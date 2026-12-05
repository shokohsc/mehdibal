<script setup lang="ts">
import { ref, watch } from 'vue'
import { useHistory } from '../composables/useHistory'
import { fuelInfo } from '../lib/fuels'
import {
  formatDate,
  formatEuroPrecise,
  formatLiters,
  formatPricePerLiter,
} from '../lib/format'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
}>()

const { entries, totalSavings, removeFillUp, clearHistory } = useHistory()
const dialogRef = ref<HTMLDialogElement | null>(null)

watch(
  () => props.open,
  (open) => {
    const dialog = dialogRef.value
    if (!dialog) return
    if (open && !dialog.open) dialog.showModal()
    if (!open && dialog.open) dialog.close()
  },
)

function close(): void {
  emit('update:open', false)
}

function handleDialogClose(): void {
  if (props.open) emit('update:open', false)
}

function onBackdropClick(event: MouseEvent): void {
  if (event.target === dialogRef.value) close()
}

function clearAll(): void {
  if (window.confirm("Effacer tout l'historique de vos pleins ? Cette action est définitive.")) {
    clearHistory()
  }
}
</script>

<template>
  <dialog
    ref="dialogRef"
    class="dialog"
    aria-labelledby="history-title"
    @close="handleDialogClose"
    @click="onBackdropClick"
  >
    <div class="dialog-card">
      <header class="dialog-head">
        <div>
          <p class="eyebrow">Dans ce navigateur</p>
          <h2 id="history-title">Mes pleins</h2>
        </div>
        <button type="button" class="btn btn-ghost icon-button" aria-label="Fermer l'historique" @click="close">
          <AppIcon name="close" :size="20" />
        </button>
      </header>

      <div class="history-summary">
        <div>
          <span>Économies estimées</span>
          <strong>{{ formatEuroPrecise(totalSavings) }}</strong>
        </div>
        <div>
          <span>Pleins enregistrés</span>
          <strong>{{ entries.length }}</strong>
        </div>
      </div>

      <div class="dialog-body">
        <ul v-if="entries.length" class="history-list">
          <li v-for="entry in entries" :key="entry.id" class="history-item">
            <span
              class="fuel-dot"
              :style="{ background: fuelInfo(entry.fuel).color }"
              aria-hidden="true"
            ></span>
            <div class="history-main">
              <strong>{{ entry.stationName }}</strong>
              <span>
                {{ formatDate(entry.createdAt) }} · {{ formatLiters(entry.liters) }} ·
                {{ fuelInfo(entry.fuel).label }} · {{ formatPricePerLiter(entry.pricePerLiter) }}
              </span>
            </div>
            <div class="history-numbers">
              <strong>{{ formatEuroPrecise(entry.totalCost) }}</strong>
              <span v-if="entry.savings > 0" class="history-saving">
                +{{ formatEuroPrecise(entry.savings) }}
              </span>
              <span v-else class="history-saving neutral">—</span>
            </div>
            <button
              type="button"
              class="btn btn-ghost icon-button small"
              :aria-label="`Supprimer le plein à ${entry.stationName}`"
              @click="removeFillUp(entry.id)"
            >
              <AppIcon name="trash" :size="16" />
            </button>
          </li>
        </ul>

        <div v-else class="history-empty">
          <span class="history-empty-icon"><AppIcon name="history" :size="26" /></span>
          <h3>Aucun plein enregistré</h3>
          <p>
            Après un scan, appuyez sur « J'ai fait le plein » pour suivre vos économies au fil du
            temps.
          </p>
        </div>

        <p class="history-note">
          <AppIcon name="info" :size="16" />
          L'économie est une estimation, calculée par rapport au coût moyen des stations du dernier
          scan. Tout est stocké dans ce navigateur, jamais sur un serveur.
        </p>
      </div>

      <footer class="dialog-foot">
        <button
          v-if="entries.length"
          type="button"
          class="btn btn-ghost danger-text"
          @click="clearAll"
        >
          <AppIcon name="trash" :size="16" />
          Tout effacer
        </button>
        <span v-else></span>
        <button type="button" class="btn btn-primary" @click="close">Fermer</button>
      </footer>
    </div>
  </dialog>
