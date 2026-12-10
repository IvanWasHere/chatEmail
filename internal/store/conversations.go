package store

import (
	"database/sql"
	"fmt"
	"strings"
)

const convSelect = `SELECT c.id, c.account_id, c.subject, c.counterparts, c.last_message_at, c.first_message_at,
	c.starred, c.archived, c.trashed, c.spam,
	(SELECT COUNT(*) FROM messages m WHERE m.conversation_id = c.id) AS cnt,
	(SELECT COUNT(*) FROM messages m WHERE m.conversation_id = c.id AND m.is_read = 0 AND m.direction = 'inbound') AS unread,
	EXISTS(SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.has_attachments = 1) AS has_att,
	COALESCE((SELECT m.snippet FROM messages m WHERE m.conversation_id = c.id ORDER BY m.sent_at DESC LIMIT 1), '') AS snippet,
	COALESCE((SELECT m.direction FROM messages m WHERE m.conversation_id = c.id ORDER BY m.sent_at DESC LIMIT 1), '') AS last_dir,
	COALESCE((SELECT group_concat(cl.label_id) FROM conversation_labels cl WHERE cl.conversation_id = c.id), '') AS label_ids,
	EXISTS(SELECT 1 FROM drafts d WHERE d.conversation_id = c.id AND d.status != 'sent') AS has_draft,
	COALESCE((SELECT co.name FROM contact_emails ce JOIN contacts co ON co.id = ce.contact_id
		WHERE ce.email = json_extract(c.counterparts, '$[0]')), '') AS cp_name
	FROM conversations c`

func scanConv(r interface{ Scan(...any) error }) (Conversation, error) {
	var c Conversation
	var cps, labels string
	var starred, archived, trashed, spam, hasAtt, hasDraft int
	err := r.Scan(&c.ID, &c.AccountID, &c.Subject, &cps, &c.LastMessageAt, &c.FirstMessageAt,
		&starred, &archived, &trashed, &spam, &c.MessageCount, &c.UnreadCount, &hasAtt, &c.Snippet,
		&c.LastDirection, &labels, &hasDraft, &c.CounterpartName)
	if err != nil {
		return c, err
	}
	c.Counterparts = fromJSON[[]string](cps)
	if c.Counterparts == nil {
		c.Counterparts = []string{}
	}
	c.LabelIDs = []string{}
	if labels != "" {
		c.LabelIDs = strings.Split(labels, ",")
	}
	c.Starred, c.Archived, c.Trashed, c.Spam = starred == 1, archived == 1, trashed == 1, spam == 1
	c.HasAttachment, c.HasDraft = hasAtt == 1, hasDraft == 1
	return c, nil
}

