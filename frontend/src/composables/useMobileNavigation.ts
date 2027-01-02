import { onBeforeUnmount, onMounted, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { lifecycleService } from '../services/bridge/lifecycleService'
import { useMobileStore } from '../stores/mobileStore'
import { useUiStore } from '../stores/uiStore'
import { useCloudSync } from './useCloudSync'
import { useNoteList } from './useNoteList'
import { useNoteSave } from './useNoteSave'

const resumeSyncPause = 30_000

function closeTopLayer() {
  const popover = [...document.querySelectorAll(':popover-open')].at(-1)
  if (popover instanceof HTMLElement) {
    popover.hidePopover()
    return true
  }
  const floating = [
    ...document.querySelectorAll(
      '[role="menu"], .zoom-viewer, .dn-select-panel',
    ),
  ].at(-1)
  if (floating) {
    const escape = { key: 'Escape', bubbles: true, cancelable: true }
    floating.dispatchEvent(new KeyboardEvent('keydown', escape))
    return true
  }
  const dialog = [...document.querySelectorAll('dialog[open]')].at(-1)
  dialog?.dispatchEvent(new Event('cancel', { cancelable: true }))
  return Boolean(dialog)
}

export function useMobileNavigation() {
  const mobile = useMobileStore()
  const ui = useUiStore()
  const sync = useCloudSync()
  const list = useNoteList()
  const { flushSave } = useNoteSave()
  const { noteOpen, drawerOpen } = storeToRefs(mobile)
  const stops: (() => void)[] = []
  let lastSync = 0

  function syncNow(force = false) {
    const { phase } = sync.status.value
    if (phase === 'off' || sync.busy.value) return Promise.resolve()
    if (!force && Date.now() - lastSync < resumeSyncPause)
      return Promise.resolve()
    lastSync = Date.now()
    return sync.syncNow().catch(() => undefined)
  }

  function leaveNote() {
    if (document.activeElement instanceof HTMLElement)
      document.activeElement.blur()
    mobile.closeNote()
    void flushSave()
  }

  function back() {
    if (closeTopLayer()) return
    if (drawerOpen.value) return mobile.closeDrawer()
    if (noteOpen.value) return leaveNote()
    if (!list.isAllNotes.value) return void list.showAllNotes()
    void lifecycleService.minimize()
  }

  watch([() => ui.titleFocus, () => ui.editorFocus], mobile.openNote, {
    flush: 'sync',
  })
  watch(
    () => list.noteId.value ?? list.collectionId.value,
    (id) => {
      if (!id && noteOpen.value) leaveNote()
    },
  )

  onMounted(() => {
    stops.push(
      lifecycleService.onBack(back),
      lifecycleService.onPause(() => void flushSave()),
      lifecycleService.onResume(() => void syncNow()),
      sync.listen(sync.apply),
    )
    void sync.refresh().catch(() => undefined)
  })
  onBeforeUnmount(() => stops.forEach((stop) => stop()))

  return {
    noteOpen,
    drawerOpen,
    openNote: mobile.openNote,
    openDrawer: mobile.openDrawer,
    closeDrawer: mobile.closeDrawer,
    leaveNote,
    back,
    syncNow,
  }
}
