import { useCallback, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useEditor, EditorContent, type Editor } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import Image from '@tiptap/extension-image'
import Placeholder from '@tiptap/extension-placeholder'
import {
  Bold, Italic, Underline as UnderlineIcon, List, ListOrdered, Link2, ImagePlus, Paperclip, X, Send, Clock, ChevronDown,
  Loader2, Trash2, Maximize2, PanelRight, Signature,
} from 'lucide-react'
import { useApp } from '../store/app'
import { Messages, OnFileDrop, OnFileDropOff, SettingsApi, asSettings, asDraft, errMsg, type Draft, type DraftAttachment } from '../lib/api'
import { RecipientInput } from './RecipientInput'
import { Popover, MenuItem, MenuDivider } from './Popover'
import { fileSize, clockTime } from '../lib/format'
import { useLayout } from '../store/layout'
import { ResizeHandle } from './ResizeHandle'

const AUTOSAVE_MS = 10_000

function readAsDataURL(f: File): Promise<string> {
  return new Promise((res, rej) => {
    const r = new FileReader()
    r.onload = () => res(String(r.result))
    r.onerror = () => rej(r.error)
    r.readAsDataURL(f)
  })
}

function Toolbar({ editor }: { editor: Editor | null }) {
  const [linkAnchor, setLinkAnchor] = useState<HTMLElement | null>(null)
  const [linkUrl, setLinkUrl] = useState('')
  if (!editor) return null
  const b = (active: boolean, label: string, icon: React.ReactNode, run: (e: React.MouseEvent<HTMLElement>) => void) => (
    <button type="button" aria-label={label} title={label} aria-pressed={active} onClick={run}
      className={`p-1.5 rounded-md ${active ? 'bg-[var(--accent-primary)] text-[#1F2A23]' : 'hover:bg-[var(--bg-surface-alt)] text-[var(--text-secondary)]'}`}>
      {icon}
    </button>
  )
  const setLink = (e: React.MouseEvent<HTMLElement>) => {
    setLinkUrl((editor.getAttributes('link').href as string | undefined) ?? 'https://')
    setLinkAnchor(e.currentTarget as HTMLElement)
  }
  const applyLink = () => {
    setLinkAnchor(null)
    if (!linkUrl || linkUrl === 'https://') editor.chain().focus().unsetLink().run()
    else editor.chain().focus().extendMarkRange('link').setLink({ href: linkUrl }).run()
  }
  const addImage = () => {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = 'image/*'
    input.onchange = async () => {
      const f = input.files?.[0]
      if (f) editor.chain().focus().setImage({ src: await readAsDataURL(f), alt: f.name }).run()
    }
    input.click()
  }
  return (
    <div className="flex items-center gap-0.5 px-3 py-1 border-b border-[var(--border-soft)]">
      {b(editor.isActive('bold'), 'Bold (⌘B)', <Bold size={14} />, () => editor.chain().focus().toggleBold().run())}
      {b(editor.isActive('italic'), 'Italic (⌘I)', <Italic size={14} />, () => editor.chain().focus().toggleItalic().run())}
      {b(editor.isActive('underline'), 'Underline (⌘U)', <UnderlineIcon size={14} />, () => editor.chain().focus().toggleUnderline().run())}
      <span className="w-px h-4 bg-[var(--border-soft)] mx-1" />
      {b(editor.isActive('bulletList'), 'Bulleted list', <List size={14} />, () => editor.chain().focus().toggleBulletList().run())}
      {b(editor.isActive('orderedList'), 'Numbered list', <ListOrdered size={14} />, () => editor.chain().focus().toggleOrderedList().run())}
      {b(editor.isActive('link'), 'Link', <Link2 size={14} />, setLink)}
      {b(false, 'Inline image', <ImagePlus size={14} />, addImage)}
      <Popover anchor={linkAnchor} open={!!linkAnchor} onClose={() => setLinkAnchor(null)}>
        <div className="p-2 flex gap-1.5 w-[300px]">
          <input className="input" autoFocus value={linkUrl} onChange={e => setLinkUrl(e.target.value)} aria-label="Link URL"
            onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); applyLink() } }} />
          <button className="btn" onClick={applyLink}>Apply</button>
        </div>
      </Popover>
    </div>
  )
}

