<script setup lang="ts">
import { computed } from 'vue'
import type { AddressResult } from '../lib/geocode'
import type { FuelCode, Settings, UserLocation } from '../types'
import AddressSearch from './AddressSearch.vue'
import AppIcon from './AppIcon.vue'
import FuelTabs from './FuelTabs.vue'

const props = defineProps<{
  location: UserLocation | null
  settings: Settings
  locating: boolean
  geoError: string | null
}>()

const emit = defineEmits<{
  (event: 'locate'): void
  (event: 'address', value: AddressResult): void
  (event: 'update:fuel', value: FuelCode): void
  (event: 'update:radius', value: number): void
  (event: 'open-settings'): void
}>()

const radius = computed({
  get: () => props.settings.radiusKm,
  set: (value: number) => {
    if (Number.isFinite(value)) emit('update:radius', value)
  },
})
</script>

<template>
  <section class="search-panel panel" aria-labelledby="search-title">
    <div class="search-head">
      <div>
        <p class="eyebrow">Votre scan</p>
        <h2 id="search-title">Où faites-vous le plein&nbsp;?</h2>
      </div>
      <button type="button" class="btn btn-ghost vehicle-button" @click="emit('open-settings')">
        <AppIcon name="tank" :size="18" />
        <span>{{ settings.tankLiters }} L · {{ settings.consumptionLPer100km }} L/100 km</span>
        <AppIcon name="chevron" :size="15" />
      </button>
    </div>

    <div class="search-row">
      <AddressSearch @select="emit('address', $event)" />
      <button
        type="button"
        class="btn btn-outline locate-button"
        :disabled="locating"
        @click="emit('locate')"
      >
        <AppIcon name="locate" :size="18" :class="{ spin: locating }" />
        {{ locating ? 'Localisation…' : 'Autour de moi' }}
      </button>
    </div>

    <div v-if="location" class="location-chip">
      <AppIcon name="map" :size="16" />
      <span class="location-label">{{ location.label }}</span>
      <span v-if="location.accuracyM" class="accuracy">± {{ Math.round(location.accuracyM) }} m</span>
    </div>

    <p v-if="geoError" class="field-error" role="alert">{{ geoError }}</p>

    <div class="panel-divider"></div>

    <div class="fuel-row">
      <div class="fuel-control">
        <p class="field-label">Carburant</p>
        <FuelTabs
          :model-value="settings.fuel"
          @update:model-value="emit('update:fuel', $event)"
        />
      </div>

      <div class="radius-control">
        <div class="radius-label">
          <label for="radius">Rayon de recherche</label>
          <strong>{{ settings.radiusKm }} km</strong>
        </div>
        <input
          id="radius"
          v-model.number="radius"
          type="range"
          min="1"
          max="50"
          step="1"
          aria-valuetext="{{ settings.radiusKm }} kilomètres"
        />
      </div>
    </div>
  </section>
</template>

<style scoped>
.search-panel {
  padding: 1.15rem;
}

.search-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.9rem;
}

.search-head h2 {
  margin: 0.05rem 0 0;
  font-family: var(--font-display);
  font-size: 1.32rem;
  letter-spacing: -0.02em;
}

.vehicle-button {
  flex: none;
  border-color: var(--line);
  background: var(--surface-2);
  color: var(--ink-soft);
  font-size: 0.78rem;
  font-weight: 600;
  white-space: nowrap;
}

.search-row {
  display: flex;
  gap: 0.55rem;
}

.locate-button {
  flex: none;
  white-space: nowrap;
}

.location-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  max-width: 100%;
  margin-top: 0.6rem;
  border-radius: 999px;
  background: var(--brand-soft);
  color: var(--brand-strong);
  font-size: 0.78rem;
  font-weight: 600;
  padding: 0.35rem 0.65rem;
}

.location-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.accuracy {
  color: var(--muted);
  font-weight: 500;
}

.field-error {
  margin: 0.5rem 0 0;
  color: var(--danger);
  font-size: 0.8rem;
}

.panel-divider {
  height: 1px;
  margin: 0.95rem -1.15rem;
  background: var(--line);
}

.fuel-row {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 1.5rem;
}

.fuel-control {
  min-width: 0;
}

.field-label {
  margin: 0 0 0.4rem;
  color: var(--muted);
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.radius-control {
  width: min(240px, 100%);
  flex: none;
}

.radius-label {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 0.3rem;
  color: var(--muted);
  font-size: 0.74rem;
}

.radius-label strong {
  color: var(--ink);
  font-size: 0.82rem;
  font-variant-numeric: tabular-nums;
}

.radius-control input[type='range'] {
  width: 100%;
}

@media (max-width: 720px) {
  .search-head {
    flex-direction: column;
    gap: 0.6rem;
  }

  .vehicle-button {
    align-self: flex-start;
  }

  .search-row {
    flex-direction: column;
  }

  .locate-button {
    justify-content: center;
  }

  .fuel-row {
    flex-direction: column;
    align-items: stretch;
    gap: 1rem;
  }

  .radius-control {
    width: 100%;
  }
}
</style>
