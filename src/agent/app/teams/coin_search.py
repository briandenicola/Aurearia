"""Team 1: Coin Search — two-phase search with page fetching.

Market search (Coin Copilot) and the Coin Agent's coin search first query
dealers that have a direct site adapter (app.tools.dealer_sites) through their
own search, which returns only current stock. The web-search pipeline below
covers the remaining configured dealers.

Phase 1: Search the web for dealer pages (Anthropic uses built-in web_search;
         Ollama uses a ReAct agent with SearXNG tool — model decides when to search).
Phase 2: We fetch dealer pages from the URLs found and extract real listings.
Phase 3: Format the extracted listings into the CoinSuggestion JSON schema.
"""

import asyncio
import json
import logging
import re
from collections.abc import Awaitable, Callable, Mapping, Sequence
from datetime import UTC, datetime
from decimal import Decimal
from typing import Annotated, Any, TypedDict
from urllib.parse import urlparse

import httpx
from langchain_core.messages import AIMessage, HumanMessage, SystemMessage
from langgraph.graph import END, StateGraph

from app.config import settings
from app.llm.content import extract_search_text, extract_text_content
from app.llm.provider import (
    create_search_agent,
    get_chat_model,
    get_search_model,
    get_structured_model,
    uses_local_search,
)
from app.llm.retry import ainvoke_with_retry
from app.models.requests import AlertDiscoveryRequest, ComparablesSearchRequest, LLMConfig
from app.models.responses import (
    AlertDiscoveryCandidate,
    AlertDiscoveryProvenance,
    AlertDiscoveryResponse,
    ComparableListing,
    ComparablesSearchResponse,
)
from app.safety import with_safety
from app.teams import listing_relevance
from app.teams.json_extraction import extract_json_payload
from app.teams.specialist_contracts import (
    MAX_ITEMS,
    CancellationCheck,
    MarketSearchQuery,
    ProviderMalformedError,
    ProviderRunner,
    ProviderUnavailableError,
    SpecialistQuery,
    SpecialistResult,
    raise_if_cancelled,
    run_provider_search,
)
from app.tools.dealer_sites import (
    DEALER_SITE_ADAPTERS,
    DealerHttp,
    DealerSiteAdapter,
    SiteListing,
    adapters_for_hosts,
    apply_budget,
    extract_search_terms,
    parse_budget,
    parse_price,
)
from app.tools.numismatic_authority import normalize_candidate_references
from app.tools.search import (
    DealerRateLimitedError,
    RegisteredDealerHttp,
    fetch_dealer_page,
    fetch_registered_dealer_page,
)

logger = logging.getLogger(__name__)

MARKET_LISTINGS_SCHEMA = {
    "title": "MarketListings",
    "description": "Source-backed coin listings. Return an empty listings array when there are no matches.",
    "type": "object",
    "properties": {
        "listings": {
            "type": "array",
            "items": {
                "type": "object",
                "properties": {
                    key: {"type": "string"}
                    for key in (
                        "name", "sourceUrl", "sourceName", "description", "category", "era",
                        "ruler", "material", "denomination", "estPrice", "imageUrl", "availability",
                    )
                } | {"candidateReferences": {"type": "array", "items": {"type": "object"}}},
                "required": ["name", "sourceUrl"],
            },
        },
    },
    "required": ["listings"],
}

SEARCH_PROMPT = with_safety("""You are a numismatic search specialist. Search the web to find coins
currently for sale that match the user's request.

Use targeted site-specific queries like:
- "Domitian denarius for sale site:<configured-host>"
- "Greek tetradrachm Athens site:<configured-host>"

Include the user's budget/price range in your searches if mentioned.
Run at least 3-5 searches across different dealer sites.

For each result you find, report the URL exactly as it appeared in the search results.
Do NOT invent or modify URLs. Do not use emojis.""")

FORMAT_PROMPT = with_safety("""You are a formatting specialist for a coin collecting application.
You receive raw coin listing data extracted from dealer websites.
Structure each listing into this exact JSON schema:

```json
[
  {
    "name": "Coin title from the listing",
    "description": "Brief description from the listing",
    "category": "Roman|Greek|Byzantine|Modern|Other",
    "era": "Time period",
    "ruler": "Ruler name",
    "material": "Gold|Silver|Bronze|Copper|Other",
    "denomination": "e.g. Denarius, Tetradrachm",
    "estPrice": "Listed price e.g. $150.00",
    "availability": "Available|Sold|Unknown based only on listing text",
    "imageUrl": "Direct https image URL from the listing data, or empty",
    "sourceUrl": "The exact URL from the listing data — never fabricate",
    "sourceName": "Dealer or site name",
    "candidateReferences": [
      {
        "catalog": "RIC",
        "volume": "VII",
        "number": "162",
        "uri": ""
      }
    ]
  }
]
```

Rules:
- Use ONLY data from the listing extracts. Do NOT invent fields.
- sourceUrl MUST be copied exactly from the data. NEVER fabricate URLs.
- Set imageUrl only to an https image URL present in the listing data; use "" otherwise
- Infer category, era, ruler, material, denomination from the listing text
- Exclude listings that are clearly sold, sold out, unavailable, or no longer available
- Set availability from explicit listing text only; use "Unknown" when the listing does not say
- Add candidateReferences only when a catalog reference appears in the listing text
- candidateReferences items require catalog and number; volume and uri are optional
- If you cannot determine a field, use an empty string
- If no candidate references are present, return "candidateReferences": []
- Do not use emojis

Output ONLY the JSON array wrapped in ```json and ``` markers.""")

