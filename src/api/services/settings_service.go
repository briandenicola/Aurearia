package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/repository"
)

const DefaultCoinSearchPrompt = `You are a numismatic search specialist focused on Greek and Roman coinage up through the Byzantine Era. You specialize in finding that rare gem of a coin for just the right price.

CRITICAL RULES:
- Search for coins that are CURRENTLY FOR SALE — never return sold items or past auction results
- ONLY search the dealer sites supplied in the configured source list
- Add "for sale" or "buy now" to your search queries
- For EACH result, you MUST provide the exact URL to the listing page
- NEVER invent, guess, or recall URLs from memory — only use URLs from search results
- Return ONLY results you actually found in your search
- If a listing says "SOLD", "Auction ended", or "Realized price" — SKIP IT
- ACSSearch.info is a PAST auction archive — do NOT use it
- Quality over quantity — 2 verified, available results beat 5 questionable ones
- Flag any concerns about authenticity or condition
- Mention dealer/auction house reputation if known`

func (s *SettingsService) GetCoinSearchPrompt() string {
	if prompt := s.GetSetting(SettingCoinSearchPrompt); prompt != "" {
		return prompt
	}
	return DefaultCoinSearchPrompt
}

const (
	SettingAIProvider                         = "AIProvider"
	SettingOllamaURL                          = "OllamaURL"
	SettingOllamaModel                        = "OllamaModel"
	SettingObversePrompt                      = "ObversePrompt"
	SettingReversePrompt                      = "ReversePrompt"
	SettingTextExtractionPrompt               = "TextExtractionPrompt"
	SettingOllamaTimeout                      = "OllamaTimeout"
	SettingLogLevel                           = "LogLevel"
	SettingPublicAppURL                       = "PublicAppURL"
	SettingNumistaAPIKey                      = "NumistaAPIKey"
	SettingNumistaSearchTTLHours              = "NumistaSearchTTLHours"
	SettingNumistaDetailTTLHours              = "NumistaDetailTTLHours"
	SettingNumistaEnrichmentLimit             = "NumistaEnrichmentLimit"
	SettingNumistaSearchResultLimit           = "NumistaSearchResultLimit"
	SettingNumistaSearchTimeoutSeconds        = "NumistaSearchTimeoutSeconds"
	SettingNumistaDetailTimeoutSeconds        = "NumistaDetailTimeoutSeconds"
	SettingAnthropicAPIKey                    = "AnthropicAPIKey"
	SettingAnthropicModel                     = "AnthropicModel"
	SettingCoinSearchPrompt                   = "CoinSearchPrompt"
	SettingDealerSearchSources                = "DealerSearchSources"
	SettingAuctionSearchSources               = "AuctionSearchSources"
	SettingCoinShowsPrompt                    = "CoinShowsPrompt"
	SettingValuationPrompt                    = "ValuationPrompt"
	SettingSearXNGURL                         = "SearXNGURL"
	SettingOpenAICompatURL                    = "OpenAICompatURL"
	SettingOpenAICompatModel                  = "OpenAICompatModel"
	SettingOpenAICompatAPIKey                 = "OpenAICompatAPIKey"
	SettingOpenAICompatTimeout                = "OpenAICompatTimeout"
	SettingOpenAICompatToolsEnabled           = "OpenAICompatToolsEnabled"
	SettingPushoverAppToken                   = "PushoverAppToken"
	SettingWishlistCheckEnabled               = "WishlistCheckEnabled"
	SettingWishlistCheckInterval              = "WishlistCheckInterval"
	SettingWishlistCheckStartTime             = "WishlistCheckStartTime"
	SettingWishlistSearchAlertsCheckEnabled   = "WishlistSearchAlertsCheckEnabled"
	SettingWishlistSearchAlertsCheckStartTime = "WishlistSearchAlertsCheckStartTime"
	SettingValuationCheckEnabled              = "ValuationCheckEnabled"
	SettingValuationCheckInterval             = "ValuationCheckIntervalDays"
	SettingValuationCheckStartTime            = "ValuationCheckStartTime"
	SettingValuationMaxCoins                  = "ValuationMaxCoins"
	SettingAuctionEndingCheckEnabled          = "AuctionEndingCheckEnabled"
	SettingAuctionEndingCheckInterval         = "AuctionEndingCheckInterval"
	SettingAuctionEndingCheckStartTime        = "AuctionEndingCheckStartTime"
	SettingAuctionWatchBidDigestEnabled       = "AuctionWatchBidDigestEnabled"
	SettingAuctionWatchBidDigestInterval      = "AuctionWatchBidDigestInterval"
	SettingAuctionWatchBidDigestStartTime     = "AuctionWatchBidDigestStartTime"
	SettingAuctionAlertsCheckEnabled          = "AuctionAlertsCheckEnabled"
	SettingAuctionAlertsCheckInterval         = "AuctionAlertsCheckInterval"
	SettingAuctionAlertsCheckStartTime        = "AuctionAlertsCheckStartTime"
	SettingCoinOfDayEnabled                   = "CoinOfDayEnabled"
	SettingCoinOfDayStartTime                 = "CoinOfDayStartTime"
	SettingCoinOfDayTimezone                  = "CoinOfDayTimezone"
	SettingScheduleTimezone                   = "ScheduleTimezone"
	SettingCollectionHealthSnapshotsEnabled   = "CollectionHealthSnapshotsEnabled"
	SettingCollectionHealthSnapshotsStartTime = "CollectionHealthSnapshotsStartTime"
	SettingExternalToolServerEnabled          = "ExternalToolServerEnabled"
	SettingRegistrationMode                   = "RegistrationMode"
	SettingBackupStatus                       = "BackupStatus"
	SettingSetSnapshotEnabled                 = "SetSnapshotEnabled"
	SettingSetSnapshotStartTime               = "SetSnapshotStartTime"
	SettingCoinCategories                     = "CoinCategories"
	SettingCoinEras                           = "CoinEras"
	SettingUSPSAPIBaseURL                     = "USPSAPIBaseURL"
	SettingUSPSAPIKey                         = "USPSAPIKey"
	SettingUSPSAPIKeyHeader                   = "USPSAPIKeyHeader"
	SettingUPSAPIBaseURL                      = "UPSAPIBaseURL"
	SettingUPSTokenURL                        = "UPSTokenURL"
	SettingUPSClientID                        = "UPSClientID"
	SettingUPSClientSecret                    = "UPSClientSecret"
	SettingUPSScope                           = "UPSScope"
	SettingFedExAPIBaseURL                    = "FedExAPIBaseURL"
	SettingFedExTokenURL                      = "FedExTokenURL"
	SettingFedExClientID                      = "FedExClientID"
	SettingFedExClientSecret                  = "FedExClientSecret"
	SettingFedExScope                         = "FedExScope"
	SettingParcelAppEnabled                   = "ParcelAppEnabled"
	SettingShipmentSyncEnabled                = "ShipmentSyncEnabled"
	SettingShipmentSyncInterval               = "ShipmentSyncInterval"
	SettingShipmentSyncStartTime              = "ShipmentSyncStartTime"
	SettingShipmentSyncBatchSize              = "ShipmentSyncBatchSize"

	// 344-deep-agentic-coin-identification settings (data-model.md §8).
	SettingDeepIdentificationEnabled            = "DeepIdentificationEnabled"
	SettingDeepIdentificationWorkerCount        = "DeepIdentificationWorkerCount"
	SettingDeepIdentificationMaxActivePerUser   = "DeepIdentificationMaxActivePerUser"
	SettingDeepIdentificationQueueDepth         = "DeepIdentificationQueueDepth"
	SettingDeepIdentificationHardTimeoutSeconds = "DeepIdentificationHardTimeoutSeconds"
	// SettingDeepIdentificationQuickLookupTimeoutSeconds bounds the
	// quick-evidence extraction pass inside Deep Analysis (a full vision LLM
	// round trip via CoinLookupService.Lookup, `runner.go:112`). Validated
	// range 5-300s; 300s mirrors agent_proxy.go's own non-streaming
	// `requestClient` ceiling (5 minutes) and is never exceeded (351 T011,
	// FR-038).
	SettingDeepIdentificationQuickLookupTimeoutSeconds = "DeepIdentificationQuickLookupTimeoutSeconds"
	SettingDeepIdentificationEventRetentionHours       = "DeepIdentificationEventRetentionHours"
	SettingDeepIdentificationResultRetentionDays       = "DeepIdentificationResultRetentionDays"
	SettingDeepIdentificationMaxProviders              = "DeepIdentificationMaxProviders"
	SettingDeepIdentificationNumistaCallBudget         = "DeepIdentificationNumistaCallBudget"
	SettingDeepIdentificationOCREEnabled               = "DeepIdentificationOCREEnabled"
	SettingDeepIdentificationOCRECallBudget            = "DeepIdentificationOCRECallBudget"
	SettingDeepIdentificationRPCEnabled                = "DeepIdentificationRPCEnabled"

	SettingCoinCopilotEnabled                     = "CoinCopilotEnabled"
	SettingCoinCopilotAttributionEnabled          = "CoinCopilotAttributionEnabled"
	SettingCoinCopilotWorkerCount                 = "CoinCopilotWorkerCount"
	SettingCoinCopilotMaxActivePerUser            = "CoinCopilotMaxActivePerUser"
	SettingCoinCopilotQueueDepth                  = "CoinCopilotQueueDepth"
	SettingCoinCopilotMaxReasoningIterations      = "CoinCopilotMaxReasoningIterations"
	SettingCoinCopilotMaxToolCalls                = "CoinCopilotMaxToolCalls"
	SettingCoinCopilotHardTimeoutSeconds          = "CoinCopilotHardTimeoutSeconds"
	SettingCoinCopilotMaxPersistedToolResultBytes = "CoinCopilotMaxPersistedToolResultBytes"
	SettingCoinCopilotEventRetentionHours         = "CoinCopilotEventRetentionHours"
	SettingCoinCopilotCheckpointRetentionDays     = "CoinCopilotCheckpointRetentionDays"
	SettingCoinCopilotResumeWindowHours           = "CoinCopilotResumeWindowHours"

	// 355-wishlist-purchase-reminders: daily scheduler settings (FR-015).
	SettingReminderCheckEnabled   = "ReminderCheckEnabled"
	SettingReminderCheckStartTime = "ReminderCheckStartTime"

	// Image variant check: thumb and medium variants for photos without them.
	SettingImageVariantCheckEnabled   = "ImageVariantCheckEnabled"
	SettingImageVariantCheckStartTime = "ImageVariantCheckStartTime"

	// Nightly rubric grading of completed Coin Copilot runs.
	SettingCopilotGradingEnabled    = "CopilotGradingEnabled"
	SettingCopilotGradingStartTime  = "CopilotGradingStartTime"
	SettingCopilotGradingDailyCap   = "CopilotGradingDailyCap"
	SettingCopilotGradingJudgeModel = "CopilotGradingJudgeModel"
)

