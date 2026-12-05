<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useSettings } from '../composables/useSettings'
import { FUELS, isFuelCode } from '../lib/fuels'
import { sanitizeSettings } from '../lib/storage'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
}>()

const { settings, resetSettings } = useSettings()
const dialogRef = ref<HTMLDialogElement | null>(null)

const fuelModel = computed({
  get: () => settings.fuel,
  set: (value: string) => {
    if (isFuelCode(value)) settings.fuel = value
  },
})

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

function normalize(): void {
  Object.assign(settings, sanitizeSettings(settings))
}

function reset(): void {
  resetSettings()
}
</script>

<template>
  <dialog
    ref="dialogRef"
    class="dialog"
    aria-labelledby="settings-title"
    @close="handleDialogClose"
    @click="onBackdropClick"
  >
    <div class="dialog-card">
      <header class="dialog-head">
        <div>
          <p class="eyebrow">Votre véhicule</p>
          <h2 id="settings-title">Réglages du plein</h2>
        </div>
        <button type="button" class="btn btn-ghost icon-button" aria-label="Fermer les réglages" @click="close">
          <AppIcon name="close" :size="20" />
        </button>
      </header>

      <div class="dialog-body">
        <p class="dialog-intro">
          Ces informations restent uniquement dans votre navigateur. Elles servent à estimer le
          coût réel de chaque plein, détour compris.
        </p>

        <div class="form-grid">
          <label class="field">
            <span class="field-name">Carburant</span>
            <select v-model="fuelModel">
              <option v-for="fuel in FUELS" :key="fuel.code" :value="fuel.code">
                {{ fuel.label }}
              </option>
            </select>
          </label>

          <label class="field">
            <span class="field-name">Capacité du réservoir</span>
            <span class="input-wrap">
              <input
                v-model.number="settings.tankLiters"
                type="number"
                inputmode="decimal"
                min="5"
                max="200"
                step="1"
                @change="normalize"
              />
              <span class="input-unit">L</span>
            </span>
          </label>

          <label class="field">
            <span class="field-name">Consommation moyenne</span>
            <span class="input-wrap">
              <input
                v-model.number="settings.consumptionLPer100km"
                type="number"
                inputmode="decimal"
                min="0.5"
                max="30"
                step="0.1"
                @change="normalize"
              />
              <span class="input-unit">L/100 km</span>
            </span>
          </label>

          <label class="field">
            <span class="field-name">Rayon de recherche</span>
            <span class="input-wrap">
              <input
                v-model.number="settings.radiusKm"
                type="number"
                inputmode="numeric"
                min="1"
                max="50"
                step="1"
                @change="normalize"
              />
              <span class="input-unit">km</span>
            </span>
          </label>
        </div>

        <label class="switch-row">
          <span class="switch-copy">
            <strong>Compter l'aller-retour</strong>
            <small>Le carburant brûlé pour revenir est ajouté au coût du plein.</small>
          </span>
          <input v-model="settings.roundTrip" type="checkbox" class="switch" />
        </label>

        <details class="advanced">
          <summary>Réglage avancé du trajet</summary>
          <div class="advanced-body">
            <div class="advanced-head">
              <label for="road-factor">Facteur route</label>
              <strong>{{ settings.roadFactor.toFixed(2) }}</strong>
            </div>
            <input
              id="road-factor"
              v-model.number="settings.roadFactor"
              type="range"
              min="1"
              max="2"
              step="0.05"
              @change="normalize"
            />
            <p>
              La distance routière est estimée à partir de la distance à vol d'oiseau. Un facteur
              de 1,25 ajoute 25 % pour tenir compte des routes réelles.
            </p>
          </div>
        </details>

        <div class="formula">
          <AppIcon name="info" :size="18" />
          <p>
            Coût réel = <strong>(réservoir + carburant du trajet) × prix au litre</strong>. Les
            stations sont classées par ce coût total, pas seulement par le prix affiché.
          </p>
        </div>
      </div>

      <footer class="dialog-foot">
        <button type="button" class="btn btn-ghost" @click="reset">Réinitialiser</button>
        <button type="button" class="btn btn-primary" @click="close">Terminé</button>
      </footer>
    </div>
  </dialog>
</template>

<style scoped>
.dialog {
  max-width: min(580px, calc(100vw - 1.5rem));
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

.dialog-body {
  max-height: min(62vh, 560px);
  overflow-y: auto;
  padding: 1.1rem 1.2rem 0.4rem;
}

.dialog-intro {
  margin: 0 0 1rem;
  color: var(--muted);
  font-size: 0.84rem;
  line-height: 1.5;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.8rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.field-name {
  color: var(--muted);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.field select,
.field input {
  width: 100%;
  border: 1px solid var(--line-strong);
  border-radius: 10px;
  background: var(--surface);
  color: var(--ink);
  font: inherit;
  font-size: 0.88rem;
  padding: 0.55rem 0.65rem;
}

.field select:focus,
.field input:focus {
  outline: none;
  border-color: var(--brand);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--brand) 14%, transparent);
}

.input-wrap {
  position: relative;
  display: flex;
  align-items: center;
}

.input-wrap input {
  padding-right: 4.4rem;
}

.input-unit {
  position: absolute;
  right: 0.7rem;
  color: var(--muted);
  font-size: 0.74rem;
  pointer-events: none;
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-top: 1rem;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
  padding: 0.75rem 0.85rem;
  cursor: pointer;
}

.switch-copy {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}

.switch-copy strong {
  font-size: 0.86rem;
}

.switch-copy small {
  color: var(--muted);
  font-size: 0.74rem;
  line-height: 1.4;
}

.switch {
  position: relative;
  width: 44px;
  height: 25px;
  flex: none;
  appearance: none;
  border-radius: 999px;
  background: var(--line-strong);
  cursor: pointer;
  transition: background 150ms ease;
}

.switch::after {
  position: absolute;
  top: 3px;
  left: 3px;
  width: 19px;
  height: 19px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
  content: '';
  transition: transform 150ms ease;
}

.switch:checked {
  background: var(--brand);
}

.switch:checked::after {
  transform: translateX(19px);
}

.advanced {
  margin-top: 1rem;
  border: 1px dashed var(--line-strong);
  border-radius: 12px;
  padding: 0.7rem 0.85rem;
}

.advanced summary {
  color: var(--ink-soft);
  cursor: pointer;
  font-size: 0.82rem;
  font-weight: 600;
}

.advanced-body {
  padding-top: 0.7rem;
}

.advanced-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  font-size: 0.82rem;
}

.advanced-head strong {
  color: var(--brand-strong);
  font-variant-numeric: tabular-nums;
}

.advanced-body input[type='range'] {
  width: 100%;
  margin: 0.5rem 0 0.3rem;
}

.advanced-body p {
  margin: 0;
  color: var(--muted);
  font-size: 0.74rem;
  line-height: 1.45;
}

.formula {
  display: flex;
  gap: 0.55rem;
  margin-top: 1rem;
  border-radius: 12px;
  background: var(--brand-soft);
  color: var(--brand-strong);
  padding: 0.7rem 0.8rem;
}

.formula svg {
  flex: none;
  margin-top: 0.1rem;
}

.formula p {
  margin: 0;
  font-size: 0.78rem;
  line-height: 1.5;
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

@media (max-width: 540px) {
  .form-grid {
    grid-template-columns: 1fr;
  }

  .dialog-body {
    max-height: 58vh;
  }
}
</style>
