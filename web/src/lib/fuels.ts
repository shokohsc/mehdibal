import { FUEL_CODES, type FuelCode, type FuelInfo } from '../types'

export const FUELS: FuelInfo[] = [
  { code: 'gazole', label: 'Gazole', short: 'Gazole', color: '#1f7a4d' },
  { code: 'sp95', label: 'SP95', short: 'SP95', color: '#2f6fbf' },
  { code: 'sp98', label: 'SP98', short: 'SP98', color: '#6b4fbf' },
  { code: 'e10', label: 'SP95-E10', short: 'E10', color: '#0f8f8a' },
  { code: 'e85', label: 'E85', short: 'E85', color: '#b4770b' },
  { code: 'gplc', label: 'GPLc', short: 'GPLc', color: '#c05621' },
]

export const FUEL_BY_CODE: Record<FuelCode, FuelInfo> = Object.fromEntries(
  FUELS.map((fuel) => [fuel.code, fuel]),
) as Record<FuelCode, FuelInfo>

export function fuelInfo(code: FuelCode): FuelInfo {
  return FUEL_BY_CODE[code] ?? FUEL_BY_CODE.gazole
}

export function isFuelCode(value: unknown): value is FuelCode {
  return typeof value === 'string' && (FUEL_CODES as readonly string[]).includes(value)
}
