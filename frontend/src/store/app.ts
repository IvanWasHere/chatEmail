import { create } from 'zustand'
import {
  Accounts, Conversations, Labels, Contacts, Messages, Search, SettingsApi,
  asFilter, asQuery, errMsg,
  type Account, type AccountStatus, type AppSettings, type Conversation, type ConversationView,
  type Contact, type Draft, type Label, type SearchResults,
} from '../lib/api'

export type ViewKey = 'inbox' | 'sent' | 'drafts' | 'archive' | 'starred' | 'spam' | 'trash' | 'label' | 'all'
export type Mode = 'mail' | 'contacts'

export interface ViewState {
  view: ViewKey
  accountId: string
  labelId: string
}

export interface SearchFilters {
  accountId: string
  labelId: string
  from: string
  range: '' | '7d' | '30d' | '1y'
  hasAttachment: boolean
}

export interface Toast {
  id: number
  text: string
  tone: 'info' | 'error' | 'success'
  action?: { label: string; run: () => void }
}

export interface ComposerState {
  draft: Draft
  key: number // remount editor when a different draft is opened
}

interface AppState {
  ready: boolean
  accounts: Account[]
  labels: Label[]
  counts: Record<string, number>
  statuses: Record<string, AccountStatus>
  settings: AppSettings | null
  unreadTotal: number

  mode: Mode
  view: ViewState
  conversations: Conversation[]
  listLoading: boolean
  selectedId: string
  checked: string[]
  conv: ConversationView | null
  convLoading: boolean
  scrollPositions: Record<string, number>

  searchText: string
  searchFilters: SearchFilters
  searchResults: SearchResults | null
  searching: boolean

  contacts: Contact[]
  selectedContactId: string

  composer: ComposerState | null
  paletteOpen: boolean
  settingsOpen: boolean
  settingsTab: string
  onboardingOpen: boolean
  toasts: Toast[]

  init: () => Promise<void>
  loadAccounts: () => Promise<void>
  loadLabels: () => Promise<void>
  loadCounts: () => Promise<void>
  loadSettings: () => Promise<void>
  loadConversations: () => Promise<void>
  setView: (v: Partial<ViewState>) => void
  setMode: (m: Mode) => void
  select: (id: string) => Promise<void>
  reloadConversation: () => Promise<void>
  loadOlder: () => Promise<void>
  toggleChecked: (id: string, on?: boolean) => void
  clearChecked: () => void
  setSearchText: (t: string) => void
  clearSearch: () => void
  searchFocused: boolean
  setSearchFilters: (f: Partial<SearchFilters>) => void
  runSearch: () => Promise<void>
  loadContacts: () => Promise<void>
  openComposer: (d: Partial<Draft>) => void
  closeComposer: () => void
  toast: (text: string, tone?: Toast['tone'], action?: Toast['action']) => void
  dismissToast: (id: number) => void
  setStatus: (s: AccountStatus) => void
  set: (p: Partial<AppState>) => void
}

let toastSeq = 1
let listSeq = 0

const emptyFilters: SearchFilters = { accountId: '', labelId: '', from: '', range: '', hasAttachment: false }

