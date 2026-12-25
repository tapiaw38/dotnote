const sizeToken = /^([wh]):(\d{1,4}%?)$/i

export function parseImageAlt(raw: string): {
  alt: string
  width: string
  height: string
} {
  const kept: string[] = []
  let width = ''
  let height = ''
  for (const token of raw.split(/\s+/).filter(Boolean)) {
    const match = sizeToken.exec(token)
    if (!match) {
      kept.push(token)
      continue
    }
    if (match[1].toLowerCase() === 'w' && !width) width = match[2]
    else if (match[1].toLowerCase() === 'h' && !height) height = match[2]
  }
  return { alt: kept.join(' '), width, height }
}

const percent = (spec: string) => spec.endsWith('%')

export function applyImageSize(img: HTMLImageElement, width = '', height = '') {
  const high = percent(height) ? '' : height
  if (width) {
    img.style.width = percent(width) ? width : `${width}px`
    if (!high) return
    if (percent(width)) img.style.height = `${high}px`
    else img.style.aspectRatio = `${width} / ${high}`
    return
  }
  if (!high) return
  const fromRatio = () => {
    if (!img.naturalWidth || !img.naturalHeight) return
    img.style.width = `calc(${high}px * ${img.naturalWidth} / ${img.naturalHeight})`
  }
  if (img.complete && img.naturalWidth) fromRatio()
  else img.addEventListener('load', fromRatio, { once: true })
}

export function sizeRenderedImages(root: Element) {
  for (const img of root.querySelectorAll('img')) {
    const width =
      img.getAttribute('width') ||
      (percent(img.style.width) ? img.style.width : '')
    const height = img.getAttribute('height') || ''
    if (width || height) applyImageSize(img, width, height)
  }
}
