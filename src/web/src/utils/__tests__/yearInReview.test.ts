import { describe, expect, it } from 'vitest'
import {
  buildYearInReviewSlides,
  formatPercent,
  standoutCoinId,
  yearInReviewShareSummary,
} from '@/utils/yearInReview'
import { yearInReviewFixture } from '@/test/fixtures/yearInReview'

describe('buildYearInReviewSlides', () => {
  it('orders every slide when the year has something for each', () => {
    expect(buildYearInReviewSlides(yearInReviewFixture())).toEqual([
      'intro', 'growth', 'months', 'rulers', 'mix', 'firsts', 'auctions', 'sold', 'money', 'outro',
    ])
  })

  it('leaves out slides with nothing to show', () => {
    const slides = buildYearInReviewSlides(yearInReviewFixture({
      auctionsWon: 0, auctionsLost: 0, coinsSold: 0, topRulers: [],
    }))
    expect(slides).toEqual(['intro', 'growth', 'months', 'mix', 'firsts', 'money', 'outro'])
  })

  it('keeps a sales-only year to sales and money', () => {
    const slides = buildYearInReviewSlides(yearInReviewFixture({
      coinsAdded: 0, auctionsWon: 0, auctionsLost: 0, topRulers: [],
    }))
    expect(slides).toEqual(['intro', 'growth', 'sold', 'money', 'outro'])
  })

  it('shows a single empty slide when nothing dated happened', () => {
    expect(buildYearInReviewSlides(yearInReviewFixture({ hasData: false }))).toEqual(['empty'])
  })
})

describe('share helpers', () => {
  it('features the biggest purchase, then the latest coin added', () => {
    expect(standoutCoinId(yearInReviewFixture())).toBe(12)
    const unpriced = yearInReviewFixture()
    unpriced.money.biggestPurchase = null
    expect(standoutCoinId(unpriced)).toBe(14)
  })

  it('summarises with counts and no amounts', () => {
    const summary = yearInReviewShareSummary(yearInReviewFixture())
    expect(summary).toBe('Added 4 coins in 2026 across 2 rulers. Busiest month: March.')
    expect(summary).not.toMatch(/\$|\d+\.\d{2}/)
  })

  it('formats signed percentages', () => {
    expect(formatPercent(25)).toBe('+25%')
    expect(formatPercent(-3.14)).toBe('-3.1%')
    expect(formatPercent(0)).toBe('0%')
  })
})
