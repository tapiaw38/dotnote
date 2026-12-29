import { desktopService } from '../../services/desktop/desktopService'
import { until } from './dom'
import { firstBodyIncludes } from './body'

export const attachmentsDroppedFileInsertsADownloadableLink = {
  name: 'attachments: dropped file inserts a downloadable link',
  run: async () => {
    desktopService.emit('dotnote:file-drop', ['/tmp/dotnote-att.txt'])
    return until(
      () => firstBodyIncludes('[dotnote-att.txt](dotnote-asset:'),
      6000,
    )
  },
}
