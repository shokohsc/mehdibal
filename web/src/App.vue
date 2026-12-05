<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AppHeader from './components/AppHeader.vue'
import AppIcon from './components/AppIcon.vue'
import BestPick from './components/BestPick.vue'
import EmptyState from './components/EmptyState.vue'
import HistoryDialog from './components/HistoryDialog.vue'
import LoadingState from './components/LoadingState.vue'
import SearchPanel from './components/SearchPanel.vue'
import SettingsDialog from './components/SettingsDialog.vue'
import StationList from './components/StationList.vue'
import StationMap from './components/StationMap.vue'
import { useGeolocation } from './composables/useGeolocation'
import { useHistory } from './composables/useHistory'
import { useMeta } from './composables/useMeta'
import { useSettings } from './composables/useSettings'
import { useStations } from './composables/useStations'
import { formatDateTime, formatEuroPrecise } from './lib/format'
import { fuelInfo } from './lib/fuels'
import type { AddressResult } from './lib/geocode'
import { rankStations, type RankedStation } from './lib/ranking'
import type { FuelCode, UserLocation } from './types'

const { settings } = useSettings()
const { totalSavings, addFillUp } = useHistory()
const { meta, load: loadMeta } = useMeta()
const { stations, loading, error, generatedAt, load, clear } = useStations()
const { locating, error: geoError, locate } = useGeolocation()

const location = ref<UserLocation | null>(null)
const settingsOpen = ref(false)
const historyOpen = ref(false)
const toast = ref<string | null>(null)

let toastTimer: number | undefined
let searchTimer: number | undefined

const ranking = computed(() => rankStations(stations.value, settings))
const otherStations = computed(() => ranking.value.ranked.slice(1))
const mapStations = computed(() => ranking.value.ranked.slice(0, 50))
const showSkeleton = computed(() => loading.value && stations.value.length === 0)
const fuelLabel = computed(() => fuelInfo(settings.fuel).label)
const lastScanLabel = computed(() => formatDateTime(generatedAt.value))
const sourceURL = computed(
  () => meta.value?.source.url ?? 'https://www.prix-carburants.gouv.fr/rubrique/opendata/',
)
const sourceLicense = computed(() => meta.value?.source.license ?? 'Licence Ouverte 2.0')

function scheduleSearch(delay = 220): void {
  if (!location.value) return

  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => {
    const current = location.value
    if (!current) return
    void load({
      lat: current.lat,
      lon: current.lon,
      radiusKm: settings.radiusKm,
      fuel: settings.fuel,
    })
  }, delay)
}

watch([location, () => settings.fuel, () => settings.radiusKm], () => {
  scheduleSearch()
})

async function handleLocate(): Promise<void> {
  const result = await locate()
  if (result) {
    location.value = result
  }
}

function handleAddress(result: AddressResult): void {
  location.value = {
    lat: result.lat,
    lon: result.lon,
    label: result.label,
    source: 'address',
  }
}

function handleFuelUpdate(value: FuelCode): void {
  settings.fuel = value
}

function handleRadiusUpdate(value: number): void {
  settings.radiusKm = value
}

function recordFill(station: RankedStation): void {
  const name = station.city ? `${station.city} — ${station.address}` : station.address
  const savings = Math.max(0, station.savingsVsAverage)

  addFillUp({
    stationId: station.id,
    stationName: name,
    city: station.city,
    fuel: settings.fuel,
    liters: Math.round(settings.tankLiters * 10) / 10,
    pricePerLiter: station.price.price,
    totalCost: Math.round(station.totalCost * 100) / 100,
    savings: Math.round(savings * 100) / 100,
  })

  showToast(
    savings >= 0.5
      ? `Plein enregistré · ${formatEuroPrecise(savings)} d'économie estimée`
      : 'Plein enregistré dans ce navigateur',
  )
}

function recordBest(): void {
  if (ranking.value.best) recordFill(ranking.value.best)
}

function showToast(message: string): void {
  toast.value = message
  window.clearTimeout(toastTimer)
  toastTimer = window.setTimeout(() => {
    toast.value = null
  }, 4200)
}

