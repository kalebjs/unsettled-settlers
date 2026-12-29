// Package store persists guest sessions, game snapshots and accepted commands.
// Two implementations exist: Postgres for real deployments and an in-memory
// store for zero-configuration LAN runs and fast tests.
package store

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrNotFound is returned when a session or game does not exist (or expired).
var ErrNotFound = errors.New("not found")

// Session is a guest identity backed by an opaque cookie token.
type Session struct {
	ID          string
	TokenHash   []byte
	DisplayName string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ExpiresAt   time.Time
}

// GameRecord is one persisted room: metadata plus the JSON-encoded snapshot.
type GameRecord struct {
	Code      string
	HostID    string
	Status    string
	Version   int64
	Data      []byte
	CreatedAt time.Time
	UpdatedAt time.Time
	ExpiresAt time.Time
}

// GameAction is an accepted command kept for audit and replay.
type GameAction struct {
	GameCode  string
	Version   int64
	PlayerID  string
	ClientSeq uint64
	Command   []byte
	CreatedAt time.Time
}

// Store is the persistence contract used by the room hub.
type Store interface {
	CreateSession(ctx context.Context, s Session) error
	SessionByTokenHash(ctx context.Context, hash []byte, now time.Time) (Session, error)
	UpdateSessionName(ctx context.Context, id, name string, now, expiresAt time.Time) error

	CreateGame(ctx context.Context, rec GameRecord) error
	GameByCode(ctx context.Context, code string) (GameRecord, error)
	// SaveGame updates an existing game and, when action is non-nil, records
	// that command in the same transaction.
	SaveGame(ctx context.Context, rec GameRecord, action *GameAction) error

	DeleteExpired(ctx context.Context, now time.Time) error
}

// Memory is a concurrency-safe in-memory Store. Data is lost on restart.
type Memory struct {
	mu       sync.RWMutex
	sessions map[string]Session
	byHash   map[string]string
	games    map[string]GameRecord
	actions  []GameAction
}

// NewMemory returns an empty in-memory store.
func NewMemory() *Memory {
	return &Memory{
		sessions: make(map[string]Session),
		byHash:   make(map[string]string),
		games:    make(map[string]GameRecord),
	}
}

// CreateSession implements Store.
func (m *Memory) CreateSession(_ context.Context, s Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.sessions[s.ID]; exists {
		return errors.New("session id already exists")
	}
	if _, exists := m.byHash[string(s.TokenHash)]; exists {
		return errors.New("session token already exists")
	}
	m.sessions[s.ID] = s
	m.byHash[string(s.TokenHash)] = s.ID
	return nil
}

// SessionByTokenHash implements Store.
func (m *Memory) SessionByTokenHash(_ context.Context, hash []byte, now time.Time) (Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.byHash[string(hash)]
	if !ok {
		return Session{}, ErrNotFound
	}
	s := m.sessions[id]
	if !s.ExpiresAt.After(now) {
		return Session{}, ErrNotFound
	}
	return s, nil
}

// UpdateSessionName implements Store.
func (m *Memory) UpdateSessionName(_ context.Context, id, name string, now, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok || !s.ExpiresAt.After(now) {
		return ErrNotFound
	}
	s.DisplayName = name
	s.UpdatedAt = now
	s.ExpiresAt = expiresAt
	m.sessions[id] = s
	return nil
}

// CreateGame implements Store.
func (m *Memory) CreateGame(_ context.Context, rec GameRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.games[rec.Code]; exists {
		return errors.New("game code already exists")
	}
	rec.Data = append([]byte(nil), rec.Data...)
	m.games[rec.Code] = rec
	return nil
}

// GameByCode implements Store.
func (m *Memory) GameByCode(_ context.Context, code string) (GameRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.games[code]
	if !ok {
		return GameRecord{}, ErrNotFound
	}
	rec.Data = append([]byte(nil), rec.Data...)
	return rec, nil
}

// SaveGame implements Store.
func (m *Memory) SaveGame(_ context.Context, rec GameRecord, action *GameAction) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.games[rec.Code]; !ok {
		return ErrNotFound
	}
	rec.Data = append([]byte(nil), rec.Data...)
	m.games[rec.Code] = rec
	if action != nil {
		a := *action
		a.Command = append([]byte(nil), action.Command...)
		m.actions = append(m.actions, a)
	}
	return nil
}

// DeleteExpired implements Store.
func (m *Memory) DeleteExpired(_ context.Context, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, s := range m.sessions {
		if !s.ExpiresAt.After(now) {
			delete(m.sessions, id)
			delete(m.byHash, string(s.TokenHash))
		}
	}
	for code, rec := range m.games {
		if !rec.ExpiresAt.After(now) {
			delete(m.games, code)
		}
	}
	return nil
}
