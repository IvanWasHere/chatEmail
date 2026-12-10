import { memo, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import {
  Archive, ArchiveRestore, Check, CheckCheck, Forward, GitMerge, MailOpen, Mail, Paperclip, Reply, ReplyAll,
  Search as SearchIcon, ShieldAlert, Star, Tag, Trash2, X, FileEdit, Clock,
} from 'lucide-react'
import { useApp, actions } from '../store/app'
import { Conversations, Messages, errMsg, type Conversation, type Draft } from '../lib/api'
import { Avatar } from './Avatar'
import { Popover, MenuItem, MenuDivider } from './Popover'
import { LabelMenu } from './LabelMenu'
import { SearchResultsView } from './SearchResults'
import { shortTime } from '../lib/format'
import { useLayout } from '../store/layout'
import { ResizeHandle } from './ResizeHandle'

const VIEW_TITLES: Record<string, string> = {
  inbox: 'Inbox', sent: 'Sent', drafts: 'Drafts', archive: 'Archive', starred: 'Starred', spam: 'Spam', trash: 'Trash', all: 'All mail',
}

export function ConversationList() {
  const { t } = useTranslation()
  const s = useApp()
  const { conversations, view, checked, accounts, labels, searchText, searchFilters, searchResults } = s
  const searchRef = useRef<HTMLInputElement>(null)
  const debounce = useRef<number>(0)
  const [labelAnchor, setLabelAnchor] = useState<HTMLElement | null>(null)
  const [standaloneDrafts, setStandaloneDrafts] = useState<Draft[]>([])
  const width = useLayout(s => s.widths.list)

  const title = view.view === 'label'
    ? labels.find(l => l.id === view.labelId)?.name ?? 'Label'
    : (view.accountId ? `${accounts.find(a => a.id === view.accountId)?.displayName || accounts.find(a => a.id === view.accountId)?.emailAddress} · ` : '') +
      t(`views.${view.view}`, VIEW_TITLES[view.view])

  useEffect(() => {
    if (view.view !== 'drafts') return setStandaloneDrafts([])
    void Messages.ListDrafts().then(ds => setStandaloneDrafts(ds.filter(d => !d.conversationId && (!view.accountId || d.accountId === view.accountId))))
  }, [view, conversations])

  const onSearch = (v: string) => {
    s.setSearchText(v)
    window.clearTimeout(debounce.current)
    debounce.current = window.setTimeout(() => void useApp.getState().runSearch(), 180)
  }
  const searchActive = !!(searchText.trim() || searchFilters.from || searchFilters.hasAttachment || searchFilters.range || searchFilters.accountId || searchFilters.labelId)
  const allChecked = checked.length > 0 && checked.length === conversations.length

  const mergeChecked = async () => {
    if (checked.length < 2) return
    // Merge into the most recent one.
    const sorted = conversations.filter(c => checked.includes(c.id)).sort((a, b) => b.lastMessageAt - a.lastMessageAt)
    try {
      await Conversations.Merge(sorted[0].id, sorted.slice(1).map(c => c.id))
      s.clearChecked()
      s.toast(t('list.merged', 'Conversations merged'), 'success')
      void s.select(sorted[0].id)
    } catch (e) { s.toast(errMsg(e), 'error') }
  }

  const inRecoverable = ['trash', 'spam', 'archive'].includes(view.view)

  return (
    <section className="relative shrink-0 h-full flex flex-col border-r border-[var(--border-soft)] bg-[var(--bg-app)]" style={{ width }} aria-label="Conversations">
      <ResizeHandle pane="list" label="Resize conversation list" />
      <div className="drag h-12 shrink-0 flex items-end px-4 pb-1">
        <h1 className="text-[16px] font-semibold truncate no-drag">{searchActive ? t('search.title', 'Search') : title}</h1>
      </div>
      <div className="px-3 pb-2 space-y-2">
        <div className="relative">
          <SearchIcon size={14} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-secondary)]" />
          <input
            id="global-search"
            ref={searchRef}
            className="input pl-8 pr-8"
            placeholder={t('search.placeholder', 'Search mail, attachments, contacts  ( / )')}
            value={searchText}
            onChange={e => onSearch(e.target.value)}
            onKeyDown={e => {
              if (e.key === 'Escape') { onSearch(''); s.set({ searchFilters: { accountId: '', labelId: '', from: '', range: '', hasAttachment: false }, searchResults: null }); (e.target as HTMLInputElement).blur() }
            }}
            aria-label="Search"
          />
          {searchActive && (
            <button className="absolute right-2 top-1/2 -translate-y-1/2 text-[var(--text-secondary)]" aria-label="Clear search"
              onClick={() => { onSearch(''); s.set({ searchFilters: { accountId: '', labelId: '', from: '', range: '', hasAttachment: false }, searchResults: null }) }}>
              <X size={14} />
            </button>
          )}
        </div>
        {(searchActive || searchRef.current === document.activeElement) && <SearchFilterChips />}
      </div>

      {checked.length > 0 && !searchActive && (
        <div className="mx-3 mb-2 card px-2 py-1 flex items-center gap-0.5 fade-in">
          <button className="btn btn-ghost btn-square" title="Select all" aria-label="Select all"
            onClick={() => s.set({ checked: allChecked ? [] : conversations.map(c => c.id) })}>
            <CheckCheck size={15} />
          </button>
          <span className="text-[12px] text-[var(--text-secondary)] px-1">{checked.length}</span>
          <div className="flex-1" />
          {inRecoverable ? (
            <button className="btn btn-ghost btn-square" title="Move to Inbox" onClick={() => actions.restore(checked)}><ArchiveRestore size={15} /></button>
          ) : (
            <button className="btn btn-ghost btn-square" title="Archive (e)" onClick={() => actions.archive(checked)}><Archive size={15} /></button>
          )}
          <button className="btn btn-ghost btn-square" title="Delete (#)" onClick={() => actions.trash(checked)}><Trash2 size={15} /></button>
          <button className="btn btn-ghost btn-square" title="Mark read" onClick={() => actions.markRead(checked, true)}><MailOpen size={15} /></button>
          <button className="btn btn-ghost btn-square" title="Mark unread" onClick={() => actions.markRead(checked, false)}><Mail size={15} /></button>
          <button className="btn btn-ghost btn-square" title="Star (s)" onClick={() => actions.star(checked)}><Star size={15} /></button>
          <button className="btn btn-ghost btn-square" title="Label" onClick={e => setLabelAnchor(e.currentTarget)}><Tag size={15} /></button>
          {checked.length > 1 && <button className="btn btn-ghost btn-square" title="Merge conversations" onClick={mergeChecked}><GitMerge size={15} /></button>}
          <button className="btn btn-ghost btn-square" title="Clear selection" onClick={() => s.clearChecked()}><X size={15} /></button>
          <LabelMenu anchor={labelAnchor} onClose={() => setLabelAnchor(null)} convIds={checked} />
        </div>
      )}

      <div className="flex-1 overflow-y-auto" role="listbox" aria-label="Conversation list" id="conversation-list" tabIndex={0}>
        {searchActive ? (
          <SearchResultsView results={searchResults} />
        ) : (
          <>
            {standaloneDrafts.map(d => <StandaloneDraftRow key={d.id} d={d} />)}
            {conversations.map(c => <Row key={c.id} c={c} />)}
            {!conversations.length && !standaloneDrafts.length && !s.listLoading && (
              <div className="text-center text-[var(--text-secondary)] text-[13px] py-16 px-6">
                <div className="text-3xl mb-2">🌿</div>
                {view.view === 'inbox' ? t('list.emptyInbox', 'All caught up. Enjoy the calm.') : t('list.empty', 'Nothing here.')}
              </div>
            )}
          </>
        )}
      </div>
    </section>
  )
}

