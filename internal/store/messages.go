package store

import (
	"database/sql"
	"strings"
)

const msgCols = `id, conversation_id, account_id, folder, uid, message_id, in_reply_to, refs, from_name, from_email,
	to_json, cc_json, subject, body_text, quoted_text, body_html, quoted_html, remote_images, snippet, sent_at,
	direction, is_read, is_receipt, seen_at`

func scanMsg(r interface{ Scan(...any) error }) (Message, error) {
	var m Message
	var refs, to, cc string
	var remote, read, receipt int
	err := r.Scan(&m.ID, &m.ConversationID, &m.AccountID, &m.Folder, &m.UID, &m.MessageID, &m.InReplyTo, &refs,
		&m.From.Name, &m.From.Email, &to, &cc, &m.Subject, &m.BodyText, &m.QuotedText, &m.BodyHTML, &m.QuotedHTML,
		&remote, &m.Snippet, &m.SentAt, &m.Direction, &read, &receipt, &m.SeenAt)
	m.References = fromJSON[[]string](refs)
	m.To = fromJSON[[]Address](to)
	m.Cc = fromJSON[[]Address](cc)
	if m.To == nil {
		m.To = []Address{}
	}
	if m.Cc == nil {
		m.Cc = []Address{}
	}
	m.HasRemoteImages, m.IsRead, m.IsReceipt = remote == 1, read == 1, receipt == 1
	m.Attachments = []Attachment{}
	return m, err
}

func (s *Store) MessageExists(accountID, messageID string) (string, bool) {
	if messageID == "" {
		return "", false
	}
	var id string
	err := s.DB.QueryRow(`SELECT id FROM messages WHERE account_id = ? AND message_id = ? LIMIT 1`, accountID, messageID).Scan(&id)
	return id, err == nil
}

func (s *Store) MessageExistsByUID(accountID, folder string, uid uint32) bool {
	var one int
	return s.DB.QueryRow(`SELECT 1 FROM messages WHERE account_id = ? AND folder = ? AND uid = ? LIMIT 1`,
		accountID, folder, uid).Scan(&one) == nil
}

// ConversationForMessageIDs finds the conversation containing any of the given RFC 822 Message-IDs,
// or a message that itself replies to one of them.
func (s *Store) ConversationForMessageIDs(accountID string, ids []string) (string, error) {
	if len(ids) == 0 {
		return "", nil
	}
	args := append([]any{accountID}, strArgs(ids)...)
	var conv string
	err := s.DB.QueryRow(`SELECT conversation_id FROM messages WHERE account_id = ? AND message_id IN (`+
		placeholders(len(ids))+`) ORDER BY sent_at DESC LIMIT 1`, args...).Scan(&conv)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return conv, err
}

func (s *Store) ConversationForReplyTo(accountID, messageID string) (string, error) {
	if messageID == "" {
		return "", nil
	}
	var conv string
	err := s.DB.QueryRow(`SELECT conversation_id FROM messages WHERE account_id = ? AND in_reply_to = ? LIMIT 1`,
		accountID, messageID).Scan(&conv)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return conv, err
}

