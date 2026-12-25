import {
  GetUIState,
  UpdateUIState,
} from '../../../wailsjs/go/wailsadapter/UIStateAPI'
import type { UiStateDocument } from '../../types/uiState'

export const uiStateService = {
  async get(): Promise<UiStateDocument> {
    return ((await GetUIState())?.data ?? {}) as UiStateDocument
  },
  update: (patch: UiStateDocument) => UpdateUIState({ patch: { ...patch } }),
}
