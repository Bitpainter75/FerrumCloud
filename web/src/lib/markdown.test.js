import { describe, it, expect } from 'vitest'
import { parseMarkdown, stripFrontMatter, isRelativeUrl } from './markdown.js'

describe('callouts', () => {
  it('renders info, tip, warning and danger boxes with markdown inside', () => {
    const html = parseMarkdown(':::info Wichtig\nDas ist **fett**.\n:::\n\nDanach Text.')
    expect(html).toContain('<div class="md-callout md-callout-info"><p class="md-callout-title">Wichtig</p>')
    expect(html).toContain('<strong>fett</strong>')
    expect(html).toContain('<p>Danach Text.</p>')
    for (const k of ['tip', 'warning', 'danger']) expect(parseMarkdown(`:::${k}\nx\n:::`)).toContain(`md-callout-${k}`)
  })

  it('escapes the title and ignores unknown kinds', () => {
    const html = parseMarkdown(':::warning <script>alert(1)</script>\nx\n:::')
    expect(html).not.toContain('<script>')
    expect(html).toContain('&lt;script&gt;')
    expect(parseMarkdown(':::boese\nx\n:::')).not.toContain('md-callout')
  })

  it('needs a closing line', () => {
    expect(parseMarkdown(':::info\nnie geschlossen')).not.toContain('md-callout')
  })
})

describe('front matter', () => {
  it('drops header lines from LeafWiki and others', () => {
    const src = '---\nleafwiki_id: abc\nleafwiki_title: Docker\ntags: [a, b]\n---\n# Docker\nText'
    expect(stripFrontMatter(src)).toBe('# Docker\nText')
    expect(parseMarkdown(src)).not.toContain('leafwiki_id')
  })

  it('keeps a horizontal rule followed by text', () => {
    const src = '---\nNur ein Satz ohne Doppelpunkt.\n---\n'
    expect(stripFrontMatter(src)).toBe(src)
  })
})

describe('isRelativeUrl', () => {
  it('tells relative from absolute targets', () => {
    expect(isRelativeUrl('a/b.md')).toBe(true)
    expect(isRelativeUrl('/assets/x.png')).toBe(false)
    expect(isRelativeUrl('https://x')).toBe(false)
    expect(isRelativeUrl('#h')).toBe(false)
  })
})
