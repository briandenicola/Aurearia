"""The openai_compatible provider: request contract, model factory, search
routing and the fail-closed Coin Copilot capability check."""

import sys
import types

import pytest
from pydantic import BaseModel, ValidationError

from app.llm.capabilities import CopilotCapabilityError, bind_coin_copilot_model
from app.llm.provider import get_chat_model, get_structured_model, uses_local_search
from app.models.requests import LLMConfig

TRUSTED_BASE_URL = "http://test-api:8080/v1"


class _FakeChatOpenAI:
    instances: list["_FakeChatOpenAI"] = []

    def __init__(self, **kwargs):
        self.kwargs = kwargs
        self.structured_calls: list[dict] = []
        _FakeChatOpenAI.instances.append(self)

    def with_structured_output(self, schema, **kwargs):
        self.structured_calls.append({"schema": schema, **kwargs})
        return "structured"


@pytest.fixture
def fake_openai(monkeypatch):
    _FakeChatOpenAI.instances = []
    monkeypatch.setitem(sys.modules, "langchain_openai", types.SimpleNamespace(ChatOpenAI=_FakeChatOpenAI))
    return _FakeChatOpenAI


def compat(**overrides) -> LLMConfig:
    values = {"provider": "openai_compatible", "model": "qwen3", "base_url": TRUSTED_BASE_URL}
    values.update(overrides)
    return LLMConfig(**values)


class TestLLMConfig:
    def test_keeps_base_url_path_key_searxng_and_tools_flag(self):
        config = compat(
            base_url=f"{TRUSTED_BASE_URL}/",
            api_key="sk-local",
            searxng_url="http://test-api:8080",
            tools_enabled=True,
            ollama_url="http://test-api:8080",
        )
        assert config.base_url == TRUSTED_BASE_URL
        assert config.api_key == "sk-local"
        assert config.searxng_url == "http://test-api:8080"
        assert config.tools_enabled is True
        assert config.ollama_url == ""

    def test_rejects_an_untrusted_base_url(self):
        with pytest.raises(ValidationError, match="base_url origin is not trusted"):
            compat(base_url="https://inference.example.net/v1")

    @pytest.mark.parametrize("provider", ["anthropic", "ollama"])
    def test_other_providers_drop_base_url_and_tools_flag(self, provider):
        config = LLMConfig(
            provider=provider,
            model="m",
            base_url="https://inference.example.net/v1",
            tools_enabled=True,
        )
        assert config.base_url == ""
        assert config.tools_enabled is False


class TestModelFactory:
    def test_builds_chat_openai_against_the_base_url(self, fake_openai):
        get_chat_model(compat(api_key="sk-local"))
        assert fake_openai.instances[-1].kwargs == {
            "model": "qwen3",
            "base_url": TRUSTED_BASE_URL,
            "api_key": "sk-local",
        }

    def test_sends_a_placeholder_key_when_none_is_configured(self, fake_openai):
        get_chat_model(compat())
        assert fake_openai.instances[-1].kwargs["api_key"] == "not-needed"

    @pytest.mark.parametrize("missing", ["model", "base_url"])
    def test_requires_model_and_base_url(self, fake_openai, missing):
        with pytest.raises(ValueError, match="needs a model and a base URL"):
            get_chat_model(compat(**{missing: ""}))

    def test_structured_output_uses_json_schema(self, fake_openai):
        class Schema(BaseModel):
            value: str

        get_structured_model(compat(), Schema)
        call = fake_openai.instances[-1].structured_calls[-1]
        assert call["method"] == "json_schema"
        assert call["include_raw"] is True


def test_only_anthropic_searches_server_side():
    assert uses_local_search(compat()) is True
    assert uses_local_search(LLMConfig(provider="ollama", model="m")) is True
    assert uses_local_search(LLMConfig(provider="anthropic", api_key="k", model="m")) is False


class _Model:
    def __init__(self):
        self.calls = []

    def bind_tools(self, tools, **kwargs):
        self.calls.append((tools, kwargs))
        return "bound"


class TestCopilotCapability:
    @pytest.mark.asyncio
    async def test_fails_closed_until_tools_are_enabled(self, monkeypatch):
        model = _Model()
        monkeypatch.setattr("app.llm.capabilities.get_chat_model", lambda _config: model)
        with pytest.raises(CopilotCapabilityError, match="not marked as supporting tools"):
            await bind_coin_copilot_model(compat(), [])
        assert model.calls == []

    @pytest.mark.asyncio
    async def test_binds_with_auto_tool_choice_when_enabled(self, monkeypatch):
        model = _Model()
        monkeypatch.setattr("app.llm.capabilities.get_chat_model", lambda _config: model)
        bound = await bind_coin_copilot_model(compat(tools_enabled=True), [])
        assert bound == "bound"
        assert model.calls == [([], {"tool_choice": "auto"})]

    @pytest.mark.asyncio
    async def test_incomplete_configuration_is_unsupported(self, monkeypatch):
        monkeypatch.setattr("app.llm.capabilities.get_chat_model", lambda _config: _Model())
        with pytest.raises(CopilotCapabilityError, match="configuration is incomplete"):
            await bind_coin_copilot_model(compat(model="", tools_enabled=True), [])