func (s *Store) ListConversations(f ListFilter) ([]Conversation, error) {
	where := []string{}
	args := []any{}
	switch f.View {
	case "", "inbox":
		where = append(where, `c.archived = 0 AND c.trashed = 0 AND c.spam = 0 AND EXISTS(SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.direction = 'inbound')`)
	case "sent":
		where = append(where, `c.trashed = 0 AND EXISTS(SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.direction = 'outbound')`)
	case "drafts":
		where = append(where, `EXISTS(SELECT 1 FROM drafts d WHERE d.conversation_id = c.id AND d.status != 'sent')`)
	case "archive":
		where = append(where, `c.archived = 1 AND c.trashed = 0 AND c.spam = 0`)
	case "starred":
		where = append(where, `c.starred = 1 AND c.trashed = 0`)
	case "spam":
		where = append(where, `c.spam = 1 AND c.trashed = 0`)
	case "trash":
		where = append(where, `c.trashed = 1`)
	case "label":
		where = append(where, `c.trashed = 0 AND c.spam = 0 AND EXISTS(SELECT 1 FROM conversation_labels cl WHERE cl.conversation_id = c.id AND cl.label_id = ?)`)
		args = append(args, f.LabelID)
	case "all":
		where = append(where, `c.trashed = 0 AND c.spam = 0`)
	default:
		return nil, fmt.Errorf("unknown view %q", f.View)
	}
	if f.AccountID != "" {
		where = append(where, `c.account_id = ?`)
		args = append(args, f.AccountID)
	}
	if f.Unread {
		where = append(where, `EXISTS(SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.is_read = 0 AND m.direction = 'inbound')`)
	}
	if f.HasAttachment {
		where = append(where, `EXISTS(SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.has_attachments = 1)`)
	}
	limit := f.Limit
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	q := convSelect + ` WHERE ` + strings.Join(where, " AND ") + ` ORDER BY c.last_message_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, f.Offset)
	return s.queryConvs(q, args...)
}

func (s *Store) queryConvs(q string, args ...any) ([]Conversation, error) {
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Conversation{}
	for rows.Next() {
		c, err := scanConv(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetConversation(id string) (Conversation, error) {
	return scanConv(s.DB.QueryRow(convSelect+` WHERE c.id = ?`, id))
}

func (s *Store) ConversationsByIDs(ids []string) ([]Conversation, error) {
	if len(ids) == 0 {
		return []Conversation{}, nil
	}
	return s.queryConvs(convSelect+` WHERE c.id IN (`+placeholders(len(ids))+`) ORDER BY c.last_message_at DESC`, strArgs(ids)...)
}

func (s *Store) InsertConversation(c *Conversation, normSubject, cpKey string) error {
	if c.ID == "" {
		c.ID = NewID()
	}
	_, err := s.DB.Exec(`INSERT INTO conversations (id, account_id, subject, norm_subject, counterparts, counterpart_key,
		last_message_at, first_message_at) VALUES (?,?,?,?,?,?,?,?)`,
		c.ID, c.AccountID, c.Subject, normSubject, toJSON(c.Counterparts), cpKey, c.LastMessageAt, c.FirstMessageAt)
	return err
}

// TouchConversation folds a new message into the conversation's summary columns.
func (s *Store) TouchConversation(id string, sentAt int64, counterparts []string, cpKey string) error {
	_, err := s.DB.Exec(`UPDATE conversations SET
		last_message_at = MAX(last_message_at, ?),
		first_message_at = CASE WHEN first_message_at = 0 OR ? < first_message_at THEN ? ELSE first_message_at END,
		counterparts = ?, counterpart_key = ?
		WHERE id = ?`, sentAt, sentAt, sentAt, toJSON(counterparts), cpKey, id)
	return err
}

// Unarchive brings a conversation back to the inbox when new inbound mail arrives.
func (s *Store) Unarchive(id string) error {
	_, err := s.DB.Exec(`UPDATE conversations SET archived = 0 WHERE id = ? AND trashed = 0 AND spam = 0`, id)
	return err
}

func (s *Store) SetConversationFlag(ids []string, flag string, value bool) error {
	switch flag {
	case "starred", "archived", "trashed", "spam":
	default:
		return fmt.Errorf("bad flag %q", flag)
	}
	if len(ids) == 0 {
		return nil
	}
	args := append([]any{b2i(value)}, strArgs(ids)...)
	_, err := s.DB.Exec(`UPDATE conversations SET `+flag+` = ? WHERE id IN (`+placeholders(len(ids))+`)`, args...)
	return err
}

func (s *Store) DeleteConversations(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	ph := placeholders(len(ids))
	if _, err := s.DB.Exec(`DELETE FROM messages_fts WHERE msg_id IN (SELECT id FROM messages WHERE conversation_id IN (`+ph+`))`, strArgs(ids)...); err != nil {
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM conversations WHERE id IN (`+ph+`)`, strArgs(ids)...)
	return err
}

// FindConversationByCounterparts implements the sender-pair fallback grouping.
// A since of 0 disables the time-window match and only same-subject threads are considered.
func (s *Store) FindConversationByCounterparts(accountID, cpKey, normSubject string, since int64) (string, error) {
	var id string
	// Prefer same subject regardless of age, then any recent exchange with the same counterparts.
	err := s.DB.QueryRow(`SELECT id FROM conversations WHERE account_id = ? AND counterpart_key = ? AND norm_subject = ?
		ORDER BY last_message_at DESC LIMIT 1`, accountID, cpKey, normSubject).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	if since == 0 {
		return "", nil
	}
	err = s.DB.QueryRow(`SELECT id FROM conversations WHERE account_id = ? AND counterpart_key = ? AND last_message_at >= ?
		ORDER BY last_message_at DESC LIMIT 1`, accountID, cpKey, since).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return id, err
}

