import { useUiStore } from '../../stores/uiStore'

export const attachCapture = {
  names: ['attach'],
  run: async () => {
    const { insertAttachments } =
      await import('../../composables/useAttachments')
    const { attachmentService } =
      await import('../../services/attachments/attachmentService')
    await insertAttachments(
      async () => [await attachmentService.attachFile('/tmp/dotnote-att.png')],
      true,
    )
    useUiStore().view = 'split'
    return
  },
}