function tryAutoLocate(): void {
  if (!('permissions' in navigator)) return

  navigator.permissions
    .query({ name: 'geolocation' as PermissionName })
    .then((permission) => {
      if (permission.state === 'granted') void handleLocate()
    })
    .catch(() => {
      // Ignore: the user can still use the button or type an address.
    })
}

onMounted(() => {
  void loadMeta()
  tryAutoLocate()
})

onBeforeUnmount(() => {
  window.clearTimeout(searchTimer)
  window.clearTimeout(toastTimer)
  clear()
})
</script>

<template>
  <div class="app-shell">
    <AppHeader
      :total-savings="totalSavings"
      :meta="meta"
      @open-settings="settingsOpen = true"
      @open-history="historyOpen = true"
    />

    <main class="container app-main">
      <section class="hero" :class="{ compact: location }">
        <div class="hero-copy">
          <p class="eyebrow">Le plein malin, en France</p>
          <h1>Le plein le moins cher qui <em>vaut le détour.</em></h1>
          <p class="hero-lede">
            PleinMalin scanne les stations autour de vous, compte le carburant brûlé pour y aller
            et désigne le plein vraiment le plus rentable. Pas une carte de pins : une réponse.
          </p>
          <ul class="hero-points">
            <li><AppIcon name="check" :size="15" /> Prix officiels DGCCRF</li>
            <li><AppIcon name="check" :size="15" /> Détour compté</li>
            <li><AppIcon name="check" :size="15" /> Sans compte</li>
          </ul>
        </div>

        <div v-if="!location" class="hero-steps" aria-label="Comment ça marche">
          <div class="hero-step">
            <span class="step-number">1</span>
            <div>
              <strong>Localisez-vous</strong>
              <p>GPS ou adresse, partout en France.</p>
            </div>
          </div>
          <div class="hero-step">
            <span class="step-number">2</span>
            <div>
              <strong>Réglez le véhicule</strong>
              <p>Réservoir et consommation, stockés ici.</p>
            </div>
          </div>
          <div class="hero-step">
            <span class="step-number">3</span>
            <div>
              <strong>Suivez la couronne</strong>
              <p>Le meilleur plein, détour inclus.</p>
            </div>
          </div>
        </div>
      </section>

      <SearchPanel
        :location="location"
        :settings="settings"
        :locating="locating"
        :geo-error="geoError"
        @locate="handleLocate"
        @address="handleAddress"
        @update:fuel="handleFuelUpdate"
        @update:radius="handleRadiusUpdate"
        @open-settings="settingsOpen = true"
      />

      <p v-if="error" class="alert alert-error" role="alert">{{ error }}</p>

      <div v-if="location" class="workspace">
        <section class="results" aria-live="polite">
          <LoadingState v-if="showSkeleton" />

          <template v-else>
            <div class="results-head">
              <div>
                <p class="eyebrow">Résultat du scan</p>
                <h2>
                  {{ ranking.ranked.length }} station{{ ranking.ranked.length > 1 ? 's' : '' }}
                  comparée{{ ranking.ranked.length > 1 ? 's' : '' }}
                </h2>
              </div>
              <p v-if="lastScanLabel" class="results-meta">
                Calculé le {{ lastScanLabel }}<br />
                Prix indicatifs, à vérifier à la pompe.
              </p>
            </div>

            <p v-if="loading" class="updating">
              <AppIcon name="refresh" :size="15" class="spin" />
              Mise à jour des prix…
            </p>

            <template v-if="ranking.best">
              <BestPick :station="ranking.best" :settings="settings" @record="recordBest" />
              <StationList
                v-if="otherStations.length"
                :stations="otherStations"
                :settings="settings"
                @record="recordFill"
              />
              <p v-else class="single-note">
                C'est la seule station qui vend ce carburant dans ce rayon. Élargissez la recherche
                pour comparer.
              </p>
            </template>

            <EmptyState
              v-else-if="!loading"
              icon="search"
              title="Aucune station trouvée"
              :message="`Aucune station ne vend du ${fuelLabel} dans un rayon de ${settings.radiusKm} km. Élargissez le rayon ou changez de carburant.`"
              action-label="Élargir à 50 km"
              @action="settings.radiusKm = 50"
            />
          </template>
        </section>

        <aside class="map-column">
          <StationMap
            :location="location"
            :stations="mapStations"
            :radius-km="settings.radiusKm"
            :best-id="ranking.best?.id ?? null"
          />
          <p class="map-note">
            <template v-if="ranking.ranked.length > mapStations.length">
              Carte limitée aux {{ mapStations.length }} meilleures stations.
            </template>
            Le trajet est estimé à partir de la distance à vol d'oiseau et du facteur route.
            Vérifiez l'itinéraire avant de partir.
          </p>
        </aside>
      </div>

      <section v-else class="how" aria-labelledby="how-title">
        <div class="how-head">
          <p class="eyebrow">Pourquoi PleinMalin</p>
          <h2 id="how-title">Un prix affiché n'est pas un coût réel.</h2>
          <p>
            Une station à 2 km peut battre une station moins chère à 15 km. Nous comptons le
            carburant du détour dans chaque plein, puis nous classons.
          </p>
        </div>

        <div class="how-grid">
          <article class="how-card">
            <span class="how-icon"><AppIcon name="locate" :size="22" /></span>
            <h3>Le bon périmètre</h3>
            <p>Un rayon réglable de 1 à 50 km, avec votre position GPS ou n'importe quelle adresse.</p>
          </article>
          <article class="how-card">
            <span class="how-icon"><AppIcon name="tank" :size="22" /></span>
            <h3>Votre véhicule</h3>
            <p>Réservoir et consommation moyenne. Ces réglages restent dans votre navigateur.</p>
          </article>
          <article class="how-card">
            <span class="how-icon"><AppIcon name="crown" :size="22" /></span>
            <h3>Une seule couronne</h3>
            <p>Le coût total le plus bas, pas seulement le prix au litre le plus bas.</p>
          </article>
        </div>
      </section>
    </main>

    <footer class="site-footer">
      <div class="container footer-inner">
        <div class="footer-brand">
          <strong>PleinMalin</strong>
          <p>Le plein qui vaut le détour.</p>
        </div>
        <div class="footer-meta">
          <p>
            Données officielles
            <a :href="sourceURL" target="_blank" rel="noopener noreferrer">DGCCRF — prix des carburants</a>,
            {{ sourceLicense }}<span v-if="meta"> · {{ meta.station_count }} stations</span>.
          </p>
          <p>
            Adresses : <a href="https://adresse.data.gouv.fr" target="_blank" rel="noopener noreferrer">Base Adresse Nationale</a>.
            Prix indicatifs, à vérifier à la pompe.
          </p>
          <p>Vos réglages et vos pleins restent dans ce navigateur. Aucun compte, aucun pistage.</p>
        </div>
      </div>
    </footer>

    <SettingsDialog v-model:open="settingsOpen" />
    <HistoryDialog v-model:open="historyOpen" />

    <Transition name="toast">
      <div v-if="toast" class="toast" role="status">{{ toast }}</div>
    </Transition>
  </div>
