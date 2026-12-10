import { useEffect, useState } from 'react'
import { Trash2, Plus, RotateCcw } from 'lucide-react'
import { useApp } from '../store/app'
import {
  Accounts, Labels, Notifications, SettingsApi, asAccount, asLabel, asNotif, asSettings, errMsg,
  type Account, type AppSettings, type NotificationSettings,
} from '../lib/api'
import { Modal } from './Modal'
import { LABEL_SWATCHES } from '../lib/format'
import { SHORTCUTS } from '../hooks/shortcuts'
import logo from '../assets/logo.png'

const TABS = [
  { id: 'accounts', label: 'Accounts' },
  { id: 'general', label: 'General' },
  { id: 'labels', label: 'Labels' },
  { id: 'notifications', label: 'Notifications' },
  { id: 'keyboard', label: 'Keyboard' },
  { id: 'about', label: 'About' },
]

function Row({ label, hint, children }: { label: string; hint?: string; children: React.ReactNode }) {
  return (
    <div className="flex items-center gap-4 py-2.5 border-b border-[var(--border-soft)] last:border-0">
      <div className="flex-1">
        <div className="text-[13px]">{label}</div>
        {hint && <div className="text-[12px] text-[var(--text-secondary)]">{hint}</div>}
      </div>
      <div className="shrink-0">{children}</div>
    </div>
  )
}

function Toggle({ on, onChange, label }: { on: boolean; onChange: (v: boolean) => void; label: string }) {
  return (
    <button role="switch" aria-checked={on} aria-label={label} onClick={() => onChange(!on)}
      className={`w-9 h-5 rounded-full relative transition-colors ${on ? 'bg-[var(--accent-primary-strong)]' : 'bg-[var(--border-soft)]'}`}>
      <span className={`absolute top-0.5 w-4 h-4 rounded-full bg-white shadow transition-all ${on ? 'left-[18px]' : 'left-0.5'}`} />
    </button>
  )
}

function useSettingsDraft() {
  const { settings, loadSettings, toast } = useApp()
  const save = async (patch: Partial<AppSettings>) => {
    if (!settings) return
    try { await SettingsApi.Save(asSettings({ ...settings, ...patch })); await loadSettings() } catch (e) { toast(errMsg(e), 'error') }
  }
  return { s: settings!, save }
}

function GeneralTab() {
  const { s, save } = useSettingsDraft()
  return (
    <div>
      <Row label="Theme" hint="Pastel-dark is a calmer evening variant">
        <select className="input !w-36" value={s.theme} onChange={e => save({ theme: e.target.value })}>
          <option value="light">Mint (light)</option><option value="dark">Pastel dark</option><option value="system">Follow system</option>
        </select>
      </Row>
      <Row label="Composer opens as">
        <select className="input !w-36" value={s.composerMode} onChange={e => save({ composerMode: e.target.value })}>
          <option value="panel">Side panel</option><option value="modal">Modal</option>
        </select>
      </Row>
      <Row label="Load remote images automatically" hint="Off by default: remote images can track when you read mail">
        <Toggle label="Load remote images" on={s.loadRemoteImages} onChange={v => save({ loadRemoteImages: v })} />
      </Row>
      <Row label="Fetch contact avatars from Gravatar" hint="Sends a hash of each contact's address to gravatar.com">
        <Toggle label="Gravatar" on={s.gravatar} onChange={v => save({ gravatar: v })} />
      </Row>
      <Row label="Request read receipts" hint="Asks recipients' clients to confirm when your mail is read">
        <Toggle label="Read receipts" on={s.requestReadReceipts} onChange={v => save({ requestReadReceipts: v })} />
      </Row>
      <Row label="Mark as read after" hint="Seconds a conversation must stay open">
        <input type="number" min={0} max={30} className="input !w-20" value={s.markReadDelaySec} onChange={e => save({ markReadDelaySec: Number(e.target.value) })} />
      </Row>
      <Row label="Conversation grouping window" hint="Days within which header-less mail from the same people joins one conversation">
        <input type="number" min={1} max={90} className="input !w-20" value={s.fallbackWindowDays} onChange={e => save({ fallbackWindowDays: Number(e.target.value) })} />
      </Row>
      <Row label="Initial sync" hint="Days of history fetched for a newly added account">
        <input type="number" min={1} max={365} className="input !w-20" value={s.initialSyncDays} onChange={e => save({ initialSyncDays: Number(e.target.value) })} />
      </Row>
      <Row label="Attachment cache limit (MB)" hint="Least recently used files are evicted and re-downloaded on demand">
        <input type="number" min={100} step={100} className="input !w-24" value={s.cacheLimitMB} onChange={e => save({ cacheLimitMB: Number(e.target.value) })} />
      </Row>
    </div>
  )
}

