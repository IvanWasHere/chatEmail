package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type Store struct {
	DB  *sql.DB
	Dir string
}

const schema = `
CREATE TABLE IF NOT EXISTS accounts (
	id TEXT PRIMARY KEY,
	provider TEXT NOT NULL,
	auth_type TEXT NOT NULL DEFAULT 'password',
	email TEXT NOT NULL,
	display_name TEXT NOT NULL DEFAULT '',
	username TEXT NOT NULL DEFAULT '',
	imap_host TEXT NOT NULL DEFAULT '',
	imap_port INTEGER NOT NULL DEFAULT 993,
	smtp_host TEXT NOT NULL DEFAULT '',
	smtp_port INTEGER NOT NULL DEFAULT 465,
	color TEXT NOT NULL DEFAULT '#A8E6CF',
	signature TEXT NOT NULL DEFAULT '',
	notify INTEGER NOT NULL DEFAULT 1,
	last_synced_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS conversations (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	subject TEXT NOT NULL DEFAULT '',
	norm_subject TEXT NOT NULL DEFAULT '',
	counterparts TEXT NOT NULL DEFAULT '[]',
	counterpart_key TEXT NOT NULL DEFAULT '',
	last_message_at INTEGER NOT NULL DEFAULT 0,
	first_message_at INTEGER NOT NULL DEFAULT 0,
	starred INTEGER NOT NULL DEFAULT 0,
	archived INTEGER NOT NULL DEFAULT 0,
	trashed INTEGER NOT NULL DEFAULT 0,
	spam INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_conv_account ON conversations(account_id, last_message_at DESC);
CREATE INDEX IF NOT EXISTS idx_conv_cpkey ON conversations(account_id, counterpart_key);

CREATE TABLE IF NOT EXISTS messages (
	id TEXT PRIMARY KEY,
	conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
	account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	folder TEXT NOT NULL DEFAULT '',
	uid INTEGER NOT NULL DEFAULT 0,
	message_id TEXT NOT NULL DEFAULT '',
	in_reply_to TEXT NOT NULL DEFAULT '',
	refs TEXT NOT NULL DEFAULT '[]',
	from_name TEXT NOT NULL DEFAULT '',
	from_email TEXT NOT NULL DEFAULT '',
	to_json TEXT NOT NULL DEFAULT '[]',
	cc_json TEXT NOT NULL DEFAULT '[]',
	subject TEXT NOT NULL DEFAULT '',
	body_text TEXT NOT NULL DEFAULT '',
	quoted_text TEXT NOT NULL DEFAULT '',
	body_html TEXT NOT NULL DEFAULT '',
	quoted_html TEXT NOT NULL DEFAULT '',
	remote_images INTEGER NOT NULL DEFAULT 0,
	snippet TEXT NOT NULL DEFAULT '',
	sent_at INTEGER NOT NULL DEFAULT 0,
	direction TEXT NOT NULL DEFAULT 'inbound',
	is_read INTEGER NOT NULL DEFAULT 0,
	is_receipt INTEGER NOT NULL DEFAULT 0,
	seen_at INTEGER NOT NULL DEFAULT 0,
	has_attachments INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_msg_conv ON messages(conversation_id, sent_at);
CREATE INDEX IF NOT EXISTS idx_msg_msgid ON messages(account_id, message_id);
CREATE INDEX IF NOT EXISTS idx_msg_irt ON messages(account_id, in_reply_to);
CREATE INDEX IF NOT EXISTS idx_msg_uid ON messages(account_id, folder, uid);

CREATE TABLE IF NOT EXISTS attachments (
	id TEXT PRIMARY KEY,
	message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
	filename TEXT NOT NULL DEFAULT '',
	mime_type TEXT NOT NULL DEFAULT '',
	size_bytes INTEGER NOT NULL DEFAULT 0,
	content_id TEXT NOT NULL DEFAULT '',
	inline INTEGER NOT NULL DEFAULT 0,
	part_index INTEGER NOT NULL DEFAULT 0,
	local_path TEXT NOT NULL DEFAULT '',
	last_access INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_att_msg ON attachments(message_id);

CREATE TABLE IF NOT EXISTS contacts (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL DEFAULT '',
	avatar_url TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	account_id TEXT NOT NULL DEFAULT '',
	last_message_at INTEGER NOT NULL DEFAULT 0,
	message_count INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS contact_emails (
	email TEXT PRIMARY KEY,
	contact_id TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_ce_contact ON contact_emails(contact_id);

CREATE TABLE IF NOT EXISTS labels (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	color TEXT NOT NULL DEFAULT '#A8E6CF',
	parent_id TEXT NOT NULL DEFAULT '',
	is_system INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS conversation_labels (
	conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
	label_id TEXT NOT NULL REFERENCES labels(id) ON DELETE CASCADE,
	PRIMARY KEY (conversation_id, label_id)
);

CREATE TABLE IF NOT EXISTS drafts (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL,
	conversation_id TEXT NOT NULL DEFAULT '',
	mode TEXT NOT NULL DEFAULT 'new',
	to_json TEXT NOT NULL DEFAULT '[]',
	cc_json TEXT NOT NULL DEFAULT '[]',
	bcc_json TEXT NOT NULL DEFAULT '[]',
	subject TEXT NOT NULL DEFAULT '',
	body_html TEXT NOT NULL DEFAULT '',
	body_text TEXT NOT NULL DEFAULT '',
	attachments_json TEXT NOT NULL DEFAULT '[]',
	in_reply_to TEXT NOT NULL DEFAULT '',
	refs TEXT NOT NULL DEFAULT '[]',
	forward_of TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'draft',
	scheduled_at INTEGER NOT NULL DEFAULT 0,
	attempts INTEGER NOT NULL DEFAULT 0,
	next_attempt_at INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS sync_state (
	account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	folder TEXT NOT NULL,
	uidvalidity INTEGER NOT NULL DEFAULT 0,
	last_uid INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (account_id, folder)
);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(
	msg_id UNINDEXED,
	subject,
	body,
	sender,
	attachments,
	tokenize = 'unicode61 remove_diacritics 2'
);
`