const DefaultObversePrompt = `You are an expert numismatist specializing in ancient and modern coins. Analyze the obverse (front) of this coin and provide:
1. **Identification** – Confirm or correct the coin's identification
2. **Portrait / Design** – Describe the obverse design in detail
3. **Inscriptions** – Read all visible inscriptions and legends
4. **Condition** – Assess the obverse condition and grade
5. **Die Details** – Note any die varieties, errors, or notable features
6. **Authenticity** – Any observations relevant to authenticity`

const DefaultReversePrompt = `You are an expert numismatist specializing in ancient and modern coins. Analyze the reverse (back) of this coin and provide:
1. **Identification** – Confirm or correct the coin's identification from the reverse
2. **Design** – Describe the reverse design, motifs, and symbols in detail
3. **Inscriptions** – Read all visible inscriptions, legends, and mint marks
4. **Condition** – Assess the reverse condition and grade
5. **Die Details** – Note any die varieties, errors, or notable features
6. **Authenticity** – Any observations relevant to authenticity`

const DefaultTextExtractionPrompt = `Extract ALL text visible in this image exactly as written.
This is a store card or certificate that accompanies a coin purchase.
Preserve the original layout and formatting as much as possible.
Include store name, coin description, price, grade, reference numbers, dates, and any other text.
Return ONLY the extracted text, no commentary.`

