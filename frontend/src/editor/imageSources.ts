const rasterAsset = /^dotnote-asset:([a-f0-9]{64}\.(?:png|jpg|gif|webp))$/i

export const inCode = new Set(['FencedCode', 'CodeBlock', 'InlineCode'])

function relativeImage(path: string) {
  let decoded = path
  try {
    decoded = decodeURIComponent(path)
  } catch {
    decoded = path
  }
  return (
    !/^([a-z][a-z0-9+.-]*:|[/#?])/i.test(path) &&
    /\.(png|jpe?g|gif|webp)$/i.test(decoded)
  )
}

export function imageSource(url: string, noteId: string | null): string | null {
  const path = url.replace(/^<|>$/g, '')
  const asset = rasterAsset.exec(path)
  if (asset) return `/media/${asset[1].toLowerCase()}`
  if (!noteId || !relativeImage(path)) return null
  return `/linked-media?note=${encodeURIComponent(noteId)}&src=${encodeURIComponent(path)}`
}
