# Product Requirements Document — MintMail

> A pastel, conversation-first desktop email client built with Wails + React.

| Field       | Value                                   |
| ----------- | --------------------------------------- |
| Document    | PRD — MintMail                          |
| Version     | 0.1 (Draft)                             |
| Date        | 2026-12-10                              |
| Owner       | Product                                  |
| Status      | Draft for review                        |
| Audience    | Product Managers + Engineering           |
| Stack       | Wails v2, Go backend, React + TypeScript |
| Target OS   | macOS, Windows, Linux                   |

---

## 1. Executive Summary

MintMail is a cross-platform desktop email client that rethinks how email is read. Instead of presenting each message as an isolated row in a flat inbox, MintMail groups every exchange between a given sender and the user into a single **chat-style conversation thread**. Incoming and outgoing messages alternate as bubbles; attachments appear inline the way they would in a modern messaging app. The result is an inbox that reads like a conversation history rather than a backlog of documents.

The product is built on **Wails v2** (Go backend + native webview frontend) with a **React + TypeScript** UI, giving us a small, fast, native binary without the overhead of Electron. Visual identity is a calm **mint pastel palette** intended to reduce the visual fatigue common in existing email clients.

The MVP ships the chat conversation view, multi-account IMAP/SMTP, compose, and contacts. Labels, global search, notifications, and keyboard shortcuts follow in subsequent releases.

---

## 2. Background & Problem

### 2.1 The Problem

Email was designed as a letter metaphor: discrete, self-contained messages stacked chronologically. Real usage, however, is conversational — a single topic bounces back and forth between two parties over days or weeks. Existing clients force users to reconstruct the thread mentally by:

- Scanning a flat list for matching subject lines.
- Opening each message individually to recall prior context.
- Losing track of which reply came after which.

This is especially painful for **1:1 email threads** (recruiters, vendors, clients, collaborators) where the back-and-forth is the unit of meaning, not the individual message.

### 2.2 Why Now

- Desktop email UX has barely evolved in 15 years; web clients (Gmail, Superhuman) innovated, but native cross-platform clients lag.
- Wails v2 finally offers a lightweight native-webview alternative to Electron, suitable for a single-team project.
- Users increasingly expect chat-style affordances (bubbles, inline attachments, read receipts) from every messaging surface, including email.

### 2.3 Competitive Landscape

| Client       | Strength                          | Gap MintMail fills                          |
| ------------ | --------------------------------- | ------------------------------------------- |
| Gmail / Web  | Labels, search                    | Not native; no chat-bubble rendering        |
| Apple Mail   | Native, simple                    | Flat list; weak threading                   |
| Superhuman   | Speed, keyboard-first             | Paid, web/mac-only, not chat-styled         |
| Outlook      | Enterprise, calendar              | Heavy, list-oriented UX                     |
| Spark        | Smart inbox                       | Cross-device sync requires account; no chat |

MintMail differentiates on **conversation-as-chat rendering** plus a **calm pastel visual identity**, delivered as a native cross-platform binary.

---

## 3. Vision & Goals

### 3.1 Vision

> Make reading email feel like reading a conversation — calm, contextual, and continuous.

### 3.2 Product Goals (next 12 months)

1. **Conversation-first reading.** ≥90% of inbound 1:1 email can be read as a continuous chat thread without switching context.
2. **Calm by design.** Reduce perceived inbox load — measured by user-reported "email fatigue" in beta surveys.
3. **Native everywhere.** Single codebase ships to macOS, Windows, and Linux with no Electron-style memory bloat.
4. **Multi-account unified.** Up to 5 IMAP/SMTP accounts visible in one merged inbox.
5. **Keyboard fluent.** A user can triage 50 emails without touching the mouse.

### 3.3 Non-Goals

- MintMail is **not** a calendar client.
- MintMail is **not** a team collaboration tool (no shared inboxes, no comments on emails).
- MintMail does **not** sync to a cloud service of its own; accounts are connected directly via IMAP/SMTP.
- No built-in AI summarization in v1 (may revisit post-MVP).

---

## 4. Target Users & Personas

### 4.1 Persona A — Maya, the freelance designer