export const useApp = create<AppState>((set, get) => ({
  ready: false,
  accounts: [],
  labels: [],
  counts: {},
  statuses: {},
  settings: null,
  unreadTotal: 0,
  mode: 'mail',
  view: { view: 'inbox', accountId: '', labelId: '' },
  conversations: [],
  listLoading: false,
  selectedId: '',
  checked: [],
  conv: null,
  convLoading: false,
  scrollPositions: {},
  searchText: '',
  searchFilters: emptyFilters,
  searchFocused: false,
  searchResults: null,
  searching: false,
  contacts: [],
  selectedContactId: '',
  composer: null,
  paletteOpen: false,
  settingsOpen: false,
  settingsTab: 'accounts',
  onboardingOpen: false,
  toasts: [],

  init: async () => {
    await Promise.all([get().loadSettings(), get().loadAccounts(), get().loadLabels(), get().loadCounts()])
    const st = await Accounts.Statuses()
    const statuses: Record<string, AccountStatus> = {}
    for (const s of st) statuses[s.accountId] = s
    set({ statuses, ready: true })
    await get().loadConversations()
  },

  loadAccounts: async () => set({ accounts: await Accounts.List() }),
  loadLabels: async () => set({ labels: await Labels.List() }),
  loadCounts: async () => set({ counts: await Conversations.Counts() }),
  loadSettings: async () => set({ settings: await SettingsApi.Get() }),

  loadConversations: async () => {
    const seq = ++listSeq
    const { view } = get()
    set({ listLoading: true })
    try {
      const list = await Conversations.List(asFilter({ view: view.view, accountId: view.accountId, labelId: view.labelId, limit: 1000 }))
      if (seq !== listSeq) return
      const ids = new Set(list.map(c => c.id))
      set({ conversations: list, listLoading: false, checked: get().checked.filter(id => ids.has(id)) })
    } catch (e) {
      set({ listLoading: false })
      get().toast(errMsg(e), 'error')
    }
  },

  setView: (v) => {
    set({ view: { ...get().view, ...v }, mode: 'mail', checked: [], searchText: '', searchResults: null })
    void get().loadConversations()
  },

  setMode: (m) => {
    set({ mode: m })
    if (m === 'contacts') void get().loadContacts()
  },

  select: async (id) => {
    const { selectedId, conv } = get()
    if (selectedId && conv && selectedId !== id) {
      const el = document.getElementById('chat-scroll')
      if (el) set({ scrollPositions: { ...get().scrollPositions, [selectedId]: el.scrollTop } })
    }
    set({ selectedId: id, mode: 'mail' })
    if (!id) {
      set({ conv: null })
      return
    }
    set({ convLoading: true })
    try {
      const v = await Conversations.Get(id)
      if (get().selectedId === id) set({ conv: v, convLoading: false })
    } catch (e) {
      set({ convLoading: false, conv: null })
      get().toast(errMsg(e), 'error')
    }
  },

  reloadConversation: async () => {
    const { selectedId, conv } = get()
    if (!selectedId) return
    try {
      const fresh = await Conversations.Get(selectedId)
      // Keep older pages the user already loaded.
      if (conv && conv.conversation.id === selectedId && conv.messages.length > fresh.messages.length) {
        const known = new Set(fresh.messages.map(m => m.id))
        const older = conv.messages.filter(m => !known.has(m.id) && m.sentAt < (fresh.messages[0]?.sentAt ?? Infinity))
        fresh.messages = [...older, ...fresh.messages]
        fresh.hasMore = conv.hasMore
      }
      if (get().selectedId === selectedId) set({ conv: fresh })
    } catch {
      set({ conv: null, selectedId: '' })
    }
  },

  loadOlder: async () => {
    const { conv } = get()
    if (!conv || !conv.messages.length) return
    const older = await Conversations.LoadOlder(conv.conversation.id, conv.messages[0].sentAt)
    const cur = get().conv
    if (!cur || cur.conversation.id !== conv.conversation.id) return
    set({ conv: { ...cur, messages: [...older.messages, ...cur.messages], hasMore: older.hasMore } as ConversationView })
  },

  toggleChecked: (id, on) => {
    const cur = new Set(get().checked)
    const want = on ?? !cur.has(id)
    if (want) cur.add(id)
    else cur.delete(id)
    set({ checked: [...cur] })
  },
  clearChecked: () => set({ checked: [] }),

  setSearchText: (t) => {
    // Results render in the mail list, so leave the contacts screen when a search starts.
    set(t.trim() && get().mode !== 'mail' ? { searchText: t, mode: 'mail' } : { searchText: t })
  },
  clearSearch: () => set({ searchText: '', searchFilters: emptyFilters, searchResults: null }),
  setSearchFilters: (f) => {
    set({ searchFilters: { ...get().searchFilters, ...f } })
    void get().runSearch()
  },

  runSearch: async () => {
    const { searchText, searchFilters: f } = get()
    const active = searchText.trim() || f.from || f.hasAttachment || f.range || f.accountId || f.labelId
    if (!active) {
      set({ searchResults: null, searching: false })
      return
    }
    const now = Date.now()
    const span = { '7d': 7, '30d': 30, '1y': 365 }
    const dateFrom = f.range ? now - span[f.range] * 86400000 : 0
    set({ searching: true })
    try {
      const res = await Search.Query(asQuery({
        text: searchText, accountId: f.accountId, labelId: f.labelId, from: f.from,
        dateFrom, dateTo: 0, hasAttachment: f.hasAttachment, limit: 50,
      }))
      if (get().searchText === searchText) set({ searchResults: res, searching: false })
    } catch (e) {
      set({ searching: false })
      get().toast(errMsg(e), 'error')
    }
  },

  loadContacts: async () => set({ contacts: await Contacts.List() }),

  openComposer: (d) => {
    const { accounts, view, conv } = get()
    const accountId = d.accountId || conv?.conversation.accountId || view.accountId || accounts[0]?.id || ''
    const draft = {
      id: '', accountId, conversationId: '', mode: 'new', to: [], cc: [], bcc: [], subject: '', bodyHtml: '', bodyText: '',
      attachments: [], inReplyTo: '', references: [], forwardOf: '', status: 'draft', scheduledAt: 0, attempts: 0,
      nextAttemptAt: 0, lastError: '', updatedAt: 0, ...d,
    } as Draft
    if (!draft.id) draft.id = crypto.randomUUID()
    set({ composer: { draft, key: Date.now() } })
  },
  closeComposer: () => set({ composer: null }),

  toast: (text, tone = 'info', action) => {
    const id = toastSeq++
    set({ toasts: [...get().toasts, { id, text, tone, action }] })
    setTimeout(() => get().dismissToast(id), tone === 'error' ? 7000 : 4000)
  },
  dismissToast: (id) => set({ toasts: get().toasts.filter(t => t.id !== id) }),

  setStatus: (s) => set({ statuses: { ...get().statuses, [s.accountId]: s } }),
  set: (p) => set(p),
}))

