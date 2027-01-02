import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import StatsPage from '@/pages/StatsPage.vue'
import type { StatsResponse } from '@/types'

const stats: StatsResponse = {
  totalCoins: 42,
  totalWishlist: 7,
  byCategory: [{ category: 'Roman', count: 20 }, { category: 'Greek', count: 15 }],
  byMaterial: [],
  byGrade: [],
  byEra: [{ era: 'Republic', count: 10 }],
  byRuler: [{ ruler: 'Augustus', count: 5 }],
  byPriceRange: [],
  values: {
    totalPurchasePrice: 1200,
    totalCurrentValue: 1500,
    avgPurchasePrice: 120,
    avgCurrentValue: 150,
  },
}

const store = vi.hoisted(() => ({
  stats: null as StatsResponse | null,
  fetchStats: vi.fn(),
}))

vi.mock('@/stores/coins', () => ({
  useCoinsStore: () => store,
}))

describe('StatsPage', () => {
  beforeEach(() => {
    document.body.innerHTML = `
      <div id="desktop-page-title"></div>
      <div id="desktop-page-actions"></div>
    `
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('renders summary metrics and distribution charts; excludes value detail block', () => {
    store.stats = stats

    const wrapper = mount(StatsPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          StatsHeatMap: { template: '<div class="stub-heatmap" />', methods: { fetchDistribution: () => {} } },
          StatsCoinFlowChart: { template: '<div class="stub-coin-flow" />' },
        },
      },
    })

    expect(wrapper.text()).toContain('Coins Owned')
    expect(wrapper.text()).toContain('On Wishlist')
    expect(wrapper.text()).toContain('42')
    expect(wrapper.text()).toContain('7')

    // Value detail block has moved to Value Details page
    expect(wrapper.text()).not.toContain('Value Summary')
    expect(wrapper.text()).not.toContain('Total Invested')

    // Distribution charts are present
    expect(wrapper.text()).toContain('By Coin Type')
    expect(wrapper.text()).toContain('By Era')
    expect(wrapper.text()).toContain('Top Rulers')

    expect(wrapper.text()).not.toContain('Open Mint Map')
    expect(wrapper.findAll('a[href^="/stats/"]')).toHaveLength(0)
  })

  it('renders stats from the normal stats store without querying quick-capture drafts', () => {
    store.stats = stats

    const wrapper = mount(StatsPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          StatsHeatMap: { template: '<div />', methods: { fetchDistribution: () => {} } },
          StatsCoinFlowChart: { template: '<div />' },
        },
      },
    })

    expect(store.fetchStats).toHaveBeenCalled()
    expect(wrapper.text()).not.toContain('Quick Capture Draft')
  })

  it('links to the year in review for the last completed year', () => {
    vi.useFakeTimers({ now: new Date('2027-01-02T12:00:00Z') })
    store.stats = stats

    const wrapper = mount(StatsPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          StatsHeatMap: { template: '<div class="stub-heatmap" />', methods: { fetchDistribution: () => {} } },
          StatsCoinFlowChart: { template: '<div class="stub-coin-flow" />' },
          'router-link': { props: ['to'], template: '<a :href="to" v-bind="$attrs"><slot /></a>' },
        },
      },
    })

    const link = wrapper.find('[data-testid="year-in-review-link"]')
    expect(link.attributes('href')).toBe('/stats/year-in-review')
    expect(link.text()).toContain('Your 2026 in coins')
    vi.useRealTimers()
  })
})
