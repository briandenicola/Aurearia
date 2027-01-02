import { ref } from 'vue'
import {
  getAppSettings, getAppSettingDefaults, updateAppSettings, getOllamaStatus,
  getAnthropicModels, getCoinSearchPrompt, getCoinShowsPrompt, getValuationPrompt,
  testAnthropicConnection, testSearXNGConnection, getAIStatus,
} from '@/api/client'
import type { AnthropicModel } from '@/api/client'
import type { AppSettings } from '@/types'
import { CATEGORIES, COIN_ERAS } from '@/types'
import { formatOptionList } from '@/utils/options'

const legacyAuctionAlertSettingKeys = [
  'PriceAlertCheckEnabled',
  'PriceAlertCheckStartTime',
  'PriceAlertCheckInterval',
] as const

export function useAdminConfig() {
  const settings = ref<AppSettings>({
    AIProvider: '',
    OllamaURL: 'http://localhost:11434',
    OllamaModel: 'llava',
    ObversePrompt: '',
    ReversePrompt: '',
    TextExtractionPrompt: '',
    OllamaTimeout: '300',
    SearXNGURL: '',
    LogLevel: 'info',
    NumistaSearchTTLHours: '24',
    NumistaDetailTTLHours: '168',
    NumistaEnrichmentLimit: '5',
    NumistaSearchResultLimit: '20',
    NumistaSearchTimeoutSeconds: '4',
    NumistaDetailTimeoutSeconds: '3',
    DeepIdentificationOCREEnabled: 'false',
    DeepIdentificationOCRECallBudget: '3',
    ExternalToolServerEnabled: 'false',
    CoinCopilotEnabled: 'false',
    CoinCopilotAttributionEnabled: 'false',
    CoinCopilotWorkerCount: '1',
    CoinCopilotMaxActivePerUser: '1',
    CoinCopilotQueueDepth: '16',
    CoinCopilotMaxReasoningIterations: '8',
    CoinCopilotMaxToolCalls: '12',
    CoinCopilotHardTimeoutSeconds: '120',
    CoinCopilotMaxPersistedToolResultBytes: '32768',
    CoinCopilotEventRetentionHours: '168',
    CoinCopilotCheckpointRetentionDays: '30',
    CoinCopilotResumeWindowHours: '168',
    CopilotGradingEnabled: 'false',
    CopilotGradingStartTime: '05:00',
    CopilotGradingDailyCap: '50',
    CopilotGradingJudgeModel: 'claude-sonnet-5-5',
    PublicAppURL: '',
    USPSAPIBaseURL: '',
    USPSAPIKey: '',
    USPSAPIKeyHeader: 'X-API-Key',
    UPSAPIBaseURL: '',
    UPSTokenURL: '',
    UPSClientID: '',
    UPSClientSecret: '',
    UPSScope: '',
    FedExAPIBaseURL: '',
    FedExTokenURL: '',
    FedExClientID: '',
    FedExClientSecret: '',
    FedExScope: '',
    ShipmentSyncEnabled: 'false',
    ShipmentSyncStartTime: '09:00',
    ShipmentSyncInterval: '60',
    ShipmentSyncBatchSize: '100',
    AuctionAlertsCheckEnabled: 'false',
    AuctionAlertsCheckStartTime: '08:00',
    AuctionAlertsCheckInterval: '60',
    WishlistSearchAlertsCheckEnabled: 'false',
    WishlistSearchAlertsCheckStartTime: '03:00',
    CoinCategories: '',
    CoinEras: '',
  })
  const settingDefaults = ref<AppSettings>({
    AIProvider: '',
    OllamaURL: '',
    OllamaModel: '',
    ObversePrompt: '',
    ReversePrompt: '',
    TextExtractionPrompt: '',
    OllamaTimeout: '',
    SearXNGURL: '',
    LogLevel: '',
    NumistaSearchTTLHours: '24',
    NumistaDetailTTLHours: '168',
    NumistaEnrichmentLimit: '5',
    NumistaSearchResultLimit: '20',
    NumistaSearchTimeoutSeconds: '4',
    NumistaDetailTimeoutSeconds: '3',
    DeepIdentificationOCREEnabled: 'false',
    DeepIdentificationOCRECallBudget: '3',
    ExternalToolServerEnabled: 'false',
    CoinCopilotEnabled: 'false',
    CoinCopilotAttributionEnabled: 'false',
    CoinCopilotWorkerCount: '1',
    CoinCopilotMaxActivePerUser: '1',
    CoinCopilotQueueDepth: '16',
    CoinCopilotMaxReasoningIterations: '8',
    CoinCopilotMaxToolCalls: '12',
    CoinCopilotHardTimeoutSeconds: '120',
    CoinCopilotMaxPersistedToolResultBytes: '32768',
    CoinCopilotEventRetentionHours: '168',
    CoinCopilotCheckpointRetentionDays: '30',
    CoinCopilotResumeWindowHours: '168',
    CopilotGradingEnabled: 'false',
    CopilotGradingStartTime: '05:00',
    CopilotGradingDailyCap: '50',
    CopilotGradingJudgeModel: 'claude-sonnet-5-5',
    PublicAppURL: '',
    USPSAPIBaseURL: '',
    USPSAPIKey: '',
    USPSAPIKeyHeader: 'X-API-Key',
    UPSAPIBaseURL: '',
    UPSTokenURL: '',
    UPSClientID: '',
    UPSClientSecret: '',
    UPSScope: '',
    FedExAPIBaseURL: '',
    FedExTokenURL: '',
    FedExClientID: '',
    FedExClientSecret: '',
    FedExScope: '',
    ShipmentSyncEnabled: 'false',
    ShipmentSyncStartTime: '09:00',
    ShipmentSyncInterval: '60',
    ShipmentSyncBatchSize: '100',
    AuctionAlertsCheckEnabled: 'false',
    AuctionAlertsCheckStartTime: '08:00',
    AuctionAlertsCheckInterval: '60',
    WishlistSearchAlertsCheckEnabled: 'false',
    WishlistSearchAlertsCheckStartTime: '03:00',
    CoinCategories: '',
    CoinEras: '',
  })
  const settingsMsg = ref('')
  const settingsError = ref(false)
  const settingsSaving = ref(false)

  let saveTimerId: ReturnType<typeof setTimeout> | null = null

  // Ollama
  const ollamaTesting = ref(false)
  const ollamaTestResult = ref('')
  const ollamaTestOk = ref(false)

  // Anthropic
  const anthropicTesting = ref(false)
  const anthropicTestResult = ref('')
  const anthropicTestOk = ref(false)
  let savedAnthropicAPIKey = ''

  // OpenAI-compatible: the test checks the saved configuration through
  // /ai-status, so unsaved edits would test the old values.
  const openaiCompatTesting = ref(false)
  const openaiCompatTestResult = ref('')
  const openaiCompatTestOk = ref(false)
  const openaiCompatKeys = ['AIProvider', 'OpenAICompatURL', 'OpenAICompatModel', 'OpenAICompatAPIKey'] as const
  let savedOpenAICompat = ''
  const openaiCompatSnapshot = () => JSON.stringify(openaiCompatKeys.map((key) => settings.value[key] ?? ''))
  const anthropicModels = ref<AnthropicModel[]>([
    { id: 'claude-opus-5-5', name: 'Claude Opus 5.5' },
    { id: 'claude-sonnet-5-5', name: 'Claude Sonnet 5.5' },
    { id: 'claude-haiku-5-5', name: 'Claude Haiku 5.5' },
    { id: 'claude-sonnet-5', name: 'Claude Sonnet 5' },
    { id: 'claude-opus-5', name: 'Claude Opus 5' },
    { id: 'claude-haiku-4-5-20251001', name: 'Claude Haiku 4.5' },
  ])

  // SearXNG
  const searxngTesting = ref(false)
  const searxngTestResult = ref('')
  const searxngTestOk = ref(false)

  // Prompts
  const coinSearchPromptDefault = ref('')
  const coinShowsPromptDefault = ref('')
  const valuationPromptDefault = ref('')

  // Schedule-tab save messages (cleared alongside main settingsMsg)
  const availSettingsMsg = ref('')
  const availSettingsError = ref(false)
  const auctionSettingsMsg = ref('')
  const auctionSettingsError = ref(false)
  const alertReminderSettingsMsg = ref('')
  const alertReminderSettingsError = ref(false)
  const watchBidDigestSettingsMsg = ref('')
  const watchBidDigestSettingsError = ref(false)
  const healthSettingsMsg = ref('')
  const healthSettingsError = ref(false)
  const valSettingsMsg = ref('')
  const valSettingsError = ref(false)

  async function loadSettings() {
    try {
      const [settingsRes, defaultsRes] = await Promise.all([
        getAppSettings(),
        getAppSettingDefaults(),
      ])
      settingDefaults.value = { ...settingDefaults.value, ...defaultsRes.data }
      settings.value = { ...settings.value, ...settingsRes.data }
      savedAnthropicAPIKey = settings.value.AnthropicAPIKey ?? ''
      savedOpenAICompat = openaiCompatSnapshot()
      legacyAuctionAlertSettingKeys.forEach(key => {
        delete settings.value[key]
      })

      // Apply defaults for coin property options if not set
      if (!settings.value.CoinCategories) {
        settings.value.CoinCategories = formatOptionList(CATEGORIES)
      }
      if (!settings.value.CoinEras) {
        settings.value.CoinEras = formatOptionList(COIN_ERAS)
      }

      // Apply defaults for auction settings if not set
      if (!settings.value.AuctionEndingCheckEnabled) {
        settings.value.AuctionEndingCheckEnabled = 'false'
      }
      if (!settings.value.AuctionEndingCheckStartTime) {
        settings.value.AuctionEndingCheckStartTime = '08:00'
      }
      if (!settings.value.AuctionEndingCheckInterval) {
        settings.value.AuctionEndingCheckInterval = '1440'
      }
      if (!settings.value.AuctionAlertsCheckEnabled) {
        settings.value.AuctionAlertsCheckEnabled = 'false'
      }
      if (!settings.value.AuctionAlertsCheckStartTime) {
        settings.value.AuctionAlertsCheckStartTime = '08:00'
      }
      if (!settings.value.AuctionAlertsCheckInterval) {
        settings.value.AuctionAlertsCheckInterval = '60'
      }
      if (!settings.value.WishlistSearchAlertsCheckEnabled) {
        settings.value.WishlistSearchAlertsCheckEnabled = 'false'
      }
      if (!settings.value.WishlistSearchAlertsCheckStartTime) {
        settings.value.WishlistSearchAlertsCheckStartTime = '03:00'
      }
      if (!settings.value.AuctionWatchBidDigestEnabled) {
        settings.value.AuctionWatchBidDigestEnabled = 'false'
      }
      if (!settings.value.AuctionWatchBidDigestStartTime) {
        settings.value.AuctionWatchBidDigestStartTime = '08:00'
      }
      if (!settings.value.AuctionWatchBidDigestInterval) {
        settings.value.AuctionWatchBidDigestInterval = '1440'
      }

      // Apply defaults for collection health snapshot settings if not set
      if (!settings.value.CollectionHealthSnapshotsEnabled) {
        settings.value.CollectionHealthSnapshotsEnabled = 'false'
      }
      if (!settings.value.CollectionHealthSnapshotsStartTime) {
        settings.value.CollectionHealthSnapshotsStartTime = '04:30'
      }

      const [modelsRes, coinSearchRes, coinShowsRes, valPromptRes] = await Promise.all([
        getAnthropicModels().catch(() => null),
        getCoinSearchPrompt().catch(() => null),
        getCoinShowsPrompt().catch(() => null),
        getValuationPrompt().catch(() => null),
      ])

      if (modelsRes?.data?.length) {
        anthropicModels.value = modelsRes.data
      }

      if (coinSearchRes?.data) {
        coinSearchPromptDefault.value = coinSearchRes.data.default
        if (!settings.value.CoinSearchPrompt) {
          settings.value.CoinSearchPrompt = coinSearchRes.data.prompt
        }
      }

      if (coinShowsRes?.data) {
        coinShowsPromptDefault.value = coinShowsRes.data.default
        if (!settings.value.CoinShowsPrompt) {
          settings.value.CoinShowsPrompt = coinShowsRes.data.prompt
        }
      }

      if (valPromptRes?.data) {
        valuationPromptDefault.value = valPromptRes.data.default
        if (!settings.value.ValuationPrompt) {
          settings.value.ValuationPrompt = valPromptRes.data.prompt
        }
      }
    } catch { /* use defaults */ }
  }

  async function saveSettings() {
    settingsSaving.value = true
    settingsMsg.value = ''
    settingsError.value = false
    availSettingsMsg.value = ''
    availSettingsError.value = false
    auctionSettingsMsg.value = ''
    auctionSettingsError.value = false
    alertReminderSettingsMsg.value = ''
    alertReminderSettingsError.value = false
    watchBidDigestSettingsMsg.value = ''
    watchBidDigestSettingsError.value = false
    healthSettingsMsg.value = ''
    healthSettingsError.value = false
    valSettingsMsg.value = ''
    valSettingsError.value = false
    try {
      const entries = Object.entries(settings.value).map(([key, value]) => ({ key, value: String(value) }))
      await updateAppSettings(entries)
      savedAnthropicAPIKey = settings.value.AnthropicAPIKey ?? ''
      savedOpenAICompat = openaiCompatSnapshot()
      settingsMsg.value = 'Settings saved'
      availSettingsMsg.value = 'Settings saved'
      auctionSettingsMsg.value = 'Settings saved'
      alertReminderSettingsMsg.value = 'Settings saved'
      watchBidDigestSettingsMsg.value = 'Settings saved'
      healthSettingsMsg.value = 'Settings saved'
      valSettingsMsg.value = 'Settings saved'
      if (saveTimerId) clearTimeout(saveTimerId)
      saveTimerId = setTimeout(() => { availSettingsMsg.value = ''; auctionSettingsMsg.value = ''; alertReminderSettingsMsg.value = ''; watchBidDigestSettingsMsg.value = ''; healthSettingsMsg.value = ''; valSettingsMsg.value = '' }, 3000)
    } catch {
      settingsMsg.value = 'Failed to save settings'
      settingsError.value = true
      availSettingsMsg.value = 'Failed to save settings'
      availSettingsError.value = true
      auctionSettingsMsg.value = 'Failed to save settings'
      auctionSettingsError.value = true
      alertReminderSettingsMsg.value = 'Failed to save settings'
      alertReminderSettingsError.value = true
      watchBidDigestSettingsMsg.value = 'Failed to save settings'
      watchBidDigestSettingsError.value = true
      healthSettingsMsg.value = 'Failed to save settings'
      healthSettingsError.value = true
      valSettingsMsg.value = 'Failed to save settings'
      valSettingsError.value = true
    } finally {
      settingsSaving.value = false
    }
  }

  async function testOllamaConnection() {
    ollamaTesting.value = true
    ollamaTestResult.value = ''
    try {
      const res = await getOllamaStatus()
      ollamaTestOk.value = res.data.available
      ollamaTestResult.value = res.data.message
    } catch {
      ollamaTestOk.value = false
      ollamaTestResult.value = 'Failed to check Ollama status'
    } finally {
      ollamaTesting.value = false
    }
  }

  async function testAnthropicConn() {
    if ((settings.value.AnthropicAPIKey ?? '') !== savedAnthropicAPIKey) {
      anthropicTestOk.value = false
      anthropicTestResult.value = 'Save AI settings before testing the Anthropic API.'
      return
    }

    anthropicTesting.value = true
    anthropicTestResult.value = ''
    try {
      const res = await testAnthropicConnection()
      anthropicTestOk.value = res.data.available
      anthropicTestResult.value = res.data.message
    } catch {
      anthropicTestOk.value = false
      anthropicTestResult.value = 'Failed to test Anthropic connection'
    } finally {
      anthropicTesting.value = false
    }
  }

  async function testOpenaiCompatConn() {
    if (openaiCompatSnapshot() !== savedOpenAICompat) {
      openaiCompatTestOk.value = false
      openaiCompatTestResult.value = 'Save AI settings before testing the server.'
      return
    }
    openaiCompatTesting.value = true
    openaiCompatTestResult.value = ''
    try {
      const res = await getAIStatus()
      openaiCompatTestOk.value = res.data.available
      openaiCompatTestResult.value = res.data.message
    } catch {
      openaiCompatTestOk.value = false
      openaiCompatTestResult.value = 'Failed to check the OpenAI-compatible server'
    } finally {
      openaiCompatTesting.value = false
    }
  }

  async function testSearxngConn() {
    searxngTesting.value = true
    searxngTestResult.value = ''
    try {
      const res = await testSearXNGConnection()
      searxngTestOk.value = res.data.available
      searxngTestResult.value = res.data.message
    } catch {
      searxngTestOk.value = false
      searxngTestResult.value = 'Failed to test SearXNG connection'
    } finally {
      searxngTesting.value = false
    }
  }

  return {
    settings,
    settingDefaults,
    settingsMsg,
    settingsError,
    settingsSaving,
    // Ollama
    ollamaTesting,
    ollamaTestResult,
    ollamaTestOk,
    // Anthropic
    anthropicTesting,
    anthropicTestResult,
    anthropicTestOk,
    anthropicModels,
    // SearXNG
    searxngTesting,
    searxngTestResult,
    searxngTestOk,
    // Prompts
    coinSearchPromptDefault,
    coinShowsPromptDefault,
    valuationPromptDefault,
    // Schedule messages
    availSettingsMsg,
    availSettingsError,
    auctionSettingsMsg,
    auctionSettingsError,
    alertReminderSettingsMsg,
    alertReminderSettingsError,
    watchBidDigestSettingsMsg,
    watchBidDigestSettingsError,
    healthSettingsMsg,
    healthSettingsError,
    valSettingsMsg,
    valSettingsError,
    // Functions
    loadSettings,
    saveSettings,
    testOllamaConnection,
    openaiCompatTesting,
    openaiCompatTestResult,
    openaiCompatTestOk,
    testOpenaiCompatConn,
    testAnthropicConn,
    testSearxngConn,
    cleanup() {
      if (saveTimerId) clearTimeout(saveTimerId)
    },
  }
}
