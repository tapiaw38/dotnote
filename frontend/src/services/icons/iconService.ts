import type { IconCatalog } from '../../types/icons'

export const iconService = {
  load: async (): Promise<IconCatalog> =>
    (await import('./lucideData')).catalog,
}

export type IconService = typeof iconService