</template>

<style scoped>
.dialog {
  max-width: min(620px, calc(100vw - 1.5rem));
  max-height: calc(100dvh - 2rem);
  border: 0;
  border-radius: var(--radius-lg);
  background: transparent;
  padding: 0;
  color: var(--ink);
}

.dialog::backdrop {
  background: rgba(12, 26, 18, 0.5);
  backdrop-filter: blur(3px);
}

.dialog-card {
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
  box-shadow: var(--shadow-lg);
}

.dialog-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  border-bottom: 1px solid var(--line);
  padding: 1.1rem 1.2rem;
}

.dialog-head h2 {
  margin: 0.1rem 0 0;
  font-family: var(--font-display);
  font-size: 1.4rem;
  letter-spacing: -0.02em;
}

.icon-button {
  width: 38px;
  height: 38px;
  justify-content: center;
  padding: 0;
}

.icon-button.small {
  width: 32px;
  height: 32px;
}

.history-summary {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1px;
  background: var(--line);
  border-bottom: 1px solid var(--line);
}

.history-summary div {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  background: var(--brand-soft);
  padding: 0.85rem 1.2rem;
}

.history-summary span {
  color: var(--brand-strong);
  font-size: 0.72rem;
  font-weight: 600;
}

.history-summary strong {
  color: var(--brand-strong);
  font-family: var(--font-display);
  font-size: 1.4rem;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.02em;
}

.history-summary div:last-child {
  background: var(--surface-2);
}

.history-summary div:last-child span,
.history-summary div:last-child strong {
  color: var(--ink-soft);
}

.dialog-body {
  max-height: min(56vh, 520px);
  overflow-y: auto;
  padding: 0;
}

.history-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.history-item {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  border-bottom: 1px solid var(--line);
  padding: 0.75rem 1.2rem;
}

.history-item:last-child {
  border-bottom: 0;
}

.fuel-dot {
  width: 8px;
  height: 8px;
  flex: none;
  border-radius: 50%;
}

.history-main {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  gap: 0.12rem;
}

.history-main strong {
  overflow: hidden;
  font-size: 0.85rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.history-main span {
  color: var(--muted);
  font-size: 0.72rem;
}

.history-numbers {
  display: flex;
  flex: none;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.12rem;
}

.history-numbers strong {
  font-size: 0.88rem;
  font-variant-numeric: tabular-nums;
}

.history-saving {
  color: var(--brand-strong);
  font-size: 0.72rem;
  font-weight: 700;
}

.history-saving.neutral {
  color: var(--muted);
}

.history-empty {
  padding: 2.4rem 1.5rem 1.6rem;
  text-align: center;
}

.history-empty-icon {
  display: inline-grid;
  width: 54px;
  height: 54px;
  border-radius: 50%;
  background: var(--brand-soft);
  color: var(--brand-strong);
  place-items: center;
}

.history-empty h3 {
  margin: 0.7rem 0 0;
  font-family: var(--font-display);
  font-size: 1.1rem;
}

.history-empty p {
  max-width: 340px;
  margin: 0.35rem auto 0;
  color: var(--muted);
  font-size: 0.8rem;
  line-height: 1.5;
}

.history-note {
  display: flex;
  gap: 0.45rem;
  margin: 0;
  border-top: 1px solid var(--line);
  color: var(--muted);
  font-size: 0.72rem;
  line-height: 1.5;
  padding: 0.8rem 1.2rem;
}

.history-note svg {
  flex: none;
  margin-top: 0.1rem;
}

.dialog-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  border-top: 1px solid var(--line);
  background: var(--surface-2);
  padding: 0.85rem 1.2rem;
}

.danger-text {
  color: var(--danger);
}

@media (max-width: 540px) {
  .history-item {
    align-items: flex-start;
  }

  .history-main span {
    display: block;
    line-height: 1.4;
  }

  .dialog-body {
    max-height: 54vh;
  }
}
</style>
