import { ref } from 'vue'
import { ApiError, searchStations } from '../lib/api'
import type { FuelCode, Station } from '../types'

interface LoadParams {
  lat: number
  lon: number
  radiusKm: number
  fuel: FuelCode
}

export function useStations() {
  const stations = ref<Station[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const generatedAt = ref<string | null>(null)

  let controller: AbortController | null = null
  let requestID = 0

  async function load(params: LoadParams): Promise<void> {
    const currentID = ++requestID
    controller?.abort()
    controller = new AbortController()

    loading.value = true
    error.value = null

    try {
      const response = await searchStations(params, controller.signal)
      if (currentID !== requestID) return
      stations.value = response.stations
      generatedAt.value = response.generated_at
    } catch (err) {
      if (currentID !== requestID) return
      if (err instanceof DOMException && err.name === 'AbortError') return

      stations.value = []
      error.value =
        err instanceof ApiError
          ? err.message
          : 'Impossible de joindre le serveur. Vérifiez votre connexion puis réessayez.'
    } finally {
      if (currentID === requestID) {
        loading.value = false
      }
    }
  }

  function clear(): void {
    requestID++
    controller?.abort()
    controller = null
    stations.value = []
    error.value = null
    generatedAt.value = null
    loading.value = false
  }

  return { stations, loading, error, generatedAt, load, clear }
}