- 2 email accounts (personal Gmail, custom domain SMTP).
- Heavy 1:1 email with clients about deliverables, invoices, revisions.
- Pain: loses track of "did the client already approve v3?" across long threads.
- Wants: see the whole client conversation at a glance, with attachments inline.

### 4.2 Persona B — Tom, startup PM

- 3 accounts (work Google Workspace, personal, side-project).
- Receives 100+ emails/day; triages ruthlessly.
- Pain: inbox overwhelm; list UI makes scanning slow.
- Wants: keyboard shortcuts, labels, fast search, low visual noise.

### 4.3 Persona C — Priya, academic researcher

- 1 university IMAP account.
- Long-running email threads with collaborators, attachments (papers, datasets).
- Pain: digging through nested "Re: Re: Re:" threads to find a specific attachment.
- Wants: attachments visible inline in the conversation, easy export.

---

## 5. Core Concept — Conversation-as-Chat

### 5.1 What is a "Conversation"?

A **Conversation** is the ordered set of all email messages exchanged between the user and a specific counterpart (or set of counterparts) on a shared topic. MintMail derives conversations using a hybrid algorithm:

1. **Email header chaining** — `References`, `In-Reply-To`, and `Subject` prefixes (`Re:`, `Fwd:`) are the primary signal.
2. **Sender-pair grouping** — when headers are missing or broken, messages between the same sender↔recipient pair within a rolling 14-day window collapse into a fallback conversation.
3. **User override** — a user can manually merge or split conversations via the conversation header menu.

### 5.2 Chat Rendering Rules