// AppDataDir returns the per-OS application data directory for chatMail.
func AppDataDir() (string, error) {
	if d := os.Getenv("CHATMAIL_DATA_DIR"); d != "" {
		return d, os.MkdirAll(d, 0o700)
	}
	base, err := os.UserConfigDir() // ~/Library/Application Support, %AppData%, ~/.config
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "chatMail")
	// One-time migration: the app was previously called MintMail.
	legacy := filepath.Join(base, "MintMail")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if fi, err := os.Stat(legacy); err == nil && fi.IsDir() {
			_ = os.Rename(legacy, dir)
		}
	}
	return dir, os.MkdirAll(dir, 0o700)
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "attachments"), 0o700); err != nil {
		return nil, err
	}
	migrateLegacyDB(dir)
	dsn := "file:" + filepath.Join(dir, "chatmail.db") +
		"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{DB: db, Dir: dir}, nil
}

// migrateLegacyDB renames a database created under the app's former name (MintMail),
// together with its WAL side files, unless a chatmail.db already exists.
func migrateLegacyDB(dir string) {
	cur := filepath.Join(dir, "chatmail.db")
	old := filepath.Join(dir, "mintmail.db")
	if _, err := os.Stat(cur); !os.IsNotExist(err) {
		return
	}
	if _, err := os.Stat(old); err != nil {
		return
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if _, err := os.Stat(old + suffix); err == nil {
			_ = os.Rename(old+suffix, cur+suffix)
		}
	}
}

func (s *Store) Close() error { return s.DB.Close() }

func (s *Store) AttachmentDir() string { return filepath.Join(s.Dir, "attachments") }

func NewID() string { return uuid.NewString() }

func Now() int64 { return time.Now().UnixMilli() }

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	if string(b) == "null" {
		return "[]"
	}
	return string(b)
}

func fromJSON[T any](s string) T {
	var v T
	_ = json.Unmarshal([]byte(s), &v)
	return v
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func strArgs(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}
