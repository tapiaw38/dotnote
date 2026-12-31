import { useAgent } from './useAgent'
import { useLibrary } from './useLibrary'
import { useNoteSave } from './useNoteSave'
import { useNoteList } from './useNoteList'
import { computed, onMounted, ref, reactive } from 'vue'
import { agentService } from '../services/agent/agentService'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import type { AgentProposal } from '../types/agent'
import { errorMessage } from '../utils/errors'
import { textDiff } from '../utils/textDiff'

export function useAgentReview(id: string) {
  const library = reactive({
    ...useLibrary(),
    ...useNoteSave(),
    ...useNoteList(),
  })
  const ui = useUiStore()
  const { agent } = useAgent()
  const modal = useModalStore()
  const proposal = ref<AgentProposal | null>(null)
  const loading = ref(true)
  const status = ref('')
  const applying = ref(false)
  const finished = ref(false)

  const diff = computed(() => {
    const item = proposal.value
    if (!item || item.link || item.kind === 'notebook') return null
    return textDiff(item.before, item.after)
  })
  const kindLabel = computed(() => {
    const kind = proposal.value?.kind
    if (kind === 'link') return 'Link a folder on this computer'
    if (kind === 'relink') return 'Move the folder link of a notebook'
    if (kind === 'status') return 'Note status'
    if (kind === 'notebook') return 'New notebook'
    if (kind === 'patch') {
      const sections = diff.value ?? []
      return sections.length > 1
        ? `${sections.length} changed regions`
        : `Changed region, starting at line ${sections[0]?.line ?? 1}`
    }
    return 'New note'
  })
  const header = computed(() => {
    const item = proposal.value
    if (!item) return ''
    if (item.link) return item.name
    return `${item.name} · ${item.title || 'Untitled note'} · ${library.notebookName(item.notebookId)}`
  })

  const accessHint = computed(() => {
    const item = proposal.value
    if (!item || finished.value) return ''
    const { enabled, writes, books } = agent.value
    if (enabled && writes && books.includes(item.notebookId)) return ''
    const reason = !enabled
      ? 'Agent access is off'
      : writes
        ? 'This notebook is not shared with agents'
        : 'Agent proposals are not allowed'
    return `${reason}, so this proposal cannot be accepted yet. In Preferences → Integrations → Agent bridge, select “${library.notebookName(item.notebookId)}”, allow proposals and choose ${enabled ? 'Update access' : 'Enable bridge'}.`
  })

  async function load() {
    try {
      proposal.value = await agentService.review(id)
    } catch (error) {
      status.value = errorMessage(error)
    } finally {
      loading.value = false
    }
  }

  function back() {
    if (!applying.value) modal.open({ kind: 'agentProposals' })
  }

  function close() {
    if (!applying.value) modal.close()
  }

  async function reject() {
    if (applying.value || finished.value) return
    try {
      await agentService.reject(id)
      modal.open({ kind: 'agentProposals' })
    } catch (error) {
      status.value = errorMessage(error)
    }
  }

  async function approveNotebookOrLink() {
    applying.value = true
    status.value = ''
    try {
      await library.flushSave()
      const result = await agentService.approve(id)
      finished.value = true
      await library.reload()
      if (result.conflicts)
        status.value = `Done. ${result.conflicts} files differ from their notes and were left as they are.`
      else modal.close()
    } catch (error) {
      finished.value = true
      status.value = errorMessage(error)
    } finally {
      applying.value = false
    }
  }

  async function accept() {
    const item = proposal.value
    if (!item || accessHint.value || applying.value || finished.value) return
    if (item.link || item.kind === 'notebook') return approveNotebookOrLink()
    applying.value = true
    status.value = ''
    try {
      await library.flushSave()
      const note = await agentService.accept(id)
      finished.value = true
      await library.adoptAgentNote(note)
      modal.close()
      if (!(await library.revealNote(note.id)))
        ui.notify(
          `Saved “${item.title}”. It is outside the list you are viewing.`,
          'info',
        )
    } catch (error) {
      status.value = errorMessage(error)
      if (finished.value) await library.reload()
    } finally {
      applying.value = false
    }
  }

  onMounted(load)

  return {
    proposal,
    loading,
    status,
    applying,
    finished,
    diff,
    kindLabel,
    header,
    accessHint,
    back,
    close,
    reject,
    accept,
  }
}
