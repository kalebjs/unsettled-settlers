package room

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/kalebsmith/unsettled-settlers/internal/game"
	"github.com/kalebsmith/unsettled-settlers/internal/store"
)

// TTLs controls how long rooms and finished games linger before cleanup.
type TTLs struct {
	Lobby    time.Duration
	Playing  time.Duration
	Finished time.Duration
}

// DefaultTTLs are generous for a casual tabletop game.
var DefaultTTLs = TTLs{
	Lobby:    24 * time.Hour,
	Playing:  30 * 24 * time.Hour,
	Finished: 7 * 24 * time.Hour,
}

// Hub owns all live rooms in this process. One server replica is assumed for
// live WebSocket fan-out; Postgres keeps snapshots durable across restarts.
type Hub struct {
	store store.Store
	log   *slog.Logger
	ttls  TTLs
	now   func() time.Time

	mu    sync.Mutex
	rooms map[string]*Room
}

// NewHub constructs a Hub. A nil logger is replaced with slog.Default.
func NewHub(st store.Store, log *slog.Logger) *Hub {
	if log == nil {
		log = slog.Default()
	}
	return &Hub{
		store: st, log: log, ttls: DefaultTTLs, now: time.Now,
		rooms: make(map[string]*Room),
	}
}

// Room is a single lobby or game with its live subscribers.
type Room struct {
	hub *Hub
	mu  sync.Mutex

	rec  store.GameRecord
	snap Snapshot

	clients map[*client]struct{}
	online  map[string]int
}

func newRoom(h *Hub, rec store.GameRecord, snap Snapshot) *Room {
	return &Room{
		hub: h, rec: rec, snap: snap,
		clients: make(map[*client]struct{}),
		online:  make(map[string]int),
	}
}

// CreateGame opens a new lobby and seats host as its first player.
func (h *Hub) CreateGame(ctx context.Context, hostID, hostName string) (*RoomView, error) {
	now := h.now()
	name := strings.TrimSpace(hostName)
	snap := Snapshot{Players: []Player{{ID: hostID, Name: name, Color: game.ColorCrimson}}}
	data, err := json.Marshal(snap)
	if err != nil {
		return nil, fmt.Errorf("marshal lobby snapshot: %w", err)
	}
	var lastErr error
	for range 8 {
		code, err := generateCode()
		if err != nil {
			return nil, fmt.Errorf("generate game code: %w", err)
		}
		rec := store.GameRecord{
			Code: code, HostID: hostID, Status: StatusLobby, Version: 1, Data: data,
			CreatedAt: now, UpdatedAt: now, ExpiresAt: now.Add(h.ttls.Lobby),
		}
		if err := h.store.CreateGame(ctx, rec); err != nil {
			lastErr = err
			continue
		}
		r := newRoom(h, rec, snap)
		h.mu.Lock()
		h.rooms[code] = r
		h.mu.Unlock()
		h.log.Info("game created", "code", code, "host", hostID)
		r.mu.Lock()
		view := r.roomViewLocked(hostID)
		r.mu.Unlock()
		return view, nil
	}
	if lastErr == nil {
		lastErr = errors.New("no unique code found")
	}
	return nil, fmt.Errorf("create game: %w", lastErr)
}

// getRoom loads a room from memory or the store.
func (h *Hub) getRoom(ctx context.Context, rawCode string) (*Room, error) {
	code := NormalizeCode(rawCode)
	if !ValidCode(code) {
		return nil, userErr(ErrNotFound, "That invite code doesn't match an open table.")
	}
	h.mu.Lock()
	r := h.rooms[code]
	h.mu.Unlock()
	if r != nil {
		return r, nil
	}
	rec, err := h.store.GameByCode(ctx, code)
	if errors.Is(err, store.ErrNotFound) {
		return nil, userErr(ErrNotFound, "That invite code doesn't match an open table.")
	}
	if err != nil {
		return nil, fmt.Errorf("load game: %w", err)
	}
	if !rec.ExpiresAt.After(h.now()) {
		return nil, userErr(ErrNotFound, "That table has expired.")
	}
	var snap Snapshot
	if err := json.Unmarshal(rec.Data, &snap); err != nil {
		return nil, fmt.Errorf("decode game snapshot: %w", err)
	}
	nr := newRoom(h, rec, snap)
	h.mu.Lock()
	if existing := h.rooms[code]; existing != nil {
		h.mu.Unlock()
		return existing, nil
	}
	h.rooms[code] = nr
	h.mu.Unlock()
	h.log.Info("game loaded from store", "code", code, "status", rec.Status)
	return nr, nil
}

