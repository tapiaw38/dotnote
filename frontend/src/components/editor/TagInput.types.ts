export type TagInputProps = {
  tags: string[]
  known: [string, number][]
}

export type TagInputEmits = {
  change: [tags: string[]]
}
