export const retryImageEvent = 'dotnote:retry-image'

export function freshImage(src: string) {
  return `${src.split('?')[0]}?r=${Date.now()}`
}

export function markPreviewImage(img: HTMLImageElement) {
  img.addEventListener(
    'error',
    () => {
      img.dataset.failed = '1'
    },
    { once: true },
  )
}

export function retryFailedMedia() {
  for (const wrap of document.querySelectorAll('.cm-image-widget.is-missing'))
    wrap.dispatchEvent(new Event(retryImageEvent))
  for (const img of document.querySelectorAll<HTMLImageElement>(
    'img[data-failed="1"]',
  )) {
    delete img.dataset.failed
    markPreviewImage(img)
    img.src = freshImage(img.getAttribute('src') ?? '')
  }
}
