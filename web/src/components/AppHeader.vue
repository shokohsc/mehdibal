<script setup lang="ts">
import { formatDateTime, formatEuro } from '../lib/format'
import type { Meta } from '../types'
import AppIcon from './AppIcon.vue'

defineProps<{
  totalSavings: number
  meta: Meta | null
}>()

defineEmits<{
  (event: 'open-settings'): void
  (event: 'open-history'): void
}>()
</script>

<template>
  <header class="site-header">
    <div class="container header-inner">
      <a class="brand" href="/" aria-label="PleinMalin, retour à l'accueil">
        <span class="brand-mark" aria-hidden="true">
          <svg viewBox="0 0 32 32">
            <rect width="32" height="32" rx="9" fill="currentColor" />
            <path
              d="M12 6.5h7a2 2 0 0 1 2 2v17H10v-17a2 2 0 0 1 2-2Z"
              fill="#fff"
            />
            <path d="M12 10h7v5h-7z" fill="currentColor" />
            <path
              d="M21 10.5h2.2l3.8 4v7.2a2 2 0 0 1-4 0v-5.2l-2-2"
              fill="none"
              stroke="#fff"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
            <path d="M8 25.5h18" stroke="#fff" stroke-width="1.8" stroke-linecap="round" />
          </svg>
        </span>
        <span class="brand-text">
          <strong>PleinMalin</strong>
          <small>Le plein qui vaut le détour</small>
        </span>
      </a>

      <p v-if="meta" class="header-status">
        Données du
        <span>{{ formatDateTime(meta.last_sync?.finished_at ?? meta.price_updated_at) }}</span>
      </p>

      <div class="header-actions">
        <button
          type="button"
          class="btn btn-ghost savings-button"
          :aria-label="`Voir mes pleins et mes économies : ${formatEuro(totalSavings)}`"
          @click="$emit('open-history')"
        >
          <AppIcon name="history" :size="18" />
          <span class="savings-label">Économies</span>
          <strong>{{ formatEuro(totalSavings) }}</strong>
        </button>
        <button
          type="button"
          class="btn btn-ghost icon-button"
          aria-label="Ouvrir les réglages du véhicule"
          @click="$emit('open-settings')"
        >
          <AppIcon name="settings" :size="20" />
        </button>
      </div>
    </div>
  </header>
</template>

<style scoped>
.site-header {
  position: sticky;
  top: 0;
  z-index: 1000;
  border-bottom: 1px solid color-mix(in srgb, var(--line) 80%, transparent);
  background: color-mix(in srgb, var(--bg) 88%, transparent);
  backdrop-filter: blur(14px);
}

.header-inner {
  display: flex;
  align-items: center;
  gap: 1.25rem;
  min-height: 68px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 0.65rem;
  color: inherit;
  text-decoration: none;
}

.brand-mark {
  display: grid;
  width: 36px;
  height: 36px;
  color: var(--brand);
  place-items: center;
}

.brand-mark svg {
  width: 36px;
  height: 36px;
}

.brand-text {
  display: flex;
  flex-direction: column;
  line-height: 1.1;
}

.brand-text strong {
  font-family: var(--font-display);
  font-size: 1.28rem;
  letter-spacing: -0.02em;
}

.brand-text small {
  color: var(--muted);
  font-size: 0.7rem;
  letter-spacing: 0.01em;
}

.header-status {
  margin-left: auto;
  color: var(--muted);
  font-size: 0.76rem;
  white-space: nowrap;
}

.header-status span {
  color: var(--ink-soft);
  font-weight: 600;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-left: auto;
}

.savings-button {
  gap: 0.45rem;
  border-color: var(--line);
  background: var(--surface);
  padding: 0.5rem 0.7rem;
}

.savings-button strong {
  color: var(--brand-strong);
  font-variant-numeric: tabular-nums;
}

.savings-label {
  color: var(--muted);
  font-size: 0.78rem;
}

.icon-button {
  width: 40px;
  height: 40px;
  justify-content: center;
  border-color: var(--line);
  background: var(--surface);
  padding: 0;
}

@media (max-width: 860px) {
  .header-status {
    display: none;
  }
}

@media (max-width: 560px) {
  .brand-text small,
  .savings-label {
    display: none;
  }

  .savings-button {
    padding: 0.5rem 0.6rem;
  }
}
</style>
