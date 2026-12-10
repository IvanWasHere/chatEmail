import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { GitMerge, PenSquare, Plus, Search as SearchIcon, Trash2, X, Check } from 'lucide-react'
import { useApp } from '../store/app'
import { Contacts, asContact, errMsg, type ContactDetail } from '../lib/api'
import { Avatar } from './Avatar'
import { AttachmentCard } from './Bubble'
import { Modal } from './Modal'
import { shortTime, relativeAgo } from '../lib/format'
import { useLayout } from '../store/layout'
import { ResizeHandle } from './ResizeHandle'

/** Contacts list (center-left) — derived from mail history plus manual entries (PRD §6.4). */
export function ContactsList() {
  const { t } = useTranslation()
  const { contacts, selectedContactId, set, loadContacts, toast } = useApp()
  const [q, setQ] = useState('')
  const [merging, setMerging] = useState<string[] | null>(null)
  const [adding, setAdding] = useState(false)
  const width = useLayout(s => s.widths.list)

  const shown = useMemo(() => {
    const s = q.trim().toLowerCase()
    if (!s) return contacts
    return contacts.filter(c => c.name.toLowerCase().includes(s) || c.emailAddresses.some(e => e.includes(s)))
  }, [q, contacts])

  const doMerge = async () => {
    if (!merging || merging.length < 2) return
    try {
      // Keep the contact with the most history as the target.
      const sorted = contacts.filter(c => merging.includes(c.id)).sort((a, b) => b.messageCount - a.messageCount)
      await Contacts.Merge(sorted[0].id, sorted.slice(1).map(c => c.id))
      setMerging(null)
      await loadContacts()
      set({ selectedContactId: sorted[0].id })
      toast('Contacts merged', 'success')
    } catch (e) { toast(errMsg(e), 'error') }
  }

  return (
    <section className="relative shrink-0 h-full flex flex-col border-r border-[var(--border-soft)]" style={{ width }} aria-label="Contacts">
      <ResizeHandle pane="list" label="Resize contacts list" />
      <div className="drag h-12 shrink-0 flex items-end px-4 pb-1 gap-2">
        <h1 className="text-[16px] font-semibold flex-1 no-drag">{t('contacts.title', 'Contacts')}</h1>
        <button className="btn btn-ghost btn-square no-drag" title="Add contact" aria-label="Add contact" onClick={() => setAdding(true)}><Plus size={15} /></button>
        <button className={`btn btn-ghost btn-square no-drag ${merging ? 'bg-[var(--accent-primary)]' : ''}`} title="Merge contacts" aria-label="Merge contacts"
          onClick={() => setMerging(merging ? null : [])}><GitMerge size={15} /></button>
      </div>
      <div className="px-3 pb-2">
        <div className="relative">
          <SearchIcon size={14} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-secondary)]" />
          <input className="input pl-8" placeholder="Search by name or email" value={q} onChange={e => setQ(e.target.value)} aria-label="Search contacts" />
        </div>
        {merging && (
          <div className="mt-2 card px-3 py-2 text-[12px] flex items-center gap-2">
            <span className="flex-1">Select contacts that are the same person ({merging.length})</span>
            <button className="btn btn-primary !py-1" disabled={merging.length < 2} onClick={doMerge}>Merge</button>
            <button aria-label="Cancel merge" onClick={() => setMerging(null)}><X size={14} /></button>
          </div>
        )}
      </div>
      <div className="flex-1 overflow-y-auto">
        {shown.map(c => {
          const sel = merging ? merging.includes(c.id) : selectedContactId === c.id
          return (
            <button key={c.id}
              className={`w-full text-left flex items-center gap-3 px-4 py-2.5 border-b border-[var(--border-soft)] ${sel ? 'bg-[color-mix(in_srgb,var(--accent-primary)_35%,var(--bg-app))]' : 'hover:bg-[var(--bg-surface-alt)]'}`}
              onClick={() => merging ? setMerging(sel ? merging.filter(x => x !== c.id) : [...merging, c.id]) : set({ selectedContactId: c.id })}>
              {merging ? (
                <div className={`w-8 h-8 rounded-full grid place-items-center border ${sel ? 'bg-[var(--accent-primary-strong)] border-transparent' : 'border-[var(--border-soft)]'}`}>
                  {sel && <Check size={15} className="text-white" />}
                </div>
              ) : <Avatar name={c.name} email={c.emailAddresses[0] || ''} url={c.avatarUrl} />}
              <div className="min-w-0 flex-1">
                <div className="truncate font-medium">{c.name || c.emailAddresses[0]}</div>
                <div className="truncate text-[12px] text-[var(--text-secondary)]">{c.emailAddresses.join(', ')}</div>
              </div>
              <span className="text-[11px] text-[var(--text-secondary)]">{c.lastMessageAt ? shortTime(c.lastMessageAt) : ''}</span>
            </button>
          )
        })}
        {!shown.length && <div className="text-center text-[13px] text-[var(--text-secondary)] py-12">No contacts</div>}
      </div>
      {adding && <AddContactModal onClose={() => setAdding(false)} />}
    </section>
  )
}

