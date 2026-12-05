<script setup lang="ts">
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  formatEuroPrecise,
  formatKm,
  formatPricePerLiter,
} from '../lib/format'
import type { RankedStation } from '../lib/ranking'
import type { UserLocation } from '../types'

const props = defineProps<{
  location: UserLocation
  stations: RankedStation[]
  radiusKm: number
  bestId: number | null
}>()

const container = ref<HTMLDivElement | null>(null)
let map: L.Map | null = null
let markerLayer: L.LayerGroup | null = null
let radiusCircle: L.Circle | null = null
let userMarker: L.CircleMarker | null = null
let resizeObserver: ResizeObserver | null = null

const crownSVG =
  '<svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor" aria-hidden="true"><path d="M3 8.2 7.5 12 12 4.5 16.5 12 21 8.2 18.8 19H5.2L3 8.2Z"/></svg>'

function escapeHTML(value: string): string {
  const entities: Record<string, string> = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
  }
  return value.replace(/[&<>"']/g, (character) => entities[character] ?? character)
}

function popupHTML(station: RankedStation): string {
  const isBest = station.id === props.bestId
  const address = [station.address, station.postal_code].filter(Boolean).join(' · ')
  const mapsURL = `https://www.google.com/maps/dir/?api=1&destination=${station.latitude},${station.longitude}&travelmode=driving`

  return `
    <div class="map-popup">
      <span class="map-popup-eyebrow">${isBest ? 'Meilleur choix' : `Station n°${station.rank}`}</span>
      <strong>${escapeHTML(station.city || station.address)}</strong>
      <span class="map-popup-address">${escapeHTML(address)}</span>
      <div class="map-popup-row">
        <span>${formatPricePerLiter(station.price.price)}</span>
        <span>≈ ${formatEuroPrecise(station.totalCost)}</span>
      </div>
      <div class="map-popup-row subtle">
        <span>${formatKm(station.roadDistanceKm)}</span>
        <span>${station.automated_24_7 ? 'Automate 24/7' : 'Horaires variables'}</span>
      </div>
      <a class="map-popup-link" href="${mapsURL}" target="_blank" rel="noopener noreferrer">Itinéraire</a>
    </div>
  `
}

function updateUser(): void {
  if (!map) return
  if (userMarker) userMarker.remove()

  userMarker = L.circleMarker([props.location.lat, props.location.lon], {
    radius: 7,
    color: '#ffffff',
    weight: 3,
    fillColor: '#0e7a4d',
    fillOpacity: 1,
  }).addTo(map)

  userMarker.bindTooltip('Vous êtes ici', { direction: 'top', offset: [0, -6] })
}

function updateRadius(): void {
  if (!map) return
  if (radiusCircle) radiusCircle.remove()

  radiusCircle = L.circle([props.location.lat, props.location.lon], {
    radius: props.radiusKm * 1000,
    color: '#0e7a4d',
    weight: 1.5,
    opacity: 0.5,
    fillColor: '#0e7a4d',
    fillOpacity: 0.06,
    interactive: false,
  }).addTo(map)
}

function fitToSearch(): void {
  if (!map || !radiusCircle) return
  map.fitBounds(radiusCircle.getBounds(), { padding: [20, 20], maxZoom: 14 })
}

function updateMarkers(): void {
  if (!map || !markerLayer) return
  markerLayer.clearLayers()

  for (const station of props.stations) {
    const isBest = station.id === props.bestId
    const icon = L.divIcon({
      className: 'station-div-icon',
      html: `<span class="map-pin${isBest ? ' best' : ''}"><span class="map-pin-inner">${isBest ? crownSVG : station.rank}</span></span>`,
      iconSize: [30, 30],
      iconAnchor: [15, 15],
      popupAnchor: [0, -16],
    })

    const marker = L.marker([station.latitude, station.longitude], {
      icon,
      title: `${station.city || station.address} — ${formatPricePerLiter(station.price.price)}`,
      zIndexOffset: isBest ? 1000 : 0,
    })

    marker.bindPopup(popupHTML(station), { maxWidth: 280, closeButton: true, autoPanPadding: [24, 24] })
    markerLayer.addLayer(marker)
  }
}

onMounted(() => {
  if (!container.value) return

  map = L.map(container.value, {
    zoomControl: true,
    scrollWheelZoom: true,
    attributionControl: true,
  }).setView([props.location.lat, props.location.lon], 12)

  L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19,
    attribution:
      '&copy; <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a>',
  }).addTo(map)

  markerLayer = L.layerGroup().addTo(map)

  updateUser()
  updateRadius()
  updateMarkers()
  fitToSearch()

  resizeObserver = new ResizeObserver(() => {
    map?.invalidateSize()
  })
  resizeObserver.observe(container.value)
})

watch(
  () => [props.location.lat, props.location.lon, props.radiusKm] as const,
  () => {
    updateUser()
    updateRadius()
    updateMarkers()
    fitToSearch()
  },
)

watch(
  () => props.stations,
  () => {
    updateMarkers()
  },
  { deep: false },
)

watch(
  () => props.bestId,
  () => {
    updateMarkers()
  },
)

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
  map?.remove()
  map = null
  markerLayer = null
  radiusCircle = null
  userMarker = null
})
</script>

<template>
  <div class="map-shell">
    <div
      ref="container"
      class="map-canvas"
      role="region"
      aria-label="Carte des stations de carburant autour de votre position"
    ></div>
    <div class="map-legend">
      <span class="legend-item">
        <span class="legend-dot best"></span>
        Meilleur choix
      </span>
      <span class="legend-item">
        <span class="legend-dot"></span>
        Autres stations
      </span>
      <span class="legend-item">
        <span class="legend-ring"></span>
        {{ radiusKm }} km
      </span>
    </div>
  </div>
</template>

<style scoped>
.map-shell {
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.map-canvas {
  height: clamp(340px, 62vh, 680px);
  width: 100%;
  background: #e9ece3;
}

.map-legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.9rem;
  border-top: 1px solid var(--line);
  padding: 0.55rem 0.8rem;
  color: var(--muted);
  font-size: 0.7rem;
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
}

.legend-dot {
  width: 9px;
  height: 9px;
  border: 2px solid #fff;
  border-radius: 50%;
  background: var(--brand);
  box-shadow: 0 0 0 1px var(--brand);
}

.legend-dot.best {
  background: var(--gold);
  box-shadow: 0 0 0 1px var(--gold);
}

.legend-ring {
  width: 10px;
  height: 10px;
  border: 1.5px solid var(--brand);
  border-radius: 50%;
  background: color-mix(in srgb, var(--brand) 12%, transparent);
}

@media (max-width: 980px) {
  .map-canvas {
    height: 340px;
  }
}
</style>
