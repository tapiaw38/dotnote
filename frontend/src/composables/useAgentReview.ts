import { useLibrary } from './useLibrary'
import { useNoteSave } from './useNoteSave'
import { useNoteList } from './useNoteList'
import { computed, onMounted, ref, reactive } from 'vue'
import { agentService } from '../services/agent/agentService'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import type { AgentProposal } from '../types/agent'
import { errorMessage } from '../utils/errors'
import { proposalExcerpt } from '../utils/proposalExcerpt'

export function useAgentReview(id: string) {
  const library = reactive({
    ...useLibrary(),
    ...useNoteSave(),
    ...useNoteList(),
  })
  const ui = useUiStore()
  const modal = useModalStore()
  const proposal = ref<AgentProposal | null>(null)
  const loading = ref(true)
  const status = ref('')
  const applying = ref(false)
  const finished = ref(false)

  const excerpt = computed(() => {
    const item = proposal.value
    if (!item || item.link) return null
    return item.kind === 'status'
      ? { from: 1, before: item.before, after: item.after }
      : proposalExcerpt(item.before, item.after)
  })
  const kindLabel = computed(() => {
    const kind = proposal.value?.kind
    if (kind === 'link') return 'Link a folder on this computer'
    if (kind === 'relink') return 'Move the folder link of a notebook'
    if (kind === 'status') return 'Note status'
    if (kind === 'patch')
      return `Changed region, starting at line ${excerpt.value?.from ?? 1}`
    return 'New note'
  })
  const header = computed(() => {
    const item = proposal.value
    if (!item) return ''
    if (item.link) return item.name
    return `${item.name} · ${item.title || 'Untitled note'} · ${library.notebookName(item.notebookId)}`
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
      await agentService.finish(id, 'rejected')
      modal.open({ kind: 'agentProposals' })
    } catch (error) {
      status.value = errorMessage(error)
    }
  }

  async function approveLink() {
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
    if (!item || applying.value || finished.value) return
    if (item.link) return approveLink()
    applying.value = true
    status.value = ''
    let claimed = false
    let saved = false
    try {
      await library.flushSave()
      const held = await agentService.claim(id)
      claimed = true
      const noteId = await library.applyProposal(held)
      saved = true
      finished.value = true
      await agentService.finish(id, 'accepted', noteId)
      modal.close()
      if (!(await library.revealNote(noteId)))
        ui.notify(
          `Saved “${item.title}”. It is outside the list you are viewing.`,
          'info',
        )
    } catch (error) {
      if (claimed && !saved)
        await agentService.finish(id, 'retry').catch(() => {})
      status.value = errorMessage(error)
      if (saved) await library.reload()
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
    excerpt,
    kindLabel,
    header,
    back,
    close,
    reject,
    accept,
  }
}
