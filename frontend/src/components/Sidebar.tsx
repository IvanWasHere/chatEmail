import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import {
  Archive, ChevronDown, ChevronRight, FileEdit, Inbox, Loader2, PenSquare, RefreshCw, Send, Settings,
  ShieldAlert, Star, Tag, Trash2, Users, WifiOff, AlertTriangle, BellOff,
} from 'lucide-react'
import { useApp, type ViewKey } from '../store/app'
import { Accounts } from '../lib/api'
import { useLayout } from '../store/layout'
import { ResizeHandle } from './ResizeHandle'
import logo from '../assets/logo.png'
import type { Label } from '../lib/api'

function NavItem({ icon, label, active, count, onClick, color, indent = 0 }: {
  icon: React.ReactNode; label: string; active: boolean; count?: number; onClick: () => void; color?: string; indent?: number
}) {
  return (
    <button
      onClick={onClick}
      aria-current={active ? 'page' : undefined}
      className={`no-drag w-full flex items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-[13px] text-left transition-colors ${
        active ? 'bg-[var(--accent-primary)] text-[#1F2A23] font-medium' : 'hover:bg-[color-mix(in_srgb,var(--accent-primary)_25%,transparent)]'
      }`}
      style={{ paddingLeft: 10 + indent * 14 }}
    >
      <span className="w-4 h-4 grid place-items-center shrink-0" style={color ? { color } : undefined}>{icon}</span>
      <span className="flex-1 truncate">{label}</span>
      {!!count && <span className={`text-[11px] font-semibold ${active ? '' : 'text-[var(--text-secondary)]'}`}>{count}</span>}
    </button>
  )
}

function LabelTree({ labels, parent, depth }: { labels: Label[]; parent: string; depth: number }) {
  const view = useApp(s => s.view)
  const setView = useApp(s => s.setView)
  const mode = useApp(s => s.mode)
  return (
    <>
      {labels.filter(l => l.parentId === parent).map(l => (
        <div key={l.id}>
          <NavItem
            icon={<span className="w-2.5 h-2.5 rounded-full" style={{ background: l.color }} />}
            label={l.name}
            count={l.unreadCount}
            indent={depth}
            active={mode === 'mail' && view.view === 'label' && view.labelId === l.id}
            onClick={() => setView({ view: 'label', labelId: l.id, accountId: '' })}
          />
          <LabelTree labels={labels} parent={l.id} depth={depth + 1} />
        </div>
      ))}
    </>
  )
}

