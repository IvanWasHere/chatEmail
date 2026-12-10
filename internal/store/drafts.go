package store

const draftCols = `id, account_id, conversation_id, mode, to_json, cc_json, bcc_json, subject, body_html, body_text,
	attachments_json, in_reply_to, refs, forward_of, status, scheduled_at, attempts, next_attempt_at, last_error, updated_at`

func scanDraft(r interface{ Scan(...any) error }) (Draft, error) {
	var d Draft
	var to, cc, bcc, atts, refs string
	err := r.Scan(&d.ID, &d.AccountID, &d.ConversationID, &d.Mode, &to, &cc, &bcc, &d.Subject, &d.BodyHTML, &d.BodyText,
		&atts, &d.InReplyTo, &refs, &d.ForwardOf, &d.Status, &d.ScheduledAt, &d.Attempts, &d.NextAttemptAt, &d.LastError, &d.UpdatedAt)
	d.To, d.Cc, d.Bcc = fromJSON[[]string](to), fromJSON[[]string](cc), fromJSON[[]string](bcc)
	d.Attachments = fromJSON[[]DraftAttachment](atts)
	d.References = fromJSON[[]string](refs)
	if d.To == nil {
		d.To = []string{}
	}
	if d.Cc == nil {
		d.Cc = []string{}
	}
	if d.Bcc == nil {
		d.Bcc = []string{}
	}
	if d.Attachments == nil {
		d.Attachments = []DraftAttachment{}
	}
	if d.References == nil {
		d.References = []string{}
	}
	return d, err
}

func (s *Store) SaveDraft(d *Draft) error {
	if d.ID == "" {
		d.ID = NewID()
	}
	if d.Status == "" {
		d.Status = "draft"
	}
	d.UpdatedAt = Now()
	_, err := s.DB.Exec(`INSERT INTO drafts (`+draftCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET account_id=excluded.account_id, conversation_id=excluded.conversation_id,
		mode=excluded.mode, to_json=excluded.to_json, cc_json=excluded.cc_json, bcc_json=excluded.bcc_json,
		subject=excluded.subject, body_html=excluded.body_html, body_text=excluded.body_text,
		attachments_json=excluded.attachments_json, in_reply_to=excluded.in_reply_to, refs=excluded.refs,
		forward_of=excluded.forward_of, status=excluded.status, scheduled_at=excluded.scheduled_at,
		attempts=excluded.attempts, next_attempt_at=excluded.next_attempt_at, last_error=excluded.last_error,
		updated_at=excluded.updated_at`,
		d.ID, d.AccountID, d.ConversationID, d.Mode, toJSON(d.To), toJSON(d.Cc), toJSON(d.Bcc), d.Subject, d.BodyHTML,
		d.BodyText, toJSON(d.Attachments), d.InReplyTo, toJSON(d.References), d.ForwardOf, d.Status, d.ScheduledAt,
		d.Attempts, d.NextAttemptAt, d.LastError, d.UpdatedAt)
	return err
}

func (s *Store) GetDraft(id string) (Draft, error) {
	return scanDraft(s.DB.QueryRow(`SELECT `+draftCols+` FROM drafts WHERE id = ?`, id))
}

func (s *Store) listDrafts(where string, args ...any) ([]Draft, error) {
	rows, err := s.DB.Query(`SELECT `+draftCols+` FROM drafts WHERE `+where+` ORDER BY updated_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Draft{}
	for rows.Next() {
		d, err := scanDraft(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) ListDrafts() ([]Draft, error) { return s.listDrafts(`status != 'sent'`) }

func (s *Store) DraftsForConversation(convID string) ([]Draft, error) {
	return s.listDrafts(`conversation_id = ? AND status != 'sent'`, convID)
}

// DueDrafts returns scheduled sends whose time has come and queued sends ready for retry.
func (s *Store) DueDrafts(now int64) ([]Draft, error) {
	return s.listDrafts(`(status = 'scheduled' AND scheduled_at <= ?) OR (status = 'queued' AND next_attempt_at <= ?)`, now, now)
}

// SendingDrafts are drafts interrupted mid-send (e.g. by a crash); they get re-queued at startup.
func (s *Store) RequeueInterrupted() error {
	_, err := s.DB.Exec(`UPDATE drafts SET status = 'queued', next_attempt_at = 0 WHERE status = 'sending'`)
	return err
}

func (s *Store) DeleteDraft(id string) error {
	_, err := s.DB.Exec(`DELETE FROM drafts WHERE id = ?`, id)
	return err
}

func (s *Store) DraftsNewestStandalone() ([]Draft, error) {
	return s.listDrafts(`conversation_id = '' AND status != 'sent'`)
}
