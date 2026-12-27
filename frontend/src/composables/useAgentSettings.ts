import { errorMessage } from '../utils/errors'
import { computed, onMounted, reactive, ref } from 'vue'
import { directoryName, shellArgument } from '../utils/paths'
import { useModalStore } from '../stores/modalStore'
import type { AgentSetup } from '../types/agent'
import { useAgent } from './useAgent'
import { useLibrary } from './useLibrary'

export const agentSetups: { value: AgentSetup; label: string }[] = [
  { value: 'codex', label: 'Codex' },
  { value: 'claude', label: 'Claude Code' },
  { value: 'stdio', label: 'Other MCP client (stdio command)' },
]

export function useAgentSettings() {
  const agent = reactive(useAgent())
  const library = reactive(useLibrary())
  const modal = useModalStore()
  const books = ref<string[]>([])
  const form = reactive({
    writes: false,
    directWrite: false,
    shareCustomTemplates: false,
    restore: false,
  })
  const setup = ref<AgentSetup>('codex')
  const copied = ref('')

  const notebooks = computed(() => library.notebooks)
  const command = computed(() => {
    if (!agent.agent.socketPath) return ''
    const profile = directoryName(directoryName(agent.agent.socketPath))
    const transport = `dotnote mcp --user-data-dir ${shellArgument(profile)}`
    if (setup.value === 'codex') return `codex mcp add dotnote -- ${transport}`
    if (setup.value === 'claude')
      return `claude mcp add dotnote --scope user -- ${transport}`
    return transport
  })
  const message = computed(() => copied.value || agent.message)

  function reset() {
    books.value = [...agent.agent.books]
    form.writes = agent.agent.writes
    form.directWrite = agent.agent.directWrite
    form.shareCustomTemplates = agent.agent.shareCustomTemplates
    form.restore = agent.agent.restoreOnLaunch
  }

  function toggleBook(id: string, checked: boolean) {
    books.value = checked
      ? [...books.value, id]
      : books.value.filter((item) => item !== id)
  }

  async function configure(enabled: boolean) {
    copied.value = ''
    const ok = await agent.configure({
      enabled,
      books: [...books.value],
      allowProposals: form.writes,
      directWrite: form.directWrite,
      shareCustomTemplates: form.shareCustomTemplates,
      restoreOnLaunch: form.restore,
    })
    if (ok) reset()
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(command.value)
      copied.value = 'Copied.'
    } catch (error) {
      copied.value = `Could not copy: ${errorMessage(error)}`
    }
  }

  function review() {
    modal.open({ kind: 'agentProposals' })
  }

  onMounted(() => {
    agent.message = ''
    reset()
  })

  return {
    agent,
    notebooks,
    books,
    form,
    setup,
    command,
    message,
    toggleBook,
    configure,
    copy,
    review,
  }
}
