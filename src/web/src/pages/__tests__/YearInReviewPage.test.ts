import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { ref } from 'vue'
import YearInReviewPage from '@/pages/YearInReviewPage.vue'
import { yearInReviewFixture } from '@/test/fixtures/yearInReview'

const mocks = vi.hoisted(() => ({
  getYearInReview: vi.fn(),
  getCoin: vi.fn(),
  shareCoinCard: vi.fn(),
  push: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  getYearInReview: (...args: unknown[]) => mocks.getYearInReview(...args),
  getCoin: (...args: unknown[]) => mocks.getCoin(...args),
  getApiErrorMessage: (err: unknown) => (err instanceof Error ? err.message : ''),
}))

vi.mock('@/composables/useCoinShareCard', () => ({
  useCoinShareCard: () => ({ sharing: ref(false), shareCoinCard: mocks.shareCoinCard }),
}))

vi.mock('vue-router', () => ({ useRouter: () => ({ push: mocks.push }) }))

const stubs = { X: true, Share2: true }
let wrapper: VueWrapper | null = null

async function mountPage() {
  wrapper = mount(YearInReviewPage, { global: { stubs }, attachTo: document.body })
  await flushPromises()
  return wrapper
}

async function press(key: string) {
  window.dispatchEvent(new KeyboardEvent('keydown', { key }))
  await flushPromises()
}

function currentSlide(page: VueWrapper) {
  return page.find('[data-slide]').attributes('data-slide')
}

beforeEach(() => {
  mocks.getYearInReview.mockReset().mockResolvedValue({ data: yearInReviewFixture() })
  mocks.getCoin.mockReset().mockResolvedValue({ data: { id: 12, name: 'Hadrian aureus' } })
  mocks.shareCoinCard.mockReset().mockResolvedValue({ status: 'shared' })
  mocks.push.mockReset()
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('YearInReviewPage', () => {
  it('shows amounts only on the money slide', async () => {
    const page = await mountPage()
    const seen: string[] = []
    for (;;) {
      const slide = currentSlide(page) ?? ''
      seen.push(slide)
      const text = page.find('[data-slide]').text()
      if (slide === 'money') {
        expect(text).toContain('$390.00 invested')
        expect(text).toContain('+25%')
        expect(text).toContain('$60.00')
        expect(text).toContain('2 coins had no valuation on record')
      } else {
        expect(text, `slide ${slide}`).not.toContain('$')
      }
      if (slide === 'outro') break
      await press('ArrowRight')
    }
    expect(seen).toEqual(['intro', 'growth', 'months', 'rulers', 'mix', 'firsts', 'auctions', 'sold', 'money', 'outro'])
  })

  it('moves with taps on either side and horizontal swipes', async () => {
    const page = await mountPage()
    const el = page.find('[data-testid="story-stage"]').element as HTMLElement
    Object.defineProperty(el, 'clientWidth', { value: 300 })
    el.getBoundingClientRect = () => ({ left: 0, top: 0, width: 300, height: 600 }) as DOMRect

    // jsdom has no settable PointerEvent coordinates; the handler only reads
    // clientX/clientY, so a MouseEvent with the pointer event names stands in.
    const pointer = async (type: string, clientX: number, clientY: number) => {
      el.dispatchEvent(new MouseEvent(type, { clientX, clientY, bubbles: true }))
      await flushPromises()
    }
    const tap = async (x: number) => {
      await pointer('pointerdown', x, 100)
      await pointer('pointerup', x, 100)
    }
    await tap(250)
    expect(currentSlide(page)).toBe('growth')
    await tap(20)
    expect(currentSlide(page)).toBe('intro')

    await pointer('pointerdown', 250, 100)
    await pointer('pointerup', 100, 110)
    expect(currentSlide(page)).toBe('growth')
    await pointer('pointerdown', 100, 100)
    await pointer('pointerup', 250, 100)
    expect(currentSlide(page)).toBe('intro')

    await press('ArrowLeft')
    expect(currentSlide(page)).toBe('intro')
  })

  it('shares the standout coin with counts-only context', async () => {
    const page = await mountPage()
    for (let i = 0; i < 9; i++) await press('ArrowRight')
    expect(currentSlide(page)).toBe('outro')
    expect(page.find('[data-testid="undated-note"]').text()).toContain('3 coins with no purchase date are not counted')

    await page.find('[data-testid="share-button"]').trigger('click')
    await flushPromises()

    expect(mocks.getCoin).toHaveBeenCalledWith(12)
    expect(mocks.shareCoinCard).toHaveBeenCalledWith(
      { id: 12, name: 'Hadrian aureus' },
      { context: { heading: '2026 in review', summary: 'Added 4 coins in 2026 across 2 rulers. Busiest month: March.' } },
    )
    expect(currentSlide(page)).toBe('outro')
  })

  it('explains an empty year and counts undated coins', async () => {
    mocks.getYearInReview.mockResolvedValue({ data: yearInReviewFixture({ hasData: false, undatedCoinCount: 1 }) })
    const page = await mountPage()
    expect(currentSlide(page)).toBe('empty')
    expect(page.text()).toContain('No dated coins in 2026')
    expect(page.find('[data-testid="undated-note"]').text()).toContain('1 coin in your collection has no purchase date')
  })

  it('offers a retry when loading fails, and closes back to Stats', async () => {
    mocks.getYearInReview.mockRejectedValueOnce(new Error('Server unavailable'))
    const page = await mountPage()
    expect(page.text()).toContain('Server unavailable')

    await page.find('button.btn-secondary').trigger('click')
    await flushPromises()
    expect(currentSlide(page)).toBe('intro')

    await press('Escape')
    expect(mocks.push).toHaveBeenCalledWith('/stats')
  })
})
