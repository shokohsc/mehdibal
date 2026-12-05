import { computed, ref, watch } from 'vue'
import { loadHistory, newFillUpId, saveHistory } from '../lib/storage'
import type { FillUp } from '../types'

const entries = ref<FillUp[]>(loadHistory())

watch(
  entries,
  (value) => {
    saveHistory(value)
  },
  { deep: true },
)

export function useHistory() {
  const totalSavings = computed(() =>
    entries.value.reduce((sum, entry) => sum + Math.max(0, entry.savings), 0),
  )

  const totalSpent = computed(() =>
    entries.value.reduce((sum, entry) => sum + Math.max(0, entry.totalCost), 0),
  )

  function addFillUp(entry: Omit<FillUp, 'id' | 'createdAt'>): FillUp {
    const fillUp: FillUp = {
      ...entry,
      id: newFillUpId(),
      createdAt: new Date().toISOString(),
    }
    entries.value = [fillUp, ...entries.value].slice(0, 200)
    return fillUp
  }

  function removeFillUp(id: string): void {
    entries.value = entries.value.filter((entry) => entry.id !== id)
  }

  function clearHistory(): void {
    entries.value = []
  }

  return { entries, totalSavings, totalSpent, addFillUp, removeFillUp, clearHistory }
}
