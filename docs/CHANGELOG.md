# Changelog

All notable changes to the Aurearia project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- **OpenAI-compatible AI provider** — Admin → AI Configuration can now point
  the app at any server that speaks the OpenAI chat API (vLLM, llama.cpp
  server, LM Studio, LocalAI or a hosted endpoint): base URL, model, optional
  API key and timeout. Analysis, search (through SearXNG), text extraction
  and the provider status check all use it. Coin Copilot runs only after the
  admin confirms the model supports tool calls. The server's origin must be
  listed in `AGENT_TRUSTED_OUTBOUND_ORIGINS`. Ollama and Anthropic are
  unchanged.

- **Year in Review** — Stats now opens a swipeable story of last year's
  collecting: coins added, how the collection grew, the busiest month, top
  rulers, the type, metal and era mix, the first and last coins of the year,
  auction wins and losses, and coins sold. Amounts appear on one slide only
  (spend, value at the start and end of the year, cost basis, unrealized gain,
  return on cost, sales and realized gain). Sharing uses the standard coin
  share card with counts and no amounts. Coins without a purchase date are
  not counted, and the story says how many were left out.

- **CNG auction lots in Add from URL** — `auctions.cngcoins.com` lot links
  now include the estimate, current bid or hammer price, sale name, lot
  number, closing time and lot status, read from the same page with no extra
  request. Links that differ only by their slug are recognised as the same
  lot, and the page's placeholder title (`{{template.title}}`) is no longer
  used as the coin name.

