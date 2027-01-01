import { onBeforeUnmount, onMounted } from 'vue'
import { attachmentService } from '../services/attachments/attachmentService'
import { dialogService } from '../services/dialogs/dialogService'
import { useCommandStore } from '../stores/commandStore'
import { useUiStore } from '../stores/uiStore'
import { errorMessage, UserError } from '../utils/errors'
import { pickFiles } from '../utils/pickFiles'
import { useNoteList } from './useNoteList'
import { usePlatform } from './usePlatform'

export async function insertAttachments(
  read: () => Promise<string[]>,
  fromMenu = false,
) {
  const commands = useCommandStore()
  const { selectedNote, collection } = useNoteList()
  const ui = useUiStore()
  if (commands.attaching || !selectedNote.value || collection.value) return
  if (ui.view === 'preview') {
    if (!fromMenu) return
    ui.view = 'edit'
  }
  commands.attaching = true
  try {
    const links = (await read()).filter(Boolean)
    if (links.length) commands.editorBridge?.insertBlock(links.join('\n'))
  } catch (error) {
    ui.error = errorMessage(error)
  } finally {
    commands.attaching = false
  }
}

export async function pickAttachment() {
  const commands = useCommandStore()
  if (commands.attaching) return ''
  const ui = useUiStore()
  commands.attaching = true
  try {
    if (!usePlatform().isMobile) return await attachmentService.pick()
    return (await attachmentService.addFiles(await pickFiles())).join('\n')
  } catch (error) {
    ui.error = errorMessage(error)
    return ''
  } finally {
    commands.attaching = false
  }
}

export const attachCommands = {
  pick: () =>
    insertAttachments(
      async () =>
        usePlatform().isMobile
          ? attachmentService.addFiles(await pickFiles())
          : [await attachmentService.pick()],
      true,
    ),
  async pasteImage() {
    await insertAttachments(async () => {
      const items = await navigator.clipboard.read()
      const files: File[] = []
      for (const item of items) {
        const type = item.types.find((value) => value.startsWith('image/'))
        if (type)
          files.push(
            new File(
              [await item.getType(type)],
              `pasted.${type.split('/')[1]}`,
              { type },
            ),
          )
      }
      if (!files.length)
        throw new UserError('The clipboard does not contain an image.')
      return attachmentService.addFiles(files)
    }, true)
  },
}

export function usePasteAttachments() {
  let stop: (() => void) | undefined

  function onPaste(event: ClipboardEvent) {
    const files = [...(event.clipboardData?.files ?? [])]
    if (!files.length) return
    event.preventDefault()
    event.stopPropagation()
    void insertAttachments(() => attachmentService.addFiles(files))
  }

  onMounted(() => {
    stop = attachmentService.onFileDrop((paths) => {
      void insertAttachments(async () => {
        const links: string[] = []
        for (const path of paths ?? [])
          links.push(await attachmentService.attachFile(path))
        return links
      })
    })
  })
  onBeforeUnmount(() => stop?.())

  return { onPaste }
}

export async function saveAttachmentAs(uri: string, name: string) {
  const path = await dialogService.saveAny(name)
  if (path) await attachmentService.save(uri, path)
}