function AccountEditor({ a }: { a: Account }) {
  const { loadAccounts, toast, init } = useApp()
  const [acc, setAcc] = useState(a)
  const [password, setPassword] = useState('')
  const [colors, setColors] = useState<string[]>([])
  const [confirm, setConfirm] = useState(false)
  useEffect(() => { void Accounts.Colors().then(setColors) }, [])
  useEffect(() => setAcc(a), [a])
  const dirty = JSON.stringify(acc) !== JSON.stringify(a) || password
  const save = async () => {
    try { await Accounts.Update(asAccount(acc), password); setPassword(''); await loadAccounts(); toast('Account updated', 'success') } catch (e) { toast(errMsg(e), 'error') }
  }
  const remove = async () => {
    try { await Accounts.Remove(a.id); await init() } catch (e) { toast(errMsg(e), 'error') }
  }
  return (
    <div className="card p-4 space-y-3">
      <div className="flex items-center gap-2">
        <span className="w-3 h-3 rounded-full" style={{ background: acc.color }} />
        <div className="font-medium flex-1">{a.emailAddress}</div>
        <span className="chip">{a.provider === 'demo' ? 'Demo' : a.authType === 'oauth' ? 'OAuth' : a.provider.toUpperCase()}</span>
      </div>
      <div className="grid grid-cols-2 gap-2">
        <label className="text-[12px] text-[var(--text-secondary)]">Display name
          <input className="input mt-1" value={acc.displayName} onChange={e => setAcc({ ...acc, displayName: e.target.value } as Account)} />
        </label>
        <div className="text-[12px] text-[var(--text-secondary)]">Colour
          <div className="flex gap-1.5 mt-2">
            {colors.map(c => (
              <button key={c} aria-label={`Colour ${c}`} onClick={() => setAcc({ ...acc, color: c } as Account)}
                className="w-6 h-6 rounded-full border-2" style={{ background: c, borderColor: c === acc.color ? 'var(--text-primary)' : 'transparent' }} />
            ))}
          </div>
        </div>
      </div>
      <label className="block text-[12px] text-[var(--text-secondary)]">Signature (HTML allowed)
        <textarea className="input mt-1 min-h-[60px] font-mono !text-[12px]" value={acc.signature} onChange={e => setAcc({ ...acc, signature: e.target.value } as Account)} placeholder="<p>— Maya</p>" />
      </label>
      {a.provider === 'imap' && (
        <div className="grid grid-cols-[1fr_80px_1fr_80px] gap-2">
          <input className="input" value={acc.imapServer} onChange={e => setAcc({ ...acc, imapServer: e.target.value } as Account)} aria-label="IMAP server" />
          <input className="input" type="number" value={acc.imapPort} onChange={e => setAcc({ ...acc, imapPort: Number(e.target.value) } as Account)} aria-label="IMAP port" />
          <input className="input" value={acc.smtpServer} onChange={e => setAcc({ ...acc, smtpServer: e.target.value } as Account)} aria-label="SMTP server" />
          <input className="input" type="number" value={acc.smtpPort} onChange={e => setAcc({ ...acc, smtpPort: Number(e.target.value) } as Account)} aria-label="SMTP port" />
        </div>
      )}
      {a.authType === 'password' && (
        <input className="input" type="password" placeholder="New password (leave empty to keep current)" value={password} onChange={e => setPassword(e.target.value)} />
      )}
      <div className="flex gap-1 justify-end">
        {confirm ? (
          <>
            <span className="text-[12px] self-center text-[var(--text-secondary)]">Remove account and its local mail?</span>
            <button className="btn" onClick={() => setConfirm(false)}>Keep</button>
            <button className="btn btn-danger" onClick={remove}>Remove</button>
          </>
        ) : (
          <button className="btn btn-ghost btn-danger" onClick={() => setConfirm(true)}><Trash2 size={13} /> Remove</button>
        )}
        <button className="btn btn-primary" disabled={!dirty} onClick={save}>Save</button>
      </div>
    </div>
  )
}

