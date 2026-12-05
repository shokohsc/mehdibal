import { describe, expect, it } from 'vitest'
import { DEFAULT_SETTINGS, sanitizeSettings } from './storage'

describe('sanitizeSettings', () => {
  it('uses the defaults when nothing is stored', () => {
    expect(sanitizeSettings(null)).toEqual(DEFAULT_SETTINGS)
    expect(sanitizeSettings({})).toEqual(DEFAULT_SETTINGS)
  })

  it('falls back to the defaults for invalid values', () => {
    expect(
      sanitizeSettings({
        fuel: 'diesel',
        radiusKm: 'large',
        tankLiters: Number.NaN,
        consumptionLPer100km: Number.POSITIVE_INFINITY,
        roundTrip: 'yes',
        roadFactor: null,
      }),
    ).toEqual(DEFAULT_SETTINGS)
  })

  it('clamps out-of-range values', () => {
    expect(
      sanitizeSettings({
        radiusKm: 99,
        tankLiters: 2,
        consumptionLPer100km: 99,
        roadFactor: 3,
      }),
    ).toMatchObject({
      radiusKm: 50,
      tankLiters: 5,
      consumptionLPer100km: 30,
      roadFactor: 2,
    })
  })

  it('keeps valid values and rounds them', () => {
    expect(
      sanitizeSettings({
        fuel: 'e85',
        radiusKm: 12.4,
        tankLiters: 48.26,
        consumptionLPer100km: 6.44,
        roundTrip: false,
        roadFactor: 1.32,
      }),
    ).toEqual({
      fuel: 'e85',
      radiusKm: 12,
      tankLiters: 48.3,
      consumptionLPer100km: 6.4,
      roundTrip: false,
      roadFactor: 1.32,
    })
  })
})
