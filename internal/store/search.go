package store

import (
	"strings"
	"time"
	"unicode"
)

// ftsQuery turns free text into a safe FTS5 prefix query: every token is quoted and gets a trailing *.
func ftsQuery(text string) string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '@' || r == '.' || r == '_' || r == '-')
	})
	parts := []string{}
	for _, f := range fields {
		f = strings.Trim(f, ".-_")
		if f == "" {
			continue
		}
		parts = append(parts, `"`+strings.ReplaceAll(f, `"`, `""`)+`"*`)
	}
	return strings.Join(parts, " ")
}

func (s *Store) Search(q SearchQuery, withAvatar bool) (SearchResults, error) {
	start := time.Now()
	res := SearchResults{Conversations: []Conversation{}, Messages: []MessageHit{}, Attachments: []Attachment{}, Contacts: []Contact{}}
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}

	// Shared message-level filters.
	filt := []string{`c.trashed = 0`}
	fargs := []any{}
	if q.AccountID != "" {
		filt = append(filt, `m.account_id = ?`)
		fargs = append(fargs, q.AccountID)
	}
	if q.LabelID != "" {
		filt = append(filt, `EXISTS(SELECT 1 FROM conversation_labels cl WHERE cl.conversation_id = m.conversation_id AND cl.label_id = ?)`)
		fargs = append(fargs, q.LabelID)
	}
	if q.From != "" {
		filt = append(filt, `(LOWER(m.from_email) LIKE ? OR LOWER(m.from_name) LIKE ?)`)
		like := "%" + strings.ToLower(q.From) + "%"
		fargs = append(fargs, like, like)
	}
	if q.DateFrom > 0 {
		filt = append(filt, `m.sent_at >= ?`)
		fargs = append(fargs, q.DateFrom)
	}
	if q.DateTo > 0 {
		filt = append(filt, `m.sent_at <= ?`)
		fargs = append(fargs, q.DateTo)
	}
	if q.HasAttachment {
		filt = append(filt, `m.has_attachments = 1`)
	}
	filter := strings.Join(filt, " AND ")

	match := ftsQuery(q.Text)
	var msgRows []MessageHit
	if match != "" {
		args := append([]any{match}, fargs...)
		args = append(args, limit)
		rows, err := s.DB.Query(`SELECT m.id, m.conversation_id, m.account_id, m.subject, m.from_name, m.from_email,
			snippet(messages_fts, 2, '«', '»', '…', 12), m.sent_at
			FROM messages_fts f JOIN messages m ON m.id = f.msg_id JOIN conversations c ON c.id = m.conversation_id
			WHERE messages_fts MATCH ? AND `+filter+` ORDER BY bm25(messages_fts, 0, 5.0, 1.0, 3.0, 2.0), m.sent_at DESC LIMIT ?`, args...)
		if err != nil {
			return res, err
		}
		for rows.Next() {
			var h MessageHit
			if err := rows.Scan(&h.MessageID, &h.ConversationID, &h.AccountID, &h.Subject, &h.From.Name, &h.From.Email, &h.Snippet, &h.SentAt); err != nil {
				rows.Close()
				return res, err
			}
			msgRows = append(msgRows, h)
		}
		rows.Close()
	} else if len(filt) > 1 {
		// Filter-only search (e.g. "has attachment from bob").
		args := append(fargs, limit)
		rows, err := s.DB.Query(`SELECT m.id, m.conversation_id, m.account_id, m.subject, m.from_name, m.from_email, m.snippet, m.sent_at
			FROM messages m JOIN conversations c ON c.id = m.conversation_id WHERE `+filter+` ORDER BY m.sent_at DESC LIMIT ?`, args...)
		if err != nil {
			return res, err
		}
		for rows.Next() {
			var h MessageHit
			if err := rows.Scan(&h.MessageID, &h.ConversationID, &h.AccountID, &h.Subject, &h.From.Name, &h.From.Email, &h.Snippet, &h.SentAt); err != nil {
				rows.Close()
				return res, err
			}
			msgRows = append(msgRows, h)
		}
		rows.Close()
	}
	if msgRows != nil {
		res.Messages = msgRows
	}

	// Conversations: those owning matched messages, in rank order.
	seen := map[string]bool{}
	convIDs := []string{}
	for _, h := range res.Messages {
		if !seen[h.ConversationID] {
			seen[h.ConversationID] = true
			convIDs = append(convIDs, h.ConversationID)
		}
	}
	convs, err := s.ConversationsByIDs(convIDs)
	if err != nil {
		return res, err
	}
	byID := map[string]Conversation{}
	for _, c := range convs {
		byID[c.ID] = c
	}
	for _, id := range convIDs {
		if c, ok := byID[id]; ok {
			res.Conversations = append(res.Conversations, c)
		}
	}

	// Attachments by filename.
	if strings.TrimSpace(q.Text) != "" || q.HasAttachment {
		args := []any{}
		cond := `a.inline = 0 AND ` + filter
		if t := strings.TrimSpace(q.Text); t != "" {
			cond = `LOWER(a.filename) LIKE ? AND ` + cond
			args = append(args, "%"+strings.ToLower(t)+"%")
		}
		args = append(args, fargs...)
		args = append(args, limit)
		rows, err := s.DB.Query(`SELECT `+attCols+`, m.sent_at, m.conversation_id FROM attachments a
			JOIN messages m ON m.id = a.message_id JOIN conversations c ON c.id = m.conversation_id
			WHERE `+cond+` ORDER BY m.sent_at DESC LIMIT ?`, args...)
		if err != nil {
			return res, err
		}
		for rows.Next() {
			var sent int64
			var conv string
			a, err := scanAtt(rows, &sent, &conv)
			if err != nil {
				rows.Close()
				return res, err
			}
			a.SentAt, a.ConversationID = sent, conv
			res.Attachments = append(res.Attachments, a)
		}
		rows.Close()
	}

	if t := strings.TrimSpace(q.Text); t != "" {
		cs, err := s.SearchContacts(t, limit, withAvatar)
		if err != nil {
			return res, err
		}
		res.Contacts = cs
	}
	res.TookMs = time.Since(start).Milliseconds()
	return res, nil
}