function AccountsTab() {
  const { accounts, set } = useApp()
  const { s, save } = useSettingsDraft()
  const [oauth, setOauth] = useState({ g: s.googleClientId, gs: s.googleClientSecret, m: s.microsoftClientId })
  return (
    <div className="space-y-3">
      {accounts.map(a => <AccountEditor key={a.id} a={a} />)}
      {accounts.length < 5 && (
        <button className="btn" onClick={() => set({ settingsOpen: false, onboardingOpen: true })}><Plus size={14} /> Add account</button>
      )}
      <details className="card p-4">
        <summary className="cursor-pointer text-[13px] font-medium">OAuth app registration (Gmail / Microsoft sign-in)</summary>
        <p className="text-[12px] text-[var(--text-secondary)] mt-2">
          Browser sign-in needs an OAuth client registered for your chatMail build (Google Cloud "Desktop app" client; Microsoft Entra
          "public client" with IMAP.AccessAsUser.All and SMTP.Send). Without one, use an app password.
        </p>
        <div className="grid gap-2 mt-3">
          <input className="input" placeholder="Google client ID" value={oauth.g} onChange={e => setOauth({ ...oauth, g: e.target.value })} />
          <input className="input" placeholder="Google client secret" value={oauth.gs} onChange={e => setOauth({ ...oauth, gs: e.target.value })} />
          <input className="input" placeholder="Microsoft client (application) ID" value={oauth.m} onChange={e => setOauth({ ...oauth, m: e.target.value })} />
          <div className="flex justify-end">
            <button className="btn btn-primary" onClick={() => save({ googleClientId: oauth.g.trim(), googleClientSecret: oauth.gs.trim(), microsoftClientId: oauth.m.trim() })}>Save</button>
          </div>
        </div>
      </details>
    </div>
  )
}

function LabelsTab() {
  const { labels, accounts, loadLabels, toast } = useApp()
  const [name, setName] = useState('')
  const [color, setColor] = useState(LABEL_SWATCHES[0])
  const [accountId, setAccountId] = useState('')
  const [parentId, setParentId] = useState('')
  const create = async () => {
    if (!name.trim()) return
    try { await Labels.Create(asLabel({ name, color, accountId, parentId })); setName(''); await loadLabels() } catch (e) { toast(errMsg(e), 'error') }
  }
  return (
    <div className="space-y-4">
      <div className="card p-4 space-y-2">
        <div className="text-[13px] font-medium">New label</div>
        <div className="flex gap-2">
          <input className="input" placeholder="Name" value={name} onChange={e => setName(e.target.value)} onKeyDown={e => e.key === 'Enter' && create()} />
          <select className="input !w-44" value={accountId} onChange={e => setAccountId(e.target.value)} aria-label="Account">
            <option value="">All accounts</option>
            {accounts.map(a => <option key={a.id} value={a.id}>{a.emailAddress}</option>)}
          </select>
          <select className="input !w-36" value={parentId} onChange={e => setParentId(e.target.value)} aria-label="Parent label">
            <option value="">No parent</option>
            {labels.map(l => <option key={l.id} value={l.id}>{l.name}</option>)}
          </select>
        </div>
        <div className="flex gap-1.5 items-center">
          {LABEL_SWATCHES.map(c => (
            <button key={c} aria-label={`Colour ${c}`} onClick={() => setColor(c)} className="w-6 h-6 rounded-full border-2"
              style={{ background: c, borderColor: c === color ? 'var(--text-primary)' : 'transparent' }} />
          ))}
          <div className="flex-1" />
          <button className="btn btn-primary" onClick={create}>Create</button>
        </div>
      </div>
      <div className="card divide-y divide-[var(--border-soft)]">
        {labels.map(l => <LabelRow key={l.id} id={l.id} />)}
        {!labels.length && <div className="p-4 text-[13px] text-[var(--text-secondary)]">No labels yet.</div>}
      </div>
    </div>
  )
}