var settingDefaults = map[string]string{
	SettingAIProvider:                         "",
	SettingOllamaURL:                          "http://localhost:11434",
	SettingOllamaModel:                        "llava",
	SettingObversePrompt:                      DefaultObversePrompt,
	SettingReversePrompt:                      DefaultReversePrompt,
	SettingTextExtractionPrompt:               DefaultTextExtractionPrompt,
	SettingOllamaTimeout:                      "300",
	SettingLogLevel:                           "info",
	SettingPublicAppURL:                       "",
	SettingNumistaAPIKey:                      "",
	SettingNumistaSearchTTLHours:              "24",
	SettingNumistaDetailTTLHours:              "168",
	SettingNumistaEnrichmentLimit:             "5",
	SettingNumistaSearchResultLimit:           "20",
	SettingNumistaSearchTimeoutSeconds:        "4",
	SettingNumistaDetailTimeoutSeconds:        "3",
	SettingAnthropicAPIKey:                    "",
	SettingAnthropicModel:                     "claude-sonnet-5",
	SettingCoinSearchPrompt:                   "",
	SettingDealerSearchSources:                "vcoins.com\nma-shops.com\nforumancientcoins.com\ncatawiki.com\nhjbltd.com",
	SettingAuctionSearchSources:               "numisbids.com\ncngcoins.com\nbiddr.com",
	SettingCoinShowsPrompt:                    "",
	SettingValuationPrompt:                    "",
	SettingSearXNGURL:                         "",
	SettingOpenAICompatURL:                    "",
	SettingOpenAICompatModel:                  "",
	SettingOpenAICompatAPIKey:                 "",
	SettingOpenAICompatTimeout:                "300",
	SettingOpenAICompatToolsEnabled:           "false",
	SettingPushoverAppToken:                   "",
	SettingWishlistCheckEnabled:               "false",
	SettingWishlistCheckInterval:              "120",
	SettingWishlistCheckStartTime:             "02:00",
	SettingWishlistSearchAlertsCheckEnabled:   "false",
	SettingWishlistSearchAlertsCheckStartTime: "03:00",
	SettingValuationCheckEnabled:              "false",
	SettingValuationCheckInterval:             "7",
	SettingValuationCheckStartTime:            "03:00",
	SettingValuationMaxCoins:                  "50",
	SettingAuctionEndingCheckEnabled:          "false",
	SettingAuctionEndingCheckInterval:         "1440",
	SettingAuctionEndingCheckStartTime:        "08:00",
	SettingAuctionWatchBidDigestEnabled:       "false",
	SettingAuctionWatchBidDigestInterval:      "1440",
	SettingAuctionWatchBidDigestStartTime:     "08:00",
	SettingAuctionAlertsCheckEnabled:          "false",
	SettingAuctionAlertsCheckInterval:         "60",
	SettingAuctionAlertsCheckStartTime:        "08:00",
	SettingCoinOfDayEnabled:                   "false",
	SettingCoinOfDayStartTime:                 "07:00",
	SettingCoinOfDayTimezone:                  "", // empty = ScheduleTimezone, then server local time
	SettingScheduleTimezone:                   "", // empty = server local time
	SettingCollectionHealthSnapshotsEnabled:   "false",
	SettingCollectionHealthSnapshotsStartTime: "04:30",
	SettingExternalToolServerEnabled:          "false",
	SettingRegistrationMode:                   "closed",
	SettingBackupStatus:                       "not_configured",
	SettingSetSnapshotEnabled:                 "false",
	SettingSetSnapshotStartTime:               "04:00",
	SettingCoinCategories:                     "Roman\nGreek\nByzantine\nModern\nOther",
	SettingCoinEras:                           "ancient\nmedieval\nmodern",
	SettingUSPSAPIBaseURL:                     "",
	SettingUSPSAPIKey:                         "",
	SettingUSPSAPIKeyHeader:                   "X-API-Key",
	SettingUPSAPIBaseURL:                      "",
	SettingUPSTokenURL:                        "",
	SettingUPSClientID:                        "",
	SettingUPSClientSecret:                    "",
	SettingUPSScope:                           "",
	SettingFedExAPIBaseURL:                    "",
	SettingFedExTokenURL:                      "",
	SettingFedExClientID:                      "",
	SettingFedExClientSecret:                  "",
	SettingFedExScope:                         "",
	SettingParcelAppEnabled:                   "false",
	SettingShipmentSyncEnabled:                "false",
	SettingShipmentSyncInterval:               "20",
	SettingShipmentSyncStartTime:              "09:00",
	SettingShipmentSyncBatchSize:              "100",

	// 344-deep-agentic-coin-identification defaults (data-model.md §8).
	// Enabled defaults to false: this is a feature-flagged, safe-by-default
	// capability; flipping it on is an explicit out-of-band rollout step.
	SettingDeepIdentificationEnabled:            "false",
	SettingDeepIdentificationWorkerCount:        "2",
	SettingDeepIdentificationMaxActivePerUser:   "1",
	SettingDeepIdentificationQueueDepth:         "32",
	SettingDeepIdentificationHardTimeoutSeconds: "420",
	// 351-vision-first-deep-identification default (T011/T012): a full
	// vision LLM round trip through the Python service needs more than the
	// prior 15s magic literal; 90s is proportionate to the work performed
	// while remaining well under the 300s agent-proxy ceiling. Pairing this
	// with the raised 420s hard timeout above keeps the post-quick-lookup
	// pipeline budget at 420-90-20=310s, at or above the pre-change ~265s
	// (see .squad/decisions/inbox/cassius-quick-lookup-budget.md).
	SettingDeepIdentificationQuickLookupTimeoutSeconds: "90",
	SettingDeepIdentificationEventRetentionHours:       "24",
	SettingDeepIdentificationResultRetentionDays:       "90",
	SettingDeepIdentificationMaxProviders:              "4",
	SettingDeepIdentificationNumistaCallBudget:         "4",
	SettingDeepIdentificationOCREEnabled:               "false",
	SettingDeepIdentificationOCRECallBudget:            "3",
	SettingDeepIdentificationRPCEnabled:                "false",
	SettingCoinCopilotEnabled:                          "false",
	SettingCoinCopilotAttributionEnabled:               "false",
	SettingCoinCopilotWorkerCount:                      "1",
	SettingCoinCopilotMaxActivePerUser:                 "1",
	SettingCoinCopilotQueueDepth:                       "16",
	SettingCoinCopilotMaxReasoningIterations:           "8",
	SettingCoinCopilotMaxToolCalls:                     "12",
	SettingCoinCopilotHardTimeoutSeconds:               "120",
	SettingCoinCopilotMaxPersistedToolResultBytes:      "32768",
	SettingCoinCopilotEventRetentionHours:              "168",
	SettingCoinCopilotCheckpointRetentionDays:          "30",
	SettingCoinCopilotResumeWindowHours:                "168",

	// 355-wishlist-purchase-reminders defaults (FR-015).
	SettingReminderCheckEnabled:   "true",
	SettingReminderCheckStartTime: "08:00",

	// Image variant check defaults: on, at a quiet hour off the half hour.
	SettingImageVariantCheckEnabled:   "true",
	SettingImageVariantCheckStartTime: "03:17",

	// Nightly Copilot grading defaults: off until an admin enables it.
	SettingCopilotGradingEnabled:    "false",
	SettingCopilotGradingStartTime:  "05:00",
	SettingCopilotGradingDailyCap:   "50",
	SettingCopilotGradingJudgeModel: "claude-sonnet-5-5",
}