function StandaloneDraftRow({ d }: { d: Draft }) {
  const openComposer = useApp(s => s.openComposer)
  return (
    <button className="w-full text-left px-4 py-3 border-b border-[var(--border-soft)] hover:bg-[var(--bg-surface-alt)] flex gap-3"
      onClick={() => openComposer(d)}>
      <div className="w-8 h-8 rounded-full grid place-items-center border-[1.5px] border-dashed border-[var(--accent-primary-strong)] shrink-0">
        {d.status === 'scheduled' ? <Clock size={14} /> : <FileEdit size={14} />}
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex justify-between gap-2">
          <span className="truncate font-medium">{d.to.join(', ') || '(no recipients)'}</span>
          <span className="text-[12px] text-[var(--text-secondary)] shrink-0">{shortTime(d.updatedAt)}</span>
        </div>
        <div className="truncate text-[12px] text-[var(--text-secondary)]">
          <span className="text-[var(--accent-secondary)] font-medium">{d.status === 'scheduled' ? 'Scheduled' : d.status === 'failed' ? 'Failed' : 'Draft'}</span>
          {' · '}{d.subject || '(no subject)'}
        </div>
      </div>
    </button>
  )
}

export function SearchFilterChips() {
  const { searchFilters: f, setSearchFilters, accounts, labels } = useApp()
  const [fromOpen, setFromOpen] = useState(false)
  return (
    <div className="flex flex-wrap gap-1.5">
      {accounts.length > 1 && (
        <select className="chip" data-on={!!f.accountId} value={f.accountId} onChange={e => setSearchFilters({ accountId: e.target.value })} aria-label="Account filter">
          <option value="">All accounts</option>
          {accounts.map(a => <option key={a.id} value={a.id}>{a.displayName || a.emailAddress}</option>)}
        </select>
      )}
      {labels.length > 0 && (
        <select className="chip" data-on={!!f.labelId} value={f.labelId} onChange={e => setSearchFilters({ labelId: e.target.value })} aria-label="Label filter">
          <option value="">Any label</option>
          {labels.map(l => <option key={l.id} value={l.id}>{l.name}</option>)}
        </select>
      )}
      <select className="chip" data-on={!!f.range} value={f.range} onChange={e => setSearchFilters({ range: e.target.value as typeof f.range })} aria-label="Date range">
        <option value="">Any time</option>
        <option value="7d">Past week</option>
        <option value="30d">Past month</option>
        <option value="1y">Past year</option>
      </select>
      <button className="chip" data-on={f.hasAttachment} onClick={() => setSearchFilters({ hasAttachment: !f.hasAttachment })}>
        <Paperclip size={11} /> Has attachment
      </button>
      {fromOpen || f.from ? (
        <input autoFocus className="chip outline-none w-36" data-on={!!f.from} placeholder="From…" value={f.from}
          onChange={e => setSearchFilters({ from: e.target.value })} onBlur={() => setFromOpen(false)} aria-label="From filter" />
      ) : (
        <button className="chip" onClick={() => setFromOpen(true)}>From…</button>
      )}
    </div>
  )
}