export function Composer() {
  const { t } = useTranslation()
  const { composer, accounts, settings, closeComposer, toast, reloadConversation, loadConversations, loadCounts } = useApp()
  const initial = composer!.draft
  const [d, setD] = useState<Draft>(initial)
  const [showCc, setShowCc] = useState(initial.cc.length > 0 || initial.bcc.length > 0)
  const [dirty, setDirty] = useState(false)
  const [savedAt, setSavedAt] = useState(initial.updatedAt || 0)
  const [persisted, setPersisted] = useState(initial.updatedAt > 0)
  const [sending, setSending] = useState(false)
  const [schedAnchor, setSchedAnchor] = useState<HTMLElement | null>(null)
  const [sigAnchor, setSigAnchor] = useState<HTMLElement | null>(null)
  const [customTime, setCustomTime] = useState('')
  const dRef = useRef(d)
  dRef.current = d
  const dirtyRef = useRef(dirty)
  dirtyRef.current = dirty
  const modal = settings?.composerMode === 'modal'
  const panelWidth = useLayout(s => s.widths.composer)
  const account = accounts.find(a => a.id === d.accountId) ?? accounts[0]

  const update = (p: Partial<Draft>) => { setD(cur => ({ ...cur, ...p }) as Draft); setDirty(true) }

  const editor = useEditor({
    extensions: [
      StarterKit.configure({ link: { openOnClick: false, autolink: true } }),
      Image.configure({ allowBase64: true }),
      Placeholder.configure({ placeholder: t('composer.placeholder', 'Write something calm…') }),
    ],
    content: initial.bodyHtml || (initial.mode === 'new' || initial.mode === 'reply' || initial.mode === 'replyAll'
      ? (account?.signature ? `<p></p><p></p>${account.signature}` : '')
      : ''),
    onUpdate: ({ editor }) => update({ bodyHtml: editor.getHTML(), bodyText: editor.getText({ blockSeparator: '\n' }) }),
    editorProps: {
      handlePaste: (_view, event) => {
        const files = Array.from(event.clipboardData?.files ?? [])
        if (!files.length) return false
        void (async () => {
          for (const f of files) {
            const dataUrl = await readAsDataURL(f)
            if (f.type.startsWith('image/')) editorRef.current?.chain().focus().setImage({ src: dataUrl, alt: f.name }).run()
            else await addPasted(f.name || 'pasted-file', f.type, dataUrl)
          }
        })()
        return true
      },
    },
  })
  const editorRef = useRef<Editor | null>(null)
  editorRef.current = editor

  // Replies arrive pre-addressed, so put the caret in the body. This runs after the click that
  // opened the composer has settled; otherwise focus stays on the button and typed keys
  // trigger single-key shortcuts instead of text.
  useEffect(() => {
    if (!editor || !initial.to.length) return
    const id = window.setTimeout(() => editor.commands.focus('start'), 60)
    return () => window.clearTimeout(id)
  }, [editor, initial.to.length])

  // Make sure body fields reflect the initial content (signature) for an untouched draft.
  useEffect(() => {
    if (editor && !initial.bodyHtml) setD(cur => ({ ...cur, bodyHtml: editor.getHTML(), bodyText: editor.getText({ blockSeparator: '\n' }) }) as Draft)
  }, [editor, initial.bodyHtml])

  const isEmpty = (x: Draft) => !x.to.length && !x.cc.length && !x.subject.trim() && !x.bodyText.trim() && !x.attachments.length

  const save = useCallback(async (force = false) => {
    const cur = dRef.current
    if (!dirtyRef.current && !force) return
    if (isEmpty(cur) && !persisted) return
    try {
      const saved = await Messages.SaveDraft(asDraft(cur))
      setSavedAt(saved.updatedAt)
      setPersisted(true)
      setDirty(false)
    } catch (e) { toast(errMsg(e), 'error') }
  }, [persisted, toast])

  // Autosave every 10 s (PRD §6.3); drafts persist to disk for crash recovery.
  useEffect(() => {
    const id = window.setInterval(() => void save(), AUTOSAVE_MS)
    return () => window.clearInterval(id)
  }, [save])

  const addPasted = async (name: string, mime: string, dataUrl: string) => {
    try {
      const a = await Messages.AddPastedFile(dRef.current.id, name, mime, dataUrl)
      update({ attachments: [...dRef.current.attachments, a] })
    } catch (e) { toast(errMsg(e), 'error') }
  }
  const addAttachments = (list: DraftAttachment[]) => {
    if (list.length) update({ attachments: [...dRef.current.attachments, ...list] })
  }

  // OS file drag-and-drop through Wails (gives real paths).
  const [dropActive, setDropActive] = useState(false)
  useEffect(() => {
    OnFileDrop((_x, _y, paths) => {
      setDropActive(false)
      Messages.AddFiles(dRef.current.id, paths).then(addAttachments).catch(e => toast(errMsg(e), 'error'))
    }, true)
    return () => OnFileDropOff()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const finish = async () => {
    await Promise.all([reloadConversation(), loadConversations(), loadCounts()])
  }

  const close = async () => {
    const cur = dRef.current
    if (isEmpty(cur)) {
      if (persisted) await Messages.DiscardDraft(cur.id).catch(() => {})
    } else {
      await save(true)
    }
    closeComposer()
    void finish()
  }

  const discard = async () => {
    if (persisted) await Messages.DiscardDraft(d.id).catch(() => {})
    closeComposer()
    void finish()
  }

  const send = async () => {
    if (!d.to.length && !d.cc.length && !d.bcc.length) return toast(t('composer.noRecipients', 'Add at least one recipient'), 'error')
    setSending(true)
    try {
      const res = await Messages.Send(asDraft(d))
      if (res.status === 'sent') toast(t('composer.sent', 'Message sent'), 'success')
      else if (res.status === 'queued') toast(`Couldn't send yet — will retry. ${res.error}`, 'error')
      else toast(`Send failed: ${res.error}`, 'error')
      closeComposer()
      if (res.status === 'sent' && res.conversationId) {
        const s = useApp.getState()
        if (s.selectedId !== res.conversationId) void s.select(res.conversationId)
      }
      void finish()
    } catch (e) {
      toast(errMsg(e), 'error')
    } finally {
      setSending(false)
    }
  }

  const schedule = async (at: number) => {
    setSchedAnchor(null)
    if (!d.to.length && !d.cc.length && !d.bcc.length) return toast('Add at least one recipient', 'error')
    try {
      await Messages.ScheduleSend(asDraft(d), at)
      toast(`Scheduled for ${new Date(at).toLocaleString(undefined, { weekday: 'short', hour: '2-digit', minute: '2-digit' })}`, 'success')
      closeComposer()
      void finish()
    } catch (e) { toast(errMsg(e), 'error') }
  }

  const presets = (() => {
    const now = new Date()
    const inHour = new Date(now.getTime() + 3600_000)
    const tomorrow8 = new Date(now); tomorrow8.setDate(now.getDate() + 1); tomorrow8.setHours(8, 0, 0, 0)
    const monday8 = new Date(now); monday8.setDate(now.getDate() + ((8 - now.getDay()) % 7 || 7)); monday8.setHours(8, 0, 0, 0)
    return [
      { label: 'In 1 hour', at: inHour },
      { label: 'Tomorrow morning', at: tomorrow8 },
      { label: 'Monday morning', at: monday8 },
    ]
  })()

  const insertSignature = (html: string) => {
    setSigAnchor(null)
    editor?.chain().focus('end').insertContent(html).run()
  }

  const onKeyDown = (e: React.KeyboardEvent) => {
    if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') { e.preventDefault(); void send() }
    if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); void close() }
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') { e.preventDefault(); void save(true) }
  }

  const toggleMode = () => {
    if (!settings) return
    void SettingsApi.Save(asSettings({ ...settings, composerMode: modal ? 'panel' : 'modal' })).then(() => useApp.getState().loadSettings())
  }

  const title = d.mode === 'forward' ? 'Forward' : d.mode === 'reply' || d.mode === 'replyAll' ? 'Reply' : 'New message'

  const body = (
    <div
      className={`flex flex-col bg-[var(--bg-surface)] h-full ${dropActive ? '' : ''}`}
      style={{ ['--wails-drop-target' as string]: 'drop' }}
      data-drop-active={dropActive}
      onDragEnter={() => setDropActive(true)}
      onDragLeave={e => { if (e.currentTarget === e.target) setDropActive(false) }}
      onKeyDown={onKeyDown}
      role="dialog"
      aria-label={title}
    >
      <div className="drag flex items-center gap-2 px-4 h-12 border-b border-[var(--border-soft)] shrink-0">
        <h2 className="font-semibold text-[15px] flex-1 no-drag">{t(`composer.${d.mode}`, title)}</h2>
        <span className="text-[11px] text-[var(--text-secondary)] no-drag">
          {dirty ? 'Editing…' : savedAt ? `Draft saved ${clockTime(savedAt)}` : ''}
        </span>
        <button className="btn btn-ghost btn-square no-drag" title={modal ? 'Dock to side panel' : 'Open as modal'} aria-label="Toggle composer mode" onClick={toggleMode}>
          {modal ? <PanelRight size={15} /> : <Maximize2 size={15} />}
        </button>
        <button className="btn btn-ghost btn-square no-drag" title="Close (Esc) — keeps draft" aria-label="Close composer" onClick={close}><X size={16} /></button>
      </div>

      <div className="flex items-center gap-2 px-4 py-1.5 border-b border-[var(--border-soft)]">
        <span className="text-[12px] text-[var(--text-secondary)] w-10">From</span>
        <select className="flex-1 bg-transparent text-[13px] outline-none py-1" value={d.accountId}
          onChange={e => update({ accountId: e.target.value })} aria-label="Sending account">
          {accounts.map(a => <option key={a.id} value={a.id}>{a.displayName ? `${a.displayName} <${a.emailAddress}>` : a.emailAddress}</option>)}
        </select>
        {account && <span className="w-2.5 h-2.5 rounded-full" style={{ background: account.color }} />}
      </div>
      <RecipientInput label="To" value={d.to} onChange={to => update({ to })} autoFocus={!d.to.length} />
      {showCc ? (
        <>
          <RecipientInput label="Cc" value={d.cc} onChange={cc => update({ cc })} />
          <RecipientInput label="Bcc" value={d.bcc} onChange={bcc => update({ bcc })} />
        </>
      ) : (
        <button className="text-left px-4 py-1 text-[12px] text-[var(--text-secondary)] hover:underline border-b border-[var(--border-soft)]" onClick={() => setShowCc(true)}>
          + Cc / Bcc
        </button>
      )}
      <input className="px-4 py-2.5 bg-transparent outline-none border-b border-[var(--border-soft)] text-[14px] font-medium"
        placeholder={t('composer.subject', 'Subject')} value={d.subject} onChange={e => update({ subject: e.target.value })} aria-label="Subject" />
      <Toolbar editor={editor} />
      <div className="flex-1 overflow-y-auto" onClick={() => editor?.commands.focus()}>
        <EditorContent editor={editor} />
      </div>

      {d.attachments.length > 0 && (
        <div className="px-4 py-2 flex flex-wrap gap-1.5 border-t border-[var(--border-soft)]">
          {d.attachments.map((a, i) => (
            <span key={a.path + i} className="chip !py-1 !text-[var(--text-primary)]">
              <Paperclip size={11} /> <span className="max-w-[160px] truncate">{a.filename}</span>
              <span className="text-[var(--text-secondary)]">{fileSize(a.sizeBytes)}</span>
              <button aria-label={`Remove ${a.filename}`} onClick={() => update({ attachments: d.attachments.filter((_, j) => j !== i) })}><X size={11} /></button>
            </span>
          ))}
        </div>
      )}
      {d.forwardOf && <div className="px-4 pb-1 text-[11px] text-[var(--text-secondary)]">Original attachments will be included.</div>}

      <div className="px-4 py-3 border-t border-[var(--border-soft)] flex items-center gap-2">
        <div className="flex">
          <button className="btn btn-primary !rounded-r-none" onClick={send} disabled={sending} title="Send (⌘↵)">
            {sending ? <Loader2 size={15} className="animate-spin" /> : <Send size={15} />} {t('composer.send', 'Send')}
          </button>
          <button className="btn btn-primary !rounded-l-none !px-2 border-l border-l-black/10" aria-label="Schedule send" title="Schedule send"
            onClick={e => setSchedAnchor(e.currentTarget)}>
            <ChevronDown size={14} />
          </button>
        </div>
        <Popover anchor={schedAnchor} open={!!schedAnchor} onClose={() => setSchedAnchor(null)} placement="top">
          <div className="px-2.5 py-1 text-[11px] font-semibold text-[var(--text-secondary)] uppercase tracking-wide">Schedule send</div>
          {presets.map(p => (
            <MenuItem key={p.label} icon={<Clock size={14} />} onClick={() => schedule(p.at.getTime())}>
              {p.label} <span className="text-[11px] text-[var(--text-secondary)] ml-1">{p.at.toLocaleString(undefined, { weekday: 'short', hour: '2-digit', minute: '2-digit' })}</span>
            </MenuItem>
          ))}
          <MenuDivider />
          <div className="p-2 flex gap-1.5">
            <input type="datetime-local" className="input !py-1" value={customTime} onChange={e => setCustomTime(e.target.value)} aria-label="Custom send time" />
            <button className="btn" disabled={!customTime} onClick={() => schedule(new Date(customTime).getTime())}>Set</button>
          </div>
        </Popover>
        <button className="btn btn-ghost btn-square" title="Attach files" aria-label="Attach files"
          onClick={() => Messages.PickAttachments(d.id).then(addAttachments).catch(e => toast(errMsg(e), 'error'))}>
          <Paperclip size={16} />
        </button>
        <button className="btn btn-ghost btn-square" title="Insert signature" aria-label="Insert signature" onClick={e => setSigAnchor(e.currentTarget)}>
          <Signature size={16} />
        </button>
        <Popover anchor={sigAnchor} open={!!sigAnchor} onClose={() => setSigAnchor(null)} placement="top">
          {accounts.filter(a => a.signature).map(a => (
            <MenuItem key={a.id} onClick={() => insertSignature(a.signature)}>{a.displayName || a.emailAddress}</MenuItem>
          ))}
          {!accounts.some(a => a.signature) && <div className="px-3 py-2 text-[12px] text-[var(--text-secondary)]">Add signatures in Settings → Accounts</div>}
        </Popover>
        <div className="flex-1" />
        <span className="text-[11px] text-[var(--text-secondary)] hidden xl:inline">Drop files here to attach</span>
        <button className="btn btn-ghost btn-square" title="Discard draft" aria-label="Discard draft" onClick={discard}><Trash2 size={16} /></button>
      </div>
    </div>
  )

  if (modal) {
    return (
      <div className="fixed inset-0 z-30 grid place-items-center bg-black/20 fade-in">
        <div className="card overflow-hidden w-[720px] max-w-[94vw] h-[78vh]">{body}</div>
      </div>
    )
  }
  return (
    <aside className="relative shrink-0 h-full border-l border-[var(--border-soft)] slide-in shadow-[-8px_0_24px_rgba(0,0,0,0.04)]" style={{ width: panelWidth }}>
      <ResizeHandle pane="composer" edge="left" label="Resize composer" />
      {body}
    </aside>
  )
}