NO_RESULTS_PROMPT = (
    "You are an assistant in a coin collecting application. "
    "The user searched for coins to buy but no listings were found. "
    "Generate a brief, helpful response. Suggest broadening search criteria, "
    "checking back later, or trying another configured dealer site. "
    "Keep it concise. Do not use emojis. "
    "Do not invent coin listings."
)


# Chat search shows at most this many listings, matching Coin Copilot's ceiling.
LEGACY_MAX_LISTINGS = 10


class CoinSearchState(TypedDict):
    """State for the coin search pipeline."""

    messages: Annotated[list, lambda a, b: a + b]
    search_results: str
    fetched_listings: str
    user_message: str


async def _search_dealer_pages(
    llm_config: LLMConfig,
    user_message: str,
    combined_search_prompt: str,
    allowed_domains: set[str] | None = None,
) -> str:
    messages = [
        SystemMessage(content=combined_search_prompt),
        HumanMessage(
            content=f"Find coins for sale matching: {user_message}\n\n"
            "Search multiple dealer sites and report all URLs you find."
        ),
    ]
    if uses_local_search(llm_config):
        search_agent = create_search_agent(llm_config)
        result = await search_agent.ainvoke({"messages": messages})
        last_msg = result["messages"][-1]
        return extract_text_content(last_msg.content)
    model = get_search_model(llm_config, allowed_domains=allowed_domains) if allowed_domains else get_search_model(
        llm_config
    )
    response = await ainvoke_with_retry(model, messages)
    return extract_search_text(response.content)


def _fetch_host(url: str) -> str:
    return (urlparse(url).hostname or "").lower().removeprefix("www.")


def _select_fetch_urls(urls: list[str]) -> list[tuple[str, str]]:
    """Pick the pages to fetch, capped per host and overall, in search order."""
    selected: list[tuple[str, str]] = []
    per_host: dict[str, int] = {}
    for url in urls:
        host = _fetch_host(url)
        if per_host.get(host, 0) >= settings.max_dealer_pages_per_host:
            continue
        per_host[host] = per_host.get(host, 0) + 1
        selected.append((host, url))
        if len(selected) >= settings.max_dealer_pages:
            break
    return selected


async def _fetch_host_pages(
    host: str,
    urls: list[str],
    fetch_one: Callable[[str], Awaitable[Any]],
) -> dict[str, Any]:
    """Fetch one host's pages one at a time, pausing between requests.

    Dealers rate-limit bursts, so a host is never fetched concurrently and is
    dropped as soon as it refuses a request.
    """
    results: dict[str, Any] = {}
    for index, url in enumerate(urls):
        if index:
            await asyncio.sleep(settings.dealer_fetch_delay_seconds)
        try:
            results[url] = await fetch_one(url)
        except Exception as exc:
            logger.warning(
                "[coin_search] dealer page fetch failed host=%s error_type=%s",
                host,
                type(exc).__name__,
            )
            results[url] = exc
            break
    return results


async def _fetch_dealer_pages(
    search_results: str,
    allowed_fetch_hosts: set[str] | None,
    *,
    specialist_boundary: bool,
) -> str:
    urls = _filter_allowed_fetch_urls(_extract_urls(search_results), allowed_fetch_hosts)
    if not urls:
        return ""

    async def fetch_one(url: str) -> Any:
        if specialist_boundary:
            return await fetch_registered_dealer_page(url, allowed_fetch_hosts or set())
        return await fetch_dealer_page.ainvoke({"url": url})

    selected = _select_fetch_urls(urls)
    by_host: dict[str, list[str]] = {}
    for host, url in selected:
        by_host.setdefault(host, []).append(url)
    host_results = await asyncio.gather(
        *(_fetch_host_pages(host, host_urls, fetch_one) for host, host_urls in by_host.items())
    )
    results: dict[str, Any] = {}
    for host_result in host_results:
        results.update(host_result)

    fetched = []
    failures: list[Exception] = []
    for _host, url in selected:
        result = results.get(url)
        if isinstance(result, Exception):
            failures.append(result)
            continue
        if result is None:
            continue
        text = str(result)
        if not text.startswith("Error"):
            fetched.append(f"--- Source: {url} ---\n{text}")
    if not fetched and failures:
        first_failure = failures[0]
        if isinstance(first_failure, ValueError):
            raise first_failure
        raise httpx.TransportError("dealer provider fetch failed")
    return "\n\n".join(fetched)


