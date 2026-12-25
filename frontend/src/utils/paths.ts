const isWindowsPath = (path: string) => /^([A-Za-z]:|\\\\)/.test(path)

const lastSeparator = (path: string) =>
  isWindowsPath(path)
    ? Math.max(path.lastIndexOf('/'), path.lastIndexOf('\\'))
    : path.lastIndexOf('/')

export function baseName(path: string): string {
  return path.slice(lastSeparator(path) + 1)
}

export function directoryName(path: string): string {
  const index = lastSeparator(path)
  const directory = path.slice(0, Math.max(1, index))
  return /^[A-Za-z]:$/.test(directory) ? path.slice(0, index + 1) : directory
}

export function shellArgument(path: string): string {
  return isWindowsPath(path)
    ? `"${path}"`
    : `'${path.replaceAll("'", "'\\''")}'`
}
