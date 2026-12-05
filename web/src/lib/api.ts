import type { FuelCode, Meta, SearchResponse, StationDetail } from '../types'

const API_BASE = (import.meta.env.VITE_API_BASE ?? '').replace(/\/$/, '')

export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

async function apiGet<T>(path: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    headers: { Accept: 'application/json' },
    signal,
  })

  if (!response.ok) {
    let code = 'http_error'
    let message = `Le serveur a répondu avec l'erreur ${response.status}.`
    try {
      const body = (await response.json()) as {
        error?: { code?: string; message?: string }
      }
      if (body.error?.code) code = body.error.code
      if (body.error?.message) message = body.error.message
    } catch {
      // Keep the generic message when the body is not JSON.
    }
    throw new ApiError(response.status, code, message)
  }

  return (await response.json()) as T
}

export interface SearchParams {
  lat: number
  lon: number
  radiusKm: number
  fuel: FuelCode
  limit?: number
}

export function searchStations(params: SearchParams, signal?: AbortSignal): Promise<SearchResponse> {
  const query = new URLSearchParams({
    lat: params.lat.toFixed(6),
    lon: params.lon.toFixed(6),
    radius: String(params.radiusKm),
    fuel: params.fuel,
    limit: String(params.limit ?? 500),
  })
  return apiGet<SearchResponse>(`/api/v1/stations?${query.toString()}`, signal)
}

export function getMeta(signal?: AbortSignal): Promise<Meta> {
  return apiGet<Meta>('/api/v1/meta', signal)
}

export function getStation(id: number, signal?: AbortSignal): Promise<StationDetail> {
  return apiGet<StationDetail>(`/api/v1/stations/${id}`, signal)
}
