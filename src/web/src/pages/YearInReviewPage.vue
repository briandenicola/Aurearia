<template>
  <div
    class="story fixed inset-0 z-[1000] flex flex-col bg-surface text-text-primary"
    role="dialog"
    aria-modal="true"
    :aria-label="review ? `${review.year} in review` : 'Year in review'"
  >
    <div class="story-top flex flex-col gap-3 px-4 pt-[max(env(safe-area-inset-top),1rem)]">
      <div v-if="slides.length > 1" class="flex gap-1" aria-hidden="true">
        <span
          v-for="(slide, i) in slides"
          :key="slide"
          class="h-1 flex-1 rounded-full transition"
          :class="i <= index ? 'bg-gold' : 'bg-gold-dim'"
        />
      </div>
      <div class="flex items-center justify-between">
        <p class="section-label m-0">{{ review ? `${review.year} in review` : 'Year in review' }}</p>
        <button class="story-close rounded-sm p-2 text-text-secondary hover:text-gold" aria-label="Close" @click="close">
          <X :size="22" />
        </button>
      </div>
    </div>

    <div v-if="loading" class="flex flex-1 items-center justify-center">
      <div class="spinner"></div>
    </div>

    <div v-else-if="error" class="flex flex-1 flex-col items-center justify-center gap-4 px-6 text-center">
      <p class="text-loss">{{ error }}</p>
      <button class="btn btn-secondary" @click="load">Try again</button>
    </div>

    <div
      v-else-if="review"
      class="story-stage relative flex flex-1 select-none touch-pan-y"
      data-testid="story-stage"
      @pointerdown="onPointerDown"
      @pointerup="onPointerUp"
      @pointercancel="pointerStart = null"
    >
      <section
        :key="current"
        class="story-slide mx-auto flex w-full max-w-[34rem] flex-1 flex-col justify-center gap-5 px-6 pb-[max(env(safe-area-inset-bottom),1.5rem)]"
        :data-slide="current"
        aria-live="polite"
      >
        <template v-if="current === 'empty'">
          <h1 class="story-title">No dated coins in {{ review.year }}</h1>
          <p class="story-lead">
            Your year in review counts coins by purchase date, and none you own was bought in {{ review.year }}.
          </p>
          <p v-if="review.undatedCoinCount > 0" class="story-note" data-testid="undated-note">
            {{ plural(review.undatedCoinCount, 'coin') }} in your collection
            {{ review.undatedCoinCount === 1 ? 'has' : 'have' }} no purchase date, so
            {{ review.undatedCoinCount === 1 ? 'it is' : 'they are' }} not counted.
          </p>
        </template>

        <template v-else-if="current === 'intro'">
          <p class="story-kicker">Your {{ review.year }} in coins</p>
          <p class="story-number">{{ review.coinsAdded }}</p>
          <h1 class="story-title">{{ review.coinsAdded === 1 ? 'coin joined' : 'coins joined' }} your collection</h1>
          <p class="story-hint">Tap or swipe to continue</p>
        </template>

        <template v-else-if="current === 'growth'">
          <p class="story-kicker">Your collection</p>
          <h1 class="story-title">
            From {{ plural(review.collectionStart, 'coin') }} to {{ plural(review.collectionEnd, 'coin') }}
          </h1>
          <p class="story-lead">
            <template v-if="review.collectionEnd >= review.collectionStart">
              {{ review.collectionEnd - review.collectionStart }} more than when the year began.
            </template>
            <template v-else>{{ review.collectionStart - review.collectionEnd }} fewer than when the year began.</template>
          </p>
        </template>

        <template v-else-if="current === 'months'">
          <p class="story-kicker">Month by month</p>
          <h1 class="story-title">{{ monthName(review.busiestMonth) }} was your busiest month</h1>
          <p class="story-lead">{{ plural(review.byMonth[review.busiestMonth - 1] ?? 0, 'coin') }} added.</p>
          <div class="flex h-36 items-end gap-1" role="img" :aria-label="monthsLabel">
            <div v-for="(count, i) in review.byMonth" :key="i" class="flex h-full flex-1 flex-col items-center gap-1">
              <div class="flex w-full flex-1 items-end">
                <div
                  class="w-full rounded-t-sm"
                  :class="i + 1 === review.busiestMonth ? 'bg-gold' : 'bg-gold-dim'"
                  :style="{ height: `${barHeight(count)}%` }"
                  data-testid="month-bar"
                />
              </div>
              <span class="text-micro text-text-muted">{{ monthName(i + 1).charAt(0) }}</span>
            </div>
          </div>
        </template>

        <template v-else-if="current === 'rulers'">
          <p class="story-kicker">Who you collected</p>
          <h1 class="story-title">{{ plural(review.distinctRulers, 'ruler') }}</h1>
          <ol class="flex flex-col gap-3">
            <li v-for="(ruler, i) in review.topRulers" :key="ruler.label" class="flex items-baseline gap-3">
              <span class="w-6 text-right text-gold">{{ i + 1 }}</span>
              <span class="flex-1 text-lg">{{ ruler.label }}</span>
              <span class="text-text-secondary">{{ plural(ruler.count, 'coin') }}</span>
            </li>
          </ol>
        </template>

        <template v-else-if="current === 'mix'">
          <p class="story-kicker">Your mix</p>
          <h1 class="story-title">Mostly {{ review.byCategory[0]?.label ?? 'varied' }}</h1>
          <div v-for="group in mixGroups" :key="group.title" class="flex flex-col gap-2">
            <p class="section-label m-0">{{ group.title }}</p>
            <div class="flex flex-wrap gap-2">
              <span v-for="entry in group.entries" :key="entry.label" class="badge">
                {{ entry.label }} · {{ entry.count }}
              </span>
            </div>
          </div>
        </template>

        <template v-else-if="current === 'firsts'">
          <p class="story-kicker">Bookends</p>
          <div v-if="review.firstAcquisition" class="flex flex-col gap-1">
            <p class="section-label m-0">First of the year · {{ formatDay(review.firstAcquisition.date) }}</p>
            <h2 class="story-subtitle">{{ review.firstAcquisition.name }}</h2>
          </div>
          <div
            v-if="review.latestAcquisition && review.latestAcquisition.id !== review.firstAcquisition?.id"
            class="flex flex-col gap-1"
          >
            <p class="section-label m-0">Last of the year · {{ formatDay(review.latestAcquisition.date) }}</p>
            <h2 class="story-subtitle">{{ review.latestAcquisition.name }}</h2>
          </div>
        </template>

        <template v-else-if="current === 'auctions'">
          <p class="story-kicker">At auction</p>
          <h1 class="story-title">{{ plural(review.auctionsWon, 'lot') }} won</h1>
          <p class="story-lead">
            {{ plural(review.auctionsLost, 'lot') }} went to someone else.
          </p>
        </template>

        <template v-else-if="current === 'sold'">
          <p class="story-kicker">Moving on</p>
          <h1 class="story-title">{{ plural(review.coinsSold, 'coin') }} sold</h1>
          <p class="story-lead">Making room for what comes next.</p>
        </template>

        <template v-else-if="current === 'money'">
          <p class="story-kicker">The numbers</p>
          <h1 class="story-title">{{ formatCurrency(review.money.spent) }} invested</h1>
          <dl class="grid grid-cols-2 gap-x-4 gap-y-3" data-testid="money-details">
            <template v-for="row in moneyRows" :key="row.label">
              <dt class="text-text-secondary">{{ row.label }}</dt>
              <dd class="m-0 text-right" :class="row.tone">{{ row.value }}</dd>
            </template>
          </dl>
          <p v-if="review.money.valuesFromPurchasePrice > 0" class="story-note">
            {{ plural(review.money.valuesFromPurchasePrice, 'coin') }} had no valuation on record and
            {{ review.money.valuesFromPurchasePrice === 1 ? 'is' : 'are' }} valued at purchase price.
          </p>
        </template>

        <template v-else-if="current === 'outro'">
          <p class="story-kicker">That was {{ review.year }}</p>
          <h1 class="story-title">{{ shareSummary }}</h1>
          <p v-if="review.undatedCoinCount > 0" class="story-note" data-testid="undated-note">
            {{ plural(review.undatedCoinCount, 'coin') }} with no purchase date
            {{ review.undatedCoinCount === 1 ? 'is' : 'are' }} not counted here.
          </p>
          <button
            v-if="standoutId !== null"
            class="btn btn-primary self-start"
            :disabled="sharing"
            data-testid="share-button"
            @pointerdown.stop
            @pointerup.stop
            @click.stop="share"
          >
            <Share2 :size="18" />
            {{ sharing ? 'Sharing...' : 'Share your year' }}
          </button>
          <p class="story-note">Sharing shows a coin and these counts, never amounts.</p>
        </template>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Share2, X } from 'lucide-vue-next'
