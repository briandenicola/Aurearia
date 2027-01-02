import type { YearInReview } from '@/types'

// The slides of the Year in Review story, in order. Slides with nothing to
// say (no auctions, no sales) are left out rather than shown empty. `money`
// is the only slide that shows amounts.
export type YearInReviewSlide =
  | 'intro'
  | 'growth'
  | 'months'
  | 'rulers'
  | 'mix'
  | 'firsts'
  | 'auctions'
  | 'sold'
  | 'money'
  | 'outro'
  | 'empty'

export const MONTH_NAMES = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December',
] as const

export function buildYearInReviewSlides(review: YearInReview): YearInReviewSlide[] {
  if (!review.hasData) return ['empty']

  const slides: YearInReviewSlide[] = ['intro', 'growth']
  if (review.coinsAdded > 0) {
    slides.push('months')
    if (review.topRulers.length > 0) slides.push('rulers')
    slides.push('mix', 'firsts')
  }
  if (review.auctionsWon + review.auctionsLost > 0) slides.push('auctions')
  if (review.coinsSold > 0) slides.push('sold')
  slides.push('money', 'outro')
  return slides
}

export function monthName(month: number): string {
  return MONTH_NAMES[month - 1] ?? ''
}

export function plural(count: number, one: string, many = `${one}s`): string {
  return `${count} ${count === 1 ? one : many}`
}

// The coin the share card features: the biggest purchase when one had a
// price, otherwise the latest coin added. Only its name and image are shared.
export function standoutCoinId(review: YearInReview): number | null {
  return review.money.biggestPurchase?.id ?? review.latestAcquisition?.id ?? null
}

// Share text for the recap. It carries counts only, never amounts.
export function yearInReviewShareSummary(review: YearInReview): string {
  const parts = [`Added ${plural(review.coinsAdded, 'coin')} in ${review.year}`]
  if (review.distinctRulers > 0) parts.push(`across ${plural(review.distinctRulers, 'ruler')}`)
  const busiest = monthName(review.busiestMonth)
  const summary = `${parts.join(' ')}.`
  return busiest ? `${summary} Busiest month: ${busiest}.` : summary
}

export function formatPercent(value: number): string {
  const rounded = Math.round(value * 10) / 10
  return `${rounded > 0 ? '+' : ''}${rounded}%`
}
