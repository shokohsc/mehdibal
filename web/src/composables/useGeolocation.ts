import { ref } from 'vue'
import type { UserLocation } from '../types'

function messageForError(error: GeolocationPositionError): string {
  switch (error.code) {
    case error.PERMISSION_DENIED:
      return "La localisation a été refusée. Vous pouvez saisir une adresse à la place."
    case error.POSITION_UNAVAILABLE:
      return "Votre position n'est pas disponible pour le moment. Essayez une adresse."
    case error.TIMEOUT:
      return 'La localisation a pris trop de temps. Réessayez ou saisissez une adresse.'
    default:
      return 'Impossible de vous localiser. Essayez une adresse.'
  }
}

export function useGeolocation() {
  const locating = ref(false)
  const error = ref<string | null>(null)

  function locate(): Promise<UserLocation | null> {
    error.value = null

    if (typeof navigator === 'undefined' || !('geolocation' in navigator)) {
      error.value = "La géolocalisation n'est pas disponible dans ce navigateur."
      return Promise.resolve(null)
    }

    locating.value = true

    return new Promise((resolve) => {
      navigator.geolocation.getCurrentPosition(
        (position) => {
          locating.value = false
          resolve({
            lat: position.coords.latitude,
            lon: position.coords.longitude,
            label: 'Ma position',
            source: 'gps',
            accuracyM: position.coords.accuracy,
          })
        },
        (positionError) => {
          locating.value = false
          error.value = messageForError(positionError)
          resolve(null)
        },
        {
          enableHighAccuracy: true,
          timeout: 15_000,
          maximumAge: 120_000,
        },
      )
    })
  }

  return { locating, error, locate }
}