import { getApiErrorMessage, getCoin, getYearInReview } from '@/api/client'
import { useCoinShareCard } from '@/composables/useCoinShareCard'
import { formatCurrency } from '@/utils/format'
import {
  buildYearInReviewSlides,
  formatPercent,
  monthName,
  plural,
  standoutCoinId,
  yearInReviewShareSummary,
} from '@/utils/yearInReview'
import type { YearInReview } from '@/types'

const router = useRouter()
const { sharing, shareCoinCard } = useCoinShareCard()

const review = ref<YearInReview | null>(null)
const loading = ref(true)
const error = ref('')
const index = ref(0)
const pointerStart = ref<{ x: number; y: number } | null>(null)

const slides = computed(() => (review.value ? buildYearInReviewSlides(review.value) : []))
const current = computed(() => slides.value[index.value] ?? 'empty')
const standoutId = computed(() => (review.value ? standoutCoinId(review.value) : null))
const shareSummary = computed(() => (review.value ? yearInReviewShareSummary(review.value) : ''))

const monthsLabel = computed(() =>
  (review.value?.byMonth ?? []).map((count, i) => `${monthName(i + 1)}: ${count}`).join(', '),
)

const mixGroups = computed(() => {
  const data = review.value
  if (!data) return []
  return [
    { title: 'Type', entries: data.byCategory },
    { title: 'Metal', entries: data.byMaterial },
    { title: 'Era', entries: data.byEra },
  ].filter((group) => group.entries.length > 0)
})

