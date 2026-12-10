import { Fragment, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import {
  Archive, ArchiveRestore, ArrowLeft, Forward, MoreVertical, Printer, Reply, ReplyAll, ShieldAlert, Star, Tag, Trash2, Mail, Loader2,
} from 'lucide-react'
import { useApp, actions } from '../store/app'
import { Conversations, errMsg } from '../lib/api'
import { Bubble, DraftBubble } from './Bubble'
import { AvatarStack } from './Avatar'
import { LabelMenu } from './LabelMenu'
import { Popover, MenuItem, MenuDivider } from './Popover'
import { chipTime, relativeAgo } from '../lib/format'

const HOUR = 3600_000

export function ChatView() {
  const { t } = useTranslation()
  const { conv, convLoading, selectedId, labels, accounts, scrollPositions, settings, toast } = useApp()
  const scrollRef = useRef<HTMLDivElement>(null)
  const [labelAnchor, setLabelAnchor] = useState<HTMLElement | null>(null)
  const [menuAnchor, setMenuAnchor] = useState<HTMLElement | null>(null)
  const [loadingOlder, setLoadingOlder] = useState(false)
  const lastConvId = useRef('')
  const lastCount = useRef(0)
  const olderAnchor = useRef<number | null>(null)
  const contentRef = useRef<HTMLDivElement>(null)
  // True while the user is reading the newest messages; images and HTML frames that finish
  // loading later then keep the view pinned to the bottom instead of pushing it up.
  const stickBottom = useRef(true)

  useEffect(() => {
    const el = scrollRef.current
    const content = contentRef.current
    if (!el || !content) return
    const onScroll = () => { stickBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80 }
    const ro = new ResizeObserver(() => { if (stickBottom.current) el.scrollTop = el.scrollHeight })
    el.addEventListener('scroll', onScroll, { passive: true })
    ro.observe(content)
    return () => { el.removeEventListener('scroll', onScroll); ro.disconnect() }
  }, [conv?.conversation.id])

  // Scroll: restore per-conversation position, follow new messages, keep place when loading older.
  useLayoutEffect(() => {
    const el = scrollRef.current
    if (!el || !conv) return
    const id = conv.conversation.id
    const count = conv.messages.length + conv.drafts.length
    if (id !== lastConvId.current) {
      lastConvId.current = id
      const saved = scrollPositions[id]
      el.scrollTop = saved !== undefined ? saved : el.scrollHeight
      stickBottom.current = saved === undefined
    } else if (olderAnchor.current !== null) {
      el.scrollTop = el.scrollHeight - olderAnchor.current
      olderAnchor.current = null
    } else if (count > lastCount.current) {
      const nearBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 240
      if (nearBottom || conv.messages[conv.messages.length - 1]?.direction === 'outbound') el.scrollTop = el.scrollHeight
    }
    lastCount.current = count
  }, [conv, scrollPositions])

  // Auto mark-as-read after the configured delay (PRD §7.2: 3 s).
  useEffect(() => {
    if (!conv || conv.conversation.unreadCount === 0) return
    const id = conv.conversation.id
    const delay = (settings?.markReadDelaySec ?? 3) * 1000
    const timer = window.setTimeout(() => {
      if (useApp.getState().selectedId === id && document.hasFocus()) void Conversations.MarkRead([id], true)
    }, delay)
    return () => window.clearTimeout(timer)
  }, [conv, settings?.markReadDelaySec])

  if (!selectedId) {
    return (
      <div className="flex-1 flex flex-col">
        <div className="drag h-12 shrink-0" />
        <div className="flex-1 grid place-items-center text-center text-[var(--text-secondary)]">
          <div>
            <div className="text-5xl mb-3">🍃</div>
            <div className="text-[15px] font-medium text-[var(--text-primary)]">{t('chat.emptyTitle', 'Pick a conversation')}</div>
            <div className="text-[13px] mt-1">{t('chat.emptyHint', 'Use j / k to move, Enter to open, c to compose, ⌘K for everything else.')}</div>
          </div>
        </div>
      </div>
    )
  }
  if (!conv) {
    return <div className="flex-1 grid place-items-center">{convLoading && <Loader2 className="animate-spin text-[var(--text-secondary)]" />}</div>
  }

  const c = conv.conversation
  const ids = [c.id]
  const group = conv.participants.length > 1
  const account = accounts.find(a => a.id === c.accountId)
  const convLabels = labels.filter(l => c.labelIds.includes(l.id))
  const lastOutboundId = [...conv.messages].reverse().find(m => m.direction === 'outbound')?.id
  const title = group
    ? conv.participants.map(p => p.name?.split(' ')[0] || p.email).join(', ')
    : conv.participants[0]?.name || conv.participants[0]?.email || c.subject
  const subtitle = group ? `${conv.participants.length + 1} participants` : conv.participants[0]?.email
  const removed = c.archived || c.trashed || c.spam

  const loadOlder = async () => {
    const el = scrollRef.current
    if (el) olderAnchor.current = el.scrollHeight - el.scrollTop
    setLoadingOlder(true)
    try { await useApp.getState().loadOlder() } catch (e) { toast(errMsg(e), 'error') } finally { setLoadingOlder(false) }
  }

  return (
    <section className="flex-1 min-w-0 flex flex-col bg-[var(--bg-surface)]" aria-label="Conversation">
      {/* Header */}
      <header className="drag shrink-0 border-b border-[var(--border-soft)] px-5 pt-3 pb-3 flex items-center gap-3">
        <button className="btn btn-ghost btn-square no-drag lg:hidden" aria-label="Back" onClick={() => useApp.getState().select('')}><ArrowLeft size={16} /></button>
        <AvatarStack people={conv.participants} />
        <div className="min-w-0 flex-1 no-drag">
          <div className="flex items-center gap-2">
            <h2 className="text-[16px] font-semibold truncate">{title}</h2>
            {!group && subtitle && subtitle !== title && <span className="text-[13px] text-[var(--text-secondary)] truncate">· {subtitle}</span>}
          </div>
          <div className="text-[12px] text-[var(--text-secondary)] flex items-center gap-2 flex-wrap">
            <span className="truncate max-w-[340px]" title={c.subject}>{c.subject || '(no subject)'}</span>
            <span>· {c.messageCount} {c.messageCount === 1 ? 'message' : 'messages'} · started {relativeAgo(c.firstMessageAt)}</span>
            {accounts.length > 1 && account && <span className="flex items-center gap-1"><span className="w-2 h-2 rounded-full" style={{ background: account.color }} />{account.emailAddress}</span>}
            {convLabels.map(l => <span key={l.id} className="chip !py-0 !text-[11px]" style={{ background: l.color, borderColor: l.color, color: '#1F2A23' }}>{l.name}</span>)}
          </div>
        </div>
        <button className="btn btn-ghost btn-square no-drag" aria-label={c.starred ? 'Unstar' : 'Star'} title="Star (s)" onClick={() => actions.star(ids, !c.starred)}>
          <Star size={16} fill={c.starred ? '#E8B400' : 'none'} color={c.starred ? '#E8B400' : 'currentColor'} />
        </button>
        <button className="btn btn-ghost btn-square no-drag" aria-label="More" onClick={e => setMenuAnchor(e.currentTarget)}><MoreVertical size={16} /></button>
        <Popover anchor={menuAnchor} open={!!menuAnchor} onClose={() => setMenuAnchor(null)} align="right">
          <MenuItem icon={<Mail size={14} />} onClick={() => { setMenuAnchor(null); void actions.markRead(ids, false); void useApp.getState().select('') }}>Mark as unread</MenuItem>
          <MenuItem icon={<Printer size={14} />} onClick={() => { setMenuAnchor(null); Conversations.Print(c.id).catch(e => toast(errMsg(e), 'error')) }}>Print conversation</MenuItem>
          <MenuDivider />
          <div className="px-2.5 py-1 text-[11px] text-[var(--text-secondary)] max-w-[240px]">
            To merge, select conversations in the list (⌘-click) and press Merge. To split, use a message's ⋯ menu.
          </div>
          <MenuDivider />
          {!c.spam && <MenuItem icon={<ShieldAlert size={14} />} onClick={() => { setMenuAnchor(null); void actions.spam(ids) }}>Report spam</MenuItem>}
          <MenuItem icon={<Trash2 size={14} />} danger onClick={() => { setMenuAnchor(null); void actions.trash(ids) }}>{c.trashed ? 'Delete forever' : 'Delete'}</MenuItem>
        </Popover>
      </header>

      {/* Thread */}
      <div id="chat-scroll" ref={scrollRef} className="flex-1 overflow-y-auto" role="log" aria-live="polite">
        <div ref={contentRef} className="py-4 space-y-2">
        {conv.hasMore && (
          <div className="flex justify-center pb-2">
            <button className="btn text-[12px]" onClick={loadOlder} disabled={loadingOlder}>
              {loadingOlder ? <Loader2 size={13} className="animate-spin" /> : null} {t('chat.loadOlder', 'Load older messages')}
            </button>
          </div>
        )}
        {conv.messages.map((m, i) => {
          const prev = conv.messages[i - 1]
          const showChip = !prev || m.sentAt - prev.sentAt > HOUR
          const showSender = group && m.direction === 'inbound' && (showChip || prev?.from.email !== m.from.email)
          return (
            <Fragment key={m.id}>
              {showChip && (
                <div className="flex justify-center py-2">
                  <span className="chip !bg-[var(--bg-surface-alt)]">{chipTime(m.sentAt)}</span>
                </div>
              )}
              <Bubble m={m} group={group} showSender={showSender} isLastOutbound={m.id === lastOutboundId} />
            </Fragment>
          )
        })}
        {conv.drafts.map(d => <DraftBubble key={d.id} d={d} />)}
        </div>
      </div>

      {/* Action footer */}
      <footer className="shrink-0 border-t border-[var(--border-soft)] px-5 py-3 flex items-center gap-2 flex-wrap">
        <button className="btn btn-primary" onClick={() => actions.reply('reply', c.id)} title="Reply (r)"><Reply size={15} /> {t('chat.reply', 'Reply')}</button>
        {(group || conv.messages.some(m => m.cc.length > 0)) && (
          <button className="btn" onClick={() => actions.reply('replyAll', c.id)} title="Reply all (a)"><ReplyAll size={15} /> {t('chat.replyAll', 'Reply All')}</button>
        )}
        <button className="btn" onClick={() => actions.reply('forward', c.id)} title="Forward (f)"><Forward size={15} /> {t('chat.forward', 'Forward')}</button>
        <button className="btn" onClick={e => setLabelAnchor(e.currentTarget)}><Tag size={15} /> {t('chat.label', 'Label')} ▾</button>
        <LabelMenu anchor={labelAnchor} onClose={() => setLabelAnchor(null)} convIds={ids} placement="top" />
        <div className="flex-1" />
        {removed ? (
          <button className="btn" onClick={() => actions.restore(ids)}><ArchiveRestore size={15} /> {t('chat.moveInbox', 'Move to Inbox')}</button>
        ) : (
          <button className="btn" onClick={() => actions.archive(ids)} title="Archive (e)"><Archive size={15} /> {t('chat.archive', 'Archive')}</button>
        )}
        <button className="btn btn-ghost btn-square" aria-label="Delete" title="Delete (#)" onClick={() => actions.trash(ids)}><Trash2 size={15} /></button>
      </footer>
    </section>
  )
}
