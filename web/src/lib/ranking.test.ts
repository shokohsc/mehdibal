import { describe, expect, it } from 'vitest'
import { rankStations } from './ranking'
import type { Settings, Station } from '../types'

const settings: Settings = {
  fuel: 'gazole',
  radiusKm: 15,
  tankLiters: 50,
  consumptionLPer100km: 6,
  roundTrip: true,
  roadFactor: 1.25,
}

function station(id: number, price: number, distanceKm: number): Station {
  return {
    id,
    address: `${id} rue du Test`,
    city: 'Testville',
    postal_code: '00000',
    department: 'Test',
    region: 'Test',
    road_type: 'R',
    latitude: 48,
    longitude: 2,
    automated_24_7: false,
    services: [],
    distance_km: distanceKm,
    price: { fuel: 'gazole', price },
  }
}

describe('rankStations', () => {
  it('multiplies tank size by the pump price for a single station', () => {
    const result = rankStations([station(1, 1.8, 0)], settings)
    expect(result.best?.totalCost).toBeCloseTo(90)
    expect(result.best?.effectivePrice).toBeCloseTo(1.8)
    expect(result.best?.isBest).toBe(true)
  })

  it('makes a close station beat a cheaper far station when the detour costs too much', () => {
    const nearby = station(1, 2.0, 0.2)
    const far = station(2, 1.9, 40)
    const result = rankStations([nearby, far], settings)
    expect(result.best?.id).toBe(1)
  })

  it('lets a cheaper station win when the detour is small enough', () => {
    const nearby = station(1, 2.0, 0.2)
    const far = station(2, 1.5, 20)
    const result = rankStations([nearby, far], settings)
    expect(result.best?.id).toBe(2)
  })

  it('counts the return trip only when roundTrip is enabled', () => {
    const far = station(1, 1.9, 20)
    const oneWay = rankStations([far], { ...settings, roundTrip: false })
    const returnTrip = rankStations([far], settings)
    expect(oneWay.best!.totalCost).toBeLessThan(returnTrip.best!.totalCost)
  })

  it('ranks stations by total cost and computes savings', () => {
    const result = rankStations(
      [station(1, 2.0, 0.2), station(2, 1.8, 2), station(3, 1.7, 25)],
      settings,
    )
    expect(result.ranked.map((s) => s.rank)).toEqual([1, 2, 3])
    expect(result.best?.rank).toBe(1)
    expect(result.best!.savingsVsAverage).toBeGreaterThanOrEqual(0)
    expect(result.best!.savingsVsMostExpensive).toBeGreaterThanOrEqual(0)
  })

  it('ignores stations without a usable price', () => {
    const result = rankStations([station(1, 0, 1), station(2, 1.9, 1)], settings)
    expect(result.ranked).toHaveLength(1)
    expect(result.ranked[0]?.id).toBe(2)
  })
})
