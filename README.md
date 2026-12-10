<p align="center"><img src="build/appicon.png" width="128" alt="chatMail icon"></p>

# chatMail

**A calm, conversation-first desktop email client.** chatMail groups every exchange between you and the people you
write with into a single chat-style thread. Your messages and theirs alternate as bubbles, and attachments appear
inline, the way they do in a messaging app.

Built with **Wails v2** (Go backend + native webview) and **React + TypeScript**. It ships as a small native binary
for macOS, Windows and Linux. Product spec: [`plan.md`](plan.md).

![chatMail chat view](docs/screenshots/03-chat-view.jpg)

---

## Contents

- [Quick start](#quick-start)
- [Features](#features)
  - [Getting started: accounts](#1-getting-started-accounts)
  - [Unified Inbox and sidebar](#2-unified-inbox-and-sidebar)
  - [Conversation list](#3-conversation-list)
  - [Chat conversation view](#4-chat-conversation-view)
  - [HTML email and privacy](#5-html-email-and-privacy)
  - [Attachments](#6-attachments)
  - [Composing, replying and forwarding](#7-composing-replying-and-forwarding)
  - [Drafts, scheduled send and the send queue](#8-drafts-scheduled-send-and-the-send-queue)
  - [Labels](#9-labels)
  - [Star, read/unread, archive, spam and trash](#10-star-readunread-archive-spam-and-trash)
  - [Merging and splitting conversations](#11-merging-and-splitting-conversations)
  - [Global search](#12-global-search)
  - [Contacts](#13-contacts)
  - [Notifications and Do Not Disturb](#14-notifications-and-do-not-disturb)
  - [Keyboard shortcuts](#15-keyboard-shortcuts)
  - [Command palette](#16-command-palette)
  - [Resizable panes](#17-resizable-panes)
  - [Dark mode and themes](#18-dark-mode-and-themes)
  - [Settings reference](#19-settings-reference)
  - [Print conversation](#20-print-conversation)
- [How it works](#how-it-works)
- [Project layout](#project-layout)
- [Development](#development)
- [Known limitations](#known-limitations)

---

## Quick start

```sh
# prerequisites: Go 1.25+, Node 20+, Wails CLI v2 (go install github.com/wailsapp/wails/v2/cmd/wails@latest)
wails dev                # live development (native window + http://localhost:34115)
wails build              # production app → build/bin/chatMail.app (.exe on Windows)
go test ./internal/...   # backend tests
```

You don't need a mail account to try it. On the welcome screen, choose **Explore with demo data**.

---

## Features

### 1. Getting started: accounts

![Welcome screen](docs/screenshots/01-welcome.jpg)

On first launch chatMail opens on a welcome screen with two choices:

- **Connect your first account** opens the account setup wizard.
- **Explore with demo data** creates a local demo account with sample conversations, attachments, labels and a
  newsletter. The demo account never touches the network. When you send a message from it, the other person
  "replies" a few seconds later, so you can watch new messages arrive live.

![Add account wizard](docs/screenshots/02-add-account.jpg)

**The account wizard** lets you pick a provider:

| Provider | What's pre-filled | Sign-in |
| --- | --- | --- |
| Gmail / Google Workspace | `imap.gmail.com:993`, `smtp.gmail.com:465` | Browser sign-in (OAuth) or app password |
| Microsoft 365 / Outlook.com | `outlook.office365.com:993`, `smtp.office365.com:587` | Browser sign-in (OAuth) or app password |
| Other (IMAP / SMTP) | — | Password, with full server settings |

- **Test connection** logs in to both IMAP and SMTP without saving anything, so you can check the settings first.
- **Connect** validates the account again and stores the credentials, then starts a background sync of the last
  30 days. A progress bar under the account in the sidebar shows how many messages have been fetched.
- **TLS is always used.** Ports 993 and 465 use implicit TLS; 143 and 587 use STARTTLS. chatMail refuses to send
  credentials over a connection that can't be encrypted.
- **Credentials never touch disk in plaintext.** Passwords and OAuth refresh tokens go into the OS secret store:
  macOS Keychain, Windows Credential Manager, or libsecret on Linux.
- **Browser sign-in** uses OAuth2 with PKCE: your browser opens and chatMail listens on a local loopback address
  for the redirect. It needs an OAuth client ID for your build (see [Settings → Accounts](#19-settings-reference)).
  Until one is configured, the option is greyed out and app passwords work instead.
- **Up to 5 accounts.** Each one automatically gets a pastel colour from a fixed palette of six, and that colour
  appears wherever its mail shows up.

### 2. Unified Inbox and sidebar

A slim **top bar** runs across the whole window, above every pane. It holds the [global search](#12-global-search)
and doubles as the window's drag area (on macOS it leaves room for the traffic-light buttons).

The left sidebar organises your mail:

- **Compose** starts a new message.
- **Unified Inbox** shows conversations from every account together, newest activity first. The number is the
  total unread count.
- **Starred, Sent, Drafts, Archive, Spam, Trash** are system views that also span every account.
- **Accounts**: each account has a coloured dot and its own unread count. Clicking it filters the inbox to that
  account. Expand it to reach that account's Sent, Drafts and Archive, plus its labels (nested labels are indented).
  A small icon next to the account shows its connection state: syncing (spinner), offline, or an error (hover to
  read the error).
- **+ Add account** opens the wizard.
- **Contacts** switches to the address book.
- The footer has **Settings**, **Sync now** (forces an immediate check on every account) and a Do Not Disturb
  indicator when DND is on.

New mail arrives in real time using IMAP IDLE. On servers without IDLE, chatMail checks every 60 seconds. If the
network drops, it reconnects automatically with increasing back-off.

### 3. Conversation list

Each row shows the latest state of a conversation:

- An **unread dot** (8px coral) to the left of the avatar.
- An **avatar**: initials on a pastel colour derived from the email address, or a Gravatar image if you enable it.
- When you have more than one account, a small **account colour badge** on the avatar.
- The **counterpart name**, with `+N` for group threads, plus the message count and a smart timestamp (time today,
  weekday this week, date otherwise).
- The **subject** and a **snippet** of the latest message. "You:" marks your own last message, and "Draft ·"
  marks a conversation with an unsent draft.
- **Label colour dots**, a **paperclip** when there are attachments, and a **star** (hover to star a conversation
  in one click).

**Right-click a row** for the context menu: Reply, Reply all, Forward, Mark read/unread, Star, Label…, Archive,
Report spam, and Delete.

![Context menu](docs/screenshots/07-context-menu.jpg)

**Bulk selection:** ⌘/Ctrl-click a row, click its avatar, or press `x`. A toolbar appears with Select all,
Archive, Delete, Mark read, Mark unread, Star, Label, **Merge** (when two or more are selected) and Clear.

![Bulk selection toolbar](docs/screenshots/09-bulk-select.jpg)

When you archive or delete the open conversation, the selection moves to the next one in the list, as in a
traditional mail client. A toast offers **Undo**.

### 4. Chat conversation view

This is the heart of chatMail. Selecting a conversation shows it as a chat:

- **Their messages** are left-aligned in coral; **your messages** are right-aligned in mint.
- A **date chip** (e.g. `Wed, Dec 9 · 07:12 PM`) appears between bubbles whenever more than an hour passes.
- **Quoted history** from earlier replies (`On … wrote:`, `> lines`, Outlook headers, Gmail quote blocks) is hidden
  behind **Show quoted text**. Each bubble shows only what's new.
- **Links** in plain-text mail are clickable and open in your system browser.
- **Group conversations** (three or more people) label each incoming bubble with the sender's name, tint each
  sender slightly differently, and list every participant in the header.

![Group conversation](docs/screenshots/04-group-chat.jpg)

- The **header** shows the avatar(s), name and address, subject, message count, when the conversation started,
  which account it belongs to (with multiple accounts) and its labels. It also has a star button and a **⋮ menu**
  (Mark as unread, Print conversation, Report spam, Delete).
- The **action footer** has Reply, Reply All (shown when there's more than one other person or a Cc),
  Forward, Label ▾, Archive (or "Move to Inbox" when viewing Archive/Spam/Trash), and Delete.
- **Auto mark-as-read:** unread messages are marked read after a conversation has been open for 3 seconds
  (configurable).
- **Live updates:** a new message in the open conversation appears immediately. If you're reading near the bottom,
  the view follows it.
- **Load older messages:** long threads load 50 messages at a time; a button at the top fetches the next page
  without losing your place.
- **Scroll position is remembered** for each conversation when you switch away and back.
- **Read receipts:** when someone's mail client returns a read receipt, "Seen hh:mm" appears under your latest
  message.

Each bubble has a **⋯ menu** on hover:

![Message actions menu](docs/screenshots/08-message-menu.jpg)

- **Reply to this / Reply all / Forward** act on that specific message rather than the latest one.
- **Show as plain text / Show original formatting** switches between the chat-style text and the full HTML.
- **Mark as unread / Mark as read** for that single message.
- **Split conversation from here** (see [§11](#11-merging-and-splitting-conversations)).
- **Remove from chatMail** deletes that one message locally.

### 5. HTML email and privacy

![HTML newsletter with remote images blocked](docs/screenshots/05-html-email.jpg)

- **When HTML is used:** simple emails display as chat text. Rich emails (layout tables, images, heavy styling)
  display in a sandboxed frame inside the bubble so their formatting is preserved.
- **Sanitized:** HTML is cleaned with bluemonday before it's stored. Scripts, event handlers, forms and anything
  that could load content through CSS are removed. The frame itself runs with scripts disabled and a strict
  Content-Security-Policy.
- **Remote images are blocked by default,** because they're commonly used to track when you open an email.
  Placeholders show where they would be, and a single click on **Remote images blocked — load images** loads
  them for that message. You can turn on automatic loading in Settings.
- **Inline images** embedded in the email itself (`cid:` images) always display, because they don't contact
  anyone.
- **Links** open in your default browser, never inside chatMail.

### 6. Attachments

- **Images** display as thumbnails inside the bubble. Click to open the image in its default app; hover and click
  the download icon to **Save As…**.
- **Other files** display as a card with a file-type icon, filename and size. Click to open with the OS default
  app; use the download icon to save it somewhere.
- **Caching:** attachments are cached in the app's data folder. The cache is capped at 1 GB (configurable);
  when it's full, the least-recently-used files are evicted. An evicted attachment is downloaded from the server
  again the next time you open it.

### 7. Composing, replying and forwarding

![Composer with schedule menu](docs/screenshots/10-composer.jpg)

The composer slides in as a **side panel** (default) or opens as a **centred modal**. The ⤢ button switches between
them, and your choice is remembered.

- **From:** choose the sending account. Replies pick the account that received the conversation automatically.
- **To / Cc / Bcc:** recipients appear as chips, with **autocomplete from your contacts** (most recent first).
  Use arrow keys and Enter/Tab to pick a suggestion. Typing `,` or `;` commits an address. Pasting a list splits
  it into chips. Backspace removes the last chip. Invalid addresses get a coral outline.
- **Subject**, with `Re:` or `Fwd:` filled in automatically for replies and forwards.
- **Rich text** (TipTap): bold, italic, underline, bulleted and numbered lists, links (editable inline) and inline
  images. Pasted images go inline; when sent, they're converted to proper embedded attachments.
- **Attachments:** drag files from Finder or Explorer onto the composer, use the 📎 file picker, or paste a file
  from the clipboard. Each one appears as a chip with its size and a remove button.
- **Signatures:** a new message or reply starts with the account's signature. The signature button inserts any
  account's signature.
- **Reply / Reply all / Forward** fill in recipients correctly: your own address is excluded, and Reply all keeps
  Cc. Threading headers (`In-Reply-To`, `References`) are set so other mail clients thread the reply too.
  Replies are sent with the quoted original below your text, but your chat bubble shows only what you wrote.
  **Forward** includes the original message and its attachments.
- **Send** with the button or **⌘/Ctrl + Enter**. A successful send shows a toast, and your bubble appears in the
  conversation straight away.
- **Close** (Esc) keeps your draft. **Discard** (🗑) deletes it.

### 8. Drafts, scheduled send and the send queue

![Scheduled message shown as a dashed bubble](docs/screenshots/11-scheduled-draft.jpg)

- **Autosave:** drafts are saved every 10 seconds, on ⌘/Ctrl+S, and when you close the composer. The header shows
  "Draft saved hh:mm". Drafts are written to disk, so they survive a crash or restart.
- **Pending bubble:** an unsent draft appears in its conversation as a **dashed-border bubble**. Click it to keep
  editing, or ✕ to discard it. The conversation list shows "Draft ·" and the Drafts view lists it. Drafts not tied
  to a conversation appear at the top of the Drafts view.
- **Schedule send:** the ▾ next to Send offers *In 1 hour*, *Tomorrow morning*, *Monday morning* or a custom date and
  time. A scheduled message shows as a dashed bubble reading "Scheduled for …", with **Cancel**. chatMail's
  background scheduler sends it at the chosen time, even if you've been offline in between.
- **Reliable sending:** if a send fails, the message is queued and retried up to 3 times, with increasing waits.
  If you're offline, it waits and sends when the connection returns, without using up retries. Messages that are
  waiting show "Waiting to send…", and failures show the error in the bubble so you can fix and resend.
  A message that was mid-send when the app quit is re-queued on the next launch.

### 9. Labels

![Label menu](docs/screenshots/06-labels.jpg)

Labels work like Gmail's: tags rather than folders, so a conversation can have any number of them.

- **Label ▾** in the chat footer, the bulk toolbar or the context menu opens the label menu. Click a label to
  toggle it on or off; the change shows immediately as a coloured dot in the list and a chip in the chat header.
- **Create new label** right from the menu: pick a name and one of 12 pastel colours, and it's applied
  immediately.
- **Sidebar:** labels are listed under their account, or under *Labels* for global ones, with unread counts.
  Clicking a label filters the list to it.
- **Nesting:** in Settings → Labels, give a label a parent to nest it (e.g. *Clients › Acme*).
- **Manage** labels (rename, recolour, re-parent, delete) in [Settings → Labels](#19-settings-reference).

### 10. Star, read/unread, archive, spam and trash

| Action | Where | Server effect |
| --- | --- | --- |
| **Star** | Star icon in list or header, `s`, context menu, bulk toolbar | Sets `\Flagged` on the server |
| **Mark read / unread** | Context menu, bulk toolbar, header ⋮, bubble ⋯, `u` | Sets or clears `\Seen` |
| **Archive** | Footer, `e`, context menu, bulk toolbar | Moves out of INBOX (to Archive, or Gmail's All Mail) |
| **Report spam** | Context menu, header ⋮ | Moves to the Junk/Spam folder |
| **Delete** | Footer 🗑, `#`, context menu, bulk toolbar | Moves to Trash. In the Trash view it deletes for good |
| **Move to Inbox** | In Archive, Spam or Trash views | Restores locally |

Every change appears instantly; the matching server update runs in the background. Archive and Delete show an
**Undo** toast. If a new reply arrives in an archived conversation, it returns to the inbox automatically.

### 11. Merging and splitting conversations

chatMail groups messages into conversations in three steps (PRD §5.1):

1. **Header chaining:** messages linked by `In-Reply-To` or `References` belong together, even if they arrive out
   of order.
2. **Sender-pair fallback:** mail without threading headers joins a recent conversation with the same people
   (within 14 days, configurable). A reply whose original is older than your sync window still finds its thread
   by subject.
3. **Your override**, for when the automatic grouping gets it wrong:
   - **Merge:** select two or more conversations in the list and press **Merge** in the bulk toolbar. Everything is
     combined into the most recent one, including labels and drafts.
   - **Split:** on any bubble, ⋯ → **Split conversation from here**. That message and everything after it move to
     a new conversation.

### 12. Global search

![Search results](docs/screenshots/12-search.jpg)

- The search bar sits in the **top bar, above all panes**, so it's always visible, even on the Contacts screen or with
  the composer open. Press **`/`** to jump to it from anywhere.
- Results replace the conversation list, under a **Search** heading. Starting a search from Contacts switches back
  to mail so you can see them.
- It searches **subjects, message text, sender names and addresses, attachment filenames and contacts**, using
  SQLite FTS5 full-text search. Typing a word prefix finds whole words, and results appear as you type (the
  query time is shown, typically a few milliseconds).
- **Results are grouped** into **Conversations**, **Messages** (with the matching words highlighted),
  **Attachments** (with an *Open* button) and **Contacts**. Each group shows its top 5 with **Show all**.
- **Filter chips:** account, label, date range (past week, month or year), **Has attachment** and **From…**.
  Filters work without any search text too, e.g. "everything with an attachment from Priya".
- Clicking a result opens it alongside the results. **Esc** or ✕ clears the search and the filters.

### 13. Contacts

![Contacts](docs/screenshots/14-contacts.jpg)

- **Built automatically** from the From, To and Cc fields of your mail. You can also add contacts by hand (**+**).
- **Filter** the contact list by name or email (the box above the list; the top-bar search covers contacts too).
- **Contact detail** shows the number of messages exchanged, when you last heard from them, how many attachments
  they've sent you, editable **notes**, every **conversation** with them, and a gallery of **every attachment**
  they've sent you.
- **Write** starts a new message to that contact. 🗑 deletes the contact.
- **Merge contacts:** press the merge icon, select the entries that are the same person (e.g. a work and a personal
  address), then press **Merge**. They become one contact with all the addresses.
- **Avatars:** initials by default. Optionally fetched from Gravatar (off by default, because it sends a hash of
  each address to gravatar.com).

### 14. Notifications and Do Not Disturb

![Notification settings](docs/screenshots/18-settings-notifications.jpg)

- **Native OS notifications** for new incoming mail show the sender, subject and a one-line snippet. Clicking one
  brings chatMail forward and opens that conversation.
- **Grouping:** several messages from the same conversation within 5 minutes collapse into one notification
  (e.g. "Maya Rivera · 3 new messages") instead of stacking up.
- **Do Not Disturb:** turn it on indefinitely, for 1 hour (button or command palette), or on a daily
  **quiet-hours** schedule (e.g. 22:00–07:00, including windows that cross midnight).
- **Per-account toggles** decide which accounts can notify you.
- **Unread badge:** the macOS dock icon shows the total unread count. On Windows and Linux the count appears in the
  window title, e.g. `chatMail (4)`.
- No notifications are shown during an account's initial sync, so connecting an account doesn't flood you.

### 15. Keyboard shortcuts

![Keyboard settings](docs/screenshots/19-settings-keyboard.jpg)

Single-key shortcuts work whenever you aren't typing in a field:

| Key | Action | Key | Action |
| --- | --- | --- | --- |
| `j` / `k` | Next / previous conversation | `c` | Compose |
| `Enter` | Open conversation | `/` | Focus search |
| `e` | Archive | `x` | Select conversation |
| `#` | Delete | `u` | Mark unread |
| `s` | Star / unstar | `l` | Label menu |
| `r` | Reply | `Esc` | Clear selection / close conversation |
| `a` | Reply all | `f` | Forward |

Global shortcuts: **⌘/Ctrl + K** command palette, **⌘/Ctrl + Enter** send, **⌘/Ctrl + S** save draft,
**⌘/Ctrl + ,** settings, **Esc** close composer or dialog.

**Remapping:** in Settings → Keyboard, click any key and press a new one. Conflicts are flagged, and ↺ resets a
shortcut to its default.

### 16. Command palette

![Command palette](docs/screenshots/13-command-palette.jpg)

**⌘/Ctrl + K** opens a fuzzy-searched list of every action. Type a few letters and press Enter:

- Go to any view (Inbox, Starred, Sent, Drafts, Archive, Spam, Trash, Contacts)
- Jump to any label · switch to any account
- **Compose to a contact** (type their name)
- Mark all as read · Sync now · Reply · Print conversation
- Toggle dark mode · Do Not Disturb for 1 hour / off
- Open Settings · Keyboard shortcuts · Add account

### 17. Resizable panes

![Dark mode, with the resize line visible on the list border](docs/screenshots/20-dark-mode-resize.jpg)

The borders between the **sidebar**, the **conversation list**, the **chat** and the **docked composer** can all be
dragged. Hover over a border and a mint line appears with a resize cursor.

- Each pane has sensible limits: sidebar 190–420px, list 260–640px, composer 360–900px.
- Widths are **remembered** between launches.
- **Double-click** a border to reset it.
- **Keyboard:** Tab to a border, then use ← / → (hold Shift for bigger steps).
- On narrow windows, opening the docked composer temporarily hides the conversation list so the chat stays readable.

### 18. Dark mode and themes

The default **Mint** theme uses the pastel palette from the design spec: cream-mint background, coral for incoming
bubbles, mint for yours, and deep-sage text. Body text was darkened slightly to keep AA contrast on every colour.
**Pastel dark** is a calmer evening variant, and **Follow system** matches your OS setting. Switch in Settings →
General or via the command palette.

### 19. Settings reference

Open with the ⚙ button, **⌘/Ctrl + ,** or the command palette. The dialog has six tabs.

**Accounts**

![Account settings](docs/screenshots/15-settings-accounts.jpg)

- Edit the display name, account colour and **signature** (HTML allowed). For custom IMAP accounts you can also
  change the server settings and the password; the new password is tested before it's saved.
- **Remove** an account, with confirmation. This deletes its local mail and keychain entry; nothing on the server
  is touched.
- **Add account**.
- **OAuth app registration:** enter the Google client ID and secret (a "Desktop app" client) and/or the Microsoft
  client ID (a public client with `IMAP.AccessAsUser.All` and `SMTP.Send`) to enable browser sign-in. These can also
  be supplied with the `CHATMAIL_GOOGLE_CLIENT_ID`, `CHATMAIL_GOOGLE_CLIENT_SECRET` and
  `CHATMAIL_MICROSOFT_CLIENT_ID` environment variables.

**General**

![General settings](docs/screenshots/16-settings-general.jpg)

| Setting | Default | Meaning |
| --- | --- | --- |
| Theme | Mint (light) | Light, Pastel dark, or follow the system |
| Composer opens as | Side panel | Side panel or modal |
| Load remote images automatically | Off | Off protects you from tracking pixels |
| Fetch contact avatars from Gravatar | Off | Sends address hashes to gravatar.com |
| Request read receipts | Off | Adds a `Disposition-Notification-To` header to outgoing mail |
| Mark as read after | 3 s | How long a conversation must stay open |
| Conversation grouping window | 14 days | Window for grouping header-less mail by sender |
| Initial sync | 30 days | History fetched for new accounts |
| Attachment cache limit | 1024 MB | The cache evicts least-recently-used files above this |

**Labels**

![Label settings](docs/screenshots/17-settings-labels.jpg)

Create labels (name, colour, account or all accounts, optional parent), and rename, recolour, re-parent or delete
existing ones.

**Notifications** · **Keyboard**: see [§14](#14-notifications-and-do-not-disturb) and [§15](#15-keyboard-shortcuts).

**About:** the version, platform, number of indexed messages and where your data is stored.

### 20. Print conversation

Header ⋮ → **Print conversation** (or the command palette) turns the thread into a clean, printable chat-style page
and opens it in your default browser with the print dialog ready. From there you can print it or save it as a PDF.

---

## How it works

```
React + TypeScript (webview)            Go backend (Wails v2)
─────────────────────────────           ─────────────────────────────────────────
Sidebar · List · Chat · Composer  ◀──▶  api.*  (Accounts, Conversations, Messages,
Zustand store, Tailwind v4,     IPC     Contacts, Labels, Search, Notifications, Settings)
TipTap, i18next                         core:  sync (IMAP IDLE) · threading · send queue
          ▲                                    scheduler · notifications · cache
          │ events: mail:new, sync:progress,   mailx: MIME parse/compose · sanitize · IMAP/SMTP
          │ send:result, draft:saved, …        store: SQLite + FTS5     secrets: OS keychain
```

- **Storage:** a single SQLite database (`chatmail.db`, pure-Go driver, no CGO) with an FTS5 full-text index,
  in the OS app-data folder (`~/Library/Application Support/chatMail` on macOS). Attachments are cached in
  `attachments/`; draft files are kept in `drafts/`. Set `CHATMAIL_DATA_DIR` to use a different folder.
- **Sync:** each account has its own loop that syncs INBOX and Sent, then waits with IMAP IDLE (falling back to
  60-second polling) and repeats. It only fetches UIDs it hasn't seen, and handles a server resetting its UIDs
  (UIDVALIDITY changes).
- **Events** pushed from the backend to the frontend: `mail:new`, `sync:progress`, `send:result`, `draft:saved`,
  `conversation:updated`, `conversations:reload`, `account:status`, `counts:changed`, `labels:changed`,
  `accounts:changed`, `notification:open`, `badge`.
- **Privacy:** no telemetry. Data only ever goes to your own mail servers, plus gravatar.com if you opt in.

## Project layout

| Path | What |
| --- | --- |
| `main.go` | Wails app setup; serves `/att/<id>` (attachment bytes and inline images) |
| `internal/api` | The bound IPC services, grouped by domain |
| `internal/core` | Application logic: sync, threading, sending/scheduling, notifications, cache, demo data |
| `internal/mailx` | MIME parsing and building, HTML sanitizing, quote splitting, IMAP/SMTP clients, XOAUTH2 |
| `internal/store` | SQLite schema and queries, FTS5 search |
| `internal/secrets` | OS keychain wrapper |
| `internal/oauth` | Browser OAuth2 + PKCE loopback flow |
| `frontend/src/components` | UI components (Sidebar, ConversationList, ChatView, Bubble, Composer, …) |
| `frontend/src/store` | Zustand app state and saved pane widths |
| `frontend/src/hooks/shortcuts.ts` | Keyboard shortcut definitions and handling |
| `frontend/src/locales/en.json` | String catalogue for translations |
| `docs/screenshots` | Images used in this README |
| `email-icon.png` | Source artwork for the app icon |
| `build/appicon.png`, `build/windows/icon.ico` | App icon (macOS/Linux/Windows) generated from `email-icon.png`: outer white made transparent, trimmed, centred on a 1024px canvas. Wails builds the macOS `.icns` from `appicon.png`. |

## Development

- `wails dev` runs the app with hot reload. The same UI is reachable at `http://localhost:34115` in a browser,
  with the Go bindings working.
- `CHATMAIL_DATA_DIR=/tmp/mm wails dev` gives you a throwaway database. Add the demo account from the welcome screen.
- `go test ./internal/...` covers threading (header chaining, fallback grouping, out-of-order arrival, merge and
  split), building and parsing MIME round-trips, quote splitting, HTML sanitizing, search, demo send/reply, and the
  DND schedule.
- `cd frontend && npx tsc --noEmit` type-checks the UI.
- After changing Go API signatures, run `wails generate module` to refresh `frontend/wailsjs`.

## Releases

`.github/workflows/release.yml` builds chatMail on native GitHub runners and publishes a GitHub Release.

```sh
git tag v0.2.0
git push origin v0.2.0      # tags containing "-" (v0.3.0-beta.1) are marked as pre-releases
```

The workflow runs these jobs in order:

1. **Test:** frontend type-check and build, `go vet`, and the Go tests. A failure stops the release.
2. **Build:** three runners in parallel. The tag's version is written into the app (Settings → About), the
   Windows file properties and the macOS `Info.plist`.

   | Runner | Output |
   | --- | --- |
   | macOS | `chatMail-<ver>-macos-universal.zip`, one `.app` for both Apple Silicon and Intel |
   | Windows | `chatMail-<ver>-windows-amd64-setup.exe` (NSIS installer that fetches WebView2 if needed) and a portable `chatMail-<ver>-windows-amd64.exe` |
   | Linux (Ubuntu 24.04) | `chatMail-<ver>-linux-amd64.tar.gz` with the binary, icon, `.desktop` file and install notes. Needs WebKitGTK 4.1 |

3. **Release:** collects the files from all three platforms, adds `SHA256SUMS.txt`, and creates the GitHub Release
   with notes generated from the commits since the last tag. If a release for the tag **already exists** (for
   example you drafted it in the GitHub UI, which also pushes the tag, or the job is being re-run), the files are
   uploaded to that release instead, replacing any with the same name.

Every release therefore carries ready-to-run apps for all three platforms:

| Download | Platform |
| --- | --- |
| `chatMail-<ver>-macos-universal.zip` | macOS (Apple Silicon and Intel): unzip and drag `chatMail.app` to Applications |
| `chatMail-<ver>-windows-amd64-setup.exe` | Windows 10/11 installer |
| `chatMail-<ver>-windows-amd64.exe` | Windows portable, no install needed |
| `chatMail-<ver>-linux-amd64.tar.gz` | Linux x86-64 (GTK 3 + WebKitGTK 4.1): run `./chatmail` |
| `SHA256SUMS.txt` | Checksums for all of the above |

**Manual runs.** **Actions → Release → Run workflow** with the *tag* field empty does the same builds but only
uploads them as workflow artifacts (kept for 14 days), without creating a release. Enter an existing tag (e.g.
`v0.2.0`) to build that tag and publish it to its release. Use this to fill in a release whose run failed:
**Re-run jobs** replays the workflow file from the tagged commit, so it would hit the same failure.

**macOS signing (optional).** Without the secrets below, the macOS app is unsigned, and users have to right-click →
Open the first time. Adding these repository secrets turns on code signing, notarization and stapling:
`MACOS_CERTIFICATE` (base64 of a Developer ID Application `.p12`), `MACOS_CERTIFICATE_PWD`, `MACOS_SIGN_IDENTITY`,
`APPLE_ID`, `APPLE_TEAM_ID` and `APPLE_APP_PASSWORD`. The Windows builds are not code-signed, so SmartScreen may warn
on first run.

## Known limitations

- **OAuth needs your own app registration.** Without one, Gmail and Microsoft accounts use app passwords.
- **Sync scope** is INBOX and Sent. **Labels** are stored locally and not pushed to the server.
- **Undoing archive, trash or spam** restores the conversation in chatMail only. Without the UIDPLUS extension
  the moved message's new location on the server isn't known.
- **Drafts** are stored locally rather than in the server's Drafts folder.
- **Notifications on macOS** need a signed app bundle. The **unread badge** is a dock badge on macOS and the window
  title elsewhere.
- **Translations:** the i18n framework is in place, but only English exists so far.

## License

chatMail is released under the [MIT License](LICENSE).
