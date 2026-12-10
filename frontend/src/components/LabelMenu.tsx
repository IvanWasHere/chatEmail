import { useState } from 'react'
import { Check, Plus } from 'lucide-react'
import { useApp } from '../store/app'
import { Conversations, Labels, asLabel, errMsg } from '../lib/api'
import { LABEL_SWATCHES } from '../lib/format'
import { Popover, MenuDivider } from './Popover'

/** "Label ▾" dropdown: toggle existing labels or create a new one (PRD §7.4). */
export function LabelMenu({ anchor, onClose, convIds, placement }: {
  anchor: HTMLElement | { x: number; y: number } | null
  onClose: () => void
  convIds: string[]
  placement?: 'top' | 'bottom'
}) {
  const { labels, conversations, conv, accounts, toast, loadLabels, loadConversations, reloadConversation } = useApp()
  const [creating, setCreating] = useState(false)
  const [name, setName] = useState('')
  const [color, setColor] = useState(LABEL_SWATCHES[0])
  const [filter, setFilter] = useState('')

  const labelIdsOf = (id: string) =>
    conversations.find(c => c.id === id)?.labelIds ?? (conv?.conversation.id === id ? conv.conversation.labelIds : [])
  const accountOf = (id: string) =>
    conversations.find(c => c.id === id)?.accountId ?? (conv?.conversation.id === id ? conv.conversation.accountId : '')
  const accountIds = new Set(convIds.map(accountOf))
  // Labels are per-account; show global labels plus those of the selected conversations' accounts.
  const usable = labels.filter(l => !l.accountId || accountIds.has(l.accountId))
    .filter(l => !filter || l.name.toLowerCase().includes(filter.toLowerCase()))

  const toggle = async (labelId: string, on: boolean) => {
    try {
      await Conversations.AssignLabel(convIds, labelId, on)
      await Promise.all([loadConversations(), reloadConversation(), loadLabels()])
    } catch (e) { toast(errMsg(e), 'error') }
  }

  const create = async () => {
    if (!name.trim()) return
    try {
      const accountId = accountIds.size === 1 ? [...accountIds][0] : ''
      const l = await Labels.Create(asLabel({ name: name.trim(), color, accountId, parentId: '' }))
      await loadLabels()
      await toggle(l.id, true)
      setCreating(false)
      setName('')
    } catch (e) { toast(errMsg(e), 'error') }
  }

  return (
    <Popover anchor={anchor} open={!!anchor} onClose={() => { setCreating(false); onClose() }} placement={placement}>
      <div className="w-[240px]">
        {usable.length > 5 && (
          <input className="input mb-1" placeholder="Filter labels…" value={filter} onChange={e => setFilter(e.target.value)} autoFocus />
        )}
        <div className="max-h-[260px] overflow-y-auto">
          {usable.map(l => {
            const on = convIds.length > 0 && convIds.every(id => labelIdsOf(id).includes(l.id))
            return (
              <button key={l.id} className="menu-item" onClick={() => toggle(l.id, !on)} role="menuitemcheckbox" aria-checked={on}>
                <span className="w-2.5 h-2.5 rounded-full" style={{ background: l.color }} />
                <span className="flex-1 truncate">{l.name}</span>
                {accounts.length > 1 && l.accountId && (
                  <span className="text-[10px] text-[var(--text-secondary)] truncate max-w-[80px]">{accounts.find(a => a.id === l.accountId)?.emailAddress}</span>
                )}
                {on && <Check size={14} />}
              </button>
            )
          })}
          {!usable.length && !creating && <div className="px-3 py-2 text-[12px] text-[var(--text-secondary)]">No labels yet</div>}
        </div>
        <MenuDivider />
        {creating ? (
          <div className="p-2 space-y-2">
            <input className="input" autoFocus placeholder="Label name" value={name} onChange={e => setName(e.target.value)}
              onKeyDown={e => { if (e.key === 'Enter') void create() }} />
            <div className="grid grid-cols-6 gap-1.5">
              {LABEL_SWATCHES.map(c => (
                <button key={c} aria-label={`Colour ${c}`} onClick={() => setColor(c)}
                  className="w-6 h-6 rounded-full border-2" style={{ background: c, borderColor: c === color ? 'var(--text-primary)' : 'transparent' }} />
              ))}
            </div>
            <button className="btn btn-primary w-full justify-center" onClick={create}>Create &amp; apply</button>
          </div>
        ) : (
          <button className="menu-item" onClick={() => setCreating(true)}><Plus size={14} /> Create new label</button>
        )}
      </div>
    </Popover>
  )
}
