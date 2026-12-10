import { useEffect } from 'react'
import { useApp, actions } from '../store/app'
import { Conversations } from '../lib/api'

/** Every remappable single-key action (PRD §6.8). Keys use KeyboardEvent.key values. */
export const SHORTCUTS: { id: string; label: string; key: string }[] = [
  { id: 'next', label: 'Next conversation', key: 'j' },
  { id: 'prev', label: 'Previous conversation', key: 'k' },
  { id: 'open', label: 'Open conversation', key: 'Enter' },
  { id: 'archive', label: 'Archive', key: 'e' },
  { id: 'delete', label: 'Delete', key: '#' },
  { id: 'star', label: 'Star / unstar', key: 's' },
  { id: 'reply', label: 'Reply', key: 'r' },
  { id: 'replyAll', label: 'Reply all', key: 'a' },
  { id: 'forward', label: 'Forward', key: 'f' },
  { id: 'compose', label: 'Compose', key: 'c' },
  { id: 'search', label: 'Focus search', key: '/' },
  { id: 'select', label: 'Select conversation', key: 'x' },
  { id: 'unread', label: 'Mark unread', key: 'u' },
  { id: 'label', label: 'Label conversation', key: 'l' },
  { id: 'close', label: 'Close conversation', key: 'Escape' },
]

export function keyMap(overrides: Record<string, string> | undefined) {
  const map: Record<string, string> = {}
  for (const s of SHORTCUTS) map[overrides?.[s.id] || s.key] = s.id
  return map
}

function typingTarget(e: KeyboardEvent) {
  const el = e.target as HTMLElement | null
  if (!el) return false
  return el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName)
}

export function useShortcuts() {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const s = useApp.getState()
      // Command palette: Cmd+K / Ctrl+K works everywhere.
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        s.set({ paletteOpen: !s.paletteOpen })
        return
      }
      if ((e.metaKey || e.ctrlKey) && e.key === ',') {
        e.preventDefault()
        s.set({ settingsOpen: true })
        return
      }
      if (e.metaKey || e.ctrlKey || e.altKey) return
      if (typingTarget(e) || s.paletteOpen || s.settingsOpen || s.onboardingOpen) return
      if (s.composer && s.settings?.composerMode === 'modal') return
      const id = keyMap(s.settings?.shortcuts)[e.key]
      if (!id) return
      const list = s.searchResults ? s.searchResults.conversations : s.conversations
      const idx = list.findIndex(c => c.id === s.selectedId)
      const target = s.checked.length ? s.checked : s.selectedId ? [s.selectedId] : []
      e.preventDefault()
      switch (id) {
        case 'next': {
          const n = list[Math.min(idx + 1, list.length - 1)]
          if (n) void s.select(n.id)
          break
        }
        case 'prev': {
          const n = list[Math.max(idx - 1, 0)]
          if (n) void s.select(n.id)
          break
        }
        case 'open':
          if (!s.selectedId && list[0]) void s.select(list[0].id)
          document.getElementById('chat-scroll')?.focus()
          break
        case 'archive': void actions.archive(target); break
        case 'delete': void actions.trash(target); break
        case 'star': void actions.star(target); break
        case 'reply': void actions.reply('reply'); break
        case 'replyAll': void actions.reply('replyAll'); break
        case 'forward': void actions.reply('forward'); break
        case 'compose': s.openComposer({}); break
        case 'search': document.getElementById('global-search')?.focus(); break
        case 'select': if (s.selectedId) s.toggleChecked(s.selectedId); break
        case 'unread':
          if (target.length) void Conversations.MarkRead(target, false).then(() => s.select(''))
          break
        case 'label': {
          const btn = Array.from(document.querySelectorAll('footer button')).find(b => b.textContent?.includes('Label')) as HTMLElement | undefined
          btn?.click()
          break
        }
        case 'close':
          if (s.checked.length) s.clearChecked()
          else void s.select('')
          break
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])
}