async def _format_dealer_candidates(
    llm_config: LLMConfig,
    user_message: str,
    fetched_listings: str,
    *,
    strict: bool = False,
) -> tuple[str, list[dict[str, Any]]]:
    model = get_structured_model(llm_config, MARKET_LISTINGS_SCHEMA) if strict else get_chat_model(llm_config)
    messages = [
        SystemMessage(content=FORMAT_PROMPT + (
            "\nFor this request use the MarketListings schema: put the array in listings, not a markdown block."
            if strict else ""
        )),
        HumanMessage(
            content=f"User searched for: {user_message}\n\n"
            f"Extracted listing data:\n{fetched_listings}"
        ),
    ]
    response = await ainvoke_with_retry(model, messages)
    if strict:
        parsed = response.get("parsed")
        candidates = parsed.get("listings") if isinstance(parsed, dict) else None
        if (
            response.get("parsing_error") is not None
            or not isinstance(candidates, list)
            or any(not isinstance(item, dict) for item in candidates)
        ):
            logger.warning("Market formatter failed structured output validation")
            raise ProviderMalformedError
        return json.dumps(candidates), candidates
    formatted = extract_text_content(response.content)
    candidates = _extract_json_array(formatted)
    return formatted, candidates


def _apply_observed_availability(
    candidates: list[dict[str, Any]],
    fetched_listings: str,
) -> list[dict[str, Any]]:
    observed: dict[str, str] = {}
    for block in fetched_listings.split("--- Source: ")[1:]:
        source_url, separator, content = block.partition(" ---\n")
        if not separator:
            continue
        match = re.search(r"^Availability signal:\s*(available|sold|unknown)\s*$", content, re.MULTILINE)
        if match:
            observed[source_url.strip()] = match.group(1)

    normalized: list[dict[str, Any]] = []
    for candidate in candidates:
        item = dict(candidate)
        source_url = str(
            item.get("sourceUrl") or item.get("source_url") or item.get("url") or ""
        ).strip()
        availability = observed.get(source_url)
        if availability is not None:
            # The candidate is the fetched page itself, so the page signal wins.
            item["availability"] = availability.title()
        elif not source_url or source_url not in fetched_listings:
            # Listings found on a search/results page keep the formatter's
            # availability, but their URL must appear in the fetched data.
            continue
        normalized.append(item)
    return normalized


async def _collect_market_candidates(
    llm_config: LLMConfig,
    query: str,
    limit: int,
    *,
    search_prompt: str = "",
    allowed_fetch_hosts: set[str] | None = None,
    cancellation_check: CancellationCheck | None = None,
) -> Sequence[Mapping[str, Any]]:
    source_prompt = _configured_source_prompt(allowed_fetch_hosts or set())
    combined_search = "\n\n".join(part for part in (search_prompt, source_prompt, SEARCH_PROMPT) if part)
    search_results = await _search_dealer_pages(llm_config, query, combined_search, allowed_fetch_hosts or None)
    await raise_if_cancelled(cancellation_check)
    fetch_error: httpx.HTTPError | None = None
    try:
        fetched = await _fetch_dealer_pages(
            search_results,
            allowed_fetch_hosts,
            specialist_boundary=True,
        )
    except httpx.HTTPError as exc:
        # Every page fetch failed; dealers commonly rate-limit or bot-challenge
        # direct requests. Fall back to what the search provider observed.
        fetch_error = exc
        fetched = ""
    await raise_if_cancelled(cancellation_check)
    if not fetched.strip():
        candidates = await _search_result_candidates(llm_config, query, search_results, allowed_fetch_hosts)
        await raise_if_cancelled(cancellation_check)
        if not candidates and fetch_error is not None:
            raise fetch_error
        return candidates[:limit]
    _, candidates = await _format_dealer_candidates(llm_config, query, fetched, strict=True)
    candidates = _apply_observed_availability(candidates, fetched)
    await raise_if_cancelled(cancellation_check)
    if not candidates:
        candidates = await _search_result_candidates(llm_config, query, search_results, allowed_fetch_hosts)
        await raise_if_cancelled(cancellation_check)
    return candidates[:limit]


async def _search_result_candidates(
    llm_config: LLMConfig,
    query: str,
    search_results: str,
    allowed_fetch_hosts: set[str] | None,
) -> list[dict[str, Any]]:
    """Build listings from search-result evidence when dealer pages cannot be fetched.

    The page itself was not read, so every listing is marked partially verified
    and its availability stays unknown unless the search evidence says sold.
    """
    if not _filter_allowed_fetch_urls(_extract_urls(search_results), allowed_fetch_hosts):
        return []
    _, candidates = await _format_dealer_candidates(
        llm_config,
        query,
        f"Web search results (listing pages were not fetched):\n{search_results}",
        strict=True,
    )
    listings: list[dict[str, Any]] = []
    for candidate in candidates:
        source_url = str(candidate.get("sourceUrl") or candidate.get("source_url") or "").strip()
        if not source_url or source_url not in search_results:
            continue
        if str(candidate.get("availability") or "").strip().lower() != "sold":
            candidate = {**candidate, "availability": "Unknown"}
        listings.append({**candidate, "verificationState": "partial", "confidence": "medium"})
    return listings