- **Add to wishlist from Coin Copilot** — Paste a dealer or auction listing
  link into Copilot and ask to add it to your wishlist. Copilot prepares the
  same review form as **Add from URL** under its answer; the coin is added
  only when you press **Confirm and add**. Links that cannot be read are
  reported in the answer instead of failing the run. See
  [Coin Copilot](features/coin-copilot.md#wishlist-proposals-from-a-link).

- **Harlan J. Berk listings in Add from URL** — HJB item links
  (`hjbltd.com/#!/inventory/item-detail/…`) now load the coin's title, grade,
  metal, price, sale and full description. Previously every HJB link returned
  the site's empty page. The same coin linked from a sale page or an
  inventory page is now recognised as a duplicate. Both the obverse and the
  reverse photos are offered for attaching.

- **Upcoming auctions over MCP** — `list_auction_lots` accepts `upcoming: true`
  to return only lots whose auction has not yet ended (by `auctionEndTime`,
  falling back to `saleDate`), sorted soonest-ending first. Questions like
  "show me upcoming auctions I'm bidding on" now resolve in one call instead of
  client-side date filtering across every page.

- **Refined MCP coin viewer for large collections** — The coin viewer says
  "Showing 20 of 312 coins", pages through the rest with **Show more**, and
  can filter inside the panel without asking Claude again. Results above
  eight coins switch to compact rows (with a grid/list toggle). Cards show
  attribution, era and mint, grade, metal and value; the detail view groups
  attribution and physical facts, shows value, price paid and gain or loss,
  and switches between obverse and reverse photos.

- **MCP collection search reports how many coins matched** —
  `search_collection` now returns the total number of matches with each page
  and accepts an `offset`, so agents and the coin viewer can tell when a
  result was cut off at 20 and fetch the rest. See
  [MCP Agentic Harness](features/mcp-agentic-harness.md#read-only-data-tools).

- **Coin viewer for MCP Apps hosts** — In MCP clients that support MCP Apps
  (Claude Desktop, VS Code GitHub Copilot, Goose, MCPJam and others),
  `search_collection` and `get_coin` now open an interactive coin viewer with
  photo thumbnails and a detail view, instead of only JSON. Photos load
  through the new app-only `get_coin_images` tool, so they stay behind the
  API key. The viewer is built with Vue, sizes itself to its content, and
  keeps thumbnails when you go back from a coin to the results. Text-only
  clients see no change. See
  [MCP Agentic Harness](features/mcp-agentic-harness.md#coin-viewer-mcp-apps).

- **Change an API key's access in place** — Settings → Keys has an access
  picker next to each key, and `PATCH /api/auth/api-keys/{id}` sets it, so a
  script or app keeps its key when it needs Read/Write or Copilot. Creating,
  changing and revoking keys now needs a signed-in session: an API key, even a
  write key, can no longer mint another key or change its own access. See
  [Authentication](authentication.md#changing-a-keys-access).

- **Life store feed** — `GET /api/lifestore/records` lists every coin the
  caller owns, collection, wishlist and sold, with tags, sets, catalog
  references, journal and value history, a page at a time, for the household's
  read-only life store. A read-only API key is enough; nothing can be changed
  through it. See the [API reference](api-reference.md#life-store-feed).

- **Coin Copilot web research** — With an Anthropic model, Coin Copilot answers
  general numismatic questions (attribution, catalogue references, legends,
  history, authenticity, grading) using provider-executed web search and web
  fetch, reads links the owner shares, and cites its sources. Dealer, auction
  and price questions still go to the specialist tools first. Ollama runs
  without web tools. Runs started over MCP get the same behaviour; the MCP
  skill and docs now route research questions to Copilot. See
  [Coin Copilot](features/coin-copilot.md#web-research).
- **Private original attribution cards** - Manual Add, Edit and confirmed AI
  intake retain card photographs privately. Share offers the originals as
  separate attachments alongside the generated collector ticket. Galleries,
  public showcases, followers and visual catalogs exclude them; sale recording
  is unchanged. Previously discarded originals cannot be recovered.

- **Collector-ticket share cards** — Coin sharing places obverse and reverse
  images above a cream attribution ticket with stored legends, descriptions,
  dimensions and catalogue references. Long attribution is preserved; private
  notes, values and owner details remain excluded.
- **Feature 366 native MCP agentic harness** — Aurearia now exposes a
  default-off, owner-scoped Streamable HTTP endpoint at `/api/mcp`. Eight
  read-only tools cover collection, wishlist, auction, and statistics data;
  four additional tools start, inspect, resume, and cancel durable Coin
  Copilot runs only for API keys with the explicit `copilot` capability. The
  adapter is stateless, rate-limited, request-bounded, and ships with a
  portable Agent Skill and GitHub Copilot CLI setup guidance. See
  [MCP Agentic Harness](features/mcp-agentic-harness.md).
- **Outbid notifications** — Losing the lead on an auction lot you are bidding on
  now notifies you, in-app and by Pushover. The app showed an `OUTBID` badge but
  said nothing: the badge was computed in the browser and the server never
  evaluated the condition. Outbid state now comes from the provider's own
  winning-bidder identity rather than a max-bid comparison, which proxy bidding
  makes unreliable in both directions. It fires once per time the lead is lost —
  not once per sync while you are behind — and re-arms when you retake it. Each
  lot names where the bidding stands and how long is left to respond, with the
  lot number linked to the auction site. CNG only; NumisBids exposes no bid
  signal (F022). Requires a background sync to be enabled in Admin → Schedules.
  See `specs/_backlog/F034-auction-outbid-notification.md`.

### Fixed

- **Releases from the wrong branch** — A pull request into `main` from a
  branch other than `beta` merged a commit with no built image, so the
  release failed with "not found" and `latest` was not updated. The new
  Promotion Guard check fails such pull requests before they are merged.

- **Add from URL reads the whole listing on vCoins and other ASP.NET sites** —
  these sites wrap the entire page in one form, which the page cleaner
  discarded, so proposals lost the full description, grade, references and
  visible price. Only forms without the page heading (search, bid, newsletter)
  are now dropped. A schema.org product price and availability are also passed
  to extraction as plain lines, so the listed price and currency are captured.

- **January 2027 Go standard-library advisories** — Go 1.26.12 (go.mod and
  the pinned `golang:1.26.12-alpine` builder) fixes GO-2026-7051 and
  GO-2026-7052 in `net/http`'s HTTP/2 code, which the API reaches through
  Server-Sent Events and its agent client. No code changes.

- **November 2026 Go standard-library advisory** — Go 1.26.11 (go.mod and the
  pinned `golang:1.26.11-alpine` builder) fixes GO-2026-6859, an HTTP/1 server
  crash from a `MaxBytesReader` header race in `net/http`, which every API
  request path reaches. No code changes.

- **Clearer coin details in the MCP coin viewer** — The detail view listed
  missing fields by their internal names (`weightGrams`, `vendorSku`) and could
  show a field and list it as missing at the same time (material "Other").
  Missing fields now read as words, fields the server counts as missing are no
  longer shown as values, prices use the same US-dollar format as the rest of
  Aurearia, and obverse and reverse photos sit in matching square frames.

- **No empty scrollbar in the MCP coin viewer** — In Claude Desktop the coin
  viewer showed a scrollbar with nothing to scroll, because the border the host
  draws around the panel made the frame a few pixels shorter than the viewer's
  height. The viewer now hides overflow that small, and keeps scrolling when
  a host caps the panel height.

- **MCP collection searches no longer fail on a large `limit`** —
  `search_collection`, `list_wishlist` and `top_coins_by_value` rejected any
  `limit` above their maximum (20, 50 and 10) with "invalid tool input", and
  their schemas never said what the maximum was, so agents that asked for
  more got an error instead of results. Each tool's schema now states its
  default and maximum, and larger values return the maximum. A `limit` below
  1 is still rejected.

- **Read-only API keys can no longer change data** — On the REST API, a key
  with only `read` (or `read,copilot`) capability could create, edit and
  delete coins and other records, and create a new key for itself. Any POST,
  PUT, PATCH or DELETE made with an API key now needs `write`, and returns 403
  otherwise. Browser sessions, write keys, the external tools and MCP are
  unchanged.

- **Late-October 2026 dependency advisories** — DOMPurify 3.4.17 (critical
  sanitizer bypasses), undici 8.12.3, serialize-javascript 7.1.4 and vitest
  4.1.12 come from their patched releases. The fast-uri override moves from
  3.1.8, which is now affected, to 3.1.9. The agent's dev-only pip-audit
  toolchain constrains filelock to 4.2.1 or later. zod under
  @imgly/background-removal has no compatible fix and is recorded as a
  reviewed audit exception.

- **October 2026 security-gate advisories** — Go 1.26.10 and its pinned builder
  image fix a `crypto/x509` standard-library advisory reachable from WebAuthn
  login. Constraints raise the agent's transitive aiohttp to 3.14.4 and certifi
  to 2026.10.19; the web app moves to vite 8.1.6, markdown-it 15.0.3 and
  follow-redirects 1.16.1. Audit thresholds are unchanged.
- **Repeated beta/PR/main validation** - Full validation runs on beta; release
  PRs and main verify identical tested content and trusted source/image evidence.
  Owner-approved main publishing promotes the recorded beta digests without
  rebuilding the images. Different content requires full beta revalidation.

- **Security-gate dependency findings** — Go 1.26.9 and the matching pinned
  builder image address standard-library advisories. Targeted Go networking,
  npm transitive and Python transitive updates address the corresponding
  dependency/container findings without weakening audit thresholds.
- **Admin schedule run-history tables overflowed on mobile** — Every run-history
  table in Admin → Schedules burst its card on a narrow PWA viewport, clipping
  the right-hand columns (Duration, Errors) with no way to reach them. All
  eleven tables across the seven schedule sections now sit in an
  `overflow-x-auto` wrapper, the same pattern the availability-run tables use.
  Desktop layout is unchanged.

### Fixed

- **In-app help pointed at the wrong screens** — The Getting Started flow sent
  new users to Settings → Data for the CSV template and import (both live under
  **Backups**), auction credentials were listed under Account instead of
  **Connections**, the Coin Agent was reached through a "Wish List → Find Coins"
  button that no longer exists, and Quick Capture and Coin Lookup were described
  without saying that both now live under **Identify Coin**. All corrected, and a
  "Where Things Live in Settings" table was added so the next reorganisation is
  one edit. `docs/features/pdf-export.md` and `docs/features/custom-tags.md`
  carried the same settings-tab drift and were corrected too.
- **CSV template wrote unusable era values** — The downloadable template put
  reign dates (`27 BC - 14 AD`) in the `era` column, which is an
  admin-configured enum, so importing the template as-is produced coins that no
  era filter matched. The template now ships `ancient` and keeps the reign dates
  with the ruler, and the help says so explicitly.

### Changed

- **In-app help now covers the whole app** — The feature tour gained the areas it
  never described: the AI assistants (coin analysis, deep identification,
  grading, price trends, gap analysis, photography guide, similar lots), tags,
  bulk operations, storage locations, journals, sold-coin profit and loss,
  shipment tracking with ParcelApp, purchase reminders, the calendar, backups and
  PDF export, saved conversations, followers and biometric login. Stats views now
  list Time Machine, and the Emperor Tracker is placed under Sets where it lives.
- **Auction price alert layout** — The price alert now leads with the lot's title
  and lot number, names the sale on its own line, and states the current high
  bid against the target it crossed (`475.00 USD (275.00 over target)`) instead
  of the stuttering `Current bid: current high bid 475.00 USD`. The Pushover
  push is rich HTML with the lot number linked straight to the lot on the
  auction site, matching the watch-bid digest. In-app notification cards now
  preserve the line breaks their messages are composed with, so every
  multi-line notification reads as lines rather than one run-on paragraph. See
  `specs/_backlog/F033-auction-price-alert-lot-block.md`.

### Added

- **Watch bid digest bid comparison and lot links** — Every lot in the Auction
  Watch Bid Digest now says how its bid moved since the previous digest — `up
  from 75.00`, `down from 95.00`, or `no change` — instead of restating the
  current bid with no context. A lot reported for the first time shows its bid
  alone. The digest is now a rich-HTML Pushover push: lots are grouped under
  their sale, each lot's title is bold, and its lot number links straight to
  that lot on the auction site. Long provider catalog titles are shortened to
  their identifying clause. The comparison baseline only moves when a digest is
  actually delivered, so a failed push or a lot trimmed for length never loses a
  change. See `specs/_backlog/F032-watch-bid-digest-change-comparison.md`.

- **New auction lot notifications** — The background watchlist sync now sends one
  batched notification when it starts tracking lots you watched or bid on at
  NumisBids or CNG. The Pushover push is rich HTML listing each lot's coin name,
  auction house and sale, lot number, and whether it is being watched or bid on,
  with a fully-qualified link to that lot in the app (`/auctions?lot=<id>`, a new
  deep link on the Auctions page). Requires **Public App URL** in Admin →
  Settings for the links; users without Pushover still get the in-app
  notification. See `specs/_backlog/F031-auction-sync-new-lot-notifications.md`.
- **Now bidding alerts** — The same sync sends a separate batched notification
  when a lot you were only watching moves to bidding (the provider now reports a
  bid of yours on it), carrying the current high bid and your max bid alongside
  the lot's app link. CNG only in practice, since NumisBids exposes no bid data.

## [4.0.0] — 2026-08-15

### Added

- **Deep Analysis** — Optional persisted background identification for new intake
  and saved coins with obverse/reverse image analysis, ephemeral hints, automatic
  provider routing, bounded fan-out, replayable SSE progress, cancel/retry, cited
  synthesis, and editable confirm-gated proposals.
- **OCRE provider** — Roman Imperial coin-type evidence through fixed-template
  Nomisma SPARQL with canonical OCRE links and visible ODbL 1.0 / American
  Numismatic Society attribution. Disabled by default.
- **Nomisma mint authority linking** — Admin-confirmed links from global mint
  locations to Nomisma concepts with CC BY 4.0 attribution.
- **Improved Numista lookup** — Editable generated queries, deterministic
  relevance scoring, bounded enrichment, caching, telemetry, and selected
  reference persistence.

- **Health endpoints** — `GET /health` and `GET /healthz` for container orchestration probes
- **API rate limiting** — General 120 req/min limit on all protected routes; 30 req/min on expensive write operations (image uploads, AI analysis, agent chat, imports)
- **ESLint config** — Flat config with `eslint-plugin-vue` and `typescript-eslint` for the Vue/TS frontend
- **golangci-lint config** — Go linter with errcheck, gocritic, misspell, bodyclose, staticcheck
- **Comprehensive API reference** — 19 missing endpoints documented; field name corrections applied
- **Project constitution** — 16 principles (v1.1.0) governing all code changes, referenced by Squad agent charters
- **Constitution enforcement** — Automated design token tests (border-radius, hex colors, font-size budgets)
- **Layer READMEs** — New README.md files for `src/api/`, `src/agent/`, replaced default Vite template in `src/web/`
- **CNG Auctions support** — Import CNG lots, sync CNG watched lots, and filter auction tracking by provider alongside NumisBids
- **Encrypted auction credentials** — Stored NumisBids and CNG provider passwords are encrypted at rest with lazy plaintext migration
- **Agentic set proposals** — Agentic set creation now submits a proposal request, runs asynchronously through the Python agent service, notifies the user when ready, and requires human review before any set is created
- **Coin Agent note saving** — Completed Coin Agent answers can be reviewed as markdown and saved into Notes from the chat surface
- **OCRE Deep Analysis provider (beta)** — Online Coins of the Roman Empire (OCRE, via the Nomisma.org SPARQL endpoint) is now a first-class, deterministic automated Deep Analysis provider for Roman Imperial coin-type identification. Off by default behind the admin-gated `DeepIdentificationOCREEnabled` flag (rollback = flag off; zero OCRE calls when disabled). Closes Feature 344 gate G-OCRE / T155. Go owns the fixed-template, injection-proof SPARQL boundary (only validated Nomisma id slugs are interpolated as bracketed URIs), bounded per-job call budget, cache, scoring, and the authenticated internal `ocre_search` tool; Python stays stateless. Typed partial outcomes (timeout/unavailable/no_match/invalid) never fail the overall job. Visible attribution on every surface where OCRE contributes: "Online Coins of the Roman Empire (OCRE), American Numismatic Society — ODbL 1.0." See [ADR 0010](adr/0010-ocre-odbl-provider.md).

### Changed

- **Coin identification choices** — Quick Identify remains the default fast path;
  Deep Analysis is an explicit opt-in for richer evidence and continues in the
  background across UI disconnects.
- **Provider boundaries** — NGC remains official-link-out only. Automated RPC
  integration is paused because no supported API or downloadable corpus is
  available; RPC images and data are not ingested.
- **Go toolchain** — All intentional pins now use Go 1.26.6.
- **CoinDetailPage decomposition** — Reduced from 1130 to ~360 lines; extracted CoinTagsSection, CoinInfoGrid, CoinActionsPanel, CoinAIAnalysis, CoinListingStatus sub-components
- **Desktop layout** — Sticky image sidebar with 2-column dashboard; sticky action bar at top: 61px
- **Mobile/PWA** — Removed sticky positioning leak; single-column layout preserved
- **formatCurrency** — Shared utility in `@/utils/format.ts` adopted across all components (replaced 6 local copies)
- **Documentation overhaul** — Updated ARCHITECTURE.md, SDD.md, features.md, social-feature.md, security-principles.md, threat-model.md, incident-response.md, references.md, authentication.md, deployment.md, getting-started.md, copilot-instructions.md
- **Coin Sets terminology** — Set types are now Standard, Goal, Smart, and Agentic; legacy Open/Defined terminology is retired in user-facing docs
- **Museum Tray display** — Tray cards now show purchase dates in `YYYY-MM-DD`; wishlist placeholders are more transparent and display `TBD`

### Fixed

- Store link rendering — Clickable link with "View Listing" fallback
- Docker TS build — Nullable props use `?? ''` coalescing for strict `vue-tsc --build`
- Actions + AI Analysis — Stacked full-width instead of squeezed side-by-side
- PWA mobile regression — Sticky CSS scoped to desktop-only `@media (min-width: 769px)`
- Sticky action bar gap — Aligned `top: 61px` with actual navbar height (60px content + 1px border)
- Removed stray `console.log` statements from `useCoinSearchChat.ts`

### Security

- **Deep Analysis isolation** — Go owns authenticated job-scoped provider tools,
  persistence, artifact cleanup, citation allowlists, and confirm-gated writes;
  the Python agent remains stateless and receives no database access.

---

## [1.0.0] — 2026-04-26

### Added

- **Core coin CRUD** — Create, read, update, delete coins with full metadata (ruler, denomination, material, grade, era, provenance, purchase/sale details)
- **Image management** — Multi-image upload (file + base64), obverse/reverse/detail types, primary image selection, proxy and scrape helpers
- **AI analysis** — Vision model coin analysis, text extraction, multi-provider support (Anthropic + Ollama)
- **Multi-agent service** — Python FastAPI/LangGraph service with 5 team pipelines (Coin Search, Coin Shows, Coin Analysis, Portfolio Review, Availability Check)
- **Auction tracking** — NumisBids and CNG Auctions integration, import/sync watchlists, lot-to-coin conversion, calendar event linking
- **Social features** — Follow/accept/block users, view follower coins, comments, ratings, public profiles
- **Showcases** — Curated public galleries with drag-and-drop ordering, shareable slugs
- **Collection tools** — Tags, bulk operations, journal entries, value history tracking, suggestions autocomplete
- **Statistics dashboard** — Collection stats, category/era distribution, portfolio value history charts
- **Calendar** — Auction events, price alerts, bid reminders
- **Notifications** — In-app notifications for wishlist status changes and new follower coins
- **User management** — JWT + API key auth, WebAuthn/passkey biometric login, user profiles, avatars
- **Admin panel** — User management, app settings, availability/valuation runs, connection testing, log viewer
- **Export/Import** — JSON collection export/import, PDF catalog generation
- **PWA** — Installable progressive web app with offline support, dark theme default
- **Architecture enforcement** — `architecture_test.go` enforces layered import rules via AST parsing
- **Scheduled jobs** — Automated valuation runs and availability checks with configurable intervals
