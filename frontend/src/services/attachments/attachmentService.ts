import { UserError } from '../../utils/errors'
import { EventsOn } from '../../../wailsjs/runtime/runtime'
import {
  AddAttachment,
  AttachFile,
  SaveAttachment,
  PickAttachment,
} from '../../../wailsjs/go/wailsadapter/AttachmentAPI'

const sizeLimit = 10 * 1024 * 1024
const batchLimit = 24 * 1024 * 1024

async function readFile(file: File) {
  try {
    return Array.from(new Uint8Array(await file.arrayBuffer()))
  } catch {
    throw new UserError(`"${file.name}" could not be read. Choose it again.`)
  }
}

export const attachmentService = {
  pick: async () => (await PickAttachment()).data,
  save: async (uri: string, name: string) =>
    (await SaveAttachment({ uri, name })).data,
  onFileDrop: (callback: (paths: string[]) => void) =>
    EventsOn('dotnote:file-drop', callback),
  attachFile: async (path: string) => (await AttachFile({ path })).data,
  async addFiles(files: File[]) {
    if (
      files.length > 8 ||
      files.some((file) => !file.size || file.size > sizeLimit) ||
      files.reduce((total, file) => total + file.size, 0) > batchLimit
    ) {
      throw new UserError(
        'Add up to eight nonempty files (10 MB per file, 24 MB total).',
      )
    }
    const links: string[] = []
    for (const file of files) {
      const bytes = await readFile(file)
      links.push((await AddAttachment({ name: file.name, data: bytes })).data)
    }
    return links
  },
}