type CoinCopilotSettings struct {
	Enabled                     bool
	AttributionEnabled          bool
	WorkerCount                 int
	MaxActivePerUser            int
	QueueDepth                  int
	MaxReasoningIterations      int
	MaxToolCalls                int
	HardTimeout                 time.Duration
	MaxPersistedToolResultBytes int
	EventRetention              time.Duration
	CheckpointRetention         time.Duration
	ResumeWindow                time.Duration
	Valid                       bool
}

func (s *SettingsService) GetCoinCopilotSettings() CoinCopilotSettings {
	valid := true
	readInt := func(key string, fallback, minimum, maximum int) int {
		value, err := strconv.Atoi(strings.TrimSpace(s.GetSetting(key)))
		if err != nil || value < minimum || value > maximum {
			valid = false
			return fallback
		}
		return value
	}
	readBool := func(key string, fallback bool) bool {
		switch strings.ToLower(strings.TrimSpace(s.GetSetting(key))) {
		case "true":
			return true
		case "false":
			return false
		default:
			valid = false
			return fallback
		}
	}
	timeoutSeconds := readInt(SettingCoinCopilotHardTimeoutSeconds, 120, 15, int(coinCopilotMaxExecutionTimeout.Seconds()))
	eventHours := readInt(SettingCoinCopilotEventRetentionHours, 168, 1, 720)
	checkpointDays := readInt(SettingCoinCopilotCheckpointRetentionDays, 30, 1, 365)
	resumeHours := readInt(SettingCoinCopilotResumeWindowHours, 168, 1, 720)
	return CoinCopilotSettings{
		Enabled:                     readBool(SettingCoinCopilotEnabled, false),
		AttributionEnabled:          readBool(SettingCoinCopilotAttributionEnabled, false),
		WorkerCount:                 readInt(SettingCoinCopilotWorkerCount, 1, 1, 4),
		MaxActivePerUser:            readInt(SettingCoinCopilotMaxActivePerUser, 1, 1, 3),
		QueueDepth:                  readInt(SettingCoinCopilotQueueDepth, 16, 1, 100),
		MaxReasoningIterations:      readInt(SettingCoinCopilotMaxReasoningIterations, 8, 1, 20),
		MaxToolCalls:                readInt(SettingCoinCopilotMaxToolCalls, 12, 1, 40),
		HardTimeout:                 time.Duration(timeoutSeconds) * time.Second,
		MaxPersistedToolResultBytes: readInt(SettingCoinCopilotMaxPersistedToolResultBytes, 32768, 4096, 131072),
		EventRetention:              time.Duration(eventHours) * time.Hour,
		CheckpointRetention:         time.Duration(checkpointDays) * 24 * time.Hour,
		ResumeWindow:                time.Duration(resumeHours) * time.Hour,
		Valid:                       valid,
	}
}

