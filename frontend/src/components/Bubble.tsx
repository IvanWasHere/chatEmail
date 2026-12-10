import { useState } from 'react'
import {
  Download, FileText, FileSpreadsheet, FileArchive, FileImage, File as FileIcon, MoreHorizontal, Reply, ReplyAll, Forward,
  Scissors, Trash2, MailOpen, Mail, ImageOff, Clock, AlertCircle, Pencil, X,
} from 'lucide-react'
import { Messages, Conversations, SettingsApi, errMsg, type Attachment, type Message, type Draft } from '../lib/api'
import { useApp, actions } from '../store/app'
import { HtmlFrame } from './HtmlFrame'
import { Popover, MenuItem, MenuDivider } from './Popover'
import { clockTime, fileSize, hashColor, isImage, splitLinks, htmlToText } from '../lib/format'

function fileIcon(mime: string, name: string) {
  if (isImage(mime)) return <FileImage size={18} />
  if (/pdf|word|text|markdown|rtf/.test(mime) || /\.(pdf|docx?|txt|md)$/i.test(name)) return <FileText size={18} />
  if (/sheet|csv|excel/.test(mime) || /\.(csv|xlsx?)$/i.test(name)) return <FileSpreadsheet size={18} />
  if (/zip|compressed|tar|gzip/.test(mime)) return <FileArchive size={18} />
  return <FileIcon size={18} />
}

export function AttachmentCard({ a }: { a: Attachment }) {
  const toast = useApp(s => s.toast)
  const open = () => Messages.OpenAttachment(a.id).catch(e => toast(errMsg(e), 'error'))
  const save = (e: React.MouseEvent) => {
    e.stopPropagation()
    Messages.SaveAttachmentAs(a.id).then(p => p && toast(`Saved to ${p}`, 'success')).catch(err => toast(errMsg(err), 'error'))
  }
  if (isImage(a.mimeType)) {
    return (
      <div className="relative group mt-2 inline-block mr-2">
        <button onClick={open} className="block rounded-lg overflow-hidden border border-black/5" title={`${a.filename} · ${fileSize(a.sizeBytes)}`}>
          <img src={`/att/${a.id}`} alt={a.filename} className="max-h-[200px] max-w-[280px] object-cover block bg-white/40" loading="lazy" />
        </button>
        <button onClick={save} aria-label={`Save ${a.filename}`}
          className="absolute top-1.5 right-1.5 opacity-0 group-hover:opacity-100 bg-white/90 text-[#1F2A23] rounded-md p-1 shadow-sm">
          <Download size={13} />
        </button>
      </div>
    )
  }
  return (
    <div role="button" tabIndex={0} onClick={open} onKeyDown={e => e.key === 'Enter' && open()}
      className="mt-2 flex items-center gap-2.5 rounded-lg bg-[color-mix(in_srgb,var(--bg-surface)_75%,transparent)] border border-[var(--border-soft)] px-3 py-2 min-w-[220px] max-w-[320px] hover:bg-[var(--bg-surface)] cursor-pointer">
      <span className="text-[var(--accent-primary-strong)]">{fileIcon(a.mimeType, a.filename)}</span>
      <div className="min-w-0 flex-1 text-[var(--text-primary)]">
        <div className="truncate text-[13px] font-medium">{a.filename}</div>
        <div className="text-[11px] opacity-70">{fileSize(a.sizeBytes)}</div>
      </div>
      <button className="p-1 rounded hover:bg-[var(--bg-surface-alt)] text-[var(--text-primary)]" onClick={save} aria-label={`Save ${a.filename}`} title="Save as…"><Download size={14} /></button>
    </div>
  )
}

function LinkedText({ text }: { text: string }) {
  return (
    <>
      {splitLinks(text).map((p, i) => p.href
        ? <a key={i} href={p.href} onClick={e => { e.preventDefault(); void SettingsApi.OpenURL(p.href!) }}>{p.text}</a>
        : <span key={i}>{p.text}</span>)}
    </>
  )
}

/** Rich HTML (tables, images, layout) renders in a frame; simple mail renders as chat text. */
function isRich(m: Message) {
  if (!m.bodyHtml) return false
  if (!m.bodyText.trim()) return true
  return /<(img|table)\b/i.test(m.bodyHtml) || (m.bodyHtml.match(/style=/g)?.length ?? 0) > 6
}