// RecomputeConversation refreshes summary columns from its messages (after merge/split).
func (s *Store) RecomputeConversation(id string) error {
	_, err := s.DB.Exec(`UPDATE conversations SET
		last_message_at = COALESCE((SELECT MAX(sent_at) FROM messages WHERE conversation_id = ?), 0),
		first_message_at = COALESCE((SELECT MIN(sent_at) FROM messages WHERE conversation_id = ?), 0)
		WHERE id = ?`, id, id, id)
	return err
}

func (s *Store) MergeConversations(targetID string, sourceIDs []string) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, src := range sourceIDs {
		if src == targetID {
			continue
		}
		if _, err := tx.Exec(`UPDATE messages SET conversation_id = ? WHERE conversation_id = ?`, targetID, src); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO conversation_labels (conversation_id, label_id)
			SELECT ?, label_id FROM conversation_labels WHERE conversation_id = ?`, targetID, src); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE drafts SET conversation_id = ? WHERE conversation_id = ?`, targetID, src); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM conversations WHERE id = ?`, src); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return s.RecomputeConversation(targetID)
}

// SplitConversation moves the given message and every later one into a new conversation.
func (s *Store) SplitConversation(messageID string) (string, error) {
	var convID, accountID string
	var sentAt int64
	if err := s.DB.QueryRow(`SELECT conversation_id, account_id, sent_at FROM messages WHERE id = ?`, messageID).
		Scan(&convID, &accountID, &sentAt); err != nil {
		return "", err
	}
	src, err := s.GetConversation(convID)
	if err != nil {
		return "", err
	}
	var subject string
	_ = s.DB.QueryRow(`SELECT subject FROM messages WHERE id = ?`, messageID).Scan(&subject)
	var normSubject, cpKey string
	_ = s.DB.QueryRow(`SELECT norm_subject, counterpart_key FROM conversations WHERE id = ?`, convID).Scan(&normSubject, &cpKey)
	nc := Conversation{AccountID: accountID, Subject: subject, Counterparts: src.Counterparts}
	// A distinct key stops the fallback grouping from immediately folding new mail back into the old thread.
	if err := s.InsertConversation(&nc, normSubject+"#split", cpKey); err != nil {
		return "", err
	}
	if _, err := s.DB.Exec(`UPDATE messages SET conversation_id = ? WHERE conversation_id = ? AND sent_at >= ?`,
		nc.ID, convID, sentAt); err != nil {
		return "", err
	}
	if err := s.RecomputeConversation(convID); err != nil {
		return "", err
	}
	return nc.ID, s.RecomputeConversation(nc.ID)
}

func (s *Store) UnreadTotal() int {
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM messages m JOIN conversations c ON c.id = m.conversation_id
		WHERE m.is_read = 0 AND m.direction = 'inbound' AND c.trashed = 0 AND c.spam = 0`).Scan(&n)
	return n
}

// ViewCounts returns unread counts per system view and account, for the sidebar.
func (s *Store) ViewCounts() (map[string]int, error) {
	out := map[string]int{}
	rows, err := s.DB.Query(`SELECT c.account_id, c.archived, c.starred, COUNT(*) FROM messages m
		JOIN conversations c ON c.id = m.conversation_id
		WHERE m.is_read = 0 AND m.direction = 'inbound' AND c.trashed = 0 AND c.spam = 0
		GROUP BY c.account_id, c.archived, c.starred`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var acc string
		var archived, starred, n int
		if err := rows.Scan(&acc, &archived, &starred, &n); err != nil {
			return nil, err
		}
		if archived == 0 {
			out["inbox"] += n
			out["inbox:"+acc] += n
		}
		if starred == 1 {
			out["starred"] += n
		}
	}
	var drafts int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM drafts WHERE status != 'sent'`).Scan(&drafts)
	out["drafts"] = drafts
	return out, rows.Err()
}