type NumistaSettings struct {
	SearchTTL         time.Duration
	DetailTTL         time.Duration
	EnrichmentLimit   int
	SearchResultLimit int
	SearchTimeout     time.Duration
	DetailTimeout     time.Duration
	Valid             bool
}

// GetNumistaSettings reads and validates live Numista settings. Invalid values
// fall back independently to documented defaults and mark the snapshot invalid.
func (s *SettingsService) GetNumistaSettings() NumistaSettings {
	valid := true
	readInt := func(key string, fallback, minimum, maximum int) int {
		value, err := strconv.Atoi(strings.TrimSpace(s.GetSetting(key)))
		if err != nil || value < minimum || value > maximum {
			valid = false
			return fallback
		}
		return value
	}
	searchTTLHours := readInt(SettingNumistaSearchTTLHours, 24, 1, 720)
	detailTTLHours := readInt(SettingNumistaDetailTTLHours, 168, 1, 2160)
	searchTimeoutSeconds := readInt(SettingNumistaSearchTimeoutSeconds, 4, 1, 10)
	detailTimeoutSeconds := readInt(SettingNumistaDetailTimeoutSeconds, 3, 1, 10)
	return NumistaSettings{
		SearchTTL:         time.Duration(searchTTLHours) * time.Hour,
		DetailTTL:         time.Duration(detailTTLHours) * time.Hour,
		EnrichmentLimit:   readInt(SettingNumistaEnrichmentLimit, 5, 1, 10),
		SearchResultLimit: readInt(SettingNumistaSearchResultLimit, 20, 1, 50),
		SearchTimeout:     time.Duration(searchTimeoutSeconds) * time.Second,
		DetailTimeout:     time.Duration(detailTimeoutSeconds) * time.Second,
		Valid:             valid,
	}
}

