import { Configure, State } from '../../../wailsjs/go/wailsadapter/TerminalAPI'
import type { TerminalState } from '../../types/terminal'

export const terminalService = {
  state: async (): Promise<TerminalState> => (await State()).data,
  configure: async (enabled: boolean): Promise<TerminalState> =>
    (await Configure({ enabled })).data,
}

export type TerminalService = typeof terminalService
