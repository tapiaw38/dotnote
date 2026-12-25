import { defineStore } from 'pinia'
import { shallowRef } from 'vue'
import type { CapturedRange } from '../editor/editor.types'
import type { EditorBridge } from '../types/menu'

export const useCommandStore = defineStore('command', () => {
  const editorBridge = shallowRef<EditorBridge | null>(null)
  const aiTarget = shallowRef<CapturedRange | null>(null)
  const attaching = shallowRef(false)

  return { editorBridge, aiTarget, attaching }
})