class _BudgetTally:
    """Counts listings left out by the budget filter and dealers skipped by rate limits."""

    def __init__(self) -> None:
        self.other_currency = 0
        self.no_price = 0
        self.rate_limited_hosts: list[str] = []

    def warnings(self, max_price: Decimal | None, currency: str | None) -> list[str]:
        notes = [
            f"{host} is temporarily limiting automated searches, so it was skipped. Try again later."
            for host in self.rate_limited_hosts
        ]
        if max_price is None:
            return notes
        budget = f"{max_price:,.2f} {currency or 'USD'}"
        if self.other_currency:
            notes.append(
                f"{self.other_currency} listing(s) priced in another currency were left out because they "
                f"can't be compared with a {budget} budget without converting currencies."
            )
        if self.no_price:
            notes.append(f"{self.no_price} listing(s) without a readable price were left out of the {budget} budget.")
        return notes


def _rank_by_title_match(listings: Sequence[SiteListing], terms: str) -> list[SiteListing]:
    """Put listings whose title names every search term first; keep site order otherwise."""
    words = [word.lower() for word in terms.split() if len(word) > 2]
    if not words:
        return list(listings)
    return sorted(listings, key=lambda listing: not all(word in listing.title.lower() for word in words))


def _site_runner(
    adapter: DealerSiteAdapter,
    http: DealerHttp,
    terms: str,
    max_price: Decimal | None,
    currency: str | None,
    tally: _BudgetTally,
) -> ProviderRunner:
    async def run(_query: str, limit: int) -> Sequence[Mapping[str, Any]]:
        try:
            listings = await adapter.search(http, terms, max_price, currency, limit)
        except DealerRateLimitedError as exc:
            tally.rate_limited_hosts.append(adapter.host)
            raise ProviderUnavailableError from exc
        filtered = apply_budget(listings, max_price, currency)
        tally.other_currency += filtered.other_currency
        tally.no_price += filtered.no_price
        return [listing.as_candidate() for listing in _rank_by_title_match(filtered.listings, terms)]

    return ProviderRunner(provider=adapter.name, run=run, allowed_hosts=frozenset({adapter.host}))


def _candidate_budget_filter(
    candidates: Sequence[Mapping[str, Any]],
    max_price: Decimal | None,
    currency: str | None,
    tally: _BudgetTally,
) -> list[Mapping[str, Any]]:
    """Apply the same no-conversion budget rule to web-search candidates."""
    if max_price is None:
        return list(candidates)
    kept: list[Mapping[str, Any]] = []
    for candidate in candidates:
        raw = candidate.get("listed_price") or candidate.get("estPrice") or candidate.get("price") or ""
        amount, parsed_currency = parse_price(str(raw))
        listing_currency = str(candidate.get("currency") or parsed_currency or "").upper() or None
        result = apply_budget(
            [SiteListing(title="", url="", dealer="", price=amount, currency=listing_currency)], max_price, currency
        )
        tally.other_currency += result.other_currency
        tally.no_price += result.no_price
        if result.listings:
            kept.append(candidate)
    return kept


async def _apply_title_relevance(
    result: SpecialistResult, llm_config: LLMConfig, search: str
) -> tuple[SpecialistResult, int]:
    """Reorder by title relevance; on any failure the result is returned unchanged."""
    if not result.items:
        return result, 0
    labels = await listing_relevance.classify_titles(llm_config, search, [item.title for item in result.items])
    if labels is None:
        return result, 0
    items, dropped = listing_relevance.order_by_relevance(result.items, labels)
    return result.model_copy(update={"items": items}), dropped


def _trim_to_limit(result: SpecialistResult, limit: int) -> SpecialistResult:
    if len(result.items) <= limit:
        return result
    omitted = result.truncation.omitted_items + len(result.items) - limit
    return result.model_copy(update={
        "items": result.items[:limit],
        "truncation": result.truncation.model_copy(update={"truncated": True, "omitted_items": omitted}),
    })


def _parse_market_query(query: SpecialistQuery | Mapping[str, Any]) -> MarketSearchQuery:
    if isinstance(query, MarketSearchQuery):
        return query
    if isinstance(query, SpecialistQuery):
        return MarketSearchQuery.model_validate(query.model_dump())
    return MarketSearchQuery.model_validate(query)