func (s *Store) InsertMessage(m *Message) error {
	if m.ID == "" {
		m.ID = NewID()
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`INSERT INTO messages (`+msgCols+`, has_attachments) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.ID, m.ConversationID, m.AccountID, m.Folder, m.UID, m.MessageID, m.InReplyTo, toJSON(m.References),
		m.From.Name, m.From.Email, toJSON(m.To), toJSON(m.Cc), m.Subject, m.BodyText, m.QuotedText, m.BodyHTML,
		m.QuotedHTML, b2i(m.HasRemoteImages), m.Snippet, m.SentAt, m.Direction, b2i(m.IsRead), b2i(m.IsReceipt), m.SeenAt,
		b2i(hasRealAttachments(m.Attachments)))
	if err != nil {
		return err
	}
	names := []string{}
	for i := range m.Attachments {
		a := &m.Attachments[i]
		if a.ID == "" {
			a.ID = NewID()
		}
		a.MessageID = m.ID
		if _, err := tx.Exec(`INSERT INTO attachments (id, message_id, filename, mime_type, size_bytes, content_id, inline,
			part_index, local_path, last_access) VALUES (?,?,?,?,?,?,?,?,?,?)`,
			a.ID, a.MessageID, a.Filename, a.MimeType, a.SizeBytes, a.ContentID, b2i(a.Inline), i, a.LocalPath, Now()); err != nil {
			return err
		}
		if !a.Inline {
			names = append(names, a.Filename)
		}
	}
	sender := strings.TrimSpace(m.From.Name + " " + m.From.Email)
	if _, err := tx.Exec(`INSERT INTO messages_fts (msg_id, subject, body, sender, attachments) VALUES (?,?,?,?,?)`,
		m.ID, m.Subject, m.BodyText+"\n"+m.QuotedText, sender, strings.Join(names, " ")); err != nil {
		return err
	}
	return tx.Commit()
}

func hasRealAttachments(as []Attachment) bool {
	for _, a := range as {
		if !a.Inline {
			return true
		}
	}
	return false
}

func (s *Store) GetMessage(id string) (Message, error) {
	m, err := scanMsg(s.DB.QueryRow(`SELECT `+msgCols+` FROM messages WHERE id = ?`, id))
	if err != nil {
		return m, err
	}
	atts, err := s.attachmentsFor([]string{m.ID})
	m.Attachments = atts[m.ID]
	if m.Attachments == nil {
		m.Attachments = []Attachment{}
	}
	return m, err
}

// ConversationMessages returns up to limit messages older than `before` (0 = newest), oldest first.
func (s *Store) ConversationMessages(convID string, before int64, limit int) ([]Message, bool, error) {
	if limit <= 0 {
		limit = 50
	}
	q := `SELECT ` + msgCols + ` FROM messages WHERE conversation_id = ?`
	args := []any{convID}
	if before > 0 {
		q += ` AND sent_at < ?`
		args = append(args, before)
	}
	q += ` ORDER BY sent_at DESC LIMIT ?`
	args = append(args, limit+1)
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	msgs := []Message{}
	for rows.Next() {
		m, err := scanMsg(rows)
		if err != nil {
			return nil, false, err
		}
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := len(msgs) > limit
	if hasMore {
		msgs = msgs[:limit]
	}
	// reverse to chronological order
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	ids := make([]string, len(msgs))
	for i, m := range msgs {
		ids[i] = m.ID
	}
	atts, err := s.attachmentsFor(ids)
	if err != nil {
		return nil, false, err
	}
	for i := range msgs {
		if a := atts[msgs[i].ID]; a != nil {
			msgs[i].Attachments = a
		}
	}
	return msgs, hasMore, nil
}

const attCols = `a.id, a.message_id, a.filename, a.mime_type, a.size_bytes, a.content_id, a.inline, a.local_path`

func scanAtt(r interface{ Scan(...any) error }, extra ...any) (Attachment, error) {
	var a Attachment
	var inline int
	dest := append([]any{&a.ID, &a.MessageID, &a.Filename, &a.MimeType, &a.SizeBytes, &a.ContentID, &inline, &a.LocalPath}, extra...)
	err := r.Scan(dest...)
	a.Inline = inline == 1
	a.Cached = a.LocalPath != ""
	return a, err
}

func (s *Store) attachmentsFor(msgIDs []string) (map[string][]Attachment, error) {
	out := map[string][]Attachment{}
	if len(msgIDs) == 0 {
		return out, nil
	}
	rows, err := s.DB.Query(`SELECT `+attCols+` FROM attachments a WHERE a.message_id IN (`+placeholders(len(msgIDs))+`) ORDER BY a.part_index`,
		strArgs(msgIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		a, err := scanAtt(rows)
		if err != nil {
			return nil, err
		}
		out[a.MessageID] = append(out[a.MessageID], a)
	}
	return out, rows.Err()
}

func (s *Store) GetAttachment(id string) (Attachment, uint32, string, string, int, error) {
	var uid uint32
	var folder, accountID string
	var partIndex int
	a, err := scanAtt(s.DB.QueryRow(`SELECT `+attCols+`, m.uid, m.folder, m.account_id, a.part_index FROM attachments a
		JOIN messages m ON m.id = a.message_id WHERE a.id = ?`, id), &uid, &folder, &accountID, &partIndex)
	return a, uid, folder, accountID, partIndex, err
}

func (s *Store) SetAttachmentPath(id, path string) error {
	_, err := s.DB.Exec(`UPDATE attachments SET local_path = ?, last_access = ? WHERE id = ?`, path, Now(), id)
	return err
}

func (s *Store) TouchAttachment(id string) {
	_, _ = s.DB.Exec(`UPDATE attachments SET last_access = ? WHERE id = ?`, Now(), id)
}

// CachedAttachmentsLRU lists cached attachment files, least recently used first.
func (s *Store) CachedAttachmentsLRU() ([]Attachment, error) {
	rows, err := s.DB.Query(`SELECT ` + attCols + ` FROM attachments a WHERE a.local_path != '' ORDER BY a.last_access ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Attachment{}
	for rows.Next() {
		a, err := scanAtt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// MarkRead sets the read flag on messages and returns (folder, uid, accountID) for server sync.
func (s *Store) MarkRead(msgIDs []string, read bool) ([]Message, error) {
	if len(msgIDs) == 0 {
		return nil, nil
	}
	args := append([]any{b2i(read)}, strArgs(msgIDs)...)
	if _, err := s.DB.Exec(`UPDATE messages SET is_read = ? WHERE id IN (`+placeholders(len(msgIDs))+`)`, args...); err != nil {
		return nil, err
	}
	return s.messagesLite(`id IN (`+placeholders(len(msgIDs))+`)`, strArgs(msgIDs)...)
}

func (s *Store) MarkConversationsRead(convIDs []string, read bool) ([]Message, error) {
	if len(convIDs) == 0 {
		return nil, nil
	}
	ph := placeholders(len(convIDs))
	affected, err := s.messagesLite(`conversation_id IN (`+ph+`) AND direction = 'inbound' AND is_read = ?`,
		append(strArgs(convIDs), b2i(!read))...)
	if err != nil {
		return nil, err
	}
	args := append([]any{b2i(read)}, strArgs(convIDs)...)
	_, err = s.DB.Exec(`UPDATE messages SET is_read = ? WHERE conversation_id IN (`+ph+`) AND direction = 'inbound'`, args...)
	return affected, err
}

func (s *Store) MarkAllRead(accountID string) ([]Message, error) {
	cond := `direction = 'inbound' AND is_read = 0`
	args := []any{}
	if accountID != "" {
		cond += ` AND account_id = ?`
		args = append(args, accountID)
	}
	affected, err := s.messagesLite(cond, args...)
	if err != nil {
		return nil, err
	}
	_, err = s.DB.Exec(`UPDATE messages SET is_read = 1 WHERE `+cond, args...)
	return affected, err
}

// messagesLite returns messages without bodies, for server-side flag syncing.
func (s *Store) messagesLite(cond string, args ...any) ([]Message, error) {
	rows, err := s.DB.Query(`SELECT id, conversation_id, account_id, folder, uid, message_id FROM messages WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.AccountID, &m.Folder, &m.UID, &m.MessageID); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) ConversationServerMessages(convIDs []string) ([]Message, error) {
	if len(convIDs) == 0 {
		return nil, nil
	}
	return s.messagesLite(`conversation_id IN (`+placeholders(len(convIDs))+`) AND uid > 0`, strArgs(convIDs)...)
}

func (s *Store) UpdateMessageLocation(id, folder string, uid uint32) error {
	_, err := s.DB.Exec(`UPDATE messages SET folder = ?, uid = ? WHERE id = ?`, folder, uid, id)
	return err
}

func (s *Store) DeleteMessage(id string) error {
	var conv string
	_ = s.DB.QueryRow(`SELECT conversation_id FROM messages WHERE id = ?`, id).Scan(&conv)
	if _, err := s.DB.Exec(`DELETE FROM messages_fts WHERE msg_id = ?`, id); err != nil {
		return err
	}
	if _, err := s.DB.Exec(`DELETE FROM messages WHERE id = ?`, id); err != nil {
		return err
	}
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM messages WHERE conversation_id = ?`, conv).Scan(&n)
	if n == 0 {
		_, err := s.DB.Exec(`DELETE FROM conversations WHERE id = ?`, conv)
		return err
	}
	return s.RecomputeConversation(conv)
}

// MarkSeen records a read receipt (MDN) against the outbound message it refers to.
func (s *Store) MarkSeen(accountID, originalMessageID string, at int64) (string, error) {
	var id, conv string
	err := s.DB.QueryRow(`SELECT id, conversation_id FROM messages WHERE account_id = ? AND message_id = ? AND direction = 'outbound'`,
		accountID, originalMessageID).Scan(&id, &conv)
	if err != nil {
		return "", err
	}
	_, err = s.DB.Exec(`UPDATE messages SET seen_at = ? WHERE id = ?`, at, id)
	return conv, err
}

// LatestOutbound returns the most recent outbound message of a conversation.
func (s *Store) LatestOutbound(convID string) (string, error) {
	var id string
	err := s.DB.QueryRow(`SELECT id FROM messages WHERE conversation_id = ? AND direction = 'outbound' ORDER BY sent_at DESC LIMIT 1`, convID).Scan(&id)
	return id, err
}

func (s *Store) MessageCount() int {
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM messages`).Scan(&n)
	return n
}
