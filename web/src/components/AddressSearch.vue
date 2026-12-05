<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { searchAddress, type AddressResult } from '../lib/geocode'
import AppIcon from './AppIcon.vue'

const emit = defineEmits<{
  (event: 'select', value: AddressResult): void
}>()

const root = ref<HTMLElement | null>(null)
const query = ref('')
const results = ref<AddressResult[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const open = ref(false)
const activeIndex = ref(-1)

let controller: AbortController | null = null
let timer: number | undefined
let lastQuery = ''

watch(query, (value) => {
  window.clearTimeout(timer)
  const term = value.trim()

  if (term.length < 3) {
    controller?.abort()
    controller = null
    loading.value = false
    results.value = []
    open.value = false
    error.value = null
    activeIndex.value = -1
    return
  }

  timer = window.setTimeout(() => {
    void run(term)
  }, 350)
})

async function run(term: string): Promise<void> {
  if (term.length < 3) return

  controller?.abort()
  const current = new AbortController()
  controller = current
  lastQuery = term
  loading.value = true
  error.value = null

  try {
    const found = await searchAddress(term, current.signal)
    if (current.signal.aborted || lastQuery !== term) return

    results.value = found
    open.value = true
    activeIndex.value = found.length > 0 ? 0 : -1
  } catch (err) {
    if (current.signal.aborted) return
    results.value = []
    open.value = false
    activeIndex.value = -1
    error.value = err instanceof Error ? err.message : "La recherche d'adresse a échoué."
  } finally {
    if (!current.signal.aborted && lastQuery === term) {
      loading.value = false
    }
  }
}

function select(result: AddressResult): void {
  emit('select', result)
  query.value = ''
  results.value = []
  open.value = false
  activeIndex.value = -1
  error.value = null
}

function onSubmit(): void {
  const active = results.value[activeIndex.value]
  if (open.value && active) {
    select(active)
    return
  }
  void run(query.value.trim())
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    open.value = false
    return
  }

  if (!open.value || results.value.length === 0) {
    return
  }

  if (event.key === 'ArrowDown') {
    event.preventDefault()
    activeIndex.value = (activeIndex.value + 1) % results.value.length
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    activeIndex.value = (activeIndex.value - 1 + results.value.length) % results.value.length
  } else if (event.key === 'Enter') {
    event.preventDefault()
    const active = results.value[activeIndex.value]
    if (active) select(active)
  }
}

function onDocumentPointer(event: PointerEvent): void {
  if (!root.value || !(event.target instanceof Node)) return
  if (!root.value.contains(event.target)) {
    open.value = false
  }
}

onMounted(() => {
  document.addEventListener('pointerdown', onDocumentPointer)
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onDocumentPointer)
  window.clearTimeout(timer)
  controller?.abort()
})
</script>

<template>
  <div ref="root" class="address-search">
    <form role="search" @submit.prevent="onSubmit">
      <div class="search-field">
        <AppIcon name="search" :size="19" class="search-icon" />
        <label class="sr-only" for="address-input">Adresse, ville ou code postal</label>
        <input
          id="address-input"
          v-model="query"
          type="search"
          role="combobox"
          aria-autocomplete="list"
          aria-controls="address-results"
          :aria-expanded="open && results.length > 0"
          :aria-activedescendant="
            open && activeIndex >= 0 ? `address-option-${activeIndex}` : undefined
          "
          placeholder="Adresse, ville ou code postal"
          autocomplete="off"
          spellcheck="false"
          @keydown="onKeydown"
          @focus="open = results.length > 0"
        />
        <button
          class="btn btn-primary search-submit"
          type="submit"
          :disabled="loading || query.trim().length < 3"
        >
          Chercher
        </button>
      </div>
    </form>

    <p v-if="error" class="field-error" role="alert">{{ error }}</p>

    <ul v-if="open && results.length > 0" id="address-results" class="address-results" role="listbox">
      <li v-for="(result, index) in results" :key="`${result.label}-${index}`">
        <button
          :id="`address-option-${index}`"
          type="button"
          role="option"
          :aria-selected="activeIndex === index"
          :class="['address-option', { active: activeIndex === index }]"
          @mousedown.prevent="select(result)"
          @mouseenter="activeIndex = index"
        >
          <span class="address-option-label">{{ result.label }}</span>
          <span class="address-option-meta">{{ result.postcode }} {{ result.city }}</span>
        </button>
      </li>
    </ul>

    <p v-if="open && !loading && results.length === 0 && !error" class="field-hint">
      Aucune adresse trouvée.
    </p>
  </div>
</template>

<style scoped>
.address-search {
  position: relative;
  min-width: 0;
}

.search-field {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  border: 1px solid var(--line-strong);
  border-radius: 14px;
  background: var(--surface);
  padding: 0.28rem 0.3rem 0.28rem 0.75rem;
  transition: border-color 150ms ease, box-shadow 150ms ease;
}

.search-field:focus-within {
  border-color: var(--brand);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--brand) 14%, transparent);
}

.search-icon {
  flex: none;
  color: var(--muted);
}

.search-field input {
  min-width: 0;
  flex: 1;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--ink);
  font: inherit;
  padding: 0.55rem 0;
}

.search-field input::-webkit-search-cancel-button {
  display: none;
}

.search-submit {
  flex: none;
  border-radius: 10px;
  padding: 0.55rem 0.8rem;
  font-size: 0.82rem;
}

.address-results {
  position: absolute;
  z-index: 50;
  top: calc(100% + 0.45rem);
  left: 0;
  right: 0;
  overflow: hidden;
  margin: 0;
  padding: 0.3rem;
  border: 1px solid var(--line-strong);
  border-radius: 14px;
  background: var(--surface);
  box-shadow: var(--shadow-lg);
  list-style: none;
}

.address-option {
  display: flex;
  width: 100%;
  flex-direction: column;
  gap: 0.12rem;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: inherit;
  cursor: pointer;
  padding: 0.55rem 0.65rem;
  text-align: left;
}

.address-option.active,
.address-option:hover {
  background: var(--brand-soft);
}

.address-option-label {
  font-size: 0.88rem;
  font-weight: 600;
}

.address-option-meta {
  color: var(--muted);
  font-size: 0.74rem;
}

.field-error {
  margin: 0.4rem 0 0;
  color: var(--danger);
  font-size: 0.78rem;
}

.field-hint {
  margin: 0.4rem 0 0;
  color: var(--muted);
  font-size: 0.78rem;
}

@media (max-width: 520px) {
  .search-submit {
    padding: 0.5rem 0.65rem;
  }
}
</style>
