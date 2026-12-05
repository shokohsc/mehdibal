const euroFormatter = new Intl.NumberFormat('fr-FR', {
  style: 'currency',
  currency: 'EUR',
  maximumFractionDigits: 2,
})

const euroPreciseFormatter = new Intl.NumberFormat('fr-FR', {
  style: 'currency',
  currency: 'EUR',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

const literPriceFormatter = new Intl.NumberFormat('fr-FR', {
  minimumFractionDigits: 3,
  maximumFractionDigits: 3,
})

const numberFormatter = new Intl.NumberFormat('fr-FR', {
  maximumFractionDigits: 1,
})

const dateFormatter = new Intl.DateTimeFormat('fr-FR', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
})

const dateTimeFormatter = new Intl.DateTimeFormat('fr-FR', {
  day: 'numeric',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
})

export function formatEuro(value: number): string {
  return euroFormatter.format(Number.isFinite(value) ? value : 0)
}

export function formatEuroPrecise(value: number): string {
  return euroPreciseFormatter.format(Number.isFinite(value) ? value : 0)
}

export function formatSignedEuro(value: number): string {
  const safe = Number.isFinite(value) ? value : 0
  return `${safe >= 0 ? '+' : '−'}${euroPreciseFormatter.format(Math.abs(safe))}`
}

export function formatPriceValue(value: number): string {
  return literPriceFormatter.format(Number.isFinite(value) ? value : 0)
}

export function formatPricePerLiter(value: number): string {
  return `${formatPriceValue(value)} €/L`
}

export function formatKm(value: number): string {
  const safe = Number.isFinite(value) ? value : 0
  if (safe < 1) return `${Math.round(safe * 1000)} m`
  return `${numberFormatter.format(safe)} km`
}

export function formatLiters(value: number): string {
  const safe = Number.isFinite(value) ? value : 0
  return `${numberFormatter.format(safe)} L`
}

export function formatDate(value: string | null | undefined): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return dateFormatter.format(date)
}

export function formatDateTime(value: string | null | undefined): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return dateTimeFormatter.format(date)
}
