const PASTELS = ['#FFD3B6', '#FFAAA5', '#A8E6CF', '#B3E5FC', '#E6E6FA', '#FFF5BA', '#F8C8DC', '#C9E4DE', '#FDE2B8', '#D4E6B5', '#CBD5F0', '#F2D7EE']

/** Label swatches: 12 pastels from the Mint palette (PRD §6.5). */
export const LABEL_SWATCHES = PASTELS

export function hashColor(key: string): string {
  let h = 0
  for (let i = 0; i < key.length; i++) h = (h * 31 + key.charCodeAt(i)) | 0
  return PASTELS[Math.abs(h) % PASTELS.length]
}

export function initials(nameOrEmail: string): string {
  const s = (nameOrEmail || '?').trim()
  const base = s.includes('@') && !s.includes(' ') ? s.split('@')[0] : s
  const parts = base.split(/[\s._-]+/).filter(Boolean)
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase()
  return (parts[0] || '?').slice(0, 1).toUpperCase()
}

export function displayName(name: string | undefined, email: string): string {
  return name && name.trim() ? name : email
}

const sameDay = (a: Date, b: Date) => a.toDateString() === b.toDateString()

/** Conversation list timestamp: time today, weekday this week, date otherwise. */
export function shortTime(ms: number): string {
  if (!ms) return ''
  const d = new Date(ms)
  const now = new Date()
  if (sameDay(d, now)) return d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
  const diff = (now.getTime() - ms) / 86400000
  if (diff < 6) return d.toLocaleDateString(undefined, { weekday: 'short' })
  if (d.getFullYear() === now.getFullYear()) return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
  return d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

/** Chat timestamp chip: "Tue, Dec 8 · 10:14" */
export function chipTime(ms: number): string {
  const d = new Date(ms)
  const date = d.toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric' })
  const time = d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
  return `${date} · ${time}`
}

export function clockTime(ms: number): string {
  return new Date(ms).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
}

export function relativeAgo(ms: number): string {
  const s = (Date.now() - ms) / 1000
  if (s < 60) return 'just now'
  if (s < 3600) return `${Math.floor(s / 60)} min ago`
  if (s < 86400) return `${Math.floor(s / 3600)} h ago`
  const d = Math.floor(s / 86400)
  return d === 1 ? 'yesterday' : `${d} days ago`
}

export function fileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

export function isImage(mime: string) {
  return /^image\/(png|jpe?g|gif|webp|bmp|svg\+xml)$/i.test(mime)
}

/** Simple fuzzy subsequence score; higher is better, -1 = no match. */
export function fuzzyScore(query: string, text: string): number {
  const q = query.toLowerCase().replace(/\s+/g, '')
  const t = text.toLowerCase()
  if (!q) return 0
  let ti = 0, score = 0, streak = 0
  for (const ch of q) {
    const idx = t.indexOf(ch, ti)
    if (idx < 0) return -1
    streak = idx === ti ? streak + 1 : 0
    score += 1 + streak * 2 + (idx === 0 || t[idx - 1] === ' ' ? 3 : 0)
    ti = idx + 1
  }
  return score - t.length * 0.01
}

const URL_RE = /(https?:\/\/[^\s<>"')]+|www\.[^\s<>"')]+)/g
export function splitLinks(text: string): Array<{ text: string; href?: string }> {
  const out: Array<{ text: string; href?: string }> = []
  let last = 0
  for (const m of text.matchAll(URL_RE)) {
    const i = m.index ?? 0
    if (i > last) out.push({ text: text.slice(last, i) })
    const href = m[0].startsWith('www.') ? 'https://' + m[0] : m[0]
    out.push({ text: m[0], href })
    last = i + m[0].length
  }
  if (last < text.length) out.push({ text: text.slice(last) })
  return out
}

export function htmlToText(html: string): string {
  const div = document.createElement('div')
  div.innerHTML = html.replace(/<\/(p|div|li|h\d)>/gi, '</$1>\n').replace(/<br\s*\/?>/gi, '\n')
  return (div.textContent || '').replace(/\n{3,}/g, '\n\n').trim()
}

export function escapeHtml(s: string) {
  return s.replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]!))
}
