"""LLM provider factory — selects Anthropic, Ollama or an OpenAI-compatible server per request."""

import logging
from collections.abc import Iterable
from typing import Any

from langchain_core.language_models import BaseChatModel
from langchain_core.runnables import Runnable
from langgraph.graph.state import CompiledStateGraph

from app.models.requests import LLMConfig
from app.outbound import validate_outbound_url

logger = logging.getLogger(__name__)

# Anthropic server-side tool — executed by Anthropic's servers, not us.
WEB_SEARCH_TOOL = {"type": "web_search_20250305", "name": "web_search"}
ANTHROPIC_CACHE_CONTROL = {"type": "ephemeral"}
# These models reject forced tool use (`tool_choice` any/tool) with a 400, which
# LangChain's function_calling structured output relies on.
NO_FORCED_TOOL_MODEL_PREFIXES = ("claude-opus-5-5", "claude-sonnet-5-5", "claude-fable-5-1", "claude-mythos-5-1")


def get_chat_model(config: LLMConfig) -> BaseChatModel:
    """Create a LangChain chat model from the per-request LLM config."""
    if config.provider == "anthropic":
        from langchain_anthropic import ChatAnthropic

        model_name = config.model or "claude-sonnet-5"
        logger.debug("Creating Anthropic model: %s", model_name)
        return ChatAnthropic(
            model=model_name,
            api_key=config.api_key,
            max_tokens=12000,
            model_kwargs={"cache_control": ANTHROPIC_CACHE_CONTROL},
        )
    elif config.provider == "ollama":
        from langchain_ollama import ChatOllama

        model_name = config.model or "llama3.1"
        base_url = validate_outbound_url(config.ollama_url or "http://localhost:11434", "ollama_url")
        logger.debug("Creating Ollama model: %s at %s", model_name, base_url)
        return ChatOllama(
            model=model_name,
            base_url=base_url,
        )
    elif config.provider == "openai_compatible":
        from langchain_openai import ChatOpenAI

        if not config.model or not config.base_url:
            raise ValueError("OpenAI-compatible provider needs a model and a base URL")
        logger.debug("Creating OpenAI-compatible model: %s at %s", config.model, config.base_url)
        # Many self-hosted servers accept any key; the client still requires one.
        return ChatOpenAI(
            model=config.model,
            base_url=config.base_url,
            api_key=config.api_key or "not-needed",
        )
    else:
        raise ValueError(f"Unknown LLM provider: {config.provider}")


def uses_local_search(config: LLMConfig) -> bool:
    """Whether web search runs through our SearXNG tool rather than the provider.

    Only Anthropic searches server-side. Every other provider gets the SearXNG
    ReAct agent from `create_search_agent`, and needs `searxng_url` for it.
    """
    return config.provider != "anthropic"


def get_structured_model(config: LLMConfig, schema: type | dict[str, Any]) -> Runnable:
    """Create a chat model bound to a strict-JSON structured-output schema.

    Per-request config, no module-level state — same shape as
    `get_chat_model`/`get_search_model`. Anthropic uses tool-based structured
    output (`method="function_calling"`, its reliable default), except models
    that reject forced tool use, which use Anthropic structured outputs
    (`method="json_schema"`); Ollama and OpenAI-compatible servers use
    their JSON/schema format mode (`method="json_schema"`), which is
    considerably less reliable across models and servers and MUST be treated
    by callers as something that can return `parsing_error` or malformed
    output rather than a guaranteed-conformant object.

    `include_raw=True` so a caller can inspect the raw model message (for a
    prose-extraction fallback) even when structured parsing fails, without
    making a second LLM call.
    """
    model = get_chat_model(config)
    rejects_forced_tools = config.provider == "anthropic" and (config.model or "").startswith(
        NO_FORCED_TOOL_MODEL_PREFIXES
    )
    method = "function_calling" if config.provider == "anthropic" and not rejects_forced_tools else "json_schema"
    logger.debug("Binding structured output schema=%s method=%s", getattr(schema, "__name__", schema), method)
    return model.with_structured_output(schema, method=method, include_raw=True)


def get_search_model(config: LLMConfig, allowed_domains: Iterable[str] | None = None) -> Runnable:
    """Create a chat model with web search enabled (Anthropic only).

    For Anthropic: binds the built-in web_search tool (server-side, handled
    by Anthropic's servers — no local tool execution needed).
    For other providers: returns a plain model. Use create_search_agent()
    instead for full tool-calling search via SearXNG.
    """
    model = get_chat_model(config)
    if config.provider == "anthropic":
        logger.debug("Binding Anthropic web_search tool")
        tool = dict(WEB_SEARCH_TOOL)
        domains = sorted({domain.strip().lower() for domain in allowed_domains or () if domain.strip()})
        if domains:
            # Enforced by the search provider, not just requested in the prompt.
            tool["allowed_domains"] = domains
        return model.bind_tools([tool])
    return model


def create_search_agent(config: LLMConfig) -> CompiledStateGraph:
    """Create a ReAct search agent with the SearXNG tool (non-Anthropic providers).

    Returns a compiled LangGraph agent that accepts {"messages": [...]}
    and returns {"messages": [...]}.  The model decides when to call
    the SearXNG search tool, mirroring how Anthropic's built-in
    web_search works server-side.

    Only for providers where `uses_local_search` is true — Anthropic uses
    get_search_model() instead.
    """
    from langchain.agents import create_agent

    from app.tools.search import create_searxng_search

    model = get_chat_model(config)
    search_tool = create_searxng_search(config.searxng_url)
    logger.debug("Creating ReAct search agent (%s) with SearXNG, url=%s", config.provider, config.searxng_url)
    return create_agent(model, tools=[search_tool])
