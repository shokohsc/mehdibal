import type { Settings, Station } from '../types'

export interface RankedStation extends Station {
  roadDistanceKm: number
  detourFuelLiters: number
  detourCost: number
  totalCost: number
  effectivePrice: number
  savingsVsAverage: number
  savingsVsMostExpensive: number
  rank: number
  isBest: boolean
}

export interface Ranking {
  ranked: RankedStation[]
  best: RankedStation | null
  averageTotal: number
  mostExpensiveTotal: number
}

export function rankStations(stations: Station[], settings: Settings): Ranking {
  const tankLiters = Math.max(1, settings.tankLiters)
  const consumption = Math.max(0, settings.consumptionLPer100km)
  const roadFactor = Math.max(1, settings.roadFactor)
  const trips = settings.roundTrip ? 2 : 1

  const computed = stations
    .filter((station) => Number.isFinite(station.price?.price) && station.price.price > 0)
    .map((station) => {
      const roadDistanceKm = Math.max(0, station.distance_km) * roadFactor
      const detourFuelLiters = (roadDistanceKm * trips * consumption) / 100
      const totalCost = (tankLiters + detourFuelLiters) * station.price.price
      const detourCost = detourFuelLiters * station.price.price

      return {
        ...station,
        roadDistanceKm,
        detourFuelLiters,
        detourCost,
        totalCost,
        effectivePrice: totalCost / tankLiters,
        savingsVsAverage: 0,
        savingsVsMostExpensive: 0,
        rank: 0,
        isBest: false,
      }
    })
    .sort((a, b) => a.totalCost - b.totalCost || a.distance_km - b.distance_km || a.id - b.id)

  if (computed.length === 0) {
    return { ranked: [], best: null, averageTotal: 0, mostExpensiveTotal: 0 }
  }

  const averageTotal = computed.reduce((sum, station) => sum + station.totalCost, 0) / computed.length
  const mostExpensiveTotal = computed[computed.length - 1]?.totalCost ?? 0

  const ranked = computed.map((station, index) => ({
    ...station,
    rank: index + 1,
    isBest: index === 0,
    savingsVsAverage: averageTotal - station.totalCost,
    savingsVsMostExpensive: mostExpensiveTotal - station.totalCost,
  }))

  return { ranked, best: ranked[0] ?? null, averageTotal, mostExpensiveTotal }
}
