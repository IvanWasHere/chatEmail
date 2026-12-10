import { useEffect, useRef, useState } from 'react'
import { X } from 'lucide-react'
import { Contacts, type Contact } from '../lib/api'
import { Avatar } from './Avatar'

const EMAIL_RE = /[^\s@<>,;]+@[^\s@<>,;]+\.[^\s@<>,;]+/

function emailOf(s: string) {
  return (s.match(/<([^>]+)>/)?.[1] ?? s).trim().toLowerCase()
}
function labelOf(s: string) {
  const m = s.match(/^\s*"?([^"<]+?)"?\s*</)
  return m ? m[1] : s
}

/** Address field with chips and contact autocomplete (recent contacts first). */
export function RecipientInput({ label, value, onChange, autoFocus }: {
  label: string; value: string[]; onChange: (v: string[]) => void; autoFocus?: boolean
}) {
  const [text, setText] = useState('')
  const [suggestions, setSuggestions] = useState<Contact[]>([])
  const [active, setActive] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    const q = text.trim()
    if (!q) return setSuggestions([])
    let cancelled = false
    const id = window.setTimeout(async () => {
      const res = await Contacts.Search(q)
      if (!cancelled) {
        const taken = new Set(value.map(emailOf))
        setSuggestions(res.filter(c => c.emailAddresses.some(e => !taken.has(e))).slice(0, 6))
        setActive(0)
      }
    }, 120)
    return () => { cancelled = true; window.clearTimeout(id) }
  }, [text, value])

  const add = (s: string) => {
    const v = s.trim().replace(/[,;]$/, '')
    if (!v) return
    if (!value.some(x => emailOf(x) === emailOf(v))) onChange([...value, v])
    setText('')
    setSuggestions([])
  }
  const pick = (c: Contact) => {
    const email = c.emailAddresses[0]
    add(c.name && !/[",<>]/.test(c.name) ? `${c.name} <${email}>` : email)
  }

  return (
    <div className="relative flex items-start gap-2 px-4 py-1.5 border-b border-[var(--border-soft)]">
      <span className="text-[12px] text-[var(--text-secondary)] w-10 pt-1.5 shrink-0">{label}</span>
      <div className="flex flex-wrap gap-1 flex-1 min-w-0" onClick={() => inputRef.current?.focus()}>
        {value.map(v => (
          <span key={v} className={`chip !py-0.5 ${EMAIL_RE.test(v) ? '' : '!border-[var(--accent-secondary)]'}`} title={v}>
            {labelOf(v)}
            <button aria-label={`Remove ${v}`} onClick={() => onChange(value.filter(x => x !== v))}><X size={11} /></button>
          </span>
        ))}
        <input
          ref={inputRef}
          autoFocus={autoFocus}
          className="flex-1 min-w-[120px] bg-transparent outline-none text-[13px] py-1"
          value={text}
          aria-label={label}
          onChange={e => {
            const v = e.target.value
            if (/[,;]$/.test(v)) add(v)
            else setText(v)
          }}
          onKeyDown={e => {
            if (suggestions.length && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
              e.preventDefault()
              setActive(a => (a + (e.key === 'ArrowDown' ? 1 : -1) + suggestions.length) % suggestions.length)
            } else if (e.key === 'Enter' || e.key === 'Tab') {
              if (suggestions.length) { e.preventDefault(); pick(suggestions[active]) }
              else if (text.trim()) { e.preventDefault(); add(text) }
            } else if (e.key === 'Backspace' && !text && value.length) {
              onChange(value.slice(0, -1))
            }
          }}
          onBlur={() => window.setTimeout(() => { if (text.trim()) add(text) }, 150)}
          onPaste={e => {
            const t = e.clipboardData.getData('text')
            if (/[,;\n]/.test(t)) {
              e.preventDefault()
              const parts = t.split(/[,;\n]+/).map(s => s.trim()).filter(Boolean)
              onChange([...value, ...parts.filter(p => !value.includes(p))])
            }
          }}
        />
      </div>
      {suggestions.length > 0 && (
        <div className="menu absolute left-14 top-full mt-1 w-[320px]" role="listbox">
          {suggestions.map((c, i) => (
            <button key={c.id} role="option" aria-selected={i === active} data-active={i === active} className="menu-item"
              onMouseDown={e => { e.preventDefault(); pick(c) }}>
              <Avatar name={c.name} email={c.emailAddresses[0]} size={24} url={c.avatarUrl} />
              <div className="min-w-0">
                <div className="truncate text-[13px]">{c.name || c.emailAddresses[0]}</div>
                {c.name && <div className="truncate text-[11px] text-[var(--text-secondary)]">{c.emailAddresses[0]}</div>}
              </div>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
