package store

func (s *Store) ListLabels() ([]Label, error) {
	rows, err := s.DB.Query(`SELECT l.id, l.account_id, l.name, l.color, l.parent_id, l.is_system,
		(SELECT COUNT(*) FROM conversation_labels cl JOIN messages m ON m.conversation_id = cl.conversation_id
			JOIN conversations c ON c.id = cl.conversation_id
			WHERE cl.label_id = l.id AND m.is_read = 0 AND m.direction = 'inbound' AND c.trashed = 0 AND c.spam = 0)
		FROM labels l ORDER BY l.account_id, l.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Label{}
	for rows.Next() {
		var l Label
		var sys int
		if err := rows.Scan(&l.ID, &l.AccountID, &l.Name, &l.Color, &l.ParentID, &sys, &l.UnreadCount); err != nil {
			return nil, err
		}
		l.IsSystem = sys == 1
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) CreateLabel(l *Label) error {
	if l.ID == "" {
		l.ID = NewID()
	}
	_, err := s.DB.Exec(`INSERT INTO labels (id, account_id, name, color, parent_id, is_system) VALUES (?,?,?,?,?,0)`,
		l.ID, l.AccountID, l.Name, l.Color, l.ParentID)
	return err
}

func (s *Store) UpdateLabel(l Label) error {
	_, err := s.DB.Exec(`UPDATE labels SET name = ?, color = ?, parent_id = ? WHERE id = ? AND is_system = 0`,
		l.Name, l.Color, l.ParentID, l.ID)
	return err
}

func (s *Store) DeleteLabel(id string) error {
	if _, err := s.DB.Exec(`UPDATE labels SET parent_id = '' WHERE parent_id = ?`, id); err != nil {
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM labels WHERE id = ? AND is_system = 0`, id)
	return err
}

func (s *Store) ApplyLabel(convIDs []string, labelID string) error {
	for _, c := range convIDs {
		if _, err := s.DB.Exec(`INSERT OR IGNORE INTO conversation_labels (conversation_id, label_id) VALUES (?,?)`, c, labelID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) RemoveLabel(convIDs []string, labelID string) error {
	if len(convIDs) == 0 {
		return nil
	}
	args := append([]any{labelID}, strArgs(convIDs)...)
	_, err := s.DB.Exec(`DELETE FROM conversation_labels WHERE label_id = ? AND conversation_id IN (`+placeholders(len(convIDs))+`)`, args...)
	return err
}

func (s *Store) GetLabel(id string) (Label, error) {
	var l Label
	var sys int
	err := s.DB.QueryRow(`SELECT id, account_id, name, color, parent_id, is_system FROM labels WHERE id = ?`, id).
		Scan(&l.ID, &l.AccountID, &l.Name, &l.Color, &l.ParentID, &sys)
	l.IsSystem = sys == 1
	return l, err
}