function LabelRow({ id }: { id: string }) {
  const { labels, accounts, loadLabels, toast } = useApp()
  const l = labels.find(x => x.id === id)!
  const [name, setName] = useState(l.name)
  const update = async (patch: Partial<typeof l>) => {
    try { await Labels.Update(asLabel({ ...l, ...patch })); await loadLabels() } catch (e) { toast(errMsg(e), 'error') }
  }
  return (
    <div className="flex items-center gap-2 px-4 py-2">
      <select className="w-6 h-6 rounded-full appearance-none cursor-pointer text-transparent" style={{ background: l.color }} value={l.color}
        onChange={e => update({ color: e.target.value })} aria-label="Label colour">
        {LABEL_SWATCHES.map(c => <option key={c} value={c} style={{ background: c, color: '#000' }}>{c}</option>)}
      </select>
      <input className="input !border-transparent hover:!border-[var(--border-soft)] flex-1" value={name} onChange={e => setName(e.target.value)}
        onBlur={() => name !== l.name && update({ name })} aria-label="Label name" />
      <select className="input !w-36" value={l.parentId} onChange={e => update({ parentId: e.target.value })} aria-label="Parent label">
        <option value="">No parent</option>
        {labels.filter(x => x.id !== l.id).map(x => <option key={x.id} value={x.id}>{x.name}</option>)}
      </select>
      <span className="text-[11px] text-[var(--text-secondary)] w-32 truncate">{accounts.find(a => a.id === l.accountId)?.emailAddress ?? 'All accounts'}</span>
      <button className="btn btn-ghost btn-square" aria-label="Delete label" onClick={async () => { await Labels.Delete(l.id); await loadLabels() }}><Trash2 size={14} /></button>
    </div>
  )
}

function NotificationsTab() {
  const { accounts, loadSettings, loadAccounts, toast } = useApp()
  const [n, setN] = useState<NotificationSettings | null>(null)
  useEffect(() => { void Notifications.GetSettings().then(setN) }, [])
  if (!n) return null
  const save = async (patch: Partial<NotificationSettings>) => {
    const next = { ...n, ...patch } as NotificationSettings
    setN(next)
    try { await Notifications.UpdateSettings(asNotif(next)); await Promise.all([loadSettings(), loadAccounts()]) } catch (e) { toast(errMsg(e), 'error') }
  }
  const tempOn = n.dndUntil > Date.now()
  return (
    <div>
      <Row label="Desktop notifications" hint="Sender, subject and a one-line snippet. Several messages from one person within 5 minutes collapse into one.">
        <Toggle label="Notifications" on={n.enabled} onChange={v => save({ enabled: v })} />
      </Row>
      <Row label="Do Not Disturb" hint={tempOn ? `On until ${new Date(n.dndUntil).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })}` : 'Silence all notifications'}>
        <div className="flex gap-2 items-center">
          {!n.dnd && !tempOn && <button className="btn !py-1" onClick={async () => { await Notifications.TriggerDND(60); setN(await Notifications.GetSettings()); await loadSettings() }}>1 hour</button>}
          {tempOn && <button className="btn !py-1" onClick={async () => { await Notifications.TriggerDND(-1); setN(await Notifications.GetSettings()); await loadSettings() }}>End now</button>}
          <Toggle label="Do Not Disturb" on={n.dnd} onChange={v => save({ dnd: v })} />
        </div>
      </Row>
      <Row label="Scheduled quiet hours">
        <div className="flex items-center gap-2">
          <input type="time" className="input !w-28" value={n.dndStart} onChange={e => save({ dndStart: e.target.value })} aria-label="Quiet hours start" />
          <span className="text-[var(--text-secondary)]">–</span>
          <input type="time" className="input !w-28" value={n.dndEnd} onChange={e => save({ dndEnd: e.target.value })} aria-label="Quiet hours end" />
          <Toggle label="Scheduled quiet hours" on={n.dndScheduled} onChange={v => save({ dndScheduled: v })} />
        </div>
      </Row>
      <div className="text-[12px] font-semibold uppercase tracking-wide text-[var(--text-secondary)] pt-4 pb-1">Per account</div>
      {accounts.map(a => (
        <Row key={a.id} label={a.displayName || a.emailAddress} hint={a.emailAddress}>
          <Toggle label={`Notifications for ${a.emailAddress}`} on={n.perAccount[a.id] ?? true} onChange={v => save({ perAccount: { ...n.perAccount, [a.id]: v } })} />
        </Row>
      ))}
    </div>
  )
}

