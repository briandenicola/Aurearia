<template>
  <PullToRefresh :on-refresh="handleRefresh">
    <div class="container flex flex-col gap-6">
      <DesktopPageContext title="Stats">
        <header class="page-header mb-0">
          <div>
            <p class="section-label">Collection Insights</p>
            <h1>Stats</h1>
            <p class="mt-[0.35rem] text-base text-text-secondary">Your collection summary at a glance.</p>
          </div>
        </header>
        <template #desktop>
          <div>
            <p class="section-label">Collection Insights</p>
            <p class="mt-[0.35rem] text-base text-text-secondary">Your collection summary at a glance.</p>
          </div>
        </template>
      </DesktopPageContext>

      <div v-if="!stats" class="loading-overlay">
        <div class="spinner"></div>
      </div>

      <template v-else>
        <router-link
          to="/stats/year-in-review"
          class="card flex items-center justify-between gap-4 no-underline transition hover:border-border-accent"
          data-testid="year-in-review-link"
        >
          <div>
            <p class="section-label m-0">Year in Review</p>
            <p class="m-0 text-lg text-text-primary">Your {{ recapYear }} in coins</p>
          </div>
          <Sparkles :size="22" class="shrink-0 text-gold" />
        </router-link>

        <section id="summary" aria-label="Summary metrics">
          <StatsSummaryCards :stats="stats" />
        </section>

        <StatsBarChart
          v-if="categoryItems.length"
          title="By Coin Type"
          :items="categoryItems"
          :fill-class="(label: string) => label"
        >
          <template #label="{ item }">
            <span
              class="badge"
              :style="{
                backgroundColor: colorForLabelBackground(item.label),
                color: colorForLabel(item.label),
                border: `1px solid ${colorForLabelBackground(item.label, 30)}`,
              }"
            >{{ item.label }}</span>
          </template>
        </StatsBarChart>

        <StatsBarChart
          v-if="eraItems.length"
          title="By Era"
          :items="eraItems"
          :fill-class="() => 'fill-era'"
        />

        <StatsBarChart
          v-if="rulerItems.length"
          title="Top Rulers"
          :items="rulerItems"
          :fill-class="() => 'fill-ruler'"
          :wide="true"
        />

        <StatsHeatMap ref="heatMapRef" />

        <StatsCoinFlowChart />
      </template>
    </div>
  </PullToRefresh>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useCoinsStore } from '@/stores/coins'
import PullToRefresh from '@/components/PullToRefresh.vue'
import StatsSummaryCards from '@/components/stats/StatsSummaryCards.vue'
import StatsBarChart from '@/components/stats/StatsBarChart.vue'
import type { BarItem } from '@/components/stats/StatsBarChart.vue'
import StatsHeatMap from '@/components/stats/StatsHeatMap.vue'
import StatsCoinFlowChart from '@/components/stats/StatsCoinFlowChart.vue'
import { colorForLabel, colorForLabelBackground } from '@/utils/categoryColor'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import { Sparkles } from 'lucide-vue-next'

const store = useCoinsStore()
// The recap covers the last completed calendar year.
const recapYear = new Date().getFullYear() - 1
const stats = computed(() => store.stats)
const heatMapRef = ref<InstanceType<typeof StatsHeatMap>>()

const categoryItems = computed<BarItem[]>(() =>
  stats.value?.byCategory.map((c) => ({ label: c.category, count: c.count })) ?? [],
)
const eraItems = computed<BarItem[]>(() =>
  stats.value?.byEra?.map((e) => ({ label: e.era, count: e.count })) ?? [],
)
const rulerItems = computed<BarItem[]>(() =>
  stats.value?.byRuler?.map((r) => ({ label: r.ruler, count: r.count })) ?? [],
)

async function handleRefresh() {
  await Promise.all([
    store.fetchStats(),
    heatMapRef.value?.fetchDistribution(),
  ])
}

onMounted(() => {
  store.fetchStats()
  heatMapRef.value?.fetchDistribution()
})
</script>
