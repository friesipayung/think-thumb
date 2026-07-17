// Package session manages AI agent conversation sessions.
package session

import "time"

// Session represents a conversation session.
type Session struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Model     string    `json:"model"`
	Messages  []Message `json:"messages"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Message is a single message in a session.
type Message struct {
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// Manager handles session persistence.
type Manager struct {
	dbPath string
}

// NewManager creates a session manager.
func NewManager(dbPath string) *Manager {
	return &Manager{dbPath: dbPath}
}

// Create starts a new session.
func (m *Manager) Create(title string, model string) (*Session, error) {
	// TODO: implement
	return nil, nil
}

// Load retrieves a session by ID.
func (m *Manager) Load(id string) (*Session, error) {
	// TODO: implement
	return nil, nil
}

// Save persists a session.
func (m *Manager) Save(s *Session) error {
	// TODO: implement
	return nil
}

// List returns all sessions.
func (m *Manager) List() ([]Session, error) {
	// TODO: implement
	return nil, nil
}