/** Bulk/single conversation actions with an undo toast, shared by list, chat view and shortcuts. */
export const actions = {
  async archive(ids: string[]) {
    if (!ids.length) return
    const s = useApp.getState()
    const inArchive = s.view.view === 'archive'
    await Conversations.Archive(ids, !inArchive)
    afterRemove(ids)
    s.toast(inArchive ? 'Moved to Inbox' : `Archived ${ids.length > 1 ? ids.length + ' conversations' : ''}`.trim(), 'info',
      inArchive ? undefined : { label: 'Undo', run: () => void Conversations.Archive(ids, false) })
  },
  async trash(ids: string[]) {
    if (!ids.length) return
    const s = useApp.getState()
    if (s.view.view === 'trash') {
      await Conversations.DeleteForever(ids)
      afterRemove(ids)
      s.toast('Deleted forever')
      return
    }
    await Conversations.Trash(ids, true)
    afterRemove(ids)
    s.toast('Moved to Trash', 'info', { label: 'Undo', run: () => void Conversations.Trash(ids, false) })
  },
  async spam(ids: string[], on = true) {
    if (!ids.length) return
    await Conversations.Spam(ids, on)
    afterRemove(ids)
    useApp.getState().toast(on ? 'Marked as spam' : 'Not spam — moved back')
  },
  async restore(ids: string[]) {
    const s = useApp.getState()
    if (s.view.view === 'trash') await Conversations.Trash(ids, false)
    if (s.view.view === 'spam') await Conversations.Spam(ids, false)
    if (s.view.view === 'archive') await Conversations.Archive(ids, false)
    afterRemove(ids)
  },
  async star(ids: string[], on?: boolean) {
    if (!ids.length) return
    const s = useApp.getState()
    const cur = s.conversations.find(c => c.id === ids[0]) ?? s.conv?.conversation
    await Conversations.Star(ids, on ?? !cur?.starred)
  },
  async markRead(ids: string[], read: boolean) {
    if (!ids.length) return
    await Conversations.MarkRead(ids, read)
  },
  async reply(mode: 'reply' | 'replyAll' | 'forward', convId?: string, messageId?: string) {
    const s = useApp.getState()
    const id = convId || s.selectedId
    if (!id && !messageId) return
    try {
      const d = messageId
        ? await Messages.ReplyContext(messageId, mode)
        : await Messages.ReplyContextForConversation(id, mode)
      s.openComposer(d)
    } catch (e) {
      s.toast(errMsg(e), 'error')
    }
  },
}

function afterRemove(ids: string[]) {
  const s = useApp.getState()
  s.clearChecked()
  if (ids.includes(s.selectedId)) {
    // Move selection to the next conversation in the list, like a mail client should.
    const list = s.conversations
    const idx = list.findIndex(c => c.id === s.selectedId)
    const next = list.slice(idx + 1).find(c => !ids.includes(c.id)) ?? list.slice(0, idx).reverse().find(c => !ids.includes(c.id))
    void s.select(next?.id ?? '')
  }
  void s.loadConversations()
}
