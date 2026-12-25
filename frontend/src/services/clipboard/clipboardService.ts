import {
  ClipboardGetText,
  ClipboardSetText,
} from '../../../wailsjs/runtime/runtime'

export const clipboardService = {
  read: () => ClipboardGetText(),
  write: (text: string) => ClipboardSetText(text),
}