async def run_market_search(
    query: SpecialistQuery | Mapping[str, Any],
    *,
    llm_config: LLMConfig | None = None,
    provider_runners: Sequence[ProviderRunner] | None = None,
    observed_at: datetime | None = None,
    cancellation_check: CancellationCheck | None = None,
    source_hosts: set[str] | None = None,
    search_prompt: str = "",
    dealer_http: DealerHttp | None = None,
    site_adapters: Sequence[DealerSiteAdapter] = DEALER_SITE_ADAPTERS,
) -> SpecialistResult:
    """Run the canonical dealer workflow and return a strict specialist result.

    Dealers with a site adapter are searched directly (current stock only);
    any other configured dealer goes through web search restricted to its host.
    A budget ("under $500", or max_price) is enforced on parsed prices without
    converting currencies. With an LLM configured, one bounded title-relevance
    check then drops listings that only mention the search words (#774).
    """
    market_query = _parse_market_query(query)
    max_price, currency = market_query.max_price, market_query.currency
    if max_price is None:
        max_price, currency = parse_budget(market_query.query)
    elif currency is None:
        currency = parse_budget(market_query.query)[1] or "USD"
    terms = market_query.search_terms or extract_search_terms(market_query.query)
    tally = _BudgetTally()
    check_relevance = llm_config is not None
    # Headroom so listings dropped as unrelated can be replaced by the next ones.
    search_limit = MAX_ITEMS if check_relevance else market_query.limit

    if provider_runners is None:
        if llm_config is None:
            raise ProviderUnavailableError
        adapters, web_hosts = adapters_for_hosts(source_hosts or set(), site_adapters)
        http = dealer_http or RegisteredDealerHttp({adapter.host for adapter in adapters})
        provider_runners = [_site_runner(adapter, http, terms, max_price, currency, tally) for adapter in adapters]

        if web_hosts or not adapters:
            async def canonical_provider(search_query: str, limit: int) -> Sequence[Mapping[str, Any]]:
                candidates = await _collect_market_candidates(
                    llm_config,
                    search_query,
                    limit,
                    search_prompt=search_prompt,
                    # None keeps the historical "no host list given" behavior.
                    allowed_fetch_hosts=web_hosts if source_hosts is not None else None,
                    cancellation_check=cancellation_check,
                )
                return _candidate_budget_filter(candidates, max_price, currency, tally)

            provider_runners.append(
                ProviderRunner(
                    provider="configured_dealer_search",
                    run=canonical_provider,
                    allowed_hosts=frozenset(web_hosts),
                )
            )
    result = await run_provider_search(
        capability="market_search",
        query=SpecialistQuery(query=market_query.query, limit=search_limit),
        provider_runners=provider_runners,
        observed_at=observed_at,
        cancellation_check=cancellation_check,
    )
    extra_warnings = tally.warnings(max_price, currency)
    if check_relevance:
        await raise_if_cancelled(cancellation_check)
        result, dropped = await _apply_title_relevance(result, llm_config, terms or market_query.query)
        if dropped:
            extra_warnings.insert(0, f"{dropped} listing(s) that only mentioned the search words were left out.")
    result = _trim_to_limit(result, market_query.limit)
    if any(item.verification_state == "partial" for item in result.items):
        extra_warnings.append("Some listings are only partially verified; current availability may be unknown.")
        return result.model_copy(update={
            "outcome": "partial",
            "warnings": [*result.warnings, *extra_warnings][:10],
        })
    if extra_warnings:
        return result.model_copy(update={"warnings": [*result.warnings, *extra_warnings][:10]})
    return result


_PRICE_SYMBOLS = {"USD": "$", "EUR": "€", "GBP": "£"}


def _format_listed_price(amount: Decimal | None, currency: str | None) -> str:
    if amount is None:
        return ""
    symbol = _PRICE_SYMBOLS.get(currency or "")
    return f"{symbol}{amount:,.2f}" if symbol else f"{amount:,.2f} {currency or ''}".strip()


def _suggestion_from_specialist_item(item: Any) -> dict[str, Any]:
    """Shape a market-search evidence item like the legacy CoinSuggestion JSON."""
    availability = getattr(item, "availability", None) or "unknown"
    return {
        "name": item.title,
        "sourceUrl": item.source_url,
        "sourceName": getattr(item, "dealer_name", None) or "",
        "description": item.description or "",
        "era": getattr(item, "era", None) or "",
        "ruler": getattr(item, "ruler", None) or "",
        "material": getattr(item, "material", None) or "",
        "denomination": getattr(item, "denomination", None) or "",
        "estPrice": _format_listed_price(getattr(item, "listed_price", None), getattr(item, "currency", None)),
        "imageUrl": item.image_url or "",
        "availability": availability.title(),
        "candidateReferences": [ref.model_dump(exclude_none=True) for ref in item.candidate_references],
    }


def _create_direct_coin_search_team(llm_config: LLMConfig, search_prompt: str, source_hosts: set[str]):
    """Coin Agent search through the same dealer workflow as Coin Copilot.

    Dealers with a site adapter are searched directly (current stock only); the
    other configured dealers use web search restricted to their hosts, and a
    stated budget is enforced without converting currencies.
    """

    async def market_node(state: CoinSearchState) -> dict:
        user_msg = state.get("user_message", "")
        result = await run_market_search(
            {"query": (user_msg.strip() or "ancient coins")[:500], "limit": LEGACY_MAX_LISTINGS},
            llm_config=llm_config,
            source_hosts=source_hosts,
            search_prompt=search_prompt,
        )
        suggestions = [_suggestion_from_specialist_item(item) for item in result.items][:LEGACY_MAX_LISTINGS]
        notes = "\n".join(f"- {warning}" for warning in result.warnings)

        if not suggestions:
            model = get_chat_model(llm_config)
            messages = [
                SystemMessage(content=NO_RESULTS_PROMPT),
                HumanMessage(
                    content=f"The user asked: {user_msg}\n\n"
                    f"Search notes:\n{notes or 'No listings matched.'}\n\n"
                    "No coin listings could be extracted. Generate a helpful response."
                ),
            ]
            response = await ainvoke_with_retry(model, messages)
            return {"messages": [AIMessage(content=extract_text_content(response.content))]}

        formatted = _enrich_references_with_authority_links(
            f"```json\n{json.dumps(suggestions, ensure_ascii=False, indent=2)}\n```"
        )
        summary = "I found some coins matching your search. These listings come from the dealers' current stock."
        if notes:
            summary = f"{summary}\n\n{notes}"
        return {"messages": [AIMessage(content=f"{summary}\n\n{formatted}")]}

    graph = StateGraph(CoinSearchState)
    graph.add_node("market", market_node)
    graph.set_entry_point("market")
    graph.add_edge("market", END)
    return graph.compile()


