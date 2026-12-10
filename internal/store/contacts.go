package store

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
)

// UpsertContact records an address seen in mail, creating the contact if needed.
func (s *Store) UpsertContact(email, name, accountID string, at int64) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil
	}
	var cid, curName string
	err := s.DB.QueryRow(`SELECT c.id, c.name FROM contact_emails ce JOIN contacts c ON c.id = ce.contact_id WHERE ce.email = ?`, email).
		Scan(&cid, &curName)
	if err == sql.ErrNoRows {
		cid = NewID()
		if _, err := s.DB.Exec(`INSERT INTO contacts (id, name, account_id, last_message_at, message_count) VALUES (?,?,?,?,1)`,
			cid, name, accountID, at); err != nil {
			return err
		}
		_, err = s.DB.Exec(`INSERT OR IGNORE INTO contact_emails (email, contact_id) VALUES (?,?)`, email, cid)
		return err
	}
	if err != nil {
		return err
	}
	if curName == "" && name != "" {
		curName = name
	}
	_, err = s.DB.Exec(`UPDATE contacts SET name = ?, message_count = message_count + 1,
		last_message_at = MAX(last_message_at, ?) WHERE id = ?`, curName, at, cid)
	return err
}

func gravatar(email string) string {
	h := md5.Sum([]byte(strings.ToLower(strings.TrimSpace(email))))
	return "https://www.gravatar.com/avatar/" + hex.EncodeToString(h[:]) + "?s=64&d=404"
}

func (s *Store) contactsQuery(where string, args []any, limit int, withAvatar bool) ([]Contact, error) {
	q := `SELECT c.id, c.name, c.avatar_url, c.notes, c.account_id, c.last_message_at, c.message_count,
		COALESCE((SELECT group_concat(email, ',') FROM contact_emails WHERE contact_id = c.id), '')
		FROM contacts c`
	if where != "" {
		q += " WHERE " + where
	}
	q += ` ORDER BY c.last_message_at DESC LIMIT ?`
	rows, err := s.DB.Query(q, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Contact{}
	for rows.Next() {
		var c Contact
		var emails string
		if err := rows.Scan(&c.ID, &c.Name, &c.AvatarURL, &c.Notes, &c.AccountID, &c.LastMessageAt, &c.MessageCount, &emails); err != nil {
			return nil, err
		}
		c.EmailAddresses = []string{}
		if emails != "" {
			c.EmailAddresses = strings.Split(emails, ",")
		}
		if c.AvatarURL == "" && withAvatar && len(c.EmailAddresses) > 0 {
			c.AvatarURL = gravatar(c.EmailAddresses[0])
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) ListContacts(limit int, withAvatar bool) ([]Contact, error) {
	if limit <= 0 {
		limit = 1000
	}
	return s.contactsQuery("", nil, limit, withAvatar)
}

func (s *Store) SearchContacts(q string, limit int, withAvatar bool) ([]Contact, error) {
	if limit <= 0 {
		limit = 20
	}
	like := "%" + strings.ToLower(q) + "%"
	return s.contactsQuery(`LOWER(c.name) LIKE ? OR EXISTS(SELECT 1 FROM contact_emails ce WHERE ce.contact_id = c.id AND ce.email LIKE ?)`,
		[]any{like, like}, limit, withAvatar)
}

func (s *Store) GetContact(id string, withAvatar bool) (Contact, error) {
	cs, err := s.contactsQuery(`c.id = ?`, []any{id}, 1, withAvatar)
	if err != nil {
		return Contact{}, err
	}
	if len(cs) == 0 {
		return Contact{}, sql.ErrNoRows
	}
	return cs[0], nil
}

func (s *Store) ContactByEmail(email string) (Contact, error) {
	var id string
	if err := s.DB.QueryRow(`SELECT contact_id FROM contact_emails WHERE email = ?`, strings.ToLower(email)).Scan(&id); err != nil {
		return Contact{}, err
	}
	return s.GetContact(id, false)
}

func (s *Store) UpdateContact(c Contact) error {
	_, err := s.DB.Exec(`UPDATE contacts SET name = ?, notes = ?, avatar_url = ? WHERE id = ?`, c.Name, c.Notes, c.AvatarURL, c.ID)
	return err
}

func (s *Store) AddContact(name string, emails []string, notes string) (Contact, error) {
	c := Contact{ID: NewID(), Name: name, Notes: notes}
	if _, err := s.DB.Exec(`INSERT INTO contacts (id, name, notes) VALUES (?,?,?)`, c.ID, name, notes); err != nil {
		return c, err
	}
	for _, e := range emails {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" {
			continue
		}
		if _, err := s.DB.Exec(`INSERT INTO contact_emails (email, contact_id) VALUES (?,?)
			ON CONFLICT(email) DO UPDATE SET contact_id = excluded.contact_id`, e, c.ID); err != nil {
			return c, err
		}
	}
	return s.GetContact(c.ID, false)
}

// MergeContacts folds every source contact (emails and stats) into target.
func (s *Store) MergeContacts(targetID string, sourceIDs []string) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, src := range sourceIDs {
		if src == targetID {
			continue
		}
		if _, err := tx.Exec(`UPDATE contact_emails SET contact_id = ? WHERE contact_id = ?`, targetID, src); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE contacts SET
			message_count = message_count + (SELECT message_count FROM contacts WHERE id = ?),
			last_message_at = MAX(last_message_at, (SELECT last_message_at FROM contacts WHERE id = ?)),
			notes = CASE WHEN notes = '' THEN (SELECT notes FROM contacts WHERE id = ?) ELSE notes END
			WHERE id = ?`, src, src, src, targetID); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM contacts WHERE id = ?`, src); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) DeleteContact(id string) error {
	_, err := s.DB.Exec(`DELETE FROM contacts WHERE id = ?`, id)
	return err
}

// ContactDetail returns attachments and conversations involving any of the contact's addresses.
func (s *Store) ContactDetail(id string, withAvatar bool) (ContactDetail, error) {
	c, err := s.GetContact(id, withAvatar)
	if err != nil {
		return ContactDetail{}, err
	}
	d := ContactDetail{Contact: c, Attachments: []Attachment{}, Conversations: []Conversation{}}
	if len(c.EmailAddresses) == 0 {
		return d, nil
	}
	ph := placeholders(len(c.EmailAddresses))
	rows, err := s.DB.Query(`SELECT `+attCols+`, m.sent_at, m.conversation_id FROM attachments a JOIN messages m ON m.id = a.message_id
		WHERE a.inline = 0 AND m.direction = 'inbound' AND m.from_email IN (`+ph+`) ORDER BY m.sent_at DESC LIMIT 200`,
		strArgs(c.EmailAddresses)...)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var sent int64
		var conv string
		a, err := scanAtt(rows, &sent, &conv)
		if err != nil {
			rows.Close()
			return d, err
		}
		a.SentAt, a.ConversationID = sent, conv
		d.Attachments = append(d.Attachments, a)
	}
	rows.Close()
	conds := make([]string, len(c.EmailAddresses))
	args := []any{}
	for i, e := range c.EmailAddresses {
		conds[i] = `EXISTS(SELECT 1 FROM json_each(c.counterparts) WHERE value = ?)`
		args = append(args, e)
	}
	d.Conversations, err = s.queryConvs(fmt.Sprintf(`%s WHERE (%s) ORDER BY c.last_message_at DESC LIMIT 100`,
		convSelect, strings.Join(conds, " OR ")), args...)
	return d, err
}
