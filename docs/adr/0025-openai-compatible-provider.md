# ADR 0025: OpenAI-Compatible Inference Provider

Date: 2027-01-02
Status: Proposed

## Context

Self-hosted inference worked only through Ollama. Many self-hosted and hosted
servers (vLLM, llama.cpp server, LM Studio, LocalAI, commercial endpoints)
speak the OpenAI chat completions API instead. Issue #903 asked for a provider
that reaches any of them. The Go API talks to Ollama through its own REST API
for image text extraction, and the agent builds Ollama models with
`langchain-ollama`; neither can reach an OpenAI-style server.

OpenAI-compatible servers expose no standard way to report a model's
capabilities. Ollama's `/api/show` is what lets Coin Copilot fail closed when
a model cannot call tools.

## Decision

Add a third provider, `openai_compatible`, beside Anthropic and Ollama rather
than replacing Ollama.

- The agent uses `langchain-openai` (`ChatOpenAI` with an admin-set
  `base_url` and optional key). It is capped below 1.7 so it stays on the
  current `langchain-core`; raising both is a separate, deliberate change.
- The base URL must be a trusted outbound origin, as Ollama's is.
- Every non-Anthropic provider searches through the existing SearXNG agent,
  selected with `uses_local_search()` rather than by provider name.
- Tool support is an explicit admin setting (`OpenAICompatToolsEnabled`,
  default off). Coin Copilot refuses to run on this provider until it is on.
  We do not infer tool support from `/models`, which only lists names.
- Go extracts image text through the chat completions API with an image data
  URL when this provider is selected, and through Ollama otherwise, as before.

## Consequences

- One more provider to keep working, with its own settings, client and tests.
- Structured output depends on each server's JSON-schema support, which
  varies; callers already treat non-Anthropic structured output as fallible.
- A model the admin wrongly marks as tool-capable can make Copilot answer
  without consulting the collection. The setting's help text says so.
- Routing Ollama through its own OpenAI-compatible endpoint, and dropping
  `ChatOllama` and the Go Ollama client, remains possible later. It would lose
  the `/api/show` capability check, so it is not part of this decision.

## Related

- Issue #903
- `src/agent/app/llm/provider.py`, `src/agent/app/llm/capabilities.py`
- `src/api/services/openai_compat_service.go`