function AddContactModal({ onClose }: { onClose: () => void }) {
  const { loadContacts, set, toast } = useApp()
  const [name, setName] = useState('')
  const [emails, setEmails] = useState('')
  const [notes, setNotes] = useState('')
  const save = async () => {
    try {
      const c = await Contacts.Add(name, emails.split(/[\s,;]+/).filter(Boolean), notes)
      await loadContacts()
      set({ selectedContactId: c.id })
      onClose()
    } catch (e) { toast(errMsg(e), 'error') }
  }
  return (
    <Modal title="New contact" onClose={onClose} width={420}
      footer={<><button className="btn" onClick={onClose}>Cancel</button><button className="btn btn-primary" onClick={save} disabled={!emails.trim()}>Save</button></>}>
      <div className="p-5 space-y-3">
        <input className="input" placeholder="Name" value={name} onChange={e => setName(e.target.value)} autoFocus />
        <input className="input" placeholder="Email address(es), comma separated" value={emails} onChange={e => setEmails(e.target.value)} />
        <textarea className="input min-h-[80px]" placeholder="Notes" value={notes} onChange={e => setNotes(e.target.value)} />
      </div>
    </Modal>
  )
}

/** Contact detail: totals, last message, every attachment received (PRD §6.4). */
export function ContactDetailView() {
  const { selectedContactId, openComposer, select, loadContacts, set, toast } = useApp()
  const [d, setD] = useState<ContactDetail | null>(null)
  const [name, setName] = useState('')
  const [notes, setNotes] = useState('')

  useEffect(() => {
    if (!selectedContactId) return setD(null)
    void Contacts.Get(selectedContactId).then(x => { setD(x); setName(x.contact.name); setNotes(x.contact.notes) }).catch(() => setD(null))
  }, [selectedContactId])

  if (!d) {
    return <div className="flex-1 flex flex-col"><div className="drag h-12" /><div className="flex-1 grid place-items-center text-[var(--text-secondary)]">Select a contact</div></div>
  }
  const c = d.contact
  const dirty = name !== c.name || notes !== c.notes
  const save = async () => {
    try {
      await Contacts.Update(asContact({ ...c, name, notes }))
      await loadContacts()
      setD({ ...d, contact: { ...c, name, notes } } as ContactDetail)
    } catch (e) { toast(errMsg(e), 'error') }
  }
  const remove = async () => {
    await Contacts.Delete(c.id)
    set({ selectedContactId: '' })
    await loadContacts()
  }

  return (
    <section className="flex-1 min-w-0 flex flex-col bg-[var(--bg-surface)] overflow-y-auto">
      <div className="drag h-12 shrink-0" />
      <div className="px-8 pb-8 max-w-[760px] w-full mx-auto">
        <div className="flex items-center gap-4">
          <Avatar name={c.name} email={c.emailAddresses[0] || ''} size={64} url={c.avatarUrl} />
          <div className="flex-1 min-w-0">
            <input className="text-[20px] font-semibold bg-transparent outline-none w-full" value={name} placeholder="Name" onChange={e => setName(e.target.value)} aria-label="Contact name" />
            <div className="text-[13px] text-[var(--text-secondary)] selectable">{c.emailAddresses.join(' · ')}</div>
          </div>
          <button className="btn btn-primary" onClick={() => openComposer({ to: [c.emailAddresses[0]] })}><PenSquare size={14} /> Write</button>
          <button className="btn btn-ghost btn-square" aria-label="Delete contact" title="Delete contact" onClick={remove}><Trash2 size={15} /></button>
        </div>

        <div className="grid grid-cols-3 gap-3 mt-6">
          <div className="card p-4"><div className="text-[22px] font-semibold">{c.messageCount}</div><div className="text-[12px] text-[var(--text-secondary)]">messages exchanged</div></div>
          <div className="card p-4"><div className="text-[15px] font-semibold mt-1.5">{c.lastMessageAt ? relativeAgo(c.lastMessageAt) : '—'}</div><div className="text-[12px] text-[var(--text-secondary)] mt-1">last message</div></div>
          <div className="card p-4"><div className="text-[22px] font-semibold">{d.attachments.length}</div><div className="text-[12px] text-[var(--text-secondary)]">attachments received</div></div>
        </div>

        <h3 className="font-semibold mt-6 mb-2">Notes</h3>
        <textarea className="input min-h-[80px]" value={notes} onChange={e => setNotes(e.target.value)} placeholder="Add a note about this contact…" />
        {dirty && <div className="mt-2 flex justify-end"><button className="btn btn-primary" onClick={save}>Save changes</button></div>}

        {d.conversations.length > 0 && (
          <>
            <h3 className="font-semibold mt-6 mb-2">Conversations</h3>
            <div className="card divide-y divide-[var(--border-soft)]">
              {d.conversations.slice(0, 20).map(cv => (
                <button key={cv.id} className="w-full text-left px-4 py-2.5 flex gap-3 hover:bg-[var(--bg-surface-alt)]" onClick={() => select(cv.id)}>
                  <span className="flex-1 truncate">{cv.subject || '(no subject)'}</span>
                  <span className="text-[12px] text-[var(--text-secondary)]">{cv.messageCount} · {shortTime(cv.lastMessageAt)}</span>
                </button>
              ))}
            </div>
          </>
        )}

        {d.attachments.length > 0 && (
          <>
            <h3 className="font-semibold mt-6 mb-1">Attachments</h3>
            <div className="flex flex-wrap gap-x-2">
              {d.attachments.map(a => <AttachmentCard key={a.id} a={a} />)}
            </div>
          </>
        )}
      </div>
    </section>
  )
}
