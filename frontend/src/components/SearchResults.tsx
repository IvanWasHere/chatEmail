import { useState, type ReactNode } from 'react'
import { Paperclip, MessageSquare, Users, Mail } from 'lucide-react'
import { useApp } from '../store/app'
import { Messages, type SearchResults } from '../lib/api'
import { Avatar } from './Avatar'
import { fileSize, shortTime } from '../lib/format'

/** Renders FTS snippets: the backend marks hits with « » which become <mark>. */
function Highlight({ text }: { text: string }) {
  const parts = text.split(/(«[^»]*»)/g)
  return <>{parts.map((p, i) => p.startsWith('«') ? <mark key={i}>{p.slice(1, -1)}</mark> : <span key={i}>{p}</span>)}</>
}

function Section<T>({ title, icon, items, render }: { title: string; icon: ReactNode; items: T[]; render: (t: T) => ReactNode }) {
  const [all, setAll] = useState(false)
  if (!items.length) return null
  const shown = all ? items : items.slice(0, 5)
  return (
    <div className="pb-2">
      <div className="flex items-center gap-1.5 px-4 pt-3 pb-1 text-[11px] font-semibold uppercase tracking-wide text-[var(--text-secondary)]">
        {icon} {title} <span className="font-normal">({items.length})</span>
        <div className="flex-1" />
        {items.length > 5 && (
          <button className="normal-case font-medium text-[#2a7f62] hover:underline" onClick={() => setAll(!all)}>
            {all ? 'Show less' : 'Show all'}
          </button>
        )}
      </div>
      {shown.map(render)}
    </div>
  )
}

export function SearchResultsView({ results }: { results: SearchResults | null }) {
  const { select, searching, set } = useApp()
  if (!results) return <div className="text-center text-[13px] text-[var(--text-secondary)] py-10">{searching ? 'Searching…' : ''}</div>
  const empty = !results.conversations.length && !results.messages.length && !results.attachments.length && !results.contacts.length
  return (
    <div>
      <div className="px-4 pt-1 text-[11px] text-[var(--text-secondary)]">{searching ? 'Searching…' : `${results.tookMs} ms`}</div>
      {empty && <div className="text-center text-[13px] text-[var(--text-secondary)] py-10">No results</div>}
      <Section title="Conversations" icon={<MessageSquare size={11} />} items={results.conversations} render={c => (
        <button key={c.id} className="w-full text-left px-4 py-2 hover:bg-[var(--bg-surface-alt)] flex gap-2.5 items-center" onClick={() => select(c.id)}>
          <Avatar name={c.counterpartName} email={c.counterparts[0] || ''} size={28} />
          <div className="min-w-0 flex-1">
            <div className="flex gap-2"><span className="truncate flex-1 font-medium">{c.counterpartName || c.counterparts[0]}</span>
              <span className="text-[12px] text-[var(--text-secondary)]">{shortTime(c.lastMessageAt)}</span></div>
            <div className="truncate text-[12px] text-[var(--text-secondary)]">{c.subject}</div>
          </div>
        </button>
      )} />
      <Section title="Messages" icon={<Mail size={11} />} items={results.messages} render={m => (
        <button key={m.messageId} className="w-full text-left px-4 py-2 hover:bg-[var(--bg-surface-alt)]" onClick={() => select(m.conversationId)}>
          <div className="flex gap-2"><span className="truncate flex-1 text-[13px] font-medium">{m.from.name || m.from.email}</span>
            <span className="text-[12px] text-[var(--text-secondary)]">{shortTime(m.sentAt)}</span></div>
          <div className="truncate text-[12px]">{m.subject}</div>
          <div className="text-[12px] text-[var(--text-secondary)] line-clamp-2"><Highlight text={m.snippet} /></div>
        </button>
      )} />
      <Section title="Attachments" icon={<Paperclip size={11} />} items={results.attachments} render={a => (
        <div key={a.id} className="px-4 py-2 hover:bg-[var(--bg-surface-alt)] flex items-center gap-2">
          <Paperclip size={14} className="text-[var(--text-secondary)]" />
          <button className="min-w-0 flex-1 text-left" onClick={() => select(a.conversationId)}>
            <div className="truncate text-[13px]">{a.filename}</div>
            <div className="text-[11px] text-[var(--text-secondary)]">{fileSize(a.sizeBytes)} · {shortTime(a.sentAt)}</div>
          </button>
          <button className="btn btn-ghost text-[12px]" onClick={() => Messages.OpenAttachment(a.id)}>Open</button>
        </div>
      )} />
      <Section title="Contacts" icon={<Users size={11} />} items={results.contacts} render={c => (
        <button key={c.id} className="w-full text-left px-4 py-2 hover:bg-[var(--bg-surface-alt)] flex gap-2.5 items-center"
          onClick={() => { set({ selectedContactId: c.id }); useApp.getState().setMode('contacts') }}>
          <Avatar name={c.name} email={c.emailAddresses[0] || ''} size={28} url={c.avatarUrl} />
          <div className="min-w-0">
            <div className="truncate font-medium">{c.name || c.emailAddresses[0]}</div>
            <div className="truncate text-[12px] text-[var(--text-secondary)]">{c.emailAddresses.join(', ')}</div>
          </div>
        </button>
      )} />
    </div>
  )
}
