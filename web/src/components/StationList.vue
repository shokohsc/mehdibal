<script setup lang="ts">
import type { RankedStation } from '../lib/ranking'
import type { Settings } from '../types'
import StationCard from './StationCard.vue'

defineProps<{
  stations: RankedStation[]
  settings: Settings
}>()

defineEmits<{
  (event: 'record', station: RankedStation): void
}>()
</script>

<template>
  <section class="station-list-section" aria-labelledby="station-list-title">
    <div class="list-head">
      <h2 id="station-list-title">Les autres stations</h2>
      <p>Classées par coût réel du plein, détour compté.</p>
    </div>

    <ol class="station-list">
      <StationCard
        v-for="station in stations"
        :key="station.id"
        :station="station"
        :settings="settings"
        @record="$emit('record', station)"
      />
    </ol>
  </section>
</template>

<style scoped>
.list-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 1rem;
  margin: 1.4rem 0 0.7rem;
}

.list-head h2 {
  margin: 0;
  font-family: var(--font-display);
  font-size: 1.18rem;
  letter-spacing: -0.02em;
}

.list-head p {
  margin: 0;
  color: var(--muted);
  font-size: 0.76rem;
  text-align: right;
}

.station-list {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

@media (max-width: 620px) {
  .list-head {
    flex-direction: column;
    gap: 0.15rem;
  }

  .list-head p {
    text-align: left;
  }
}
</style>
