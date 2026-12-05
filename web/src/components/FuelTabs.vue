<script setup lang="ts">
import { FUELS } from '../lib/fuels'
import type { FuelCode } from '../types'

defineProps<{ modelValue: FuelCode }>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: FuelCode): void
}>()
</script>

<template>
  <div class="fuel-tabs" role="tablist" aria-label="Choix du carburant">
    <button
      v-for="fuel in FUELS"
      :key="fuel.code"
      type="button"
      role="tab"
      :aria-selected="modelValue === fuel.code"
      :class="['fuel-tab', { active: modelValue === fuel.code }]"
      @click="emit('update:modelValue', fuel.code)"
    >
      <span class="fuel-dot" :style="{ background: fuel.color }" aria-hidden="true"></span>
      {{ fuel.short }}
    </button>
  </div>
</template>

<style scoped>
.fuel-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
}

.fuel-tab {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--surface);
  color: var(--ink-soft);
  cursor: pointer;
  font-size: 0.8rem;
  font-weight: 600;
  padding: 0.42rem 0.7rem;
  transition: border-color 150ms ease, background 150ms ease, color 150ms ease;
}

.fuel-tab:hover {
  border-color: var(--line-strong);
  background: var(--surface-2);
}

.fuel-tab.active {
  border-color: var(--brand);
  background: var(--brand);
  color: #fff;
}

.fuel-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  box-shadow: 0 0 0 2px color-mix(in srgb, #fff 55%, transparent);
}

.fuel-tab.active .fuel-dot {
  box-shadow: 0 0 0 2px color-mix(in srgb, #fff 35%, transparent);
}
</style>
