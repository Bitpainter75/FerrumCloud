// Markdown in sicheres HTML: marked setzt um, DOMPurify entfernt alles, was Skripte ausführen
// könnte. Inhalte aus Dateien gelangen nie ungereinigt in die Seite. Die Darstellung steht an
// einer Stelle in markdown.css (Klasse md-content).
import { marked } from 'marked'
import DOMPurify from 'dompurify'

// Hinweiskästen wie in LeafWiki:
//   :::info Optionaler Titel
//   Text in **Markdown**
//   :::
// Arten: info, tip, warning, danger. Der Inhalt wird wie gewöhnliches Markdown gelesen.
export const calloutKinds = ['info', 'tip', 'warning', 'danger']

const callout = {
  name: 'callout',
  level: 'block',
  start(src) {
    return src.match(/^:::/m)?.index
  },
  tokenizer(src) {
    const m = /^:::[ \t]*(info|tip|warning|danger)\b[ \t]*([^\n]*)\n([\s\S]*?)\n:::[ \t]*(?:\n+|$)/.exec(src)
    if (!m) return undefined
    const token = { type: 'callout', raw: m[0], kind: m[1], title: m[2].trim(), tokens: [] }
    this.lexer.blockTokens(m[3], token.tokens)
    return token
  },
  renderer(token) {
    const title = token.title ? `<p class="md-callout-title">${escapeHtml(token.title)}</p>` : ''
    return `<div class="md-callout md-callout-${token.kind}">${title}${this.parser.parse(token.tokens)}</div>\n`
  },
}

marked.use({ gfm: true, breaks: false, extensions: [callout] })

function escapeHtml(s) {
  return s.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c])
}

// stripFrontMatter entfernt Kopfzeilen zwischen zwei Zeilen "---" am Anfang (title, date,
// leafwiki_id ...). Sie gehören nicht zum sichtbaren Text.
export function stripFrontMatter(source) {
  const s = (source || '').replace(/^﻿/, '')
  const m = /^---\r?\n([\s\S]*?)\r?\n(?:---|\.\.\.)[ \t]*(?:\r?\n|$)/.exec(s)
  if (!m) return s
  // Nur, wenn es wirklich Kopfzeilen sind: jede nicht leere Zeile "schlüssel: wert" oder
  // Fortsetzung einer Liste. Sonst ist es eine Trennlinie mit Text darunter.
  const ok = m[1].split(/\r?\n/).every((l) => !l.trim() || l.trim().startsWith('#') || /^[A-Za-z][\w-]*\s*:/.test(l) || /^\s+(-|\S)/.test(l))
  return ok ? s.slice(m[0].length) : s
}

// parseMarkdown setzt um, ohne zu reinigen; nur für Tests und als Vorstufe von renderMarkdown.
export function parseMarkdown(source) {
  return marked.parse(stripFrontMatter(source), { async: false })
}

// renderMarkdown gibt gereinigtes HTML zurück. resolveUrl darf relative Adressen von Bildern
// und Links umschreiben, etwa auf die Dateiadresse der Ablage.
export function renderMarkdown(source, resolveUrl) {
  const html = parseMarkdown(source)
  const clean = DOMPurify.sanitize(html, { USE_PROFILES: { html: true } })
  if (!resolveUrl) return clean
  const doc = new DOMParser().parseFromString(clean, 'text/html')
  for (const el of doc.querySelectorAll('img[src]')) {
    el.setAttribute('src', resolveUrl(el.getAttribute('src'), 'img'))
  }
  for (const el of doc.querySelectorAll('a[href]')) {
    el.setAttribute('href', resolveUrl(el.getAttribute('href'), 'link'))
  }
  return doc.body.innerHTML
}

// enhanceMarkdown setzt nach dem Einfügen in die Seite einen Knopf "Kopieren" an jeden
// Codeblock. labels: { copy, copied }.
export function enhanceMarkdown(root, labels = { copy: 'Copy', copied: 'Copied' }) {
  if (!root) return
  for (const pre of root.querySelectorAll('pre')) {
    if (pre.querySelector(':scope > .md-copy')) continue
    const btn = document.createElement('button')
    btn.type = 'button'
    btn.className = 'md-copy'
    btn.textContent = labels.copy
    btn.addEventListener('click', async (e) => {
      e.preventDefault()
      e.stopPropagation()
      const code = pre.querySelector('code')?.textContent ?? pre.textContent
      try {
        await navigator.clipboard.writeText(code.replace(/\n$/, ''))
        btn.textContent = labels.copied
        btn.classList.add('done')
        setTimeout(() => {
          btn.textContent = labels.copy
          btn.classList.remove('done')
        }, 1500)
      } catch {
        // Ohne Zugriff auf die Zwischenablage (http im Heimnetz): Text markieren statt kopieren.
        const range = document.createRange()
        range.selectNodeContents(pre.querySelector('code') || pre)
        const sel = getSelection()
        sel.removeAllRanges()
        sel.addRange(range)
      }
    })
    pre.appendChild(btn)
  }
}

// isRelativeUrl: keine Adresse mit Schema, kein absoluter Pfad, kein reiner Sprungpunkt.
export function isRelativeUrl(u) {
  return !!u && !/^[a-z][a-z0-9+.-]*:/i.test(u) && !u.startsWith('/') && !u.startsWith('#')
}
