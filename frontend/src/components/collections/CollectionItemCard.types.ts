import type { CollectionItem } from '../../types/library'

export type CollectionItemCardProps = {
  item: CollectionItem
  selected: boolean
  trash: boolean
}

export type CollectionItemCardEmits = {
  select: [id: string]
}
