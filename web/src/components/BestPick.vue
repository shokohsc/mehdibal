<script setup lang="ts">
import { computed } from 'vue'
import {
  formatDateTime,
  formatEuroPrecise,
  formatKm,
  formatLiters,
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

const roadLabel = computed(() => {
  if (props.station.road_type === 'A') return 'Autoroute'
  if (props.station.road_type === 'R') return 'Route'
  return ''
})

const roundTripLabel = computed(() =>
  props.settings.roundTrip ? 'aller-retour compté' : 'aller simple compté',
)

const services = computed(() => props.station.services.slice(0, 4))
const extraServices = computed(() => Math.max(0, props.station.services.length - 4))

const savingsMessage = computed(() => {
  if (props.station.savingsVsAverage >= 0.5) {
    return `≈ ${formatEuroPrecise(props.station.savingsVsAverage)} de moins que la moyenne locale`
  }
  if (props.station.savingsVsMostExpensive >= 0.5) {
    return `≈ ${formatEuroPrecise(props.station.savingsVsMostExpensive)} de moins que l'option la plus chère`
  }
  return ''
})
</script>

<template>
  <article class="best-pick" aria-labelledby="best-pick-title">
    <div class="best-top">
      <span class="crown-badge">
        <AppIcon name="crown" :size="15" />
        Meilleur choix
      </span>
      <span class="best-note">Détour compté</span>
    </div>

    <div class="best-main">
      <div class="best-price">
        <div class="price-line">
          <span class="price-value">{{ formatPriceValue(station.price.price) }}</span>
          <span class="price-unit">€/L</span>
        </div>
        <p class="best-total">
          ≈ <strong>{{ formatEuroPrecise(station.totalCost) }}</strong> le plein complet
        </p>
      </div>

      <div class="best-location">
        <h3 id="best-pick-title">{{ station.city || station.address }}</h3>
        <p class="best-address">
          {{ station.address }}<span v-if="station.postal_code"> · {{ station.postal_code }}</span>
        </p>
        <div class="best-facts">
          <span class="fact">
            <AppIcon name="route" :size="14" />
            {{ formatKm(station.roadDistanceKm) }}
            <span class="fact-muted">({{ roundTripLabel }})</span>
          </span>
          <span v-if="station.automated_24_7" class="fact-pill">
            <AppIcon name="check" :size="13" />
            24/7
          </span>
          <span v-if="roadLabel" class="fact-pill">{{ roadLabel }}</span>
        </div>
      </div>
    </div>

    <p v-if="savingsMessage" class="best-savings">
      <AppIcon name="leaf" :size="16" />
      {{ savingsMessage }}
    </p>

    <dl class="best-breakdown">
      <div>
        <dt>Plein</dt>
        <dd>{{ settings.tankLiters }} L × {{ formatPricePerLiter(station.price.price) }}</dd>
      </div>
      <div>
        <dt>Détour</dt>
        <dd>{{ formatLiters(station.detourFuelLiters) }} · {{ formatEuroPrecise(station.detourCost) }}</dd>
      </div>
      <div>
        <dt>Prix réel</dt>
        <dd>{{ formatPricePerLiter(station.effectivePrice) }}</dd>
      </div>
      <div>
        <dt>Prix relevé</dt>
        <dd>{{ formatDateTime(station.price.updated_at) }}</dd>
      </div>
    </dl>

    <div v-if="services.length" class="service-chips">
      <span v-for="service in services" :key="service" class="service-chip">{{ service }}</span>
      <span v-if="extraServices > 0" class="service-chip muted">+{{ extraServices }}</span>
    </div>

    <div class="best-actions">
      <a class="btn btn-light" :href="mapsURL" target="_blank" rel="noopener noreferrer">
        <AppIcon name="route" :size="18" />
        Itinéraire
      </a>
      <button type="button" class="btn btn-outline-light" @click="emit('record')">
        <AppIcon name="check" :size="18" />
        J'ai fait le plein
      </button>
    </div>
  </article>
</template>

<style scoped>
.best-pick {
  position: relative;
  overflow: hidden;
  border: 1px solid color-mix(in srgb, var(--brand-strong) 70%, #000);
  border-radius: var(--radius-lg);
  background:
    radial-gradient(circle at 85% 0%, rgba(199, 232, 107, 0.22), transparent 45%),
    linear-gradient(145deg, #0b5c3a 0%, #094a2f 55%, #073b26 100%);
  box-shadow: 0 24px 50px -28px rgba(7, 59, 38, 0.75);
  color: #f4fbf6;
  padding: 1.25rem;
}

.best-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1rem;
}

.crown-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  border: 1px solid rgba(199, 232, 107, 0.5);
  border-radius: 999px;
  background: rgba(199, 232, 107, 0.16);
  color: #dcf59c;
  font-size: 0.74rem;
  font-weight: 700;
  letter-spacing: 0.02em;
  padding: 0.32rem 0.65rem;
}

.best-note {
  color: rgba(244, 251, 246, 0.62);
  font-size: 0.72rem;
}

.best-main {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 1.4rem;
  align-items: center;
}

.price-line {
  display: flex;
  align-items: baseline;
  gap: 0.3rem;
  line-height: 0.9;
}

.price-value {
  font-family: var(--font-display);
  font-size: clamp(2.9rem, 7vw, 4rem);
  font-weight: 700;
  letter-spacing: -0.04em;
  font-variant-numeric: tabular-nums;
}

.price-unit {
  color: rgba(244, 251, 246, 0.7);
  font-size: 1rem;
  font-weight: 600;
}

.best-total {
  margin: 0.55rem 0 0;
  color: rgba(244, 251, 246, 0.76);
  font-size: 0.82rem;
}

.best-total strong {
  color: #fff;
  font-size: 0.95rem;
}

.best-location h3 {
  margin: 0;
  font-family: var(--font-display);
  font-size: 1.35rem;
  letter-spacing: -0.02em;
}

.best-address {
  margin: 0.2rem 0 0;
  color: rgba(244, 251, 246, 0.72);
  font-size: 0.84rem;
  line-height: 1.45;
}

.best-facts {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.45rem;
  margin-top: 0.6rem;
}

.fact {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  color: rgba(244, 251, 246, 0.9);
  font-size: 0.78rem;
  font-weight: 600;
}

.fact-muted {
  color: rgba(244, 251, 246, 0.55);
  font-weight: 500;
}

.fact-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.28rem;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.12);
  color: rgba(244, 251, 246, 0.9);
  font-size: 0.7rem;
  font-weight: 600;
  padding: 0.22rem 0.5rem;
}

