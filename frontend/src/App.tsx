import { useEffect, useState } from 'react'
import { Loader2 } from 'lucide-react'
import { useApp } from './store/app'
import { EventsOn, SettingsApi, type AccountStatus, type SendResult } from './lib/api'
import { useShortcuts } from './hooks/shortcuts'
import { useLayout, MIN_CHAT_WIDTH } from './store/layout'
import { Sidebar } from './components/Sidebar'
import { ConversationList } from './components/ConversationList'
import { ChatView } from './components/ChatView'
import { Composer } from './components/Composer'
import { Welcome, AddAccountModal } from './components/Onboarding'
import { SettingsModal } from './components/SettingsModal'
import { CommandPalette } from './components/CommandPalette'
import { ContactsList, ContactDetailView } from './components/ContactsView'
import { Toasts } from './components/Toasts'
import { TopBar } from './components/TopBar'

/** Coalesces bursts of backend events (e.g. initial sync) into one refresh. */
function debounced(fn: () => void, ms: number) {
  let t = 0
  return () => { window.clearTimeout(t); t = window.setTimeout(fn, ms) }
}

function useBackendEvents() {
  useEffect(() => {
    const s = () => useApp.getState()
    const refreshList = debounced(() => { void s().loadConversations(); void s().loadCounts(); void s().loadLabels() }, 250)
    const refreshConv = debounced(() => void s().reloadConversation(), 150)
    const offs = [
      EventsOn('mail:new', (e: { conversationId: string }) => {
        refreshList()
        if (e.conversationId === s().selectedId) refreshConv()
      }),
      EventsOn('conversation:updated', (id: string) => {
        refreshList()
        if (id === s().selectedId) refreshConv()
      }),
      EventsOn('conversations:reload', refreshList),
      EventsOn('counts:changed', debounced(() => void s().loadCounts(), 200)),
      EventsOn('labels:changed', () => void s().loadLabels()),
      EventsOn('contacts:changed', () => void s().loadContacts()),
      EventsOn('accounts:changed', () => void s().loadAccounts()),
      EventsOn('settings:changed', () => void s().loadSettings()),
      EventsOn('account:status', (st: AccountStatus) => s().setStatus(st)),
      EventsOn('sync:progress', (st: AccountStatus) => s().setStatus(st)),
      EventsOn('sync:done', refreshList),
      EventsOn('draft:saved', (e: { conversationId: string }) => { if (e.conversationId && e.conversationId === s().selectedId) refreshConv() }),
      EventsOn('send:result', (r: SendResult) => {
        if (r.status === 'sent') refreshConv()
        if (r.status === 'failed') s().toast(`A message failed to send: ${r.error}`, 'error')
        refreshList()
      }),
      EventsOn('notification:open', (convId: string) => { if (convId) void s().select(convId) }),
      EventsOn('badge', (n: number) => {
        s().set({ unreadTotal: n })
        SettingsApi.SetTitle(n > 0 ? `chatMail (${n})` : 'chatMail')
      }),
      EventsOn('error', (msg: string) => s().toast(msg, 'error')),
    ]
    return () => offs.forEach(off => off())
  }, [])
}

function useTheme() {
  const theme = useApp(s => s.settings?.theme)
  useEffect(() => {
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const apply = () => {
      const dark = theme === 'dark' || (theme === 'system' && mq.matches)
      document.documentElement.dataset.theme = dark ? 'dark' : 'light'
    }
    apply()
    mq.addEventListener('change', apply)
    return () => mq.removeEventListener('change', apply)
  }, [theme])
}

function useWindowWidth() {
  const [w, setW] = useState(window.innerWidth)
  useEffect(() => {
    const on = () => setW(window.innerWidth)
    window.addEventListener('resize', on)
    return () => window.removeEventListener('resize', on)
  }, [])
  return w
}

export default function App() {
  const { ready, accounts, mode, composer, settingsOpen, paletteOpen, onboardingOpen, init, settings } = useApp()
  useBackendEvents()
  useShortcuts()
  useTheme()
  useEffect(() => { void init() }, [init])
  const width = useWindowWidth()
  const panes = useLayout(s => s.widths)
  const searching = useApp(s => s.searchText.trim() !== '')

  if (!ready) {
    return <div className="h-full grid place-items-center"><Loader2 className="animate-spin text-[var(--text-secondary)]" /></div>
  }
  if (!accounts.length) {
    return <><Welcome /><Toasts /></>
  }
  const modalComposer = settings?.composerMode === 'modal'
  // With the composer docked, keep the chat readable on narrower windows by hiding the list.
  const hideList = !searching && !!composer && !modalComposer && width - panes.sidebar - panes.list - panes.composer < MIN_CHAT_WIDTH
  return (
    <div className="h-full flex flex-col">
      <TopBar />
      <div className="flex-1 min-h-0 flex">
      <Sidebar />
      {mode === 'contacts' ? (
        <>
          <ContactsList />
          <ContactDetailView />
        </>
      ) : (
        <>
          {!hideList && <ConversationList />}
          <ChatView />
        </>
      )}
      {composer && !modalComposer && <Composer key={composer.key} />}
      </div>
      {composer && modalComposer && <Composer key={composer.key} />}
      {settingsOpen && <SettingsModal />}
      {onboardingOpen && <AddAccountModal />}
      {paletteOpen && <CommandPalette />}
      <Toasts />
    </div>
  )
}
