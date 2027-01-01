const chunk = 0x8000

export function toBase64(bytes: number[]) {
  let text = ''
  for (let at = 0; at < bytes.length; at += chunk)
    text += String.fromCharCode(...bytes.slice(at, at + chunk))
  return btoa(text)
}