</template>

<style scoped>
.app-main {
  padding-top: 2rem;
  padding-bottom: 3rem;
}

.hero {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr);
  gap: 2rem;
  align-items: end;
  margin-bottom: 1.5rem;
}

.hero.compact {
  grid-template-columns: 1fr;
  margin-bottom: 1.1rem;
}

.hero.compact .hero-lede {
  max-width: 720px;
}

.hero-copy h1 {
  max-width: 780px;
  margin: 0.25rem 0 0;
  font-family: var(--font-display);
  font-size: clamp(2.1rem, 5.1vw, 3.7rem);
  font-weight: 700;
  letter-spacing: -0.04em;
  line-height: 0.98;
}

.hero-copy h1 em {
  color: var(--brand);
  font-style: italic;
}

.hero-lede {
  max-width: 610px;
  margin: 0.9rem 0 0;
  color: var(--muted);
  font-size: 0.98rem;
  line-height: 1.6;
}

.hero-points {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem 1rem;
  margin: 1rem 0 0;
  padding: 0;
  color: var(--ink-soft);
  font-size: 0.78rem;
  font-weight: 600;
  list-style: none;
}

.hero-points li {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
}

.hero-points svg {
  color: var(--brand);
}

.hero-steps {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

.hero-step {
  display: flex;
  align-items: flex-start;
  gap: 0.65rem;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--surface);
  padding: 0.7rem 0.8rem;
}

