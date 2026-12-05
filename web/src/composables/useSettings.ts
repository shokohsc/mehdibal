import { reactive, watch } from 'vue'
import { DEFAULT_SETTINGS, loadSettings, sanitizeSettings, saveSettings } from '../lib/storage'
import type { Settings } from '../types'

const settings = reactive<Settings>(loadSettings())

watch(
  settings,
  () => {
    const clean = sanitizeSettings(settings)
    saveSettings(clean)
  },
  { deep: true },
)

export function useSettings() {
  function resetSettings(): void {
    Object.assign(settings, DEFAULT_SETTINGS)
  }

  function applySettings(patch: Partial<Settings>): void {
    Object.assign(settings, sanitizeSettings({ ...settings, ...patch }))
  }

  return { settings, resetSettings, applySettings }
}