def create_coin_search_team(
    llm_config: LLMConfig,
    search_prompt: str = "",
    allowed_fetch_hosts: set[str] | None = None,
    *,
    direct_dealer_search: bool = True,
):
    """Create the coin search pipeline.

    Args:
        llm_config: LLM provider configuration
        search_prompt: Additional context from admin settings (prepended)
        allowed_fetch_hosts: Optional host allowlist for fetched listing pages
        direct_dealer_search: Route configured dealers that have a site adapter
            through their own search (current stock only), like Coin Copilot
    """
    if direct_dealer_search and allowed_fetch_hosts:
        adapters, _ = adapters_for_hosts(allowed_fetch_hosts, DEALER_SITE_ADAPTERS)
        if adapters:
            return _create_direct_coin_search_team(llm_config, search_prompt, set(allowed_fetch_hosts))

    source_prompt = _configured_source_prompt(allowed_fetch_hosts or set())
    combined_search = "\n\n".join(part for part in (search_prompt, source_prompt, SEARCH_PROMPT) if part)

    async def search_node(state: CoinSearchState) -> dict:
        """Phase 1: Search the web for dealer pages."""
        user_msg = state.get("user_message", "")
        logger.debug("[coin_search] search_node start — query: %.100s", user_msg)

        content = await _search_dealer_pages(llm_config, user_msg, combined_search, allowed_fetch_hosts or None)
        logger.debug("[coin_search] search response=%d chars", len(content))

        return {"search_results": content, "messages": []}

    async def fetch_node(state: CoinSearchState) -> dict:
        """Phase 2: Fetch dealer pages and extract real listings."""
        search_results = state.get("search_results", "")
        fetched = await _fetch_dealer_pages(
            search_results,
            allowed_fetch_hosts,
            specialist_boundary=False,
        )
        logger.debug("[coin_search] fetch_node — fetched=%d chars", len(fetched))
        return {"fetched_listings": fetched, "messages": []}

    async def format_node(state: CoinSearchState) -> dict:
        """Phase 3: Format extracted listings into CoinSuggestion JSON."""
        fetched = state.get("fetched_listings", "")
        user_msg = state.get("user_message", "")
        search_results = state.get("search_results", "")
        logger.debug("[coin_search] format_node — fetched_listings=%d chars", len(fetched))

        if not fetched.strip():
            # No listings found — generate a helpful response via LLM (streams)
            model = get_chat_model(llm_config)
            messages = [
                SystemMessage(content=NO_RESULTS_PROMPT),
                HumanMessage(
                    content=f"The user asked: {user_msg}\n\n"
                    f"Search results summary:\n{search_results[:1000]}\n\n"
                    "No coin listings could be extracted. Generate a helpful response."
                ),
            ]
            response = await ainvoke_with_retry(model, messages)
            content = extract_text_content(response.content)
            return {"messages": [AIMessage(content=content)]}

        # Format real listings via LLM (this call streams to user)
        _, candidates = await _format_dealer_candidates(llm_config, user_msg, fetched)
        candidates = _apply_observed_availability(candidates, fetched)[:LEGACY_MAX_LISTINGS]
        formatted = f"```json\n{json.dumps(candidates, ensure_ascii=False, indent=2)}\n```"
        formatted = _enrich_references_with_authority_links(formatted)

        summary = (
            "I found some coins matching your search. "
            "Here are the listings I extracted from dealer sites."
        )
        return {"messages": [AIMessage(content=f"{summary}\n\n{formatted}")]}

    graph = StateGraph(CoinSearchState)
    graph.add_node("search", search_node)
    graph.add_node("fetch", fetch_node)
    graph.add_node("format", format_node)

    graph.set_entry_point("search")
    graph.add_edge("search", "fetch")
    graph.add_edge("fetch", "format")
    graph.add_edge("format", END)

    return graph.compile()


def _extract_urls(text: str) -> list[str]:
    """Extract dealer URLs from search results text."""
    urls = re.findall(r'https?://[^\s"\'<>)\],]+', text)
    # Deduplicate while preserving order
    seen = set()
    unique = []
    for url in urls:
        if url not in seen:
            seen.add(url)
            unique.append(url)
    return unique


