<script setup lang="ts">
import type { IconName } from '../lib/icons'
import AppIcon from './AppIcon.vue'

withDefaults(
  defineProps<{
    title: string
    message: string
    icon?: IconName
    actionLabel?: string
  }>(),
  { icon: 'search', actionLabel: '' },
)

defineEmits<{
  (event: 'action'): void
}>()
</script>

<template>
  <div class="empty-state">
    <span class="empty-icon"><AppIcon :name="icon" :size="28" /></span>
    <h3>{{ title }}</h3>
    <p>{{ message }}</p>
    <button v-if="actionLabel" type="button" class="btn btn-outline" @click="$emit('action')">
      {{ actionLabel }}
    </button>
  </div>
</template>

<style scoped>
.empty-state {
  border: 1px dashed var(--line-strong);
  border-radius: var(--radius-lg);
  background: var(--surface);
  padding: 2.6rem 1.5rem;
  text-align: center;
}

.empty-icon {
  display: inline-grid;
  width: 58px;
  height: 58px;
  border-radius: 50%;
  background: var(--brand-soft);
  color: var(--brand-strong);
  place-items: center;
}

.empty-state h3 {
  margin: 0.8rem 0 0;
  font-family: var(--font-display);
  font-size: 1.25rem;
  letter-spacing: -0.02em;
}

.empty-state p {
  max-width: 420px;
  margin: 0.35rem auto 0;
  color: var(--muted);
  font-size: 0.85rem;
  line-height: 1.55;
}

.empty-state .btn {
  margin-top: 1rem;
}
</style>
