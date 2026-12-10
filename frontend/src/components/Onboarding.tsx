import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ArrowLeft, CheckCircle2, KeyRound, Loader2, Server, Sparkles } from 'lucide-react'
import { useApp } from '../store/app'
import { Accounts, SettingsApi, asAccountInput, errMsg, type NewAccountInput } from '../lib/api'
import { Modal } from './Modal'
import logo from '../assets/logo.png'

type Provider = 'gmail' | 'microsoft' | 'imap'

const PROVIDERS: { id: Provider; name: string; hint: string; emoji: string }[] = [
  { id: 'gmail', name: 'Gmail / Google Workspace', hint: 'Sign in with Google or use an app password', emoji: '✉️' },
  { id: 'microsoft', name: 'Microsoft 365 / Outlook.com', hint: 'Sign in with Microsoft or use an app password', emoji: '📮' },
  { id: 'imap', name: 'Other (IMAP / SMTP)', hint: 'Any mail server: Fastmail, iCloud, your own domain…', emoji: '🛠️' },
]

const APP_PASSWORD_HELP: Record<string, string> = {
  gmail: 'https://support.google.com/accounts/answer/185833',
  microsoft: 'https://support.microsoft.com/account-billing/5896ed9b-4263-e681-128a-a6f2979a7944',
}

function Wizard({ onDone, onCancel }: { onDone: () => void; onCancel?: () => void }) {
  const { t } = useTranslation()
  const toast = useApp(s => s.toast)
  const [provider, setProvider] = useState<Provider | null>(null)
  const [oauthReady, setOauthReady] = useState(false)
  const [auth, setAuth] = useState<'oauth' | 'password'>('password')
  const [form, setForm] = useState<Partial<NewAccountInput>>({ imapPort: 993, smtpPort: 465 })
  const [busy, setBusy] = useState<'' | 'test' | 'add'>('')
  const [error, setError] = useState('')
  const [tested, setTested] = useState(false)

  useEffect(() => {
    if (!provider) return
    void Accounts.Presets(provider).then(p => {
      setOauthReady(p.oauthReady)
      setAuth(p.oauthReady ? 'oauth' : 'password')
      setForm(f => ({ ...f, imapServer: p.imapServer, imapPort: p.imapPort, smtpServer: p.smtpServer, smtpPort: p.smtpPort }))
    })
  }, [provider])

  const set = (p: Partial<NewAccountInput>) => { setForm(f => ({ ...f, ...p })); setTested(false); setError('') }
  const input = () => asAccountInput({ ...form, provider: provider!, authType: auth })

  const test = async () => {
    setBusy('test'); setError('')
    try { await Accounts.TestConnection(input()); setTested(true) } catch (e) { setError(errMsg(e)) } finally { setBusy('') }
  }
  const add = async () => {
    setBusy('add'); setError('')
    try {
      await Accounts.Add(input())
      toast(t('onboarding.connected', 'Account connected — syncing the last 30 days in the background'), 'success')
      onDone()
    } catch (e) { setError(errMsg(e)) } finally { setBusy('') }
  }

  if (!provider) {
    return (
      <div className="p-5 space-y-2">
        {PROVIDERS.map(p => (
          <button key={p.id} className="w-full card px-4 py-3 flex items-center gap-3 text-left hover:border-[var(--accent-primary-strong)]" onClick={() => setProvider(p.id)}>
            <span className="text-2xl">{p.emoji}</span>
            <div>
              <div className="font-medium">{p.name}</div>
              <div className="text-[12px] text-[var(--text-secondary)]">{p.hint}</div>
            </div>
          </button>
        ))}
        {onCancel && <div className="pt-2 text-right"><button className="btn btn-ghost" onClick={onCancel}>Cancel</button></div>}
      </div>
    )
  }

  const custom = provider === 'imap'
  return (
    <div className="p-5 space-y-3">
      <button className="text-[12px] text-[var(--text-secondary)] flex items-center gap-1 hover:underline" onClick={() => { setProvider(null); setError('') }}>
        <ArrowLeft size={12} /> {PROVIDERS.find(p => p.id === provider)?.name}
      </button>
      <div className="grid grid-cols-2 gap-3">
        <label className="col-span-2 text-[12px] text-[var(--text-secondary)]">Email address
          <input className="input mt-1" type="email" autoFocus value={form.email ?? ''} onChange={e => set({ email: e.target.value })} placeholder="you@example.com" />
        </label>
        <label className="col-span-2 text-[12px] text-[var(--text-secondary)]">Your name (shown to recipients)
          <input className="input mt-1" value={form.displayName ?? ''} onChange={e => set({ displayName: e.target.value })} placeholder="Maya Rivera" />
        </label>
      </div>

      {!custom && (
        <div className="flex gap-2">
          <button className="chip" data-on={auth === 'oauth'} disabled={!oauthReady} onClick={() => setAuth('oauth')}
            title={oauthReady ? '' : 'Add an OAuth client ID in Settings → Accounts to enable browser sign-in'}>
            <Sparkles size={11} /> Sign in with browser
          </button>
          <button className="chip" data-on={auth === 'password'} onClick={() => setAuth('password')}><KeyRound size={11} /> App password</button>
        </div>
      )}

      {auth === 'password' && (
        <label className="block text-[12px] text-[var(--text-secondary)]">{custom ? 'Password' : 'App password'}
          <input className="input mt-1" type="password" value={form.password ?? ''} onChange={e => set({ password: e.target.value })} />
          {!custom && (
            <span className="block mt-1">
              Create one in your account security settings.{' '}
              <button className="underline" onClick={() => SettingsApi.OpenURL(APP_PASSWORD_HELP[provider])}>How?</button>
            </span>
          )}
        </label>
      )}
      {auth === 'oauth' && (
        <p className="text-[12px] text-[var(--text-secondary)]">
          Your browser will open to sign in. chatMail stores only a refresh token, in your system keychain.
        </p>
      )}

      {(custom || auth === 'password') && (
        <details open={custom} className="card px-3 py-2">
          <summary className="text-[12px] text-[var(--text-secondary)] cursor-pointer flex items-center gap-1.5"><Server size={12} /> Server settings</summary>
          <div className="grid grid-cols-[1fr_90px] gap-2 mt-2">
            <input className="input" placeholder="IMAP server (imap.example.com)" value={form.imapServer ?? ''} onChange={e => set({ imapServer: e.target.value })} aria-label="IMAP server" />
            <input className="input" type="number" value={form.imapPort ?? 993} onChange={e => set({ imapPort: Number(e.target.value) })} aria-label="IMAP port" />
            <input className="input" placeholder="SMTP server (smtp.example.com)" value={form.smtpServer ?? ''} onChange={e => set({ smtpServer: e.target.value })} aria-label="SMTP server" />
            <input className="input" type="number" value={form.smtpPort ?? 465} onChange={e => set({ smtpPort: Number(e.target.value) })} aria-label="SMTP port" />
            <input className="input col-span-2" placeholder="Username (defaults to email)" value={form.username ?? ''} onChange={e => set({ username: e.target.value })} aria-label="Username" />
          </div>
          <p className="text-[11px] text-[var(--text-secondary)] mt-2">TLS is always used: 993/465 implicit TLS, 143/587 STARTTLS.</p>
        </details>
      )}

      {error && <div className="text-[12px] text-[#B4413B] bg-[color-mix(in_srgb,var(--accent-secondary)_15%,transparent)] rounded-md px-3 py-2 selectable">{error}</div>}
      {tested && <div className="text-[12px] text-[#2a7f62] flex items-center gap-1"><CheckCircle2 size={13} /> Connection works</div>}

      <div className="flex justify-end gap-1 pt-1">
        {auth === 'password' && (
          <button className="btn" onClick={test} disabled={!!busy || !form.email}>
            {busy === 'test' && <Loader2 size={13} className="animate-spin" />} Test connection
          </button>
        )}
        <button className="btn btn-primary" onClick={add} disabled={!!busy || !form.email}>
          {busy === 'add' && <Loader2 size={13} className="animate-spin" />} {auth === 'oauth' ? 'Sign in & connect' : 'Connect'}
        </button>
      </div>
    </div>
  )
}

