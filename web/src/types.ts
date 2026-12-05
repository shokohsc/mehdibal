export const FUEL_CODES = ['gazole', 'sp95', 'sp98', 'e10', 'e85', 'gplc'] as const

export type FuelCode = (typeof FUEL_CODES)[number]

export interface FuelInfo {
  code: FuelCode
  label: string
  short: string
  color: string
}

export interface Price {
  fuel: FuelCode
  price: number
  updated_at?: string | null
}

export interface Station {
  id: number
  address: string
  city: string
  postal_code: string
  department: string
  region: string
  road_type: string
  latitude: number
  longitude: number
  automated_24_7: boolean
  services: string[]
  opening_hours?: unknown
  distance_km: number
  price: Price
}

export interface StationDetail extends Omit<Station, 'price' | 'distance_km'> {
  prices: Price[]
}

export interface SearchResponse {
  center: { lat: number; lon: number }
  radius_km: number
  fuel: FuelCode
  count: number
  stations: Station[]
  generated_at: string
}

export interface SyncRun {
  id: number
  started_at: string
  finished_at?: string
  status: string
  station_count: number
  error?: string
}

export interface Meta {
  station_count: number
  price_updated_at?: string | null
  last_sync?: SyncRun | null
  generated_at: string
  source: {
    name: string
    url: string
    license: string
  }
}

export interface UserLocation {
  lat: number
  lon: number
  label: string
  source: 'gps' | 'address'
  accuracyM?: number
}

export interface Settings {
  fuel: FuelCode
  radiusKm: number
  tankLiters: number
  consumptionLPer100km: number
  roundTrip: boolean
  roadFactor: number
}

export interface FillUp {
  id: string
  createdAt: string
  stationId: number
  stationName: string
  city: string
  fuel: FuelCode
  liters: number
  pricePerLiter: number
  totalCost: number
  savings: number
}