.step-number {
  display: grid;
  width: 26px;
  height: 26px;
  flex: none;
  border-radius: 8px;
  background: var(--brand-soft);
  color: var(--brand-strong);
  font-size: 0.76rem;
  font-weight: 800;
  place-items: center;
}

.hero-step strong {
  font-size: 0.84rem;
}

.hero-step p {
  margin: 0.1rem 0 0;
  color: var(--muted);
  font-size: 0.75rem;
  line-height: 1.4;
}

.workspace {
  display: grid;
  grid-template-columns: minmax(0, 1.45fr) minmax(0, 1fr);
  gap: 1.1rem;
  align-items: start;
  margin-top: 1.1rem;
}

.results {
  min-width: 0;
}

.results-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.7rem;
}

.results-head h2 {
  margin: 0.1rem 0 0;
  font-family: var(--font-display);
  font-size: 1.35rem;
  letter-spacing: -0.02em;
}

.results-meta {
  margin: 0;
  color: var(--muted);
  font-size: 0.72rem;
  line-height: 1.5;
  text-align: right;
}

.updating {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  margin: 0 0 0.6rem;
  color: var(--muted);
  font-size: 0.76rem;
}

.map-column {
  position: sticky;
  top: 84px;
  min-width: 0;
}

.map-note {
  margin: 0.55rem 0.2rem 0;
  color: var(--muted);
  font-size: 0.7rem;
  line-height: 1.45;
}

.single-note {
  margin: 0.9rem 0 0;
  border: 1px dashed var(--line-strong);
  border-radius: var(--radius);
  color: var(--muted);
  font-size: 0.8rem;
  line-height: 1.5;
  padding: 0.8rem 0.9rem;
}

.how {
  margin-top: 2.4rem;
  border-top: 1px solid var(--line);
  padding-top: 2rem;
}

.how-head {
  max-width: 620px;
}

.how-head h2 {
  margin: 0.2rem 0 0;
  font-family: var(--font-display);
  font-size: clamp(1.5rem, 3vw, 2rem);
  letter-spacing: -0.03em;
}

.how-head > p:last-child {
  margin: 0.5rem 0 0;
  color: var(--muted);
  font-size: 0.88rem;
  line-height: 1.6;
}

.how-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.7rem;
  margin-top: 1.2rem;
}

.how-card {
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--surface);
  padding: 1rem;
}

.how-icon {
  display: inline-grid;
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: var(--brand-soft);
  color: var(--brand-strong);
  place-items: center;
}

.how-card h3 {
  margin: 0.7rem 0 0;
  font-family: var(--font-display);
  font-size: 1.02rem;
}

.how-card p {
  margin: 0.3rem 0 0;
  color: var(--muted);
  font-size: 0.8rem;
  line-height: 1.5;
}

.site-footer {
  border-top: 1px solid var(--line);
  background: var(--surface);
}

.footer-inner {
  display: grid;
  grid-template-columns: minmax(0, 0.7fr) minmax(0, 1.3fr);
  gap: 1.5rem;
  padding-top: 1.5rem;
  padding-bottom: 1.8rem;
}

.footer-brand strong {
  font-family: var(--font-display);
  font-size: 1.1rem;
}

.footer-brand p {
  margin: 0.2rem 0 0;
  color: var(--muted);
  font-size: 0.78rem;
}

.footer-meta p {
  margin: 0 0 0.3rem;
  color: var(--muted);
  font-size: 0.74rem;
  line-height: 1.5;
}

.footer-meta a {
  color: var(--brand-strong);
  font-weight: 600;
}

@media (max-width: 980px) {
  .hero {
    grid-template-columns: 1fr;
    gap: 1.1rem;
    align-items: start;
  }

  .hero-steps {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .workspace {
    grid-template-columns: 1fr;
  }

  .map-column {
    position: static;
    order: -1;
  }

  .map-column .map-note {
    display: none;
  }
}

@media (max-width: 720px) {
  .app-main {
    padding-top: 1.3rem;
  }

  .hero-steps {
    grid-template-columns: 1fr;
  }

  .results-head {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.3rem;
  }

  .results-meta {
    text-align: left;
  }

  .how-grid {
    grid-template-columns: 1fr;
  }

  .footer-inner {
    grid-template-columns: 1fr;
    gap: 1rem;
  }
}
</style>
