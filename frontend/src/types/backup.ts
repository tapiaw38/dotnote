export type AutomaticBackup = {
  enabled: boolean
  working: boolean
  paused: boolean
  problem: string
  folder: string
  file: string
  lastSaved: number | null
}