const moneyRows = computed(() => {
  const money = review.value?.money
  if (!money) return []
  const gainTone = (value: number) => (value > 0 ? 'text-gain' : value < 0 ? 'text-loss' : '')
  const rows: { label: string; value: string; tone?: string }[] = []
  if (money.pricedAcquisitions > 0) {
    rows.push({ label: 'Average price', value: formatCurrency(money.averagePrice) })
  }
  if (money.biggestPurchase) {
    rows.push({ label: 'Biggest purchase', value: formatCurrency(money.biggestPurchasePrice) })
  }
  rows.push(
    { label: 'Value, start of year', value: formatCurrency(money.valueStart) },
    { label: 'Value, end of year', value: formatCurrency(money.valueEnd) },
    { label: 'Cost basis, end of year', value: formatCurrency(money.investedEnd) },
    { label: 'Unrealized gain', value: formatCurrency(money.unrealizedGain), tone: gainTone(money.unrealizedGain) },
  )
  if (money.returnPercent !== null) {
    rows.push({ label: 'Return on cost', value: formatPercent(money.returnPercent), tone: gainTone(money.returnPercent) })
  }
  if (money.soldProceeds > 0) {
    rows.push({ label: 'Sales', value: formatCurrency(money.soldProceeds) })
  }
  if (money.realizedGainSales > 0) {
    rows.push({ label: 'Realized gain', value: formatCurrency(money.realizedGain), tone: gainTone(money.realizedGain) })
  }
  return rows
})

function barHeight(count: number): number {
  const max = Math.max(...(review.value?.byMonth ?? [0]), 1)
  return count === 0 ? 2 : Math.max(8, Math.round((count / max) * 100))
}

function formatDay(date: string): string {
  const [year, month, dayOfMonth] = date.split('-').map(Number)
  if (!year || !month || !dayOfMonth) return date
  return `${monthName(month)} ${dayOfMonth}`
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await getYearInReview()
    review.value = data
    index.value = 0
  } catch (err) {
    error.value = getApiErrorMessage(err) || 'Failed to load your year in review.'
  } finally {
    loading.value = false
  }
}

function next() {
  if (index.value < slides.value.length - 1) index.value++
}

function previous() {
  if (index.value > 0) index.value--
}

function close() {
  router.push('/stats')
}

// A horizontal swipe moves between slides; a tap moves by which side of the
// screen it lands on, as in other story viewers.
function onPointerDown(event: PointerEvent) {
  pointerStart.value = { x: event.clientX, y: event.clientY }
}

function onPointerUp(event: PointerEvent) {
  const start = pointerStart.value
  pointerStart.value = null
  if (!start) return
  const dx = event.clientX - start.x
  const dy = event.clientY - start.y
  if (Math.abs(dx) > 50 && Math.abs(dx) > Math.abs(dy)) {
    if (dx < 0) next()
    else previous()
    return
  }
  if (Math.abs(dx) > 10 || Math.abs(dy) > 10) return
  const stage = event.currentTarget as HTMLElement | null
  const width = stage?.clientWidth ?? 0
  if (width > 0 && event.clientX - (stage?.getBoundingClientRect().left ?? 0) < width / 3) previous()
  else next()
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowRight' || event.key === ' ') next()
  else if (event.key === 'ArrowLeft') previous()
  else if (event.key === 'Escape') close()
}

async function share() {
  const data = review.value
  const coinId = standoutId.value
  if (!data || coinId === null) return
  try {
    const { data: coin } = await getCoin(coinId)
    await shareCoinCard(coin, {
      context: { heading: `${data.year} in review`, summary: yearInReviewShareSummary(data) },
    })
  } catch (err) {
    error.value = getApiErrorMessage(err) || 'Could not prepare the share card.'
  }
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  load()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>

<style scoped>
.story-kicker {
  margin: 0;
  color: var(--accent-gold);
  font-size: 0.85rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.story-number {
  margin: 0;
  color: var(--text-heading);
  font-size: clamp(4.5rem, 22vw, 8rem);
  font-weight: 700;
  line-height: 1;
}

.story-title {
  margin: 0;
  font-size: clamp(1.75rem, 7vw, 2.6rem);
  line-height: 1.15;
}

.story-subtitle {
  margin: 0;
  font-size: 1.35rem;
}

.story-lead {
  margin: 0;
  color: var(--text-secondary);
  font-size: 1.1rem;
}

.story-note,
.story-hint {
  margin: 0;
  color: var(--text-muted);
  font-size: 0.85rem;
}

.story-slide {
  animation: story-in var(--transition-med);
}

@keyframes story-in {
  from {
    opacity: 0;
    transform: translateY(0.75rem);
  }
  to {
    opacity: 1;
    transform: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .story-slide {
    animation: none;
  }
}
</style>