/** First-run welcome screen (PRD §7.1). */
export function Welcome() {
  const { t } = useTranslation()
  const { init, toast } = useApp()
  const [wizard, setWizard] = useState(false)
  const [busy, setBusy] = useState(false)
  const demo = async () => {
    setBusy(true)
    try { await Accounts.AddDemo(); await init() } catch (e) { toast(errMsg(e), 'error') } finally { setBusy(false) }
  }
  return (
    <div className="h-full flex flex-col">
      <div className="drag h-12 shrink-0" />
      <div className="flex-1 grid place-items-center p-6">
        <div className="card w-[480px] max-w-full overflow-hidden">
          {!wizard ? (
            <div className="p-8 text-center">
              <img src={logo} alt="" className="w-20 h-20 mx-auto mb-3" />
              <h1 className="text-[22px] font-semibold">{t('welcome.title', 'Welcome to chatMail')}</h1>
              <p className="text-[var(--text-secondary)] mt-2 mb-6">{t('welcome.body', 'Email that reads like a conversation. Calm, contextual, continuous.')}</p>
              <button className="btn btn-primary w-full justify-center py-2.5" onClick={() => setWizard(true)}>
                {t('welcome.connect', 'Connect your first account')}
              </button>
              <button className="btn btn-ghost w-full justify-center mt-2 text-[var(--text-secondary)]" onClick={demo} disabled={busy}>
                {busy && <Loader2 size={13} className="animate-spin" />} {t('welcome.demo', 'Explore with demo data')}
              </button>
              <p className="text-[11px] text-[var(--text-secondary)] mt-6">Your mail stays on this device. chatMail talks only to your own mail servers.</p>
            </div>
          ) : (
            <>
              <div className="px-5 pt-4 font-semibold">{t('welcome.chooseProvider', 'Connect an account')}</div>
              <Wizard onDone={() => void init()} onCancel={() => setWizard(false)} />
            </>
          )}
        </div>
      </div>
    </div>
  )
}

export function AddAccountModal() {
  const { set, init } = useApp()
  const close = () => set({ onboardingOpen: false })
  return (
    <Modal title="Add account" onClose={close} width={500}>
      <Wizard onDone={() => { close(); void init() }} onCancel={close} />
    </Modal>
  )
}