.best-savings {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  margin: 1rem 0 0;
  border-radius: 10px;
  background: rgba(199, 232, 107, 0.16);
  color: #e1f8ab;
  font-size: 0.8rem;
  font-weight: 600;
  padding: 0.55rem 0.7rem;
}

.best-breakdown {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.75rem;
  margin: 1rem 0 0;
  border-top: 1px solid rgba(255, 255, 255, 0.14);
  border-bottom: 1px solid rgba(255, 255, 255, 0.14);
  padding: 0.85rem 0;
}

.best-breakdown div {
  min-width: 0;
}

.best-breakdown dt {
  color: rgba(244, 251, 246, 0.52);
  font-size: 0.66rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.best-breakdown dd {
  margin: 0.22rem 0 0;
  overflow: hidden;
  color: rgba(244, 251, 246, 0.92);
  font-size: 0.78rem;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.service-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  margin-top: 0.85rem;
}

.service-chip {
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.1);
  color: rgba(244, 251, 246, 0.78);
  font-size: 0.68rem;
  padding: 0.24rem 0.5rem;
}

.service-chip.muted {
  color: rgba(244, 251, 246, 0.55);
}

.best-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.55rem;
  margin-top: 1rem;
}

.btn-light {
  background: #f4fbf6;
  color: var(--brand-strong);
  font-weight: 700;
}

.btn-light:hover {
  background: #fff;
}

.btn-outline-light {
  border-color: rgba(255, 255, 255, 0.32);
  background: transparent;
  color: #f4fbf6;
}

.btn-outline-light:hover {
  border-color: rgba(255, 255, 255, 0.6);
  background: rgba(255, 255, 255, 0.08);
}

@media (max-width: 620px) {
  .best-main {
    grid-template-columns: 1fr;
    gap: 0.8rem;
  }

  .best-breakdown {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .best-actions .btn {
    flex: 1;
    justify-content: center;
  }
}
</style>