export function Bubble({ m, group, showSender, isLastOutbound }: { m: Message; group: boolean; showSender: boolean; isLastOutbound: boolean }) {
  const out = m.direction === 'outbound'
  const settings = useApp(s => s.settings)
  const toast = useApp(s => s.toast)
  const [showQuoted, setShowQuoted] = useState(false)
  const [remote, setRemote] = useState(!!settings?.loadRemoteImages)
  const [menu, setMenu] = useState<HTMLElement | null>(null)
  const [showHtml, setShowHtml] = useState(isRich(m))
  const dark = settings?.theme === 'dark'

  const files = m.attachments.filter(a => !a.inline)
  const hasQuoted = !!(m.quotedText.trim() || m.quotedHtml.trim())
  const tint = !out && group ? `color-mix(in srgb, ${hashColor(m.from.email)} 55%, var(--bg-bubble-inbound))` : undefined
  const rich = showHtml && !!m.bodyHtml

  const split = async () => {
    try {
      const id = await Conversations.Split(m.id)
      toast('Split into a new conversation', 'success')
      void useApp.getState().select(id)
    } catch (e) { toast(errMsg(e), 'error') }
  }
  const remove = async () => {
    try { await Messages.Delete(m.id); await useApp.getState().reloadConversation() } catch (e) { toast(errMsg(e), 'error') }
  }

  return (
    <div className={`group flex ${out ? 'justify-end' : 'justify-start'} px-6`}>
      <div className={`flex flex-col ${out ? 'items-end' : 'items-start'} ${rich ? 'w-[70%]' : 'max-w-[70%]'}`}>
        {showSender && !out && (
          <div className="text-[12px] text-[var(--text-secondary)] mb-1 ml-1 font-medium">{m.from.name || m.from.email}</div>
        )}
        <div className="flex items-center gap-1 w-full" style={{ flexDirection: out ? 'row-reverse' : 'row' }}>
          <article
            className={`bubble ${out ? 'bubble-out' : 'bubble-in'} ${rich ? 'w-full' : ''} relative`}
            style={tint ? { background: tint } : undefined}
            aria-label={`${out ? 'You' : m.from.name || m.from.email} at ${clockTime(m.sentAt)}: ${m.subject}`}
          >
            {rich ? (
              <>
                {m.hasRemoteImages && !remote && (
                  <button className="mb-2 flex items-center gap-1.5 text-[12px] opacity-80 hover:opacity-100" onClick={() => setRemote(true)}>
                    <ImageOff size={13} /> Remote images blocked — load images
                  </button>
                )}
                <div className="rounded-md overflow-hidden bg-[var(--bg-surface)] p-2"><HtmlFrame html={m.bodyHtml} loadRemote={remote} dark={dark} /></div>
              </>
            ) : (
              <LinkedText text={m.bodyText || htmlToText(m.bodyHtml) || '(empty message)'} />
            )}
            {files.map(a => <div key={a.id}><AttachmentCard a={a} /></div>)}
            {hasQuoted && (
              <div className="mt-1.5">
                <button className="text-[12px] opacity-70 hover:opacity-100 underline decoration-dotted" onClick={() => setShowQuoted(!showQuoted)}
                  aria-expanded={showQuoted}>
                  {showQuoted ? 'Hide quoted text' : 'Show quoted text'}
                </button>
                {showQuoted && (
                  m.quotedHtml.trim() && rich
                    ? <div className="mt-1 rounded-md bg-[var(--bg-surface)] p-2 opacity-90"><HtmlFrame html={m.quotedHtml} loadRemote={remote} dark={dark} /></div>
                    : <div className="mt-1 text-[13px] opacity-75 border-l-2 border-black/15 pl-2">{m.quotedText || htmlToText(m.quotedHtml)}</div>
                )}
              </div>
            )}
          </article>
          <button className="opacity-0 group-hover:opacity-100 focus:opacity-100 p-1 rounded-full hover:bg-[var(--bg-surface-alt)] text-[var(--text-secondary)] shrink-0"
            aria-label="Message actions" onClick={e => setMenu(e.currentTarget)}>
            <MoreHorizontal size={16} />
          </button>
        </div>
        <div className="text-[11px] text-[var(--text-secondary)] mt-1 mx-1 flex gap-2">
          <span title={new Date(m.sentAt).toLocaleString()}>{clockTime(m.sentAt)}</span>
          {isLastOutbound && m.seenAt > 0 && <span>· Seen {clockTime(m.seenAt)}</span>}
        </div>
      </div>
      <Popover anchor={menu} open={!!menu} onClose={() => setMenu(null)} align={out ? 'right' : 'left'}>
        <MenuItem icon={<Reply size={14} />} onClick={() => { setMenu(null); void actions.reply('reply', undefined, m.id) }}>Reply to this</MenuItem>
        <MenuItem icon={<ReplyAll size={14} />} onClick={() => { setMenu(null); void actions.reply('replyAll', undefined, m.id) }}>Reply all</MenuItem>
        <MenuItem icon={<Forward size={14} />} onClick={() => { setMenu(null); void actions.reply('forward', undefined, m.id) }}>Forward</MenuItem>
        <MenuDivider />
        {m.bodyHtml && (
          <MenuItem icon={<FileText size={14} />} onClick={() => { setMenu(null); setShowHtml(!showHtml) }}>
            {showHtml ? 'Show as plain text' : 'Show original formatting'}
          </MenuItem>
        )}
        {!out && (
          <MenuItem icon={m.isRead ? <Mail size={14} /> : <MailOpen size={14} />} onClick={() => { setMenu(null); void Conversations.MarkMessagesRead([m.id], !m.isRead) }}>
            {m.isRead ? 'Mark as unread' : 'Mark as read'}
          </MenuItem>
        )}
        <MenuItem icon={<Scissors size={14} />} onClick={() => { setMenu(null); void split() }}>Split conversation from here</MenuItem>
        <MenuItem icon={<Trash2 size={14} />} danger onClick={() => { setMenu(null); void remove() }}>Remove from MintMail</MenuItem>
      </Popover>
    </div>
  )
}

