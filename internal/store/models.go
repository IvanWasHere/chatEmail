package store

// All timestamps are unix milliseconds so they cross the Wails bridge as plain numbers.

type Account struct {
	ID           string `json:"id"`
	Provider     string `json:"provider"` // gmail | microsoft | imap | demo
	AuthType     string `json:"authType"` // password | oauth | none
	EmailAddress string `json:"emailAddress"`
	DisplayName  string `json:"displayName"`
	Username     string `json:"username"`
	IMAPServer   string `json:"imapServer"`
	IMAPPort     int    `json:"imapPort"`
	SMTPServer   string `json:"smtpServer"`
	SMTPPort     int    `json:"smtpPort"`
	Color        string `json:"color"`
	Signature    string `json:"signature"`
	Notify       bool   `json:"notify"`
	LastSyncedAt int64  `json:"lastSyncedAt"`
	CreatedAt    int64  `json:"createdAt"`
}

type Conversation struct {
	ID              string   `json:"id"`
	AccountID       string   `json:"accountId"`
	Subject         string   `json:"subject"`
	Counterparts    []string `json:"counterparts"`
	CounterpartName string   `json:"counterpartName"`
	LabelIDs        []string `json:"labelIds"`
	LastMessageAt   int64    `json:"lastMessageAt"`
	FirstMessageAt  int64    `json:"firstMessageAt"`
	MessageCount    int      `json:"messageCount"`
	UnreadCount     int      `json:"unreadCount"`
	HasAttachment   bool     `json:"hasAttachment"`
	Snippet         string   `json:"snippet"`
	LastDirection   string   `json:"lastDirection"`
	Starred         bool     `json:"starred"`
	Archived        bool     `json:"archived"`
	Trashed         bool     `json:"trashed"`
	Spam            bool     `json:"spam"`
	HasDraft        bool     `json:"hasDraft"`
}

type Address struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Message struct {
	ID              string       `json:"id"`
	ConversationID  string       `json:"conversationId"`
	AccountID       string       `json:"accountId"`
	Folder          string       `json:"folder"`
	UID             uint32       `json:"uid"`
	MessageID       string       `json:"messageId"`
	InReplyTo       string       `json:"inReplyTo"`
	References      []string     `json:"references"`
	From            Address      `json:"from"`
	To              []Address    `json:"to"`
	Cc              []Address    `json:"cc"`
	Subject         string       `json:"subject"`
	BodyText        string       `json:"bodyText"`
	QuotedText      string       `json:"quotedText"`
	BodyHTML        string       `json:"bodyHtml"`
	QuotedHTML      string       `json:"quotedHtml"`
	HasRemoteImages bool         `json:"hasRemoteImages"`
	Snippet         string       `json:"snippet"`
	SentAt          int64        `json:"sentAt"`
	Direction       string       `json:"direction"` // inbound | outbound
	IsRead          bool         `json:"isRead"`
	IsReceipt       bool         `json:"isReceipt"`
	SeenAt          int64        `json:"seenAt"`
	Attachments     []Attachment `json:"attachments"`
}

type Attachment struct {
	ID             string `json:"id"`
	MessageID      string `json:"messageId"`
	Filename       string `json:"filename"`
	MimeType       string `json:"mimeType"`
	SizeBytes      int64  `json:"sizeBytes"`
	ContentID      string `json:"contentId"`
	Inline         bool   `json:"inline"`
	LocalPath      string `json:"-"`
	Cached         bool   `json:"cached"`
	SentAt         int64  `json:"sentAt"`
	ConversationID string `json:"conversationId"`
}

type Contact struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	EmailAddresses []string `json:"emailAddresses"`
	AvatarURL      string   `json:"avatarUrl"`
	Notes          string   `json:"notes"`
	AccountID      string   `json:"accountId"`
	LastMessageAt  int64    `json:"lastMessageAt"`
	MessageCount   int      `json:"messageCount"`
}

type ContactDetail struct {
	Contact       Contact        `json:"contact"`
	Attachments   []Attachment   `json:"attachments"`
	Conversations []Conversation `json:"conversations"`
}

type Label struct {
	ID          string `json:"id"`
	AccountID   string `json:"accountId"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	ParentID    string `json:"parentId"`
	IsSystem    bool   `json:"isSystem"`
	UnreadCount int    `json:"unreadCount"`
}

type DraftAttachment struct {
	Path      string `json:"path"`
	Filename  string `json:"filename"`
	MimeType  string `json:"mimeType"`
	SizeBytes int64  `json:"sizeBytes"`
}

type Draft struct {
	ID             string            `json:"id"`
	AccountID      string            `json:"accountId"`
	ConversationID string            `json:"conversationId"`
	Mode           string            `json:"mode"` // new | reply | replyAll | forward
	To             []string          `json:"to"`
	Cc             []string          `json:"cc"`
	Bcc            []string          `json:"bcc"`
	Subject        string            `json:"subject"`
	BodyHTML       string            `json:"bodyHtml"`
	BodyText       string            `json:"bodyText"`
	Attachments    []DraftAttachment `json:"attachments"`
	InReplyTo      string            `json:"inReplyTo"`
	References     []string          `json:"references"`
	ForwardOf      string            `json:"forwardOf"`
	Status         string            `json:"status"` // draft | scheduled | queued | sending | failed
	ScheduledAt    int64             `json:"scheduledAt"`
	Attempts       int               `json:"attempts"`
	NextAttemptAt  int64             `json:"nextAttemptAt"`
	LastError      string            `json:"lastError"`
	UpdatedAt      int64             `json:"updatedAt"`
}

// ListFilter selects which conversations the list shows.
type ListFilter struct {
	View          string `json:"view"` // inbox | sent | drafts | archive | starred | spam | trash | label | all
	AccountID     string `json:"accountId"`
	LabelID       string `json:"labelId"`
	Unread        bool   `json:"unread"`
	HasAttachment bool   `json:"hasAttachment"`
	Limit         int    `json:"limit"`
	Offset        int    `json:"offset"`
}

type SearchQuery struct {
	Text          string `json:"text"`
	AccountID     string `json:"accountId"`
	LabelID       string `json:"labelId"`
	From          string `json:"from"`
	DateFrom      int64  `json:"dateFrom"`
	DateTo        int64  `json:"dateTo"`
	HasAttachment bool   `json:"hasAttachment"`
	Limit         int    `json:"limit"`
}

type MessageHit struct {
	MessageID      string  `json:"messageId"`
	ConversationID string  `json:"conversationId"`
	AccountID      string  `json:"accountId"`
	Subject        string  `json:"subject"`
	From           Address `json:"from"`
	Snippet        string  `json:"snippet"`
	SentAt         int64   `json:"sentAt"`
}

type SearchResults struct {
	Conversations []Conversation `json:"conversations"`
	Messages      []MessageHit   `json:"messages"`
	Attachments   []Attachment   `json:"attachments"`
	Contacts      []Contact      `json:"contacts"`
	TookMs        int64          `json:"tookMs"`
}

type SyncState struct {
	AccountID   string
	Folder      string
	UIDValidity uint32
	LastUID     uint32
}
