// Typed access to the Go services (PRD §10.2). Generated bindings live in /wailsjs.
export * as Accounts from '../../wailsjs/go/api/Accounts'
export * as Conversations from '../../wailsjs/go/api/Conversations'
export * as Messages from '../../wailsjs/go/api/Messages'
export * as Contacts from '../../wailsjs/go/api/Contacts'
export * as Labels from '../../wailsjs/go/api/Labels'
export * as Search from '../../wailsjs/go/api/Search'
export * as Notifications from '../../wailsjs/go/api/Notifications'
export * as SettingsApi from '../../wailsjs/go/api/Settings'
export { EventsOn, OnFileDrop, OnFileDropOff } from '../../wailsjs/runtime/runtime'

import { store, core, api } from '../../wailsjs/go/models'

export type Account = store.Account
export type Conversation = store.Conversation
export type Message = store.Message
export type Attachment = store.Attachment
export type Contact = store.Contact
export type ContactDetail = store.ContactDetail
export type Label = store.Label
export type Draft = store.Draft
export type DraftAttachment = store.DraftAttachment
export type ListFilter = store.ListFilter
export type SearchQuery = store.SearchQuery
export type SearchResults = store.SearchResults
export type Address = store.Address
export type ConversationView = core.ConversationView
export type AccountStatus = core.AccountStatus
export type AppSettings = core.Settings
export type NewAccountInput = core.NewAccountInput
export type SendResult = core.SendResult
export type NotificationSettings = api.NotificationSettings

/** Plain object → Wails model class (bindings accept either, but TS wants the class). */
export const asDraft = (d: Partial<Draft>) => store.Draft.createFrom(d)
export const asFilter = (f: Partial<ListFilter>) => store.ListFilter.createFrom(f)
export const asQuery = (q: Partial<SearchQuery>) => store.SearchQuery.createFrom(q)
export const asSettings = (s: Partial<AppSettings>) => core.Settings.createFrom(s)
export const asAccountInput = (s: Partial<NewAccountInput>) => core.NewAccountInput.createFrom(s)
export const asAccount = (a: Partial<Account>) => store.Account.createFrom(a)
export const asLabel = (l: Partial<Label>) => store.Label.createFrom(l)
export const asContact = (c: Partial<Contact>) => store.Contact.createFrom(c)
export const asNotif = (n: Partial<NotificationSettings>) => api.NotificationSettings.createFrom(n)

export function errMsg(e: unknown): string {
  if (typeof e === 'string') return e
  if (e instanceof Error) return e.message
  return String(e)
}