/** A pending outbound bubble with dashed border for drafts / scheduled / failed sends (PRD §6.3). */
export function DraftBubble({ d }: { d: Draft }) {
  const { openComposer, toast, reloadConversation } = useApp()
  const text = d.bodyText || htmlToText(d.bodyHtml) || '(empty draft)'
  const cancelSchedule = async () => {
    try { await Messages.CancelScheduled(d.id); await reloadConversation() } catch (e) { toast(errMsg(e), 'error') }
  }
  const discard = async () => {
    try { await Messages.DiscardDraft(d.id); await reloadConversation() } catch (e) { toast(errMsg(e), 'error') }
  }
  return (
    <div className="flex justify-end px-6">
      <div className="max-w-[70%] flex flex-col items-end">
        <div className="bubble bubble-draft cursor-pointer" onClick={() => openComposer(d)} role="button" aria-label="Edit draft">
          <div className="line-clamp-4">{text}</div>
          {d.attachments.length > 0 && <div className="text-[12px] mt-1 opacity-70">📎 {d.attachments.map(a => a.filename).join(', ')}</div>}
        </div>
        <div className="text-[11px] text-[var(--text-secondary)] mt-1 mx-1 flex items-center gap-2">
          {d.status === 'scheduled' && <><Clock size={11} /> Scheduled for {new Date(d.scheduledAt).toLocaleString(undefined, { weekday: 'short', hour: '2-digit', minute: '2-digit', month: 'short', day: 'numeric' })}
            <button className="underline" onClick={cancelSchedule}>Cancel</button></>}
          {d.status === 'queued' && <><Clock size={11} /> Waiting to send… {d.lastError && <span title={d.lastError}>(retrying)</span>}</>}
          {d.status === 'failed' && <span className="text-[#B4413B] flex items-center gap-1"><AlertCircle size={11} /> Failed: {d.lastError}</span>}
          {d.status === 'draft' && <><Pencil size={11} /> Draft</>}
          <button className="hover:text-[var(--text-primary)]" aria-label="Discard draft" onClick={discard}><X size={12} /></button>
        </div>
      </div>
    </div>
  )
}
