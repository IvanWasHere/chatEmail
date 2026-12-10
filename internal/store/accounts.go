package store

import "database/sql"

const accountCols = `id, provider, auth_type, email, display_name, username, imap_host, imap_port,
	smtp_host, smtp_port, color, signature, notify, last_synced_at, created_at`

func scanAccount(r interface{ Scan(...any) error }) (Account, error) {
	var a Account
	var notify int
	err := r.Scan(&a.ID, &a.Provider, &a.AuthType, &a.EmailAddress, &a.DisplayName, &a.Username,
		&a.IMAPServer, &a.IMAPPort, &a.SMTPServer, &a.SMTPPort, &a.Color, &a.Signature, &notify,
		&a.LastSyncedAt, &a.CreatedAt)
	a.Notify = notify == 1
	return a, err
}

func (s *Store) ListAccounts() ([]Account, error) {
	rows, err := s.DB.Query(`SELECT ` + accountCols + ` FROM accounts ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Account{}
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) GetAccount(id string) (Account, error) {
	return scanAccount(s.DB.QueryRow(`SELECT `+accountCols+` FROM accounts WHERE id = ?`, id))
}

func (s *Store) InsertAccount(a *Account) error {
	if a.ID == "" {
		a.ID = NewID()
	}
	if a.CreatedAt == 0 {
		a.CreatedAt = Now()
	}
	_, err := s.DB.Exec(`INSERT INTO accounts (`+accountCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.ID, a.Provider, a.AuthType, a.EmailAddress, a.DisplayName, a.Username, a.IMAPServer, a.IMAPPort,
		a.SMTPServer, a.SMTPPort, a.Color, a.Signature, b2i(a.Notify), a.LastSyncedAt, a.CreatedAt)
	return err
}

func (s *Store) UpdateAccount(a Account) error {
	_, err := s.DB.Exec(`UPDATE accounts SET display_name=?, color=?, signature=?, notify=?,
		imap_host=?, imap_port=?, smtp_host=?, smtp_port=?, username=? WHERE id=?`,
		a.DisplayName, a.Color, a.Signature, b2i(a.Notify), a.IMAPServer, a.IMAPPort,
		a.SMTPServer, a.SMTPPort, a.Username, a.ID)
	return err
}

func (s *Store) TouchAccountSynced(id string) error {
	_, err := s.DB.Exec(`UPDATE accounts SET last_synced_at=? WHERE id=?`, Now(), id)
	return err
}

func (s *Store) DeleteAccount(id string) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`DELETE FROM messages_fts WHERE msg_id IN (SELECT id FROM messages WHERE account_id = ?)`,
		`DELETE FROM drafts WHERE account_id = ?`,
		`DELETE FROM labels WHERE account_id = ?`,
		`DELETE FROM accounts WHERE id = ?`,
	}
	for _, q := range stmts {
		if _, err := tx.Exec(q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) GetSyncState(accountID, folder string) (SyncState, error) {
	st := SyncState{AccountID: accountID, Folder: folder}
	err := s.DB.QueryRow(`SELECT uidvalidity, last_uid FROM sync_state WHERE account_id=? AND folder=?`,
		accountID, folder).Scan(&st.UIDValidity, &st.LastUID)
	if err == sql.ErrNoRows {
		return st, nil
	}
	return st, err
}

func (s *Store) SaveSyncState(st SyncState) error {
	_, err := s.DB.Exec(`INSERT INTO sync_state (account_id, folder, uidvalidity, last_uid) VALUES (?,?,?,?)
		ON CONFLICT(account_id, folder) DO UPDATE SET uidvalidity=excluded.uidvalidity, last_uid=excluded.last_uid`,
		st.AccountID, st.Folder, st.UIDValidity, st.LastUID)
	return err
}

func (s *Store) GetSetting(key, def string) string {
	var v string
	if err := s.DB.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v); err != nil {
		return def
	}
	return v
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.DB.Exec(`INSERT INTO settings (key, value) VALUES (?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}