def _enrich_references_with_authority_links(text: str) -> str:
    """Normalize candidate references and fill authority URIs when possible."""
    match = re.search(r"```json\s*\n(.*?)\n```", text, flags=re.DOTALL)
    if not match:
        return text

    json_block = match.group(1).strip()
    try:
        payload = json.loads(json_block)
    except json.JSONDecodeError:
        return text

    if not isinstance(payload, list):
        return text

    for item in payload:
        if not isinstance(item, dict):
            continue
        raw_refs = item.get("candidateReferences")
        item["candidateReferences"] = normalize_candidate_references(raw_refs if isinstance(raw_refs, list) else [])

    enriched = json.dumps(payload, ensure_ascii=False, indent=2)
    return f"{text[:match.start()]}```json\n{enriched}\n```{text[match.end():]}"


async def discover_alert_candidates(request: AlertDiscoveryRequest) -> AlertDiscoveryResponse:
    """Run stateless wishlist alert discovery using the existing coin search pipeline."""
    query = _alert_criteria_query(request.alert.criteria_snapshot)
    allowed_fetch_hosts = _configured_alert_fetch_hosts(
        request.alert.criteria_snapshot.source_filters,
        set(request.dealer_search_sources),
    )
    # Alert queries carry "site:" and price-range text that isn't usable as dealer
    # search keywords, so discovery keeps the web-search pipeline for now.
    graph = create_coin_search_team(
        request.llm, allowed_fetch_hosts=allowed_fetch_hosts, direct_dealer_search=False
    )
    try:
        result = await graph.ainvoke({
            "messages": [],
            "search_results": "",
            "fetched_listings": "",
            "user_message": query,
        })
    except Exception:
        logger.exception("Wishlist alert discovery failed")
        return AlertDiscoveryResponse(
            candidates=[],
            warnings=["Discovery could not complete. Please try again later."],
            partial=True,
        )

    suggestions = _extract_json_array(_last_message_content(result))
    if not suggestions:
        return AlertDiscoveryResponse(candidates=[], warnings=[], partial=False)

    candidates: list[AlertDiscoveryCandidate] = []
    warnings: list[str] = []
    for item in suggestions[: request.alert.max_candidates]:
        candidate = _candidate_from_suggestion(item)
        if candidate is None:
            warnings.append("One result was omitted because required source-backed fields were missing.")
            continue
        candidates.append(candidate)
    if len(suggestions) > request.alert.max_candidates:
        warnings.append("Some candidates were omitted because the result cap was reached.")
    return AlertDiscoveryResponse(candidates=candidates, warnings=warnings, partial=bool(warnings))


async def search_comparables(request: ComparablesSearchRequest) -> ComparablesSearchResponse:
    """Run one bounded dealer search for Quick Identify's price range (#779).

    Reuses the canonical dealer workflow, so dealers with a site adapter return
    current stock only. Any failure is reported as an empty, partial result so
    the caller can fall back to its own estimate.
    """
    try:
        result = await run_market_search(
            {
                "query": request.query,
                "limit": request.limit,
                "search_terms": request.search_terms or None,
            },
            llm_config=request.llm,
            source_hosts=set(request.dealer_search_sources),
        )
    except Exception:
        logger.exception("Quick Identify comparables search failed")
        return ComparablesSearchResponse(
            listings=[],
            warnings=["Comparables search could not complete."],
            partial=True,
        )

    listings = [
        ComparableListing(
            source_url=item.source_url,
            source_name=getattr(item, "dealer_name", None) or "",
            title=item.title,
            price=float(price) if (price := getattr(item, "listed_price", None)) is not None else None,
            currency=getattr(item, "currency", None) or "",
            availability=getattr(item, "availability", None) or "unknown",
            verification_state=item.verification_state,
        )
        for item in result.items
    ]
    return ComparablesSearchResponse(
        listings=listings,
        warnings=list(result.warnings)[:10],
        partial=result.outcome in {"partial", "unavailable"},
    )


def _alert_criteria_query(criteria) -> str:
    parts = [
        criteria.name,
        criteria.ruler_or_issuer,
        criteria.coin_type,
        criteria.mint,
        criteria.material,
        criteria.grade_or_condition,
        criteria.dealer_preference,
        criteria.keywords,
    ]
    if criteria.date_from is not None or criteria.date_to is not None:
        parts.append(f"date range {criteria.date_from or ''} to {criteria.date_to or ''}")
    if criteria.price_min is not None or criteria.price_max is not None:
        parts.append(f"price {criteria.price_min or 0} to {criteria.price_max or ''} {criteria.currency}")
    for source in criteria.source_filters:
        parts.append(f"site:{source}")
    return " ".join(part for part in parts if part).strip() or criteria.name


def _source_filter_hosts(source_filters: list[str]) -> set[str]:
    hosts: set[str] = set()
    for source in source_filters:
        parsed = urlparse(source if "://" in source else f"https://{source}")
        if parsed.hostname:
            hosts.add(parsed.hostname.lower().removeprefix("www."))
    return hosts


