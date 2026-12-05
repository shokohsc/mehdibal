export interface AddressResult {
  label: string
  lat: number
  lon: number
  city: string
  postcode: string
}

interface BanFeature {
  properties?: {
    label?: string
    city?: string
    postcode?: string
  }
  geometry?: {
    coordinates?: [number, number]
  }
}

interface BanResponse {
  features?: BanFeature[]
}

export async function searchAddress(query: string, signal?: AbortSignal): Promise<AddressResult[]> {
  const url = new URL('https://api-adresse.data.gouv.fr/search/')
  url.searchParams.set('q', query)
  url.searchParams.set('limit', '6')

  const response = await fetch(url, signal ? { signal } : undefined)
  if (!response.ok) {
    throw new Error("La recherche d'adresse est momentanément indisponible.")
  }

  const body = (await response.json()) as BanResponse
  const features = Array.isArray(body.features) ? body.features : []

  return features.flatMap((feature) => {
    const label = feature.properties?.label
    const coordinates = feature.geometry?.coordinates
    if (!label || !coordinates || coordinates.length < 2) return []

    const [lon, lat] = coordinates
    if (!Number.isFinite(lat) || !Number.isFinite(lon)) return []

    return [
      {
        label,
        lat,
        lon,
        city: feature.properties?.city ?? '',
        postcode: feature.properties?.postcode ?? '',
      },
    ]
  })
}
