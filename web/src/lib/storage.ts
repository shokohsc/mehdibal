import { isFuelCode } from './fuels'
import type { FillUp, Settings } from '../types'

const SETTINGS_KEY = 'pleinmalin:settings:v1'
const HISTORY_KEY = 'pleinmalin:fillups:v1'
const MAX_HISTORY = 200

export const DEFAULT_SETTINGS: Settings = {
  fuel: 'gazole',
  radiusKm: 15,
  tankLiters: 50,
  consumptionLPer100km: 6,
  roundTrip: true,
  roadFactor: 1.25,
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

function numericSetting(value: unknown, fallback: number, min: number, max: number): number {
  return typeof value === 'number' && Number.isFinite(value) ? clamp(value, min, max) : fallback
}

function readJSON(key: string): unknown {
  try {
    const raw = window.localStorage.getItem(key)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

function writeJSON(key: string, value: unknown): void {
  try {
    window.localStorage.setItem(key, JSON.stringify(value))
  } catch {
    // Storage can be unavailable (private mode, quota). Settings still work in memory.
  }
}

export function sanitizeSettings(input: unknown): Settings {
  const value = typeof input === 'object' && input !== null ? (input as Record<string, unknown>) : {}

  return {
    fuel: isFuelCode(value.fuel) ? value.fuel : DEFAULT_SETTINGS.fuel,
    radiusKm: Math.round(numericSetting(value.radiusKm, DEFAULT_SETTINGS.radiusKm, 1, 50)),
    tankLiters:
      Math.round(numericSetting(value.tankLiters, DEFAULT_SETTINGS.tankLiters, 5, 200) * 10) / 10,
    consumptionLPer100km:
      Math.round(
        numericSetting(value.consumptionLPer100km, DEFAULT_SETTINGS.consumptionLPer100km, 0.5, 30) *
          10,
      ) / 10,
    roundTrip: typeof value.roundTrip === 'boolean' ? value.roundTrip : DEFAULT_SETTINGS.roundTrip,
    roadFactor:
      Math.round(numericSetting(value.roadFactor, DEFAULT_SETTINGS.roadFactor, 1, 2) * 100) / 100,
  }
}

export function loadSettings(): Settings {
  return sanitizeSettings(readJSON(SETTINGS_KEY))
}

export function saveSettings(settings: Settings): void {
  writeJSON(SETTINGS_KEY, settings)
}

function isFiniteNumber(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

function sanitizeFillUp(input: unknown): FillUp | null {
  if (typeof input !== 'object' || input === null) return null
  const value = input as Record<string, unknown>

  if (
    typeof value.id !== 'string' ||
    typeof value.createdAt !== 'string' ||
    typeof value.stationId !== 'number' ||
    typeof value.stationName !== 'string' ||
    !isFuelCode(value.fuel) ||
    !isFiniteNumber(value.liters) ||
    !isFiniteNumber(value.pricePerLiter) ||
    !isFiniteNumber(value.totalCost)
  ) {
    return null
  }

  return {
    id: value.id,
    createdAt: value.createdAt,
    stationId: value.stationId,
    stationName: value.stationName,
    city: typeof value.city === 'string' ? value.city : '',
    fuel: value.fuel,
    liters: value.liters,
    pricePerLiter: value.pricePerLiter,
    totalCost: value.totalCost,
    savings: isFiniteNumber(value.savings) ? value.savings : 0,
  }
}

export function loadHistory(): FillUp[] {
  const raw = readJSON(HISTORY_KEY)
  if (!Array.isArray(raw)) return []
  return raw
    .map(sanitizeFillUp)
    .filter((entry): entry is FillUp => entry !== null)
    .slice(0, MAX_HISTORY)
}

export function saveHistory(entries: FillUp[]): void {
  writeJSON(HISTORY_KEY, entries.slice(0, MAX_HISTORY))
}

export function newFillUpId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
}
