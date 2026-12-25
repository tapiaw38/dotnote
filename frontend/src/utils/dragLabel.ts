export function setDragLabel(event: DragEvent, text: string) {
  if (!event.dataTransfer) return
  const label = document.createElement('div')
  label.className = 'drag-label'
  const chip = document.createElement('span')
  chip.textContent = text
  label.append(chip)
  document.body.append(label)
  event.dataTransfer.setDragImage(label, 0, 0)
  setTimeout(() => label.remove())
}