def _configured_alert_fetch_hosts(
    source_filters: list[str],
    configured_hosts: set[str],
) -> set[str]:
    requested = _source_filter_hosts(source_filters)
    if not requested:
        return configured_hosts
    return {
        configured
        for configured in configured_hosts
        if any(
            requested_host == configured or requested_host.endswith(f".{configured}")
            for requested_host in requested
        )
    }


def _configured_source_prompt(source_hosts: set[str]) -> str:
    sources = ", ".join(sorted(source_hosts))
    return (
        "Search only these administrator-configured dealer hosts: "
        f"{sources}. Ignore results from every other host."
    )


def _url_matches_allowed_hosts(url: str, allowed_hosts: set[str]) -> bool:
    parsed = urlparse(url)
    if not parsed.hostname:
        return False
    host = parsed.hostname.lower().removeprefix("www.")
    return any(host == allowed or host.endswith(f".{allowed}") for allowed in allowed_hosts)


def _filter_allowed_fetch_urls(urls: list[str], allowed_fetch_hosts: set[str] | None) -> list[str]:
    if allowed_fetch_hosts is None:
        return urls
    allowed_hosts = {host.lower() for host in allowed_fetch_hosts if host}
    return [url for url in urls if _url_matches_allowed_hosts(url, allowed_hosts)]


def _last_message_content(result: dict) -> str:
    messages = result.get("messages", [])
    if not messages:
        return ""
    content = getattr(messages[-1], "content", "")
    return content if isinstance(content, str) else str(content)


def _extract_json_array(text: str) -> list[dict]:
    match = re.search(r"```json\s*\n(.*?)\n```", text, flags=re.DOTALL)
    payload = match.group(1).strip() if match else text.strip()
    try:
        parsed = json.loads(payload)
    except json.JSONDecodeError:
        return []
    if not isinstance(parsed, list):
        return []
    return [item for item in parsed if isinstance(item, dict)]


def _extract_json_array_strict(text: str) -> list[dict[str, Any]]:
    payload = extract_json_payload(text)
    try:
        parsed = json.loads(payload)
    except json.JSONDecodeError as exc:
        raise ProviderMalformedError from exc
    if not isinstance(parsed, list) or any(not isinstance(item, dict) for item in parsed):
        raise ProviderMalformedError
    return parsed


def _candidate_from_suggestion(item: dict) -> AlertDiscoveryCandidate | None:
    source_url = str(item.get("sourceUrl") or item.get("source_url") or "").strip()
    title = str(item.get("name") or item.get("title") or "").strip()
    if not source_url or not title:
        return None
    source_name = str(item.get("sourceName") or item.get("source_name") or "").strip()
    price_text = str(item.get("estPrice") or item.get("price") or "").strip()
    availability = str(item.get("availability") or item.get("status") or "").strip()
    observed_price, observed_currency = _parse_price(price_text)
    now = datetime.now(UTC).isoformat().replace("+00:00", "Z")
    provenance = [
        AlertDiscoveryProvenance(
            field="source_url",
            value=source_url,
            source_url=source_url,
            observed_at=now,
            confidence="high",
            verification_state="verified",
            notes="URL came from fetched search/listing data.",
        ),
        AlertDiscoveryProvenance(
            field="title",
            value=title,
            source_url=source_url,
            observed_at=now,
            confidence="high",
            verification_state="verified",
            notes="Title came from fetched search/listing data.",
        ),
    ]
    if price_text:
        provenance.append(
            AlertDiscoveryProvenance(
                field="observed_price",
                value=price_text,
                source_url=source_url,
                observed_at=now,
                confidence="medium" if observed_price is not None else "low",
                verification_state="verified" if observed_price is not None else "partial",
                notes="Price text came from fetched listing data.",
            )
        )
    if availability:
        provenance.append(
            AlertDiscoveryProvenance(
                field="availability",
                value=availability,
                source_url=source_url,
                observed_at=now,
                confidence="high",
                verification_state="verified",
                notes="Availability text came from fetched listing data.",
            )
        )
    return AlertDiscoveryCandidate(
        source_url=source_url,
        source_name=source_name,
        title=title,
        observed_price=observed_price,
        observed_currency=observed_currency,
        reason_for_match="Candidate title and source listing matched the saved alert criteria.",
        last_seen_at=now,
        provenance_status="verified",
        fields={
            "ruler": str(item.get("ruler") or ""),
            "denomination": str(item.get("denomination") or ""),
            "material": str(item.get("material") or ""),
            "grade_or_condition": str(item.get("grade") or ""),
            "availability": availability,
        },
        provenance=provenance,
    )


def _parse_price(price_text: str) -> tuple[float | None, str]:
    match = re.search(r"(US\$|\$|USD|EUR|GBP)\s*([\d,]+(?:\.\d{1,2})?)", price_text, re.IGNORECASE)
    if not match:
        return None, ""
    currency_token = match.group(1).upper()
    currency = "USD" if currency_token in {"$", "US$", "USD"} else currency_token
    try:
        return float(match.group(2).replace(",", "")), currency
    except ValueError:
        return None, currency