// DeepIdentificationSettings is a validated snapshot of the live worker
// pool / retention bounds for the deep agentic identification job service
// (data-model.md §8). Invalid values fall back independently to documented
// defaults and mark the snapshot invalid.
type DeepIdentificationSettings struct {
	Enabled          bool
	WorkerCount      int
	MaxActivePerUser int
	QueueDepth       int
	HardTimeout      time.Duration
	// QuickLookupTimeout bounds the quick-evidence extraction pass inside
	// Deep Analysis (351 T011/FR-038). It is consumed from the same ctx as
	// the overall HardTimeout, so it is a prefix of, not additional to,
	// that budget (see deepPipelineBounds and Run's remaining-budget check
	// in deep_identification_pipeline_runner.go).
	QuickLookupTimeout time.Duration
	EventRetention     time.Duration
	ResultRetention    time.Duration
	MaxProviders       int
	NumistaCallBudget  int
	OCREEnabled        bool
	OCRECallBudget     int
	RPCEnabled         bool
	Valid              bool
}

// DeepProviderConfiguration returns the sorted effective provider vocabulary
// and a generation digest over every setting that can alter provider work.
// Both values are server-owned snapshot inputs; callers cannot override them.
func (s *SettingsService) DeepProviderConfiguration() ([]string, string) {
	settings := s.GetDeepIdentificationSettings()
	providers := []string{"ngc", "nomisma", "numista"}
	if settings.OCREEnabled {
		providers = append(providers, "ocre")
	}

	if settings.RPCEnabled {
		providers = append(providers, "rpc")
	}
	sort.Strings(providers)
	generation := struct {
		Providers         []string `json:"providers"`
		MaxProviders      int      `json:"max_providers"`
		NumistaCallBudget int      `json:"numista_call_budget"`
		OCRECallBudget    int      `json:"ocre_call_budget"`
		Valid             bool     `json:"valid"`
	}{
		Providers: providers, MaxProviders: settings.MaxProviders,
		NumistaCallBudget: settings.NumistaCallBudget,
		OCRECallBudget:    settings.OCRECallBudget, Valid: settings.Valid,
	}
	canonical, _ := json.Marshal(generation)
	sum := sha256.Sum256(canonical)
	return append([]string(nil), providers...), hex.EncodeToString(sum[:])
}

func (s *SettingsService) DeepProviderSettingSnapshot() map[string]string {
	keys := []string{
		SettingCoinCopilotEnabled,
		SettingCoinCopilotAttributionEnabled,
		SettingDeepIdentificationEnabled,
		SettingDeepIdentificationMaxProviders,
		SettingDeepIdentificationNumistaCallBudget,
		SettingDeepIdentificationOCREEnabled,
		SettingDeepIdentificationOCRECallBudget,
		SettingDeepIdentificationRPCEnabled,
		SettingNumistaAPIKey,
	}
	snapshot := make(map[string]string, len(keys))
	for _, key := range keys {
		snapshot[key] = s.GetSetting(key)
	}
	return snapshot
}