- **Inbound messages** (from counterpart to user) render as left-aligned bubbles in the counterpart's pastel accent color.
- **Outbound messages** (from user to counterpart) render as right-aligned bubbles in mint green.
- **Timestamps** appear as a centered chip between bubbles when the gap exceeds 60 minutes.
- **Attachments** render inline inside the bubble: image attachments as thumbnails, documents as a card with icon + filename + size, with click-to-open.
- **Quoted text** from prior messages is collapsed by default behind a "Show quoted text" toggle.
- **Read receipts** (if the account's protocol exposes them) appear as a small "seen" footer under the most recent outbound bubble.

### 5.3 Chat View Wireframe (ASCII)

```
+--------------------------------------------------------------------+
|  ←  Maya Rivera · maya@studio.com              ⋮  (menu)           |
|  3 messages · started 2 days ago                                   |
+--------------------------------------------------------------------+
|                                                                    |
|              [ Tue, Dec 8 · 10:14 ]                                |
|                                                                    |
|  +----------------------------+                                    |
|  | Hi Maya, attached is the   |                                    |
|  | v2 brief. Can you confirm  |                                    |
|  | by Friday?                 |                                    |
|  |                            |                                    |
|  | 📎 brief-v2.pdf · 240 KB   |                                    |
|  +----------------------------+                                    |
|                                                                    |
|                                    +----------------------------+   |
|                                    | Got it — reviewing now.   |   |
|                                    | Will send feedback today. |   |
|                                    +----------------------------+   |
|                                                                    |
|              [ Wed, Dec 9 · 09:02 ]                                |
|                                                                    |
|  +----------------------------+                                    |
|  | Quick question — do you    |                                    |
|  | prefer PDF or Figma for    |                                    |
|  | the next round?            |                                    |
|  +----------------------------+                                    |
|                                                                    |
+--------------------------------------------------------------------+
|  [ Reply ]  [ Reply All ]  [ Forward ]  [ Label ▾ ]  [ Archive ]   |
+--------------------------------------------------------------------+
```

---

## 6. Feature Specifications

Features are prioritized as **P0** (MVP-blocker), **P1** (v1.1, within 8 weeks of MVP), **P2** (later).

### 6.1 Multi-Account Management — P0

**Goal:** Connect and surface multiple IMAP/SMTP accounts in a single app.

- Protocols: IMAP for receive, SMTP for send. OAuth2 for Gmail and Microsoft (via Wails' native browser flow).
- Account types supported in MVP: Gmail, Google Workspace, Microsoft 365, Outlook.com, and any custom IMAP/SMTP server.
- A merged **Unified Inbox** view shows conversations from all accounts, sorted by latest activity. Per-account filters available in the sidebar.
- Account colors: each account gets a pastel accent dot (from a fixed palette of 6) so the user can tell at a glance which account a conversation belongs to.
- Sending account is auto-selected based on which account received the conversation; user can override in the composer.

**Key behaviors:**

- Account onboarding wizard collects credentials, validates connection, syncs the most recent 30 days of mail in the background.
- Credentials are stored in the OS-native secret store (macOS Keychain, Windows Credential Manager, libsecret on Linux) — never in plaintext.

### 6.2 Chat Conversation View — P0

**Goal:** The signature feature. Render any 1:1 or small-group email thread as a chat.

See §5 for the core concept. Additional specs:

- The conversation list (left rail) shows the most recent conversation per counterpart, with: avatar/initial, counterpart name, snippet of latest message, timestamp, unread badge, attachment paperclip indicator.
- Selecting a conversation opens the chat view in the center pane.
- Scroll position is restored per conversation when navigating away and back.
- New inbound messages in an open conversation append live (via IMAP IDLE) without requiring a manual refresh.
- A "Load older messages" button at the top of the chat fetches the next page of the thread (50 messages at a time).
- Group conversations (3+ participants) render with each inbound bubble labeled with the sender's name; the chat header shows all participants.

### 6.3 Compose & Reply — P0

**Goal:** Author messages with a calm, focused composer.

- Composer opens in a right-side panel or modal (user preference).
- Rich text editor: bold, italic, underline, lists, links, inline images. Powered by TipTap.
- Attachments: drag-and-drop, file picker, paste-from-clipboard. Each attachment shows as a chip with filename + size + remove button.
- Reply / Reply All / Forward accessible from the chat footer and from the conversation list context menu.
- Drafts auto-save every 10 seconds; drafts appear as a pending outbound bubble (dashed border) in the chat view until sent.
- Send scheduling: pick a future time; scheduled sends are stored locally and dispatched by the Go backend's scheduler.
- Signature picker (per account).

### 6.4 Contacts — P1

**Goal:** A lightweight address book derived from email history plus manual entries.

- Contacts are auto-populated from the From/To/Cc fields of synced mail. A contact is uniquely identified by email address; multiple addresses for the same person can be merged into one contact manually.
- Contact fields: name, email(s), avatar (auto-fetched via Gravatar or Libravatar if available), notes, associated account.
- Recent contacts surface first when composing (autocomplete on the To field).
- Search contacts by name or email from the Contacts view.
- Contact detail view shows: total messages exchanged, last message date, all attachments ever received from this contact.

### 6.5 Labels — P1

**Goal:** Gmail-style multi-tag labeling, not folder-only organization.

- Any conversation can have zero, one, or many labels.
- Default labels: `Inbox`, `Sent`, `Drafts`, `Archive`, `Starred`, `Spam`, `Trash` — these are system labels per account.
- User-created labels: arbitrary name, pastel color pick from the Mint palette (12 swatches), optional parent label for nesting.
- Sidebar lists labels grouped by account, with unread counts.
- Clicking a label filters the conversation list to conversations carrying that label.
- Bulk apply: select multiple conversations in the list, then assign/remove a label.
- Labels are synced to the server when the IMAP server supports custom flags/keywords (Gmail labels, JMAP labels). For servers without support, labels are stored locally in MintMail's SQLite index.

### 6.6 Global Search — P1

**Goal:** Find any message, attachment, or contact quickly.

- Search bar at the top, persistent across views. Keyboard shortcut `/` focuses it.
- Searches across: message body (subject + text body + HTML-extracted text), attachment filenames, contact names, and email addresses.
- Search results are grouped: **Conversations**, **Messages**, **Attachments**, **Contacts** — each section shows top 5 with a "show all" link.
- Filter chips: account, label, date range, has-attachment, from-specific-sender.
- Backend uses SQLite FTS5 full-text index for sub-100ms results on up to 100k messages.

### 6.7 Notifications — P1

**Goal:** Surface new mail without disrupting focus.

- Native OS notifications (via Wails' notification API) on new inbound mail.
- Notification shows: sender name, subject, snippet (1 line). Click opens the relevant conversation.
- Per-account notification toggles, plus a global "Do Not Disturb" mode with a time window.
- Unread badges: dock icon badge (macOS) / taskbar overlay (Windows) showing total unread across accounts.
- Notification grouping: multiple new messages from the same counterpart within 5 minutes collapse into a single notification.

### 6.8 Keyboard Shortcuts & Command Palette — P2

**Goal:** Triage without the mouse.

- Gmail-style single-key shortcuts when the conversation list is focused: `j`/`k` to move down/up, `e` to archive, `#` to delete, `s` to star, `r` to reply, `c` to compose.
- A command palette (`Cmd+K` / `Ctrl+K`) exposes every action: jump to label, switch account, compose to contact, mark all read, open settings. Fuzzy-searched.
- All shortcuts are listed in Settings → Keyboard, and are remappable.

### 6.9 Standard Email Client Features — P0/P1

MintMail must include the baseline functionality users expect from any email client:

| Feature                          | Priority | Notes                                                        |
| -------------------------------- | -------- | ------------------------------------------------------------ |
| Inbox / Sent / Drafts / Archive  | P0       | System views per account and unified.                        |
| Star / Flag                      | P0       | Toggle on any conversation; surfaces in Starred view.        |
| Mark as read/unread              | P0       | Per message or bulk.                                         |
| Move to Trash / Spam             | P0       | Server-side move when supported; local flag otherwise.       |
| Forward / Reply All              | P0       | Standard email semantics.                                    |
| HTML email rendering             | P0       | Sanitized HTML; remote images blocked by default, loaded on click. |
| Attachment open / save           | P0       | Open with OS default app; Save As to disk.                   |
| Settings (accounts, signatures)  | P0       | Per-account and global.                                      |
| Print conversation               | P1       | Renders the chat thread as a clean PDF.                      |
| Dark mode                        | P2       | Pastel-dark variant of the Mint palette.                     |

---

## 7. User Flows

### 7.1 First Run — Account Onboarding

1. App launches into an empty Welcome screen with a "Connect your first account" CTA.
2. User picks provider (Gmail / Microsoft / Custom IMAP).
3. For Gmail/Microsoft: OS browser opens for OAuth; on success, credentials are stored in the OS keychain.
4. For custom IMAP: user enters server, port, username, password; app validates connection.
5. App begins initial sync (30 days). A progress indicator shows messages fetched per account.
6. On sync completion, the Unified Inbox populates and the chat view becomes usable.

### 7.2 Reading a Conversation

1. User opens MintMail; Unified Inbox loads with conversations sorted by latest activity.
2. User clicks a conversation in the left rail.
3. Center pane renders the chat thread, scrolled to the most recent message.
4. Unread messages auto-mark as read 3 seconds after the conversation is opened.
5. User scrolls up to load older messages; clicks "Load older" if needed.
6. User clicks an attachment thumbnail inside a bubble; the OS-default app opens it.

### 7.3 Replying in a Conversation

1. With a conversation open, user clicks Reply (or presses `r`).
2. Composer panel slides in from the right, pre-addressed to the conversation counterpart.
3. User types; draft auto-saves.
4. User drags an attachment onto the composer; attachment chip appears.
5. User clicks Send (or `Cmd+Enter`). The message sends via SMTP; on success, a new outbound bubble appears in the chat.

### 7.4 Labeling a Conversation

1. User selects a conversation (click checkbox in list, or opens it).
2. User clicks "Label ▾" in the chat footer or list toolbar.
3. A dropdown shows existing labels + "Create new label".
4. User toggles one or more labels; the conversation's list row updates with label color dots.

---

## 8. Information Architecture

```
MintMail
├── Sidebar (left, 260px)
│   ├── Compose button
│   ├── Unified Inbox
│   ├── Per-account sections (expandable)
│   │   ├── Inbox
│   │   ├── Sent
│   │   ├── Drafts
│   │   └── Archive
│   ├── Starred
│   ├── Labels (custom, grouped)
│   └── Contacts
├── Conversation List (center-left, 360px)
│   ├── Search bar (top)
│   ├── Filter chips
│   └── Conversation rows
├── Chat View (center-right, flexible)
│   ├── Conversation header
│   ├── Chat thread (scrollable)
│   └── Action footer (Reply, Reply All, Forward, Label, Archive)
├── Composer Panel (right, slides in, 480px)
└── Settings (modal)
    ├── Accounts
    ├── Labels
    ├── Notifications
    ├── Keyboard
    └── About
```

---

## 9. Visual Design — Mint Pastel Palette

### 9.1 Design Principles

1. **Calm over density.** Generous whitespace; never crowd the chat view.
2. **Soft, not washed out.** Pastel hues with enough saturation to remain legible.
3. **Consistent accent language.** Mint green = outbound/user; coral = inbound/counterpart.
4. **Readable type.** System sans for body (Inter / SF Pro / Segoe UI depending on OS); 14px body, 12px meta.

### 9.2 Color Tokens

| Token                  | Hex       | Usage                                            |
| ---------------------- | --------- | ------------------------------------------------ |
| `--bg-app`             | `#F7FBF8` | App background — soft cream-mint.                |
| `--bg-surface`         | `#FFFFFF` | Cards, composer, chat bubbles (outbound).        |
| `--bg-surface-alt`     | `#EFF7F1` | Sidebar, conversation list hover.                |
| `--bg-bubble-inbound`  | `#FFE8E5` | Inbound chat bubble (soft coral).                |
| `--bg-bubble-outbound` | `#A8E6CF` | Outbound chat bubble (mint).                     |
| `--text-primary`       | `#2E3A33` | Body text — deep sage, not pure black.           |
| `--text-secondary`     | `#6B7A72` | Meta, timestamps, snippets.                      |
| `--accent-primary`     | `#A8E6CF` | Primary accent — buttons, selections.            |
| `--accent-secondary`   | `#FFAAA5` | Coral accent — notifications, unread dots.       |
| `--accent-tertiary`    | `#B3E5FC` | Info / link bubbles.                             |
| `--border-soft`        | `#E0EBE3` | Dividers, bubble borders.                        |
| `--label-1`            | `#FFD3B6` | Label swatch 1 (peach).                          |
| `--label-2`            | `#FFAAA5` | Label swatch 2 (coral).                          |
| `--label-3`            | `#A8E6CF` | Label swatch 3 (mint).                           |
| `--label-4`            | `#B3E5FC` | Label swatch 4 (sky).                            |
| `--label-5`            | `#E6E6FA` | Label swatch 5 (lavender).                       |
| `--label-6`            | `#FFF5BA` | Label swatch 6 (butter).                         |

### 9.3 Typography

- **Headings:** Inter, 16px semibold.
- **Body:** Inter / SF Pro Text / Segoe UI (OS default), 14px regular, 1.5 line-height.
- **Meta:** 12px regular, `--text-secondary`.
- **Chat bubble text:** 14px, 1.45 line-height.

### 9.4 Component Style Notes

- **Bubbles:** 12px border-radius; max-width 70% of chat pane width; 10px 14px padding.
- **Buttons:** Pill-shaped, 8px 16px padding, 6px border-radius for square variant; no harsh shadows (max 4% black at 8px blur).
- **Avatars:** 32px circle, initial on pastel background derived from a hash of the email address.
- **Unread indicator:** 8px coral dot in the conversation list row, left of the avatar.

---

## 10. Technical Architecture

### 10.1 High-Level Architecture

```
+-------------------------------------------------------------+
|                       Native Window                          |
|  +-----------------------+      +-------------------------+ |
|  |  React + TypeScript   |      |   Go Backend (Wails v2) | |
|  |  Frontend (Webview)   |<---->|                         | |
|  |                       | IPC |  - IMAP client (idle)    | |
|  |  - Chat view          |     |  - SMTP client           | |
|  |  - Composer (TipTap)  |     |  - SQLite index + FTS5   | |
|  |  - State (Zustand)    |     |  - Sync orchestrator     | |
|  |  - Tailwind styling   |     |  - Notification service  | |
|  +-----------------------+      |  - Secret store adapter | |
|                                 |  - Scheduler (drafts)    | |
|                                 +-------------------------+ |
|                                                             |
|  OS: macOS / Windows / Linux                                |
+-------------------------------------------------------------+
```

### 10.2 Wails IPC Overview

The frontend and backend communicate via Wails' typed bindings. Go methods exposed to the frontend are grouped by domain:

- **`accounts.*`** — `List`, `Add`, `Remove`, `TestConnection`, `Sync`.
- **`conversations.*`** — `List`, `Get`, `LoadOlder`, `MarkRead`, `AssignLabel`.
- **`messages.*`** — `Send`, `SaveDraft`, `ScheduleSend`, `Delete`, `Forward`.
- **`contacts.*`** — `List`, `Search`, `Merge`, `Update`.
- **`labels.*`** — `List`, `Create`, `Update`, `Delete`, `Apply`, `Remove`.
- **`search.*`** — `Query` (returns grouped results).
- **`notifications.*`** — `GetSettings`, `UpdateSettings`, `TriggerDND`.

Events flow backend → frontend via Wails' event system:
- `mail:new` — a new message arrived (payload: account id, conversation id).
- `sync:progress` — initial sync progress (payload: account id, fetched, total).
- `send:result` — async send result (payload: message id, success/error).
- `draft:saved` — draft autosaved (payload: draft id, timestamp).

### 10.3 Key Data Models (Go structs, simplified)

```go
type Account struct {
    ID            string
    Provider      string   // "gmail", "microsoft", "imap"
    EmailAddress  string
    DisplayName   string
    IMAPServer    string
    SMTPServer    string
    Color         string   // pastel accent hex
    LastSyncedAt  time.Time
}

type Conversation struct {
    ID            string
    AccountID     string
    Subject       string
    Counterparts  []string  // email addresses other than the user
    LabelIDs      []string
    LastMessageAt time.Time
    UnreadCount   int
    HasAttachment bool
}

type Message struct {
    ID             string
    ConversationID string
    AccountID      string
    MessageID      string   // RFC 822 Message-ID
    InReplyTo      string
    References     []string
    From           string
    To             []string
    Cc             []string
    Subject        string
    BodyText       string
    BodyHTML       string
    SentAt         time.Time
    Direction      string   // "inbound" | "outbound"
    IsRead         bool
    Attachments    []Attachment
}

type Attachment struct {
    ID          string
    MessageID   string
    Filename    string
    MimeType    string
    SizeBytes   int
    LocalPath   string  // cached file in app data dir
}

type Contact struct {
    ID            string
    Name          string
    EmailAddresses []string
    AvatarURL     string
    Notes         string
    LastMessageAt time.Time
    MessageCount  int
}

type Label struct {
    ID        string
    AccountID string
    Name      string
    Color     string   // hex from palette
    ParentID  string   // optional
    IsSystem  bool
}
```

### 10.4 Storage

- **SQLite** database at the OS app-data dir (`~/Library/Application Support/MintMail/mintmail.db` on macOS, equivalent on Windows/Linux).
- **FTS5** virtual table mirrors `messages.body_text` for full-text search.
- Attachments are downloaded on demand and cached under `attachments/` subdir, with a 1 GB LRU eviction policy.
- Sync state (last UID fetched per IMAP folder) is persisted in a `sync_state` table.

### 10.5 Sync Strategy

- **Initial sync:** last 30 days per account; background goroutine per account.
- **Ongoing:** IMAP IDLE keeps a long-lived connection per account; new messages are pushed to the app.
- **Fallback:** if IDLE is unsupported, poll every 60 seconds.
- **Outbound:** SMTP send is synchronous from the user's perspective; failures queue for retry (3 attempts, exponential backoff).

---

## 11. Non-Functional Requirements

| Category      | Requirement                                                                                  |
| ------------- | -------------------------------------------------------------------------------------------- |
| Performance   | App cold-start < 2s. Conversation list renders < 200ms for 1,000 conversations.              |
| Memory        | RSS < 250 MB at idle with 5 accounts and 30k messages indexed.                               |
| Disk          | Initial 30-day sync of one account < 100 MB (excluding attachments).                         |
| Security      | All credentials in OS keychain. TLS for all IMAP/SMTP connections. HTML email sanitization.  |
| Privacy       | No telemetry in v1. No data ever leaves the device except to the user's own mail servers.    |
| Accessibility | Keyboard-navigable UI; AA contrast on all text; screen-reader labels on chat bubbles.        |
| Localization  | English in MVP; i18n framework wired (i18next) for future translations.                      |
| Offline       | Read access and draft authoring work fully offline; sends queue and dispatch on reconnect.   |
| Crash safety  | Drafts persist to disk on every autosave; recoverable on next launch after crash.            |

---

## 12. Milestones & Roadmap

| Milestone                       | Target       | Scope                                                                |
| ------------------------------- | ------------ | ------------------------------------------------------------------- |
| **M0 — Skeleton**               | Week 2       | Wails project scaffolded; React app shell; SQLite wired; IPC demo. |
| **M1 — Single-account MVP**    | Week 6       | IMAP sync (one account), conversation grouping, chat view, compose. |
| **M2 — Multi-account + Ship MVP** | Week 10   | Multi-account, OAuth (Gmail/Microsoft), labels, contacts, settings. Closed beta. |
| **M3 — Search + Notifications** | Week 14     | Global search, FTS5 index, OS notifications, DND mode.              |
| **M4 — Power user**             | Week 18      | Keyboard shortcuts, command palette, scheduled send, print.         |
| **M5 — Polish + 1.0**           | Week 22      | UX polish, accessibility audit, public release.                     |

---

## 13. Risks & Mitigations

| Risk                                              | Likelihood | Impact | Mitigation                                                                              |
| ------------------------------------------------- | ---------- | ------ | --------------------------------------------------------------------------------------- |
| Conversation grouping heuristics mis-merge threads | Medium     | High   | Always allow manual merge/split; show a "this conversation contains N messages" hint.  |
| IMAP IDLE unstable on some providers              | Medium     | Medium | Fall back to polling; surface connection status in the UI.                              |
| HTML email rendering breaks layout                | High       | Medium | Sanitize with bluemonday; sandbox in an iframe; block remote images by default.        |
| Wails v2 macOS notarization friction              | Medium     | High   | Set up CI notarization early (M0); document the signing flow before M2.                |
| Pastel palette reduces contrast below AA         | Low        | High   | Run contrast checks on every token in §9.2; bump `--text-primary` to `#1F2A23` if needed. |
| Attachment cache grows unbounded                  | Medium     | Low    | 1 GB LRU cap; user-configurable in Settings.                                           |
| OAuth flow rejected by enterprise admins          | Low        | Medium | Always offer IMAP/SMTP fallback; document app-specific password setup per provider.    |
| Single-developer bottleneck on Go backend         | Medium     | High   | Keep IPC surface small; document each method; frontend can mock via dev fixtures.      |

---

## 14. Open Questions

1. **Calendar integration?** Out of scope for v1, but should we leave an extension point for a future plugin system?
2. **PGP / S/MIME encryption?** Some personas (Priya) may want it. Deferred to post-1.0 pending demand.
3. **Mobile companion?** Wails is desktop-only. If demand exists, a separate React Native client sharing the data model is an option for v2.
4. **Read receipts rendering** — IMAP does not natively expose them; we will rely on the message body for MDN-style receipts. Confirm this is acceptable.
5. **Conversation grouping — what maximum age window?** §5.2 proposes 14 days for fallback grouping. Needs validation against real inboxes during M1.
6. **Label color limit** — 6 palette swatches in §9.2; do we allow arbitrary hex input for power users?

---

## 15. Appendix

### 15.1 Glossary

- **Conversation** — MintMail's unit of email grouping (see §5.1).
- **Counterpart** — the non-user party in a 1:1 email exchange.
- **Bubble** — a single message rendered in the chat view.
- **System label** — per-account reserved label (Inbox, Sent, etc.).
- **User label** — custom label created by the user.
- **Unified Inbox** — a merged view of conversations across all connected accounts.

### 15.2 Reference Materials

- Wails v2 documentation: https://wails.io/
- IMAP4rev1 (RFC 3501): https://www.rfc-editor.org/rfc/rfc3501
- SMTP (RFC 5321): https://www.rfc-editor.org/rfc/rfc5321
- Email threading (RFC 5256): https://www.rfc-editor.org/rfc/rfc5256
- TipTap editor: https://tiptap.dev/
- SQLite FTS5: https://www.sqlite.org/fts5.html

### 15.3 Revision History

| Version | Date       | Author  | Notes                       |
| ------- | ---------- | ------- | --------------------------- |
| 0.1     | 2026-12-10 | Product | Initial draft for review.   |
