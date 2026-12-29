// Package room manages live lobbies and games: invite codes, seats, presence,
// WebSocket fan-out, idempotent commands, persistence and rematches.
package room

import (
	"strings"

	"github.com/kalebsmith/unsettled-settlers/internal/game"
)

// Room statuses.
const (
	StatusLobby    = "lobby"
	StatusPlaying  = "playing"
	StatusFinished = "finished"
)

// MaxPlayers is the base-game seat limit.
const MaxPlayers = 4

// MinPlayers is the minimum needed to start.
const MinPlayers = 3

// codeAlphabet avoids visually ambiguous characters (no I, L, O, 0, 1).
const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// Player is a seated member of a room as persisted in its snapshot.
type Player struct {
	ID      string           `json:"id"`
	Name    string           `json:"name"`
	Color   game.PlayerColor `json:"color"`
	LastSeq uint64           `json:"lastSeq"`
}

// Snapshot is the JSON document persisted as a game's state.
type Snapshot struct {
	Players []Player    `json:"players"`
	Game    *game.State `json:"game,omitempty"`
}

// NormalizeCode accepts "ab-cd", "ABCD", "ab cd" and returns "ABCD".
func NormalizeCode(input string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(input)) {
		if r >= 'A' && r <= 'Z' || r >= '2' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// codeLength is the number of random characters in an invite code. Four
// characters from the 32-character alphabet give ~1M combinations, which is
// plenty for private tables and much easier to read out loud.
const codeLength = 4

// ValidCode reports whether a normalized code has the right shape.
func ValidCode(code string) bool {
	if len(code) != codeLength {
		return false
	}
	for _, r := range code {
		if !strings.ContainsRune(codeAlphabet, r) {
			return false
		}
	}
	return true
}

// FormatCode renders a code for humans as XX-XX.
func FormatCode(code string) string {
	if len(code) != codeLength {
		return code
	}
	return code[:2] + "-" + code[2:]
}

// LobbyCommand is a non-game room mutation.
type LobbyCommand struct {
	Type   string            `json:"type"` // set_color, kick, start, rematch
	Color  *game.PlayerColor `json:"color,omitempty"`
	Target *string           `json:"target,omitempty"`
}

// ClientMessage is the envelope for anything a browser sends over the socket.
type ClientMessage struct {
	Type    string        `json:"type"` // command or lobby
	Seq     uint64        `json:"seq"`
	Command *game.Command `json:"command,omitempty"`
	Lobby   *LobbyCommand `json:"lobby,omitempty"`
}

// ServerMessage is the envelope for everything the server sends.
type ServerMessage struct {
	Type    string       `json:"type"` // room, error, rematch, removed, pong
	Room    *RoomView    `json:"room,omitempty"`
	Events  []game.Event `json:"events,omitempty"`
	Code    string       `json:"code,omitempty"`    // rematch code
	Message string       `json:"message,omitempty"` // error/removed explanation
}

// RoomPlayerView is a seat in the room, including presence.
type RoomPlayerView struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Color     game.PlayerColor `json:"color"`
	Connected bool             `json:"connected"`
	IsHost    bool             `json:"isHost"`
	IsYou     bool             `json:"isYou"`
}

// RoomView is one player's complete picture of a room. Game is nil in the lobby.
type RoomView struct {
	Code        string           `json:"code"`
	Status      string           `json:"status"`
	Version     int64            `json:"version"`
	HostID      string           `json:"hostId"`
	YourID      string           `json:"yourId"`
	YourLastSeq uint64           `json:"yourLastSeq"`
	Players     []RoomPlayerView `json:"players"`
	Game        *game.View       `json:"game,omitempty"`
}

// InvitePreview is public metadata used by the join screen.
type InvitePreview struct {
	Code        string `json:"code"`
	DisplayCode string `json:"displayCode"`
	Status      string `json:"status"`
	PlayerCount int    `json:"playerCount"`
	MaxPlayers  int    `json:"maxPlayers"`
	MinPlayers  int    `json:"minPlayers"`
	Joinable    bool   `json:"joinable"`
}