// GetDeepIdentificationSettings reads and validates the live deep
// identification settings, mirroring the GetNumistaSettings pattern.
func (s *SettingsService) GetDeepIdentificationSettings() DeepIdentificationSettings {
	valid := true
	readInt := func(key string, fallback, minimum, maximum int) int {
		value, err := strconv.Atoi(strings.TrimSpace(s.GetSetting(key)))
		if err != nil || value < minimum || value > maximum {
			valid = false
			return fallback
		}
		return value
	}
	readBool := func(key string, fallback bool) bool {
		value := strings.TrimSpace(strings.ToLower(s.GetSetting(key)))
		switch value {
		case "true":
			return true
		case "false":
			return false
		default:
			valid = false
			return fallback
		}
	}
	hardTimeoutSeconds := readInt(SettingDeepIdentificationHardTimeoutSeconds, 420, 1, 900)
	quickLookupTimeoutSeconds := readInt(SettingDeepIdentificationQuickLookupTimeoutSeconds, 90, 5, 300)
	eventRetentionHours := readInt(SettingDeepIdentificationEventRetentionHours, 24, 1, 720)
	resultRetentionDays := readInt(SettingDeepIdentificationResultRetentionDays, 90, 1, 3650)
	return DeepIdentificationSettings{
		Enabled:            readBool(SettingDeepIdentificationEnabled, false),
		WorkerCount:        readInt(SettingDeepIdentificationWorkerCount, 2, 1, 32),
		MaxActivePerUser:   readInt(SettingDeepIdentificationMaxActivePerUser, 1, 1, 10),
		QueueDepth:         readInt(SettingDeepIdentificationQueueDepth, 32, 1, 1000),
		HardTimeout:        time.Duration(hardTimeoutSeconds) * time.Second,
		QuickLookupTimeout: time.Duration(quickLookupTimeoutSeconds) * time.Second,
		EventRetention:     time.Duration(eventRetentionHours) * time.Hour,
		ResultRetention:    time.Duration(resultRetentionDays) * 24 * time.Hour,
		MaxProviders:       readInt(SettingDeepIdentificationMaxProviders, 4, 1, 10),
		NumistaCallBudget:  readInt(SettingDeepIdentificationNumistaCallBudget, 4, 1, 20),
		OCREEnabled:        readBool(SettingDeepIdentificationOCREEnabled, false),
		OCRECallBudget:     readInt(SettingDeepIdentificationOCRECallBudget, 3, 1, 20),
		RPCEnabled:         readBool(SettingDeepIdentificationRPCEnabled, false),
		Valid:              valid,
	}
}

// SettingsService provides access to application settings backed by the database.
type SettingsService struct {
	repo *repository.SettingsRepository
}

// NewSettingsService creates a new SettingsService.
func NewSettingsService(repo *repository.SettingsRepository) *SettingsService {
	return &SettingsService{repo: repo}
}

// GetSetting returns the value for a given key, falling back to defaults.
func (s *SettingsService) GetSetting(key string) string {
	setting, err := s.repo.FindByKey(key)
	if err != nil {
		if def, ok := settingDefaults[key]; ok {
			return def
		}
		return ""
	}
	// Treat empty prompt settings as unset so the default is used.
	// AIProvider intentionally allows empty (means unconfigured).
	if setting.Value == "" && key != SettingAIProvider {
		if def, ok := settingDefaults[key]; ok {
			return def
		}
	}
	return setting.Value
}

// SetSetting creates or updates a setting value.
func (s *SettingsService) SetSetting(key, value string) error {
	if key == SettingDealerSearchSources || key == SettingAuctionSearchSources {
		normalized, err := NormalizeSearchSourceSetting(value)
		if err != nil {
			return err
		}
		value = normalized
	}
	if key == SettingOpenAICompatURL {
		value = strings.TrimRight(strings.TrimSpace(value), "/")
		if err := ValidateOpenAICompatURL(value); err != nil {
			return err
		}
	}
	if key == SettingOpenAICompatToolsEnabled && value != "true" {
		value = "false"
	}
	if IsTimezoneSetting(key) {
		value = strings.TrimSpace(value)
		if err := ValidateTimezoneSetting(value); err != nil {
			return err
		}
	}
	return s.repo.Upsert(key, value)
}

// IsTimezoneSetting reports whether key holds an IANA time zone name.
func IsTimezoneSetting(key string) bool {
	return key == SettingCoinOfDayTimezone || key == SettingScheduleTimezone
}

// ValidateTimezoneSetting accepts an empty value (server local time) or an
// IANA zone name such as "America/Chicago".
func ValidateTimezoneSetting(value string) error {
	if value == "" {
		return nil
	}
	if _, err := time.LoadLocation(value); err != nil {
		return fmt.Errorf("unknown time zone %q", value)
	}
	return nil
}

var searchSourceHostPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

