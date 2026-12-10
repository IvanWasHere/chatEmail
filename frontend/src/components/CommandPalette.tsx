import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import {
  Inbox, Star, Send, FileEdit, Archive, Trash2, ShieldAlert, Tag, PenSquare, Settings, CheckCheck, RefreshCw, Users, Moon,
  Sun, AtSign, BellOff, Bell, Printer,
} from 'lucide-react'
import { useApp, actions, type ViewKey } from '../store/app'
import { Accounts, Conversations, Notifications, SettingsApi, asSettings } from '../lib/api'
import { fuzzyScore } from '../lib/format'

interface Command { id: string; title: string; hint?: string; icon: ReactNode; run: () => void }

/** ⌘K command palette exposing every action, fuzzy-searched (PRD §6.8). */
export function CommandPalette() {
  const s = useApp()
  const [q, setQ] = useState('')
  const [active, setActive] = useState(0)
  const listRef = useRef<HTMLDivElement>(null)
  const close = () => s.set({ paletteOpen: false })

  const commands = useMemo<Command[]>(() => {
    const go = (view: ViewKey, accountId = '', labelId = '') => () => s.setView({ view, accountId, labelId })
    const out: Command[] = [
      { id: 'compose', title: 'Compose new message', icon: <PenSquare size={15} />, hint: 'c', run: () => s.openComposer({}) },
      { id: 'inbox', title: 'Go to Unified Inbox', icon: <Inbox size={15} />, run: go('inbox') },
      { id: 'starred', title: 'Go to Starred', icon: <Star size={15} />, run: go('starred') },
      { id: 'sent', title: 'Go to Sent', icon: <Send size={15} />, run: go('sent') },
      { id: 'drafts', title: 'Go to Drafts', icon: <FileEdit size={15} />, run: go('drafts') },
      { id: 'archive', title: 'Go to Archive', icon: <Archive size={15} />, run: go('archive') },
      { id: 'spam', title: 'Go to Spam', icon: <ShieldAlert size={15} />, run: go('spam') },
      { id: 'trash', title: 'Go to Trash', icon: <Trash2 size={15} />, run: go('trash') },
      { id: 'contacts', title: 'Open Contacts', icon: <Users size={15} />, run: () => s.setMode('contacts') },
      { id: 'markall', title: 'Mark all as read', icon: <CheckCheck size={15} />, run: () => void Conversations.MarkAllRead(s.view.accountId) },
      { id: 'sync', title: 'Sync all accounts now', icon: <RefreshCw size={15} />, run: () => Accounts.Sync('') },
      { id: 'settings', title: 'Open Settings', icon: <Settings size={15} />, hint: '⌘,', run: () => s.set({ settingsOpen: true, settingsTab: 'accounts' }) },
      { id: 'shortcuts', title: 'Keyboard shortcuts', icon: <Settings size={15} />, run: () => s.set({ settingsOpen: true, settingsTab: 'keyboard' }) },
      { id: 'addaccount', title: 'Add account', icon: <AtSign size={15} />, run: () => s.set({ onboardingOpen: true }) },
      {
        id: 'theme', title: s.settings?.theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode',
        icon: s.settings?.theme === 'dark' ? <Sun size={15} /> : <Moon size={15} />,
        run: () => s.settings && void SettingsApi.Save(asSettings({ ...s.settings, theme: s.settings.theme === 'dark' ? 'light' : 'dark' })).then(s.loadSettings),
      },
      { id: 'dnd1', title: 'Do Not Disturb for 1 hour', icon: <BellOff size={15} />, run: () => void Notifications.TriggerDND(60).then(s.loadSettings) },
      { id: 'dndoff', title: 'Turn off Do Not Disturb', icon: <Bell size={15} />, run: () => void Notifications.TriggerDND(-1).then(s.loadSettings) },
    ]
    if (s.selectedId) {
      out.push(
        { id: 'reply', title: 'Reply', icon: <Send size={15} />, hint: 'r', run: () => void actions.reply('reply') },
        { id: 'print', title: 'Print conversation', icon: <Printer size={15} />, run: () => void Conversations.Print(s.selectedId) },
      )
    }
    for (const a of s.accounts) {
      out.push({ id: 'acc-' + a.id, title: `Switch to ${a.displayName || a.emailAddress}`, hint: a.emailAddress, icon: <span className="w-2.5 h-2.5 rounded-full" style={{ background: a.color }} />, run: go('inbox', a.id) })
    }
    for (const l of s.labels) {
      out.push({ id: 'label-' + l.id, title: `Jump to label: ${l.name}`, icon: <Tag size={15} color={l.color} />, run: go('label', '', l.id) })
    }
    for (const c of s.contacts.slice(0, 300)) {
      const email = c.emailAddresses[0]
      if (!email) continue
      out.push({ id: 'to-' + c.id, title: `Compose to ${c.name || email}`, hint: email, icon: <PenSquare size={15} />, run: () => s.openComposer({ to: [c.name ? `${c.name} <${email}>` : email] }) })
    }
    return out
  }, [s])

  useEffect(() => { void useApp.getState().loadContacts() }, [])

  const results = useMemo(() => {
    if (!q.trim()) return commands.filter(c => !c.id.startsWith('to-')).slice(0, 30)
    return commands
      .map(c => ({ c, score: Math.max(fuzzyScore(q, c.title), c.hint ? fuzzyScore(q, c.hint) - 1 : -1) }))
      .filter(x => x.score >= 0)
      .sort((a, b) => b.score - a.score)
      .slice(0, 30)
      .map(x => x.c)
  }, [q, commands])

  useEffect(() => setActive(0), [q])
  useEffect(() => {
    listRef.current?.querySelector('[data-active="true"]')?.scrollIntoView({ block: 'nearest' })
  }, [active])

  const run = (c: Command) => { close(); c.run() }

  return createPortal(
    <div className="fixed inset-0 z-50 bg-black/15 flex justify-center pt-[14vh] fade-in" onMouseDown={e => { if (e.target === e.currentTarget) close() }}>
      <div className="card w-[560px] max-w-[92vw] h-fit overflow-hidden" role="dialog" aria-label="Command palette">
        <input
          autoFocus
          className="w-full px-4 py-3.5 text-[15px] bg-transparent outline-none border-b border-[var(--border-soft)]"
          placeholder="Type a command, label, account or contact…"
          value={q}
          onChange={e => setQ(e.target.value)}
          onKeyDown={e => {
            if (e.key === 'ArrowDown') { e.preventDefault(); setActive(a => Math.min(a + 1, results.length - 1)) }
            else if (e.key === 'ArrowUp') { e.preventDefault(); setActive(a => Math.max(a - 1, 0)) }
            else if (e.key === 'Enter' && results[active]) { e.preventDefault(); run(results[active]) }
            else if (e.key === 'Escape') { e.preventDefault(); close() }
          }}
          aria-label="Command"
        />
        <div ref={listRef} className="max-h-[50vh] overflow-y-auto p-1.5" role="listbox">
          {results.map((c, i) => (
            <button key={c.id} role="option" aria-selected={i === active} data-active={i === active} className="menu-item !py-2"
              onMouseEnter={() => setActive(i)} onClick={() => run(c)}>
              <span className="w-5 grid place-items-center text-[var(--text-secondary)]">{c.icon}</span>
              <span className="flex-1 truncate">{c.title}</span>
              {c.hint && <span className="text-[11px] text-[var(--text-secondary)] truncate max-w-[200px]">{c.hint}</span>}
            </button>
          ))}
          {!results.length && <div className="px-3 py-6 text-center text-[13px] text-[var(--text-secondary)]">No matching commands</div>}
        </div>
      </div>
    </div>,
    document.body,
  )
}
