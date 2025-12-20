package state

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type ConnectionRequest struct {
	ID          int64
	ProfileURL  string
	ProfileName string
	Note        string
	SentAt      time.Time
	Status      string // "pending", "sent", "accepted", "rejected"
}

type Message struct {
	ID          int64
	ProfileURL  string
	ProfileName string
	Content     string
	SentAt      time.Time
	Status      string // "sent", "failed"
}

func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	store := &Store{db: db}
	if err := store.init(); err != nil {
		return nil, err
	}

	return store, nil
}

func (s *Store) init() error {
	// Connection requests table
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS connection_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile_url TEXT NOT NULL UNIQUE,
			profile_name TEXT,
			note TEXT,
			sent_at DATETIME NOT NULL,
			status TEXT NOT NULL DEFAULT 'sent'
		)
	`)
	if err != nil {
		return err
	}

	// Messages table
	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile_url TEXT NOT NULL,
			profile_name TEXT,
			content TEXT NOT NULL,
			sent_at DATETIME NOT NULL,
			status TEXT NOT NULL DEFAULT 'sent'
		)
	`)
	if err != nil {
		return err
	}

	// Create indexes
	_, err = s.db.Exec(`CREATE INDEX IF NOT EXISTS idx_connection_profile ON connection_requests(profile_url)`)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`CREATE INDEX IF NOT EXISTS idx_message_profile ON messages(profile_url)`)
	return err
}

func (s *Store) AddConnectionRequest(profileURL, profileName, note string) error {
	_, err := s.db.Exec(
		`INSERT INTO connection_requests (profile_url, profile_name, note, sent_at, status) 
		 VALUES (?, ?, ?, ?, 'sent')`,
		profileURL, profileName, note, time.Now(),
	)
	return err
}

func (s *Store) HasConnectionRequest(profileURL string) (bool, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM connection_requests WHERE profile_url = ?`,
		profileURL,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) GetConnectionRequestsCount(day time.Time) (int, error) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	end := start.Add(24 * time.Hour)

	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM connection_requests WHERE sent_at >= ? AND sent_at < ?`,
		start, end,
	).Scan(&count)
	return count, err
}

func (s *Store) UpdateConnectionStatus(profileURL, status string) error {
	_, err := s.db.Exec(
		`UPDATE connection_requests SET status = ? WHERE profile_url = ?`,
		status, profileURL,
	)
	return err
}

func (s *Store) GetAcceptedConnections() ([]ConnectionRequest, error) {
	rows, err := s.db.Query(
		`SELECT id, profile_url, profile_name, note, sent_at, status 
		 FROM connection_requests WHERE status = 'accepted'`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []ConnectionRequest
	for rows.Next() {
		var req ConnectionRequest
		err := rows.Scan(&req.ID, &req.ProfileURL, &req.ProfileName, &req.Note, &req.SentAt, &req.Status)
		if err != nil {
			return nil, err
		}
		requests = append(requests, req)
	}
	return requests, rows.Err()
}

func (s *Store) AddMessage(profileURL, profileName, content string) error {
	_, err := s.db.Exec(
		`INSERT INTO messages (profile_url, profile_name, content, sent_at, status) 
		 VALUES (?, ?, ?, ?, 'sent')`,
		profileURL, profileName, content, time.Now(),
	)
	return err
}

func (s *Store) HasMessage(profileURL string) (bool, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM messages WHERE profile_url = ?`,
		profileURL,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
