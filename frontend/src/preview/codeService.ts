import { LanguageDescription } from '@codemirror/language'
import { languages } from '@codemirror/language-data'
import { classHighlighter, highlightCode } from '@lezer/highlight'
import type { CopyCode } from '../types/preview'

const highlightLimit = 100_000
const confirmationTime = 1600

type CodeBlock = {
  pre: HTMLPreElement
  code: HTMLElement
  text: string
  label: string
  language: LanguageDescription | null
}

function readBlock(code: HTMLElement): CodeBlock {
  const label =
    [...code.classList]
      .find((name) => name.startsWith('language-'))
      ?.slice('language-'.length) ?? ''
  return {
    pre: code.parentElement as HTMLPreElement,
    code,
    text: (code.textContent ?? '').replace(/\n$/, ''),
    label,
    language: label
      ? LanguageDescription.matchLanguageName(languages, label, false)
      : null,
  }
}

function element(tag: string, className: string, text = '') {
  const node = document.createElement(tag)
  node.className = className
  node.textContent = text
  return node
}

function writeLines({ code, text, language }: CodeBlock) {
  const lines = [element('span', 'md-code-row')]
  const write = (value: string, classes: string) =>
    lines[lines.length - 1].append(
      classes ? element('span', classes, value) : value,
    )
  const breakLine = () => {
    lines[lines.length - 1].append('\n')
    lines.push(element('span', 'md-code-row'))
  }
  const parser = language?.support?.language.parser
  if (parser && text.length <= highlightLimit) {
    highlightCode(text, parser.parse(text), classHighlighter, write, breakLine)
  } else {
    text.split('\n').forEach((line, index) => {
      if (index) breakLine()
      write(line, '')
    })
  }
  code.replaceChildren(...lines)
}

function copyButton(text: string, copy: CopyCode) {
  const button = element('button', 'md-code-copy') as HTMLButtonElement
  const icon = element('span', 'ui-icon')
  let timer: ReturnType<typeof setTimeout> | undefined
  const show = (copied: boolean) => {
    icon.dataset.icon = copied ? 'check' : 'copy'
    button.title = copied ? 'Copied' : 'Copy code'
    button.setAttribute('aria-label', button.title)
  }
  button.type = 'button'
  icon.setAttribute('aria-hidden', 'true')
  button.append(icon)
  button.addEventListener('click', async () => {
    if (!(await copy(text))) return
    show(true)
    clearTimeout(timer)
    timer = setTimeout(() => show(false), confirmationTime)
  })
  show(false)
  return button
}

function decorate(block: CodeBlock, copy: CopyCode | undefined) {
  const { pre, text, label, language } = block
  const { filename, title, line } = pre.dataset
  const box = element('div', 'md-code')
  const name = language?.name ?? label
  if (name || filename || title) {
    const head = element('div', 'md-code-head')
    if (filename) head.append(element('span', 'md-code-file', filename))
    if (title) head.append(element('span', 'md-code-title', title))
    if (name) head.append(element('span', 'md-code-language', name))
    box.append(head)
  }
  if (label || line) {
    const first = Number(line) || 1
    const last = first + text.split('\n').length - 1
    pre.classList.add('md-code-numbered')
    pre.style.setProperty('--md-first-line', String(first - 1))
    pre.style.setProperty('--md-line-digits', `${String(last).length}ch`)
  }
  pre.replaceWith(box)
  box.append(pre)
  if (copy) box.append(copyButton(text, copy))
}

export const codeService = {
  async render(root: HTMLElement, copy?: CopyCode) {
    const blocks = [...root.querySelectorAll<HTMLElement>('pre > code')]
      .filter(
        (code) =>
          !code.classList.contains('language-mermaid') &&
          !code.closest('.md-code'),
      )
      .map(readBlock)
    for (const block of blocks) {
      decorate(block, copy)
      writeLines(block)
    }
    await Promise.all(
      blocks.map(async (block) => {
        if (!block.language || block.language.support) return
        try {
          await block.language.load()
          writeLines(block)
        } catch {
          return
        }
      }),
    )
  },
}