export function Sidebar() {
  const { t } = useTranslation()
  const { accounts, labels, counts, view, setView, mode, setMode, statuses, openComposer, settings } = useApp()
  const set = useApp(s => s.set)
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})
  const width = useLayout(s => s.widths.sidebar)

  const is = (v: ViewKey, acc = '') => mode === 'mail' && view.view === v && view.accountId === acc
  const go = (v: ViewKey, acc = '') => setView({ view: v, accountId: acc, labelId: '' })
  const dndOn = settings && (settings.dnd || settings.dndUntil > Date.now())

  const byAccount = accounts.map(a => ({ a, labels: labels.filter(l => l.accountId === a.id) }))
  const globalLabels = labels.filter(l => !l.accountId)

  return (
    <aside className="relative shrink-0 h-full flex flex-col bg-[var(--bg-surface-alt)] border-r border-[var(--border-soft)]" style={{ width }} aria-label="Mailboxes">
      <ResizeHandle pane="sidebar" label="Resize sidebar" />
      <div className="drag h-12 shrink-0" />
      <div className="px-3 pb-3">
        <button className="btn btn-primary w-full justify-center py-2.5 no-drag" onClick={() => openComposer({})}>
          <PenSquare size={16} /> {t('sidebar.compose', 'Compose')}
        </button>
      </div>
      <nav className="flex-1 overflow-y-auto px-2 pb-3 space-y-0.5">
        <NavItem icon={<Inbox size={16} />} label={t('sidebar.unified', 'Unified Inbox')} count={counts.inbox} active={is('inbox')} onClick={() => go('inbox')} />
        <NavItem icon={<Star size={16} />} label={t('sidebar.starred', 'Starred')} active={is('starred')} onClick={() => go('starred')} />
        <NavItem icon={<Send size={16} />} label={t('sidebar.sent', 'Sent')} active={is('sent')} onClick={() => go('sent')} />
        <NavItem icon={<FileEdit size={16} />} label={t('sidebar.drafts', 'Drafts')} count={counts.drafts} active={is('drafts')} onClick={() => go('drafts')} />
        <NavItem icon={<Archive size={16} />} label={t('sidebar.archive', 'Archive')} active={is('archive')} onClick={() => go('archive')} />
        <NavItem icon={<ShieldAlert size={16} />} label={t('sidebar.spam', 'Spam')} active={is('spam')} onClick={() => go('spam')} />
        <NavItem icon={<Trash2 size={16} />} label={t('sidebar.trash', 'Trash')} active={is('trash')} onClick={() => go('trash')} />

        <div className="pt-4 pb-1 px-2.5 text-[11px] font-semibold uppercase tracking-wide text-[var(--text-secondary)]">
          {t('sidebar.accounts', 'Accounts')}
        </div>
        {byAccount.map(({ a, labels: accLabels }) => {
          const open = expanded[a.id] ?? accounts.length <= 2
          const st = statuses[a.id]
          return (
            <div key={a.id}>
              <div className="flex items-center group">
                <button className="no-drag p-1 text-[var(--text-secondary)]" aria-label={open ? 'Collapse' : 'Expand'}
                  onClick={() => setExpanded({ ...expanded, [a.id]: !open })}>
                  {open ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                </button>
                <div className="flex-1 min-w-0">
                  <NavItem
                    icon={<span className="w-2.5 h-2.5 rounded-full" style={{ background: a.color }} />}
                    label={a.displayName || a.emailAddress}
                    count={counts['inbox:' + a.id]}
                    active={is('inbox', a.id)}
                    onClick={() => go('inbox', a.id)}
                  />
                </div>
                <span className="w-5 grid place-items-center" title={st?.message}>
                  {st?.state === 'syncing' && <Loader2 size={13} className="animate-spin text-[var(--text-secondary)]" />}
                  {st?.state === 'offline' && <WifiOff size={13} className="text-[var(--text-secondary)]" />}
                  {st?.state === 'error' && <AlertTriangle size={13} className="text-[var(--accent-secondary)]" />}
                </span>
              </div>
              {open && (
                <div className="ml-4">
                  <NavItem icon={<Send size={14} />} label={t('sidebar.sent', 'Sent')} active={is('sent', a.id)} onClick={() => go('sent', a.id)} />
                  <NavItem icon={<FileEdit size={14} />} label={t('sidebar.drafts', 'Drafts')} active={is('drafts', a.id)} onClick={() => go('drafts', a.id)} />
                  <NavItem icon={<Archive size={14} />} label={t('sidebar.archive', 'Archive')} active={is('archive', a.id)} onClick={() => go('archive', a.id)} />
                  {st?.state === 'syncing' && st.total > 0 && (
                    <div className="px-3 py-1">
                      <div className="h-1 rounded bg-[var(--border-soft)] overflow-hidden">
                        <div className="h-full bg-[var(--accent-primary-strong)] transition-all" style={{ width: `${Math.round((st.fetched / st.total) * 100)}%` }} />
                      </div>
                      <div className="text-[11px] text-[var(--text-secondary)] mt-1">{st.fetched} / {st.total}</div>
                    </div>
                  )}
                  {accLabels.length > 0 && <LabelTree labels={accLabels} parent="" depth={0} />}
                </div>
              )}
            </div>
          )
        })}
        {accounts.length < 5 && (
          <button className="no-drag w-full text-left px-2.5 py-1.5 text-[12px] text-[var(--text-secondary)] hover:underline"
            onClick={() => set({ onboardingOpen: true })}>
            + {t('sidebar.addAccount', 'Add account')}
          </button>
        )}

        {globalLabels.length > 0 && (
          <>
            <div className="pt-4 pb-1 px-2.5 text-[11px] font-semibold uppercase tracking-wide text-[var(--text-secondary)] flex items-center gap-1">
              <Tag size={11} /> {t('sidebar.labels', 'Labels')}
            </div>
            <LabelTree labels={globalLabels} parent="" depth={0} />
          </>
        )}

        <div className="pt-4">
          <NavItem icon={<Users size={16} />} label={t('sidebar.contacts', 'Contacts')} active={mode === 'contacts'} onClick={() => setMode('contacts')} />
        </div>
      </nav>
      <div className="px-3 py-2 border-t border-[var(--border-soft)] flex items-center gap-1">
        <button className="btn btn-ghost btn-square no-drag" title={t('sidebar.settings', 'Settings')} aria-label="Settings"
          onClick={() => set({ settingsOpen: true, settingsTab: 'accounts' })}>
          <Settings size={16} />
        </button>
        <button className="btn btn-ghost btn-square no-drag" title={t('sidebar.sync', 'Sync now')} aria-label="Sync now" onClick={() => Accounts.Sync('')}>
          <RefreshCw size={16} />
        </button>
        {dndOn && (
          <button className="btn btn-ghost btn-square no-drag" title="Do Not Disturb is on" onClick={() => set({ settingsOpen: true, settingsTab: 'notifications' })}>
            <BellOff size={16} />
          </button>
        )}
        <div className="flex-1" />
        <span className="text-[11px] text-[var(--text-secondary)] flex items-center gap-1"><img src={logo} alt="" className="w-4 h-4" /> chatMail</span>
      </div>
    </aside>
  )
}