function KeyboardTab() {
  const { s, save } = useSettingsDraft()
  const [recording, setRecording] = useState('')
  useEffect(() => {
    if (!recording) return
    const onKey = (e: KeyboardEvent) => {
      e.preventDefault()
      e.stopPropagation()
      if (e.key !== 'Escape') void save({ shortcuts: { ...s.shortcuts, [recording]: e.key } })
      setRecording('')
    }
    window.addEventListener('keydown', onKey, true)
    return () => window.removeEventListener('keydown', onKey, true)
  }, [recording, s, save])
  const keyFor = (id: string, def: string) => s.shortcuts?.[id] || def
  const used: Record<string, number> = {}
  for (const sc of SHORTCUTS) { const k = keyFor(sc.id, sc.key); used[k] = (used[k] ?? 0) + 1 }
  return (
    <div>
      <p className="text-[12px] text-[var(--text-secondary)] mb-2">Single-key shortcuts work when you're not typing. Click a key to remap it. <kbd>⌘K</kbd> opens the command palette, <kbd>⌘↵</kbd> sends, <kbd>⌘,</kbd> opens settings.</p>
      {SHORTCUTS.map(sc => {
        const k = keyFor(sc.id, sc.key)
        return (
          <Row key={sc.id} label={sc.label} hint={used[k] > 1 ? 'Conflicts with another shortcut' : undefined}>
            <div className="flex items-center gap-1">
              <button className="chip !font-mono min-w-[64px] justify-center" data-on={recording === sc.id} onClick={() => setRecording(sc.id)}>
                {recording === sc.id ? 'press a key…' : k === ' ' ? 'Space' : k}
              </button>
              {s.shortcuts?.[sc.id] && (
                <button className="btn btn-ghost btn-square" aria-label="Reset" title="Reset to default"
                  onClick={() => { const next = { ...s.shortcuts }; delete next[sc.id]; void save({ shortcuts: next }) }}>
                  <RotateCcw size={12} />
                </button>
              )}
            </div>
          </Row>
        )
      })}
    </div>
  )
}

function AboutTab() {
  const [info, setInfo] = useState<{ version: string; dataDir: string; messages: number; platform: string } | null>(null)
  useEffect(() => { void SettingsApi.Info().then(setInfo) }, [])
  return (
    <div className="text-center py-6">
      <img src={logo} alt="" className="w-20 h-20 mx-auto" />
      <div className="text-[18px] font-semibold mt-2">chatMail</div>
      <div className="text-[var(--text-secondary)] text-[13px]">Version {info?.version} · {info?.platform}</div>
      <p className="text-[13px] mt-4 max-w-[380px] mx-auto">A calm, conversation-first email client. No telemetry; your mail only travels between this device and your own mail servers.</p>
      <div className="text-[12px] text-[var(--text-secondary)] mt-4 selectable">{info?.messages} messages indexed · {info?.dataDir}</div>
    </div>
  )
}

export function SettingsModal() {
  const { settingsTab, set, settings } = useApp()
  if (!settings) return null
  return (
    <Modal title="Settings" onClose={() => set({ settingsOpen: false })} width={820}>
      {/* Fixed height so the dialog (and its tab list) doesn't jump when switching tabs. */}
      <div className="flex h-[min(620px,78vh)]">
        <nav className="w-44 shrink-0 border-r border-[var(--border-soft)] p-2 space-y-0.5">
          {TABS.map(tb => (
            <button key={tb.id} className="menu-item" data-active={settingsTab === tb.id} onClick={() => set({ settingsTab: tb.id })}>{tb.label}</button>
          ))}
        </nav>
        <div className="flex-1 p-5 overflow-y-auto">
          {settingsTab === 'general' && <GeneralTab />}
          {settingsTab === 'accounts' && <AccountsTab />}
          {settingsTab === 'labels' && <LabelsTab />}
          {settingsTab === 'notifications' && <NotificationsTab />}
          {settingsTab === 'keyboard' && <KeyboardTab />}
          {settingsTab === 'about' && <AboutTab />}
        </div>
      </div>
    </Modal>
  )
}
