<script setup lang="ts">
import { computed } from 'vue'
import {
  formatEuroPrecise,
  formatKm,
  formatPricePerLiter,
  formatPriceValue,
} from '../lib/format'
import type { RankedStation } from '../lib/ranking'
import type { Settings } from '../types'
import AppIcon from './AppIcon.vue'

const props = defineProps<{
  station: RankedStation
  settings: Settings
}>()

const emit = defineEmits<{
  (event: 'record'): void
}>()

const mapsURL = computed(
  () =>
    `https://www.google.com/maps/dir/?api=1&destination=${props.station.latitude},${props.station.longitude}&travelmode=driving`,
)

const services = computed(() => props.station.services.slice(0, 2))
const stationName = computed(() => props.station.city || props.station.address)
const savings = computed(() => props.station.savingsVsAverage)
</script>

<template>
  <li class="station-card">
    <span class="rank" aria-hidden="true">{{ station.rank }}</span>

    <div class="station-body">
      <div class="station-head">
        <div class="station-title">
          <h3>{{ stationName }}</h3>
          <p class="station-address">
            {{ station.address }}<span v-if="station.postal_code"> · {{ station.postal_code }}</span>
          </p>
        </div>
        <div class="station-price">
          <strong>{{ formatPriceValue(station.price.price) }}</strong>
          <span>€/L</span>
        </div>
      </div>

      <div class="station-facts">
        <span class="fact">
          <AppIcon name="route" :size="14" />
          {{ formatKm(station.roadDistanceKm) }}
        </span>
        <span class="fact total">≈ {{ formatEuroPrecise(station.totalCost) }} le plein</span>
        <span class="fact subtle">{{ formatPricePerLiter(station.effectivePrice) }} réel</span>
        <span v-if="station.automated_24_7" class="fact-pill">24/7</span>
        <span v-if="station.road_type === 'A'" class="fact-pill">Autoroute</span>
      </div>

      <p v-if="savings >= 0.5" class="station-saving">
        <AppIcon name="leaf" :size="14" />
        {{ formatEuroPrecise(savings) }} de moins que la moyenne locale
      </p>

      <div class="station-footer">
        <div class="station-services">
          <span v-for="service in services" :key="service" class="service-chip">{{ service }}</span>
        </div>
        <div class="station-actions">
          <button
            type="button"
            class="btn btn-ghost btn-sm"
            :aria-label="`Enregistrer un plein à ${stationName}`"
            @click="emit('record')"
          >
            <AppIcon name="check" :size="15" />
            Plein fait
          </button>
          <a
            class="btn btn-outline btn-sm"
            :href="mapsURL"
            target="_blank"
            rel="noopener noreferrer"
            :aria-label="`Itinéraire vers ${stationName}`"
          >
            <AppIcon name="route" :size="15" />
            Itinéraire
          </a>
        </div>
      </div>
    </div>
  </li>
</template>

<style scoped>
.station-card {
  display: flex;
  gap: 0.85rem;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--surface);
  padding: 0.95rem;
  transition: border-color 150ms ease, box-shadow 150ms ease, transform 150ms ease;
}

.station-card:hover {
  border-color: var(--line-strong);
  box-shadow: var(--shadow-sm);
}

.rank {
  display: grid;
  width: 30px;
  height: 30px;
  flex: none;
  border-radius: 10px;
  background: var(--surface-2);
  color: var(--muted);
  font-size: 0.8rem;
  font-weight: 700;
  place-items: center;
}

.station-body {
  min-width: 0;
  flex: 1;
}

.station-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
}

.station-title {
  min-width: 0;
}

.station-title h3 {
  overflow: hidden;
  margin: 0;
  font-family: var(--font-display);
  font-size: 1.05rem;
  letter-spacing: -0.01em;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.station-address {
  overflow: hidden;
  margin: 0.12rem 0 0;
  color: var(--muted);
  font-size: 0.76rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.station-price {
  display: flex;
  flex: none;
  align-items: baseline;
  gap: 0.18rem;
  color: var(--ink);
}

.station-price strong {
  font-family: var(--font-display);
  font-size: 1.5rem;
  letter-spacing: -0.03em;
  font-variant-numeric: tabular-nums;
}

.station-price span {
  color: var(--muted);
  font-size: 0.7rem;
  font-weight: 600;
}

.station-facts {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem 0.75rem;
  margin-top: 0.5rem;
}

.fact {
  display: inline-flex;
  align-items: center;
  gap: 0.28rem;
  color: var(--ink-soft);
  font-size: 0.76rem;
  font-weight: 600;
}

.fact.subtle {
  color: var(--muted);
  font-weight: 500;
}

.fact.total {
  color: var(--brand-strong);
}

.fact-pill {
  border-radius: 999px;
  background: var(--surface-2);
  color: var(--muted);
  font-size: 0.68rem;
  font-weight: 600;
  padding: 0.22rem 0.48rem;
}

.station-saving {
  display: flex;
  align-items: center;
  gap: 0.3rem;
  margin: 0.45rem 0 0;
  color: var(--brand-strong);
  font-size: 0.74rem;
  font-weight: 600;
}

.station-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-top: 0.75rem;
  border-top: 1px solid var(--line);
  padding-top: 0.6rem;
}

.station-services {
  display: flex;
  min-width: 0;
  flex-wrap: wrap;
  gap: 0.3rem;
}

.service-chip {
  overflow: hidden;
  max-width: 150px;
  border-radius: 999px;
  background: var(--surface-2);
  color: var(--muted);
  font-size: 0.66rem;
  padding: 0.22rem 0.48rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.station-actions {
  display: flex;
  flex: none;
  gap: 0.35rem;
}

.btn-sm {
  padding: 0.38rem 0.58rem;
  font-size: 0.74rem;
}

@media (max-width: 640px) {
  .station-footer {
    flex-direction: column;
    align-items: stretch;
  }

  .station-actions {
    justify-content: flex-end;
  }
}

@media (max-width: 460px) {
  .station-card {
    gap: 0.6rem;
    padding: 0.8rem;
  }

  .rank {
    width: 26px;
    height: 26px;
  }

  .station-price strong {
    font-size: 1.3rem;
  }

  .btn-sm {
    padding: 0.36rem 0.5rem;
  }
}
</style>
