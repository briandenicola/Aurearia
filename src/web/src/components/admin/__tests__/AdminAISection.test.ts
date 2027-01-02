import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AdminAISection from '@/components/admin/AdminAISection.vue'
import type { AppSettings } from '@/types'

describe('AdminAISection', () => {
  it('loads and saves the default-off external tool server setting', async () => {
    const props = baseProps()
    const wrapper = mount(AdminAISection, { props })
    const toggle = wrapper.get<HTMLInputElement>('input[name="ExternalToolServerEnabled"]')

    expect(toggle.element.checked).toBe(false)

    await toggle.setValue(true)
    expect(props.settings.ExternalToolServerEnabled).toBe('true')

    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('save')).toHaveLength(1)
  })

  it('clarifies provider tests do not validate the internal agent service', () => {
    const wrapper = mount(AdminAISection, {
      props: baseProps(),
    })

    expect(wrapper.text()).toContain('Provider tests validate the selected AI provider only.')
    expect(wrapper.text()).toContain('Agent chat and image analysis also require the internal agent service to be configured and running.')
  })

  it('offers an OpenAI-compatible provider with its own fields and a default-off tools toggle', async () => {
    const props = baseProps()
    const wrapper = mount(AdminAISection, { props })
    expect(wrapper.find('#openai-compat-url').exists()).toBe(false)

    await wrapper.get('input[type="radio"][value="openai_compatible"]').setValue(true)
    expect(props.settings.AIProvider).toBe('openai_compatible')

    await wrapper.get('#openai-compat-url').setValue('http://vllm:8000/v1')
    await wrapper.get('#openai-compat-model').setValue('qwen2.5-vl')
    await wrapper.get('#openai-compat-key').setValue('sk-local')
    expect(props.settings.OpenAICompatURL).toBe('http://vllm:8000/v1')
    expect(props.settings.OpenAICompatModel).toBe('qwen2.5-vl')
    expect(props.settings.OpenAICompatAPIKey).toBe('sk-local')
    expect(wrapper.get('#openai-compat-key').attributes('type')).toBe('password')

    const tools = wrapper.get<HTMLInputElement>('input[name="OpenAICompatToolsEnabled"]')
    expect(tools.element.checked).toBe(false)
    await tools.setValue(true)
    expect(props.settings.OpenAICompatToolsEnabled).toBe('true')

    expect(wrapper.text()).toContain('SearXNG URL')
    expect(wrapper.text()).toContain('Web search features require a SearXNG instance')
    expect(wrapper.text()).not.toContain('Anthropic API Key')
    expect(wrapper.text()).not.toContain('Ollama URL')

    await wrapper.get('button.btn-secondary').trigger('click')
    expect(wrapper.emitted('testOpenaiCompatConn')).toHaveLength(1)
  })

  it('shows the OpenAI-compatible test result', () => {
    const props = { ...baseProps(), openaiCompatTestResult: "Model 'qwen2.5-vl' is available", openaiCompatTestOk: true }
    props.settings.AIProvider = 'openai_compatible'
    const wrapper = mount(AdminAISection, { props })
    expect(wrapper.get('[data-testid="openai-compat-test-result"]').text()).toContain("Model 'qwen2.5-vl' is available")
  })

  it('keeps the SearXNG field for Ollama and hides it for Anthropic', async () => {
    const props = baseProps()
    const wrapper = mount(AdminAISection, { props })
    expect(wrapper.text()).not.toContain('SearXNG URL')
    await wrapper.get('input[type="radio"][value="ollama"]').setValue(true)
    expect(wrapper.text()).toContain('SearXNG URL')
    expect(wrapper.text()).toContain('Ollama URL')
  })
})

function baseProps() {
  const settings: AppSettings = {
    AIProvider: 'anthropic',
    AnthropicAPIKey: '',
    AnthropicModel: 'claude-sonnet-4',
    OllamaURL: '',
    OllamaModel: '',
    ObversePrompt: '',
    ReversePrompt: '',
    TextExtractionPrompt: '',
    OllamaTimeout: '300',
    SearXNGURL: '',
    LogLevel: 'info',
    ExternalToolServerEnabled: 'false',
    CoinSearchPrompt: '',
    CoinShowsPrompt: '',
    ValuationPrompt: '',
  }

  return {
    settings,
    settingDefaults: { ...settings },
    settingsMsg: '',
    settingsError: false,
    settingsSaving: false,
    anthropicModels: [{ id: 'claude-sonnet-4', name: 'Claude Sonnet 4' }],
    anthropicTesting: false,
    anthropicTestResult: 'Anthropic key is valid',
    anthropicTestOk: true,
    ollamaTesting: false,
    ollamaTestResult: '',
    ollamaTestOk: false,
    searxngTesting: false,
    searxngTestResult: '',
    searxngTestOk: false,
    openaiCompatTesting: false,
    openaiCompatTestResult: '',
    openaiCompatTestOk: false,
    coinSearchPromptDefault: '',
    coinShowsPromptDefault: '',
    valuationPromptDefault: '',
  }
}
