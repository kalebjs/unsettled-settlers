package room

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/kalebsmith/unsettled-settlers/internal/game"
	"github.com/kalebsmith/unsettled-settlers/internal/store"
)

func drainMessages(t *testing.T, c *client) []ServerMessage {
	t.Helper()
	var out []ServerMessage
	for {
		select {
		case data := <-c.send:
			var msg ServerMessage
			if err := json.Unmarshal(data, &msg); err != nil {
				t.Fatalf("decode server message: %v", err)
			}
			out = append(out, msg)
		default:
			return out
		}
	}
}

func lastRoom(t *testing.T, msgs []ServerMessage) *RoomView {
	t.Helper()
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Room != nil {
			return msgs[i].Room
		}
	}
	return nil
}

func TestRematchCopiesSeatsIntoNewLobby(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	st := store.NewMemory()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewHub(st, logger)
	hub.now = func() time.Time { return time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC) }

	hostView, err := hub.CreateGame(ctx, "host", "Alice")
	if err != nil {
		t.Fatalf("create game: %v", err)
	}
	code := hostView.Code
	if _, err := hub.Join(ctx, code, "p2", "Bob"); err != nil {
		t.Fatalf("join Bob: %v", err)
	}
	if _, err := hub.Join(ctx, code, "p3", "Cara"); err != nil {
		t.Fatalf("join Cara: %v", err)
	}
	r, err := hub.getRoom(ctx, code)
	if err != nil {
		t.Fatalf("get room: %v", err)
	}

	// Fake clients collect outbound envelopes without a socket.
	hostClient := &client{playerID: "host", send: make(chan []byte, 32), done: make(chan struct{})}
	bobClient := &client{playerID: "p2", send: make(chan []byte, 32), done: make(chan struct{})}
	hub.mu.Lock()
	r.clients[hostClient] = struct{}{}
	r.clients[bobClient] = struct{}{}
	hub.mu.Unlock()

	sendLobby := func(player string, cl *client, seq uint64, cmd LobbyCommand) []ServerMessage {
		t.Helper()
		r.mu.Lock()
		defer r.mu.Unlock()
		idx := r.playerIndexLocked(player)
		if idx < 0 {
			t.Fatalf("player %s not seated", player)
		}
		p := &r.snap.Players[idx]
		p.LastSeq = seq
		r.applyLobbyCommandLocked(ctx, p, cl, &cmd)
		return drainMessages(t, cl)
	}

	// Non-host cannot start.
	msgs := sendLobby("p2", bobClient, 1, LobbyCommand{Type: "start"})
	if len(msgs) != 1 || msgs[0].Type != "error" || !strings.Contains(msgs[0].Message, "Only the host") {
		t.Fatalf("non-host start response = %+v", msgs)
	}

	// Host starts the game.
	msgs = sendLobby("host", hostClient, 1, LobbyCommand{Type: "start"})
	playing := lastRoom(t, msgs)
	if playing == nil || playing.Status != StatusPlaying || playing.Game == nil || playing.Game.Phase != game.PhaseSetupSettlement {
		t.Fatalf("start response = %+v", msgs)
	}
	// Rematch before the game ends is refused.
	msgs = sendLobby("host", hostClient, 2, LobbyCommand{Type: "rematch"})
	if len(msgs) != 1 || msgs[0].Type != "error" || !strings.Contains(msgs[0].Message, "once the game has ended") {
		t.Fatalf("early rematch response = %+v", msgs)
	}
	drainMessages(t, bobClient)

	// Simulate the game ending (rules tests cover how it ends).
	r.mu.Lock()
	r.rec.Status = StatusFinished
	r.snap.Game.Phase = game.PhaseGameOver
	r.snap.Game.Winner = 0
	r.mu.Unlock()

	msgs = sendLobby("p2", bobClient, 2, LobbyCommand{Type: "rematch"})
	if len(msgs) != 1 || msgs[0].Type != "error" || !strings.Contains(msgs[0].Message, "Only the host") {
		t.Fatalf("non-host rematch response = %+v", msgs)
	}

	msgs = sendLobby("host", hostClient, 3, LobbyCommand{Type: "rematch"})
	var rematch *ServerMessage
	for i := range msgs {
		if msgs[i].Type == "rematch" {
			rematch = &msgs[i]
		}
	}
	if rematch == nil || rematch.Code == "" || rematch.Code == code || !ValidCode(rematch.Code) {
		t.Fatalf("rematch response = %+v (want rematch with fresh code)", msgs)
	}
	// Both connected clients (host and Bob) received the rematch notice.
	if got := drainMessages(t, bobClient); len(got) != 1 || got[0].Type != "rematch" || got[0].Code != rematch.Code {
		t.Fatalf("Bob rematch notice = %+v", got)
	}

	// The new game is a lobby with the same three seats and colors, hosted by Alice.
	preview, err := hub.Preview(ctx, rematch.Code)
	if err != nil {
		t.Fatalf("preview rematch: %v", err)
	}
	if preview.Status != StatusLobby || preview.PlayerCount != 3 || !preview.Joinable {
		t.Fatalf("rematch preview = %+v", preview)
	}
	newRoom, err := hub.getRoom(ctx, rematch.Code)
	if err != nil {
		t.Fatalf("get rematch room: %v", err)
	}
	newRoom.mu.Lock()
	if newRoom.rec.HostID != "host" || newRoom.snap.Game != nil || len(newRoom.snap.Players) != 3 {
		t.Fatalf("new room record wrong: host=%s game=%v players=%+v", newRoom.rec.HostID, newRoom.snap.Game, newRoom.snap.Players)
	}
	for i, p := range newRoom.snap.Players {
		old := r.snap.Players[i]
		if p.ID != old.ID || p.Name != old.Name || p.Color != old.Color || p.LastSeq != 0 {
			t.Fatalf("seat %d not copied cleanly: new=%+v old=%+v", i, p, old)
		}
	}
	newRoom.mu.Unlock()

	// A brand-new hub (simulating a server restart) can still load and view the rematch lobby from the store.
	hub2 := NewHub(st, logger)
	persisted, err := hub2.Preview(ctx, rematch.Code)
	if err != nil {
		t.Fatalf("preview rematch after restart: %v", err)
	}
	if persisted.Status != StatusLobby || persisted.PlayerCount != 3 {
		t.Fatalf("persisted rematch preview = %+v", persisted)
	}
	// Original room players can reconnect to the new lobby without re-joining.
	if err := hub2.CanConnect(ctx, rematch.Code, "p2"); err != nil {
		t.Fatalf("Bob cannot connect to rematch lobby: %v", err)
	}
	if err := hub2.CanConnect(ctx, rematch.Code, "stranger"); err == nil {
		t.Fatal("stranger allowed into rematch lobby")
	}
}