// Preview returns public join-screen metadata without requiring a session.
func (h *Hub) Preview(ctx context.Context, rawCode string) (InvitePreview, error) {
	r, err := h.getRoom(ctx, rawCode)
	if err != nil {
		return InvitePreview{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.rec.ExpiresAt.After(h.now()) {
		return InvitePreview{}, userErr(ErrNotFound, "That table has expired.")
	}
	return InvitePreview{
		Code: r.rec.Code, DisplayCode: FormatCode(r.rec.Code), Status: r.rec.Status,
		PlayerCount: len(r.snap.Players), MaxPlayers: MaxPlayers, MinPlayers: MinPlayers,
		Joinable: r.rec.Status == StatusLobby && len(r.snap.Players) < MaxPlayers,
	}, nil
}

// Join seats a player in a lobby. Joining again with the same session is
// idempotent, which makes retries and page reloads painless.
func (h *Hub) Join(ctx context.Context, rawCode, playerID, playerName string) (*RoomView, error) {
	r, err := h.getRoom(ctx, rawCode)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	view, err := r.joinLocked(ctx, playerID, playerName)
	if err != nil {
		return nil, err
	}
	r.broadcastLocked(nil, nil)
	return view, nil
}

func (r *Room) joinLocked(ctx context.Context, playerID, playerName string) (*RoomView, error) {
	now := r.hub.now()
	for _, p := range r.snap.Players {
		if p.ID == playerID {
			return r.roomViewLocked(playerID), nil
		}
	}
	if !r.rec.ExpiresAt.After(now) {
		return nil, userErr(ErrNotFound, "That table has expired.")
	}
	if r.rec.Status != StatusLobby {
		return nil, userErr(ErrStarted, "That game has already started. Ask the host for a rematch.")
	}
	if len(r.snap.Players) >= MaxPlayers {
		return nil, userErr(ErrFull, "This table already has four players.")
	}
	name := strings.TrimSpace(playerName)
	if name == "" {
		return nil, userErr(ErrInvalid, "Enter a name to join.")
	}
	for _, p := range r.snap.Players {
		if strings.EqualFold(strings.TrimSpace(p.Name), name) {
			return nil, userErr(ErrNameTaken, "Someone at this table is already using that name.")
		}
	}
	used := map[game.PlayerColor]bool{}
	for _, p := range r.snap.Players {
		used[p.Color] = true
	}
	color := game.ColorCrimson
	found := false
	for _, c := range game.ColorOrder {
		if !used[c] {
			color, found = c, true
			break
		}
	}
	if !found {
		return nil, userErr(ErrFull, "This table already has four players.")
	}
	candidate := cloneSnapshot(r.snap)
	candidate.Players = append(candidate.Players, Player{ID: playerID, Name: name, Color: color})
	newRec := r.rec
	newRec.Version++
	newRec.UpdatedAt = now
	newRec.ExpiresAt = now.Add(r.hub.ttls.Lobby)
	if err := r.persistLocked(ctx, newRec, candidate, nil); err != nil {
		return nil, err
	}
	r.snap = candidate
	r.rec = newRec
	r.hub.log.Info("player joined", "code", r.rec.Code, "player", name, "seats", len(r.snap.Players))
	return r.roomViewLocked(playerID), nil
}

func cloneSnapshot(s Snapshot) Snapshot {
	out := s
	out.Players = append([]Player(nil), s.Players...)
	return out
}

// persistLocked marshals a candidate snapshot into newRec.Data and saves it.
// It does not mutate live room state; callers commit only after success.
func (r *Room) persistLocked(ctx context.Context, newRec store.GameRecord, candidate Snapshot, action *store.GameAction) error {
	data, err := json.Marshal(candidate)
	if err != nil {
		return fmt.Errorf("marshal game snapshot: %w", err)
	}
	newRec.Data = data
	if err := r.hub.store.SaveGame(ctx, newRec, action); err != nil {
		return fmt.Errorf("save game: %w", err)
	}
	return nil
}

func (r *Room) roomViewLocked(viewerID string) *RoomView {
	view := &RoomView{
		Code: r.rec.Code, Status: r.rec.Status, Version: r.rec.Version,
		HostID: r.rec.HostID, YourID: viewerID,
		Players: make([]RoomPlayerView, 0, len(r.snap.Players)),
	}
	online := make(map[string]bool, len(r.snap.Players))
	for _, p := range r.snap.Players {
		connected := r.online[p.ID] > 0
		online[p.ID] = connected
		if p.ID == viewerID {
			view.YourLastSeq = p.LastSeq
		}
		view.Players = append(view.Players, RoomPlayerView{
			ID: p.ID, Name: p.Name, Color: p.Color, Connected: connected,
			IsHost: p.ID == r.rec.HostID, IsYou: p.ID == viewerID,
		})
	}
	if r.snap.Game != nil {
		view.Game = r.snap.Game.View(game.ViewOptions{
			ViewerID: viewerID, HostID: r.rec.HostID, Online: online, Version: r.rec.Version,
		})
	}
	return view
}

func (r *Room) playerIndexLocked(playerID string) int {
	for i, p := range r.snap.Players {
		if p.ID == playerID {
			return i
		}
	}
	return -1
}

func (r *Room) stateBytesLocked(viewerID string, events []game.Event) []byte {
	msg := ServerMessage{Type: "room", Room: r.roomViewLocked(viewerID), Events: events}
	data, err := json.Marshal(msg)
	if err != nil {
		r.hub.log.Error("marshal room view", "error", err, "code", r.rec.Code)
		return nil
	}
	return data
}

// sendErrorLocked reports a rejected request and includes the current view so
// the client can resynchronize its sequence counter immediately.
func (r *Room) sendErrorLocked(c *client, message string) {
	data, err := json.Marshal(ServerMessage{Type: "error", Message: message, Room: r.roomViewLocked(c.playerID)})
	if err != nil {
		return
	}
	c.enqueue(data)
}

func (r *Room) broadcastLocked(events []game.Event, except *client) {
	member := make(map[string]bool, len(r.snap.Players))
	for _, p := range r.snap.Players {
		member[p.ID] = true
	}
	for c := range r.clients {
		if c == except {
			continue
		}
		if !member[c.playerID] {
			// Removed by the host: let the writer flush this notice and close.
			if data, err := json.Marshal(ServerMessage{Type: "removed", Message: "You were removed from this table."}); err == nil {
				c.enqueue(data)
				c.kill()
			}
			continue
		}
		if data := r.stateBytesLocked(c.playerID, events); data != nil {
			c.enqueue(data)
		}
	}
}

// handleClientMessage processes one client envelope. seq is a per-player
// monotonic client sequence: duplicates get a fresh snapshot, stale sequences
// resync, and rule violations still advance the in-memory counter so retries
// cannot accidentally apply later.
func (r *Room) handleClientMessage(ctx context.Context, playerID string, c *client, msg ClientMessage) {
	r.mu.Lock()
	defer r.mu.Unlock()
	idx := r.playerIndexLocked(playerID)
	if idx < 0 {
		if data, err := json.Marshal(ServerMessage{Type: "removed", Message: "You are no longer seated at this table."}); err == nil {
			c.enqueue(data)
		}
		c.kill()
		return
	}
	p := &r.snap.Players[idx]
	if msg.Seq == 0 {
		r.sendErrorLocked(c, "The request is missing a sequence number.")
		return
	}
	if msg.Seq <= p.LastSeq {
		if msg.Seq < p.LastSeq {
			r.sendErrorLocked(c, "Your view was out of date and has been refreshed.")
			return
		}
		// Exact duplicate: acknowledge with the current state, no side effects.
		if data := r.stateBytesLocked(playerID, nil); data != nil {
			c.enqueue(data)
		}
		return
	}
	p.LastSeq = msg.Seq

	switch msg.Type {
	case "command":
		if msg.Command == nil {
			r.sendErrorLocked(c, "The command is empty.")
			return
		}
		r.applyGameCommandLocked(ctx, p, c, msg.Seq, msg.Command)
	case "lobby":
		if msg.Lobby == nil {
			r.sendErrorLocked(c, "The lobby request is empty.")
			return
		}
		r.applyLobbyCommandLocked(ctx, p, c, msg.Lobby)
	default:
		r.sendErrorLocked(c, "Unknown message type.")
	}
}

func (r *Room) applyGameCommandLocked(ctx context.Context, p *Player, c *client, seq uint64, cmd *game.Command) {
	if r.snap.Game == nil {
		r.sendErrorLocked(c, "The game has not started yet.")
		return
	}
	if r.rec.Status != StatusPlaying {
		r.sendErrorLocked(c, "The game is already over.")
		return
	}
	next, events, err := r.snap.Game.Apply(p.ID, *cmd)
	if err != nil {
		r.sendErrorLocked(c, err.Error())
		return
	}
	now := r.hub.now()
	candidate := r.snap
	candidate.Game = next
	newRec := r.rec
	newRec.Version++
	newRec.UpdatedAt = now
	newRec.ExpiresAt = now.Add(r.hub.ttls.Playing)
	if next.Phase == game.PhaseGameOver {
		newRec.Status = StatusFinished
		newRec.ExpiresAt = now.Add(r.hub.ttls.Finished)
	}
	cmdBytes, err := json.Marshal(cmd)
	if err != nil {
		r.sendErrorLocked(c, "The command could not be encoded.")
		return
	}
	action := &store.GameAction{
		GameCode: newRec.Code, Version: newRec.Version, PlayerID: p.ID,
		ClientSeq: seq, Command: cmdBytes, CreatedAt: now,
	}
	if err := r.persistLocked(ctx, newRec, candidate, action); err != nil {
		r.hub.log.Error("persist command", "error", err, "code", r.rec.Code, "command", cmd.Type)
		r.sendErrorLocked(c, "We couldn't save that move. Please try again.")
		return
	}
	r.snap = candidate
	r.rec = newRec
	r.hub.log.Debug("command applied", "code", r.rec.Code, "player", p.Name, "command", cmd.Type, "version", r.rec.Version)
	if next.Phase == game.PhaseGameOver {
		r.hub.log.Info("game finished", "code", r.rec.Code, "winner", next.Players[next.Winner].Name)
	}
	r.broadcastLocked(events, nil)
}

func (r *Room) applyLobbyCommandLocked(ctx context.Context, p *Player, c *client, cmd *LobbyCommand) {
	now := r.hub.now()
	requireLobby := func() bool {
		if r.rec.Status != StatusLobby {
			r.sendErrorLocked(c, "That can only be changed in the lobby.")
			return false
		}
		return true
	}
	requireHost := func() bool {
		if p.ID != r.rec.HostID {
			r.sendErrorLocked(c, "Only the host can do that.")
			return false
		}
		return true
	}
	commitLobby := func(candidate Snapshot, newRec store.GameRecord) bool {
		if err := r.persistLocked(ctx, newRec, candidate, nil); err != nil {
			r.hub.log.Error("persist lobby change", "error", err, "code", r.rec.Code, "command", cmd.Type)
			r.sendErrorLocked(c, "We couldn't save that change. Please try again.")
			return false
		}
		r.snap = candidate
		r.rec = newRec
		r.broadcastLocked(nil, nil)
		return true
	}

	switch cmd.Type {
	case "set_color":
		if !requireLobby() {
			return
		}
		if cmd.Color == nil || !game.ValidColor(*cmd.Color) {
			r.sendErrorLocked(c, "Choose one of the four seat colors.")
			return
		}
		if r.snap.Players[r.playerIndexLocked(p.ID)].Color == *cmd.Color {
			if data := r.stateBytesLocked(p.ID, nil); data != nil {
				c.enqueue(data)
			}
			return
		}
		for _, other := range r.snap.Players {
			if other.ID != p.ID && other.Color == *cmd.Color {
				r.sendErrorLocked(c, "That color is already taken.")
				return
			}
		}
		candidate := cloneSnapshot(r.snap)
		candidate.Players[r.playerIndexLocked(p.ID)].Color = *cmd.Color
		newRec := r.rec
		newRec.Version++
		newRec.UpdatedAt = now
		newRec.ExpiresAt = now.Add(r.hub.ttls.Lobby)
		commitLobby(candidate, newRec)

	case "kick":
		if !requireLobby() || !requireHost() {
			return
		}
		if cmd.Target == nil {
			r.sendErrorLocked(c, "Choose a player to remove.")
			return
		}
		if *cmd.Target == p.ID {
			r.sendErrorLocked(c, "You can't remove yourself.")
			return
		}
		idx := r.playerIndexLocked(*cmd.Target)
		if idx < 0 {
			r.sendErrorLocked(c, "That player is no longer at the table.")
			return
		}
		candidate := cloneSnapshot(r.snap)
		candidate.Players = append(candidate.Players[:idx], candidate.Players[idx+1:]...)
		newRec := r.rec
		newRec.Version++
		newRec.UpdatedAt = now
		newRec.ExpiresAt = now.Add(r.hub.ttls.Lobby)
		commitLobby(candidate, newRec)

	case "start":
		if !requireLobby() || !requireHost() {
			return
		}
		if len(r.snap.Players) < MinPlayers {
			r.sendErrorLocked(c, "You need at least three players to start. Share the invite code!")
			return
		}
		seed, err := randomSeed()
		if err != nil {
			r.hub.log.Error("generate seed", "error", err)
			r.sendErrorLocked(c, "The dice couldn't be prepared. Please try again.")
			return
		}
		specs := make([]game.PlayerSpec, 0, len(r.snap.Players))
		for _, pl := range r.snap.Players {
			specs = append(specs, game.PlayerSpec{ID: pl.ID, Name: pl.Name, Color: pl.Color})
		}
		state, err := game.New(specs, seed)
		if err != nil {
			r.hub.log.Error("start game", "error", err, "code", r.rec.Code)
			r.sendErrorLocked(c, "The game couldn't be started.")
			return
		}
		candidate := cloneSnapshot(r.snap)
		candidate.Game = state
		newRec := r.rec
		newRec.Status = StatusPlaying
		newRec.Version++
		newRec.UpdatedAt = now
		newRec.ExpiresAt = now.Add(r.hub.ttls.Playing)
		if err := r.persistLocked(ctx, newRec, candidate, nil); err != nil {
			r.hub.log.Error("persist start", "error", err, "code", r.rec.Code)
			r.sendErrorLocked(c, "The game couldn't be started. Please try again.")
			return
		}
		r.snap = candidate
		r.rec = newRec
		r.hub.log.Info("game started", "code", r.rec.Code, "players", len(r.snap.Players))
		r.broadcastLocked(nil, nil)

	case "rematch":
		if !requireHost() {
			return
		}
		if r.rec.Status != StatusFinished {
			r.sendErrorLocked(c, "A rematch is available once the game has ended.")
			return
		}
		newSnap := Snapshot{Players: make([]Player, len(r.snap.Players))}
		for i, pl := range r.snap.Players {
			newSnap.Players[i] = Player{ID: pl.ID, Name: pl.Name, Color: pl.Color}
		}
		var createdCode string
		var newRec store.GameRecord
		var lastErr error
		for range 8 {
			code, err := generateCode()
			if err != nil {
				lastErr = err
				continue
			}
			rec := store.GameRecord{
				Code: code, HostID: r.rec.HostID, Status: StatusLobby, Version: 1,
				CreatedAt: now, UpdatedAt: now, ExpiresAt: now.Add(r.hub.ttls.Lobby),
			}
			data, err := json.Marshal(newSnap)
			if err != nil {
				lastErr = err
				continue
			}
			rec.Data = data
			if err := r.hub.store.CreateGame(ctx, rec); err != nil {
				lastErr = err
				continue
			}
			createdCode, newRec = code, rec
			break
		}
		if createdCode == "" {
			r.hub.log.Error("create rematch", "error", lastErr, "code", r.rec.Code)
			r.sendErrorLocked(c, "The rematch couldn't be created. Please try again.")
			return
		}
		newRoom := newRoom(r.hub, newRec, newSnap)
		r.hub.mu.Lock()
		r.hub.rooms[createdCode] = newRoom
		r.hub.mu.Unlock()
		r.hub.log.Info("rematch created", "old", r.rec.Code, "new", createdCode)
		notice, _ := json.Marshal(ServerMessage{Type: "rematch", Code: createdCode, Message: "The host started a rematch."})
		for cl := range r.clients {
			cl.enqueue(notice)
		}

	default:
		r.sendErrorLocked(c, "Unknown lobby request.")
	}
}

// CleanupExpired deletes expired sessions and games from the store.
func (h *Hub) CleanupExpired(ctx context.Context) error {
	return h.store.DeleteExpired(ctx, h.now())
}

func generateCode() (string, error) {
	var raw [codeLength]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	out := make([]byte, codeLength)
	for i := range out {
		// len(codeAlphabet) is 32, so masking a random byte is uniform.
		out[i] = codeAlphabet[int(raw[i])&31]
	}
	return string(out), nil
}

func randomSeed() (uint64, error) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(raw[:]), nil
}
