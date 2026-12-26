import type { WorkspaceSettings, Onboarding } from '../../types/settings'
import {
  GetOnboarding,
  GetWorkspaceSettings,
  UpdateOnboarding,
  UpdateWorkspaceSettings,
} from '../../../wailsjs/go/wailsadapter/SettingsAPI'
import type {
  ShortcutBinding,
  ShortcutContext,
  WrapMode,
} from '../../types/editor'
import type { NoteOrder } from '../../types/library'

type RawSettings = Awaited<ReturnType<typeof GetWorkspaceSettings>>['data']

const wrapModes: WrapMode[] = ['off', 'all', 'prose', 'unwrap-at-cursor']
const contexts: ShortcutContext[] = ['global', 'editor', 'noteList']

function toShortcutBinding(value: unknown): ShortcutBinding {
  if (typeof value === 'string') {
    return { context: 'global', keys: value }
  }
  const raw = (value ?? {}) as Partial<ShortcutBinding>
  return {
    context: contexts.includes(raw.context as ShortcutContext)
      ? (raw.context as ShortcutContext)
      : 'global',
    keys: typeof raw.keys === 'string' ? raw.keys : '',
  }
}

function toSettings(value: RawSettings | null | undefined): WorkspaceSettings {
  const raw = value ?? ({} as RawSettings)
  const rawShortcuts = (raw.shortcuts ?? {}) as Record<string, unknown>
  const shortcuts: Record<string, ShortcutBinding> = {}
  for (const [key, item] of Object.entries(rawShortcuts)) {
    shortcuts[key] = toShortcutBinding(item)
  }
  const wrapMode: WrapMode = wrapModes.includes(raw.wrapMode as WrapMode)
    ? (raw.wrapMode as WrapMode)
    : raw.wrap === false
      ? 'off'
      : 'unwrap-at-cursor'
  return {
    order: (raw.order || 'updated-desc') as NoteOrder,
    fontSize: raw.fontSize,
    previewFontSize: raw.previewFontSize,
    fontFamily: raw.fontFamily,
    fontWeight: raw.fontWeight,
    lineHeight: raw.lineHeight,
    spellcheck: raw.spellcheck,
    wrap: wrapMode !== 'off',
    wrapMode,
    vimMode: raw.vimMode === true,
    vimRelativeLineNumbers: raw.vimRelativeLineNumbers === true,
    vimSystemClipboard: raw.vimSystemClipboard !== false,
    vimMappings: raw.vimMappings ?? '',
    pdfPageSize: raw.pdfPageSize === 'Letter' ? 'Letter' : 'A4',
    highlightActiveLine: raw.highlightActiveLine,
    cursorScrollMargin: raw.cursorScrollMargin ?? 0,
    cursorStyle: raw.cursorStyle === 'bar' ? 'bar' : 'block',
    statusBars: raw.statusBars,
    inlineImageWidgets: raw.inlineImageWidgets !== false,
    hideTableToolbar: raw.hideTableToolbar === true,
    hideAgentChanges: raw.hideAgentChanges === true,
    defaultNotebook: raw.defaultNotebook ?? null,
    shortcuts,
  }
}

export const settingsService = {
  async get() {
    return toSettings((await GetWorkspaceSettings())?.data)
  },
  async update(patch: Partial<WorkspaceSettings>) {
    const next: Record<string, unknown> = { ...patch }
    if (patch.wrap !== undefined && patch.wrapMode === undefined) {
      next.wrapMode = patch.wrap ? 'all' : 'off'
    }
    return toSettings((await UpdateWorkspaceSettings({ patch: next })).data)
  },
  async onboarding(): Promise<Onboarding> {
    const raw = (await GetOnboarding())?.data ?? {
      hidden: false,
      completed: [],
    }
    return { hidden: raw.hidden, completed: raw.completed ?? [] }
  },
  async updateOnboarding(
    hidden: boolean | null,
    complete = '',
  ): Promise<Onboarding> {
    const raw = (
      await UpdateOnboarding({ hidden: hidden ?? undefined, complete })
    ).data
    return { hidden: raw.hidden, completed: raw.completed ?? [] }
  },
}

export type SettingsService = typeof settingsService
