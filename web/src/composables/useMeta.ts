import { ref } from 'vue'
import { getMeta } from '../lib/api'
import type { Meta } from '../types'

export function useMeta() {
  const meta = ref<Meta | null>(null)

  async function load(signal?: AbortSignal): Promise<void> {
    try {
      meta.value = await getMeta(signal)
    } catch {
      // Metadata is decorative: the app keeps working without it.
    }
  }

  return { meta, load }
}
