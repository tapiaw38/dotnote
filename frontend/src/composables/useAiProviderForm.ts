import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useAi } from './useAi'

export function useAiProviderForm() {
  const ai = reactive(useAi())
  const provider = ref('')
  const form = reactive({
    name: '',
    url: '',
    auth: 'bearer',
    model: '',
    fastModel: '',
    key: '',
  })

  const current = computed(() =>
    ai.ai.providers.find((item) => item.id === provider.value),
  )
  const isCustom = computed(
    () => provider.value === '__new__' || current.value?.custom === true,
  )
  const hasProvider = computed(
    () => Boolean(current.value) || provider.value === '__new__',
  )
  const providerItems = computed(() => [
    ...ai.ai.providers.map((item) => ({ value: item.id, label: item.name })),
    { value: '__new__', label: 'Custom (OpenAI-compatible)…' },
  ])
  const authItems = [
    { value: 'bearer', label: 'Bearer token' },
    { value: 'api-key', label: 'API key header (Azure)' },
  ]

  function reset() {
    const item = current.value
    form.model = item?.model ?? ''
    form.fastModel = item?.fastModel ?? ''
    form.key = ''
    form.name = item?.custom ? item.name : ''
    form.url = item?.custom ? item.url : ''
    form.auth = item?.custom ? item.auth || 'bearer' : 'bearer'
  }

  function select(id: string) {
    provider.value = id
    ai.status = ''
    reset()
  }

  async function save() {
    const input = {
      provider: provider.value,
      name: isCustom.value ? form.name : '',
      url: isCustom.value ? form.url : '',
      auth: isCustom.value ? form.auth : '',
      model: form.model,
      fastModel: form.fastModel,
      key: form.key,
    }
    form.key = ''
    await ai.save(input)
    if (ai.ai.active) provider.value = ai.ai.active
    reset()
  }

  onMounted(async () => {
    await ai.load()
    provider.value =
      ai.ai.active || ai.ai.pending || ai.ai.providers[0]?.id || '__new__'
    reset()
  })
  onBeforeUnmount(() => (form.key = ''))
  watch(
    () => ai.ai.active,
    () => undefined,
  )

  return {
    ai,
    provider,
    form,
    current,
    isCustom,
    hasProvider,
    providerItems,
    authItems,
    reset,
    select,
    save,
  }
}
