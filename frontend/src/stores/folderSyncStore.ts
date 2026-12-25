import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import type { FolderSyncService } from '../services/folderSync/folderSyncService'
import type { FolderBinding, PausedNotice } from '../types/folderSync'

export const useFolderSyncStore = (service: FolderSyncService) =>
  defineStore('folderSync', () => {
    const bindings = ref<FolderBinding[]>([])
    const notices = ref<PausedNotice[]>([])
    const announced = ref<string[]>([])
    const loaded = ref(false)

    const linkKey = computed(() =>
      bindings.value
        .map((item) => `${item.notebookId}:${item.state}:${item.folder}`)
        .join('|'),
    )
    const paused = computed(
      () =>
        new Set(
          bindings.value
            .filter((item) => item.state === 'paused')
            .map((item) => item.notebookId),
        ),
    )

    const binding = (notebookId: string) =>
      bindings.value.find((item) => item.notebookId === notebookId) ?? null

    const missingFiles = (noteId: string) =>
      bindings.value
        .filter((item) => item.state !== 'paused')
        .flatMap((item) =>
          item.missing
            .filter((file) => file.noteId === noteId)
            .map((file) => ({ ...file, notebookId: item.notebookId })),
        )

    function apply(next: FolderBinding[]) {
      bindings.value = next
      const stopped = next.filter((item) => item.state === 'paused')
      notices.value = notices.value.filter((notice) =>
        stopped.some(
          (item) =>
            item.notebookId === notice.notebookId &&
            item.folder === notice.folder,
        ),
      )
      announced.value = announced.value.filter((id) =>
        stopped.some((item) => item.notebookId === id),
      )
      for (const item of stopped) {
        if (announced.value.includes(item.notebookId)) continue
        announced.value.push(item.notebookId)
        if (!loaded.value) continue
        notices.value.push({
          notebookId: item.notebookId,
          folder: item.folder,
          suggestion: null,
        })
        void suggestFor(item.notebookId)
      }
      loaded.value = true
    }

    async function suggestFor(notebookId: string) {
      const found = await service.suggest(notebookId).catch(() => [])
      const notice = notices.value.find(
        (item) => item.notebookId === notebookId,
      )
      if (notice)
        notice.suggestion = found.find((item) => item.preferred) ?? null
    }

    function dismiss(notebookId: string) {
      notices.value = notices.value.filter(
        (item) => item.notebookId !== notebookId,
      )
    }

    return {
      bindings,
      notices,
      loaded,
      linkKey,
      paused,
      binding,
      missingFiles,
      apply,
      dismiss,
      refresh: async () => apply(await service.status()),
      recreateFile: async (notebookId: string, noteId: string) =>
        apply(await service.recreateFile(notebookId, noteId)),
      skipNote: async (notebookId: string, noteId: string) =>
        apply(await service.skipNote(notebookId, noteId)),
      disable: async (notebookId: string) =>
        apply(await service.disable(notebookId)),
      relink: (notebookId: string, folder: string) =>
        service.relink(notebookId, folder),
    }
  })