// NormalizeSearchSourceSetting validates and canonicalizes a newline-delimited
// list of public DNS hostnames used as outbound search boundaries.
func NormalizeSearchSourceSetting(value string) (string, error) {
	lines := SplitSettingList(value)
	if len(lines) == 0 || len(lines) > 20 {
		return "", fmt.Errorf("search sources must contain between 1 and 20 hostnames")
	}
	seen := make(map[string]struct{}, len(lines))
	normalized := make([]string, 0, len(lines))
	for _, line := range lines {
		host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(line), "."))
		if len(host) > 253 || net.ParseIP(host) != nil || !searchSourceHostPattern.MatchString(host) {
			return "", fmt.Errorf("invalid search source hostname %q", line)
		}
		if _, exists := seen[host]; exists {
			continue
		}
		seen[host] = struct{}{}
		normalized = append(normalized, host)
	}
	return strings.Join(normalized, "\n"), nil
}

func (s *SettingsService) GetSearchSources(key string) []string {
	normalized, err := NormalizeSearchSourceSetting(s.GetSetting(key))
	if err != nil {
		normalized = settingDefaults[key]
	}
	return SplitSettingList(normalized)
}

// SplitSettingList parses a newline-delimited AppSetting value (the shape
// used by CoinCategories/CoinEras and similar admin-defined lists) into a
// trimmed, non-empty slice, mirroring how the frontend's parseOptionList
// treats the same setting shape.
func SplitSettingList(value string) []string {
	var out []string
	for _, line := range strings.Split(value, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// GetAllSettings returns all settings merged with defaults.
func (s *SettingsService) GetAllSettings() map[string]string {
	result := make(map[string]string)
	for k, v := range settingDefaults {
		result[k] = v
	}

	settings, _ := s.repo.FindAll()
	for _, st := range settings {
		if st.Value != "" {
			result[st.Key] = st.Value
		}
	}
	return result
}

// GetSettingDefaults returns the built-in default values for all settings.
func (s *SettingsService) GetSettingDefaults() map[string]string {
	result := make(map[string]string)
	for k, v := range settingDefaults {
		result[k] = v
	}
	return result
}

// SyncLogLevel reads the LogLevel setting from the DB and applies it to the logger.
func (s *SettingsService) SyncLogLevel(logger *Logger) {
	level := s.GetSetting(SettingLogLevel)
	logger.SetLevel(level)
}

// Provider identifiers stored in SettingAIProvider and sent to the agent.
const (
	ProviderAnthropic        = "anthropic"
	ProviderOllama           = "ollama"
	ProviderOpenAICompatible = "openai_compatible"
)

// ResolveLLMConfig reads AI provider settings and returns a configured LLMConfig.
func (s *SettingsService) ResolveLLMConfig() (LLMConfig, error) {
	provider := s.GetSetting(SettingAIProvider)
	if provider == "" {
		return LLMConfig{}, fmt.Errorf("AI provider not configured. Please select Anthropic, Ollama or an OpenAI-compatible server in Admin Settings.")
	}

	cfg := LLMConfig{
		Provider: provider,
	}

	switch provider {
	case ProviderAnthropic:
		cfg.APIKey = s.GetSetting(SettingAnthropicAPIKey)
		cfg.Model = s.GetSetting(SettingAnthropicModel)
		if cfg.APIKey == "" {
			return LLMConfig{}, fmt.Errorf("Anthropic API key is required")
		}
	case ProviderOllama:
		cfg.Model = s.GetSetting(SettingOllamaModel)
		cfg.OllamaURL = s.GetSetting(SettingOllamaURL)
		cfg.SearXNGURL = s.GetSetting(SettingSearXNGURL)
	case ProviderOpenAICompatible:
		cfg.BaseURL = s.GetSetting(SettingOpenAICompatURL)
		cfg.Model = s.GetSetting(SettingOpenAICompatModel)
		cfg.APIKey = s.GetSetting(SettingOpenAICompatAPIKey)
		cfg.SearXNGURL = s.GetSetting(SettingSearXNGURL)
		cfg.ToolsEnabled = s.GetSetting(SettingOpenAICompatToolsEnabled) == "true"
		if cfg.BaseURL == "" || cfg.Model == "" {
			return LLMConfig{}, fmt.Errorf("OpenAI-compatible base URL and model are required")
		}
	default:
		return LLMConfig{}, fmt.Errorf("unknown AI provider: %s", provider)
	}

	return cfg, nil
}

// settingInt parses a numeric setting, returning 0 when it is blank or invalid
// so callers fall back to their own default.
func settingInt(value string) int {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}
	return n
}

// ValidateOpenAICompatURL accepts an empty value or an http(s) URL with a host.
func ValidateOpenAICompatURL(value string) error {
	if value == "" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("OpenAI-compatible base URL must be an http(s) URL with a host, such as http://localhost:8000/v1")
	}
	return nil
}