const Row = memo(function Row({ c }: { c: Conversation }) {
  const selected = useApp(s => s.selectedId === c.id)
  const checked = useApp(s => s.checked.includes(c.id))
  const anyChecked = useApp(s => s.checked.length > 0)
  const account = useApp(s => s.accounts.find(a => a.id === c.accountId))
  const multiAccount = useApp(s => s.accounts.length > 1)
  const labels = useApp(s => s.labels)
  const select = useApp(s => s.select)
  const toggleChecked = useApp(s => s.toggleChecked)
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null)
  const [labelAnchor, setLabelAnchor] = useState<{ x: number; y: number } | null>(null)
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (selected) ref.current?.scrollIntoView({ block: 'nearest' })
  }, [selected])

  const name = c.counterpartName || c.counterparts[0] || '(no recipient)'
  const others = c.counterparts.length > 1 ? ` +${c.counterparts.length - 1}` : ''
  const unread = c.unreadCount > 0
  const rowLabels = labels.filter(l => c.labelIds.includes(l.id))
  const ids = [c.id]

  return (
    <div
      ref={ref}
      role="option"
      aria-selected={selected}
      data-conv-id={c.id}
      className={`group relative flex gap-2.5 pl-2 pr-4 py-3 border-b border-[var(--border-soft)] cursor-default transition-colors ${
        selected ? 'bg-[color-mix(in_srgb,var(--accent-primary)_35%,var(--bg-app))]' : checked ? 'bg-[var(--bg-surface-alt)]' : 'hover:bg-[var(--bg-surface-alt)]'
      }`}
      onClick={e => {
        if (e.metaKey || e.ctrlKey) toggleChecked(c.id)
        else void select(c.id)
      }}
      onContextMenu={e => { e.preventDefault(); setMenu({ x: e.clientX, y: e.clientY }) }}
    >
      {/* Unread indicator: 8px coral dot left of the avatar (PRD §9.4) */}
      <div className="w-3 flex items-start pt-3 justify-center shrink-0">
        {unread && <span className="w-2 h-2 rounded-full bg-[var(--accent-secondary)]" aria-label="Unread" />}
      </div>
      <div className="relative shrink-0" onClick={e => { e.stopPropagation(); toggleChecked(c.id) }}>
        {checked || anyChecked ? (
          <div className={`w-8 h-8 rounded-full grid place-items-center border ${checked ? 'bg-[var(--accent-primary-strong)] border-transparent' : 'border-[var(--border-soft)] bg-[var(--bg-surface)]'}`}
            role="checkbox" aria-checked={checked}>
            {checked && <Check size={16} className="text-white" />}
          </div>
        ) : (
          <div className="group-hover:hidden"><Avatar name={c.counterpartName} email={c.counterparts[0] || ''} /></div>
        )}
        {!checked && !anyChecked && (
          <div className="hidden group-hover:grid w-8 h-8 rounded-full place-items-center border border-[var(--border-soft)] bg-[var(--bg-surface)]" role="checkbox" aria-checked={false} aria-label="Select" />
        )}
        {multiAccount && account && (
          <span className="absolute -bottom-0.5 -right-0.5 w-3 h-3 rounded-full ring-2 ring-[var(--bg-app)]" style={{ background: account.color }} title={account.emailAddress} />
        )}
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex items-baseline gap-2">
          <span className={`truncate flex-1 ${unread ? 'font-semibold' : ''}`}>{name}<span className="text-[var(--text-secondary)] font-normal">{others}</span></span>
          {c.messageCount > 1 && <span className="text-[11px] text-[var(--text-secondary)]">{c.messageCount}</span>}
          <span className={`text-[12px] shrink-0 ${unread ? 'text-[var(--text-primary)] font-medium' : 'text-[var(--text-secondary)]'}`}>{shortTime(c.lastMessageAt)}</span>
        </div>
        <div className={`truncate text-[13px] ${unread ? 'text-[var(--text-primary)]' : 'text-[var(--text-secondary)]'}`}>{c.subject || '(no subject)'}</div>
        <div className="flex items-center gap-1.5">
          <span className="truncate flex-1 text-[12px] text-[var(--text-secondary)]">
            {c.hasDraft && <span className="text-[var(--accent-secondary)] font-medium">Draft · </span>}
            {c.lastDirection === 'outbound' && 'You: '}{c.snippet}
          </span>
          {rowLabels.map(l => <span key={l.id} className="w-2 h-2 rounded-full shrink-0" style={{ background: l.color }} title={l.name} />)}
          {c.hasAttachment && <Paperclip size={12} className="text-[var(--text-secondary)] shrink-0" aria-label="Has attachment" />}
          <button
            className={`shrink-0 ${c.starred ? 'text-[#E8B400]' : 'text-[var(--text-secondary)] opacity-0 group-hover:opacity-100'}`}
            aria-label={c.starred ? 'Unstar' : 'Star'}
            onClick={e => { e.stopPropagation(); void actions.star(ids, !c.starred) }}
          >
            <Star size={13} fill={c.starred ? 'currentColor' : 'none'} />
          </button>
        </div>
      </div>

      <Popover anchor={menu} open={!!menu} onClose={() => setMenu(null)}>
        <MenuItem icon={<Reply size={14} />} shortcut="r" onClick={() => { setMenu(null); void actions.reply('reply', c.id) }}>Reply</MenuItem>
        <MenuItem icon={<ReplyAll size={14} />} shortcut="a" onClick={() => { setMenu(null); void actions.reply('replyAll', c.id) }}>Reply all</MenuItem>
        <MenuItem icon={<Forward size={14} />} shortcut="f" onClick={() => { setMenu(null); void actions.reply('forward', c.id) }}>Forward</MenuItem>
        <MenuDivider />
        <MenuItem icon={unread ? <MailOpen size={14} /> : <Mail size={14} />} onClick={() => { setMenu(null); void actions.markRead(ids, unread) }}>
          {unread ? 'Mark as read' : 'Mark as unread'}
        </MenuItem>
        <MenuItem icon={<Star size={14} />} shortcut="s" onClick={() => { setMenu(null); void actions.star(ids, !c.starred) }}>{c.starred ? 'Unstar' : 'Star'}</MenuItem>
        <MenuItem icon={<Tag size={14} />} onClick={() => { setLabelAnchor(menu); setMenu(null) }}>Label…</MenuItem>
        <MenuDivider />
        {c.archived || c.trashed || c.spam
          ? <MenuItem icon={<ArchiveRestore size={14} />} onClick={() => { setMenu(null); void actions.restore(ids) }}>Move to Inbox</MenuItem>
          : <MenuItem icon={<Archive size={14} />} shortcut="e" onClick={() => { setMenu(null); void actions.archive(ids) }}>Archive</MenuItem>}
        {!c.spam && <MenuItem icon={<ShieldAlert size={14} />} onClick={() => { setMenu(null); void actions.spam(ids) }}>Report spam</MenuItem>}
        <MenuItem icon={<Trash2 size={14} />} shortcut="#" danger onClick={() => { setMenu(null); void actions.trash(ids) }}>
          {c.trashed ? 'Delete forever' : 'Delete'}
        </MenuItem>
      </Popover>
      <LabelMenu anchor={labelAnchor} onClose={() => setLabelAnchor(null)} convIds={ids} />
    </div>
  )
})
