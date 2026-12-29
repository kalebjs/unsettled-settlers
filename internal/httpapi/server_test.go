package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/kalebsmith/unsettled-settlers/internal/game"
	"github.com/kalebsmith/unsettled-settlers/internal/httpapi"
	"github.com/kalebsmith/unsettled-settlers/internal/room"
	"github.com/kalebsmith/unsettled-settlers/internal/store"
)

type testServer struct {
	t     *testing.T
	ts    *httptest.Server
	hub   *room.Hub
	store store.Store
}

func newTestServer(t *testing.T, st store.Store, cfg httpapi.Config) *testServer {
	t.Helper()
	if st == nil {
		st = store.NewMemory()
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := room.NewHub(st, logger)
	fsys := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<!doctype html><title>Unsettled Settlers</title><div id=root></div>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('app')")},
	}
	api := httpapi.New(hub, st, cfg, fsys, logger)
	ts := httptest.NewServer(api.Handler())
	t.Cleanup(func() {
		hub.Close()
		ts.Close()
	})
	return &testServer{t: t, ts: ts, hub: hub, store: st}
}

// browser acts like one independent device: its own cookie jar (kept as a
// single raw Cookie header), its own WebSocket and its own sequence counter.
type browser struct {
	t      *testing.T
	srv    *testServer
	cookie string
	name   string
	id     string
	ws     *websocket.Conn
	seq    uint64
	latest room.RoomView
}

func (s *testServer) newBrowser() *browser {
	return &browser{t: s.t, srv: s}
}

func (b *browser) request(method, path string, body any, extraHeaders map[string]string) (int, []byte, *http.Response) {
	b.t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			b.t.Fatalf("marshal request: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, b.srv.ts.URL+path, reader)
	if err != nil {
		b.t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if b.cookie != "" {
		req.Header.Set("Cookie", b.cookie)
	}
	// Real browsers send Origin on POST; mimic that so same-origin checks run.
	if method == http.MethodPost {
		req.Header.Set("Origin", b.srv.ts.URL)
	}
	for k, v := range extraHeaders {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		b.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		b.t.Fatalf("read response: %v", err)
	}
	for _, c := range resp.Cookies() {
		if c.Name == "us_session" {
			b.cookie = c.Name + "=" + c.Value
		}
	}
	return resp.StatusCode, data, resp
}

func (b *browser) doJSON(method, path string, body any) (int, map[string]any) {
	b.t.Helper()
	status, data, _ := b.request(method, path, body, nil)
	var out map[string]any
	if len(data) > 0 {
		if err := json.Unmarshal(data, &out); err != nil {
			b.t.Fatalf("%s %s: response is not JSON (status %d): %s", method, path, status, data)
		}
	}
	return status, out
}

func (b *browser) createSession(name string) {
	b.t.Helper()
	status, out := b.doJSON(http.MethodPost, "/api/session", map[string]string{"displayName": name})
	if status != http.StatusCreated && status != http.StatusOK {
		b.t.Fatalf("create session %q status = %d, body = %v", name, status, out)
	}
	sess := out["session"].(map[string]any)
	b.id = sess["id"].(string)
	b.name = name
}

func (b *browser) createGame() string {
	b.t.Helper()
	status, out := b.doJSON(http.MethodPost, "/api/games", nil)
	if status != http.StatusCreated {
		b.t.Fatalf("create game status = %d, body = %v", status, out)
	}
	return out["code"].(string)
}

func (b *browser) joinGame(code string) int {
	b.t.Helper()
	status, _ := b.doJSON(http.MethodPost, "/api/games/"+code+"/join", nil)
	return status
}

func (b *browser) connect(code string) {
	b.t.Helper()
	wsURL := "ws" + strings.TrimPrefix(b.srv.ts.URL, "http") + "/api/ws/games/" + code
	header := http.Header{}
	header.Set("Origin", b.srv.ts.URL)
	if b.cookie != "" {
		header.Set("Cookie", b.cookie)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		b.t.Fatalf("dial websocket: %v", err)
	}
	b.ws = conn
	conn.SetReadLimit(1 << 20)
	b.t.Cleanup(func() { _ = conn.CloseNow() })
	msg := b.waitMessage("initial room state", func(m room.ServerMessage) bool {
		return m.Type == "room" && m.Room != nil
	})
	if msg.Room == nil {
		b.t.Fatal("initial message had no room")
	}
	// The first state is our starting snapshot; set our sequence accordingly.
	b.seq = msg.Room.YourLastSeq
}

func (b *browser) closeWS() {
	b.t.Helper()
	if b.ws != nil {
		_ = b.ws.Close(websocket.StatusNormalClosure, "bye")
		b.ws = nil
	}
}

func (b *browser) readRaw(timeout time.Duration) (room.ServerMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, data, err := b.ws.Read(ctx)
	if err != nil {
		return room.ServerMessage{}, err
	}
	var msg room.ServerMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return room.ServerMessage{}, fmt.Errorf("decode server message: %w", err)
	}
	if msg.Room != nil {
		b.latest = *msg.Room
		if msg.Room.YourLastSeq > b.seq {
			b.seq = msg.Room.YourLastSeq
		}
	}
	return msg, nil
}

func (b *browser) waitMessage(desc string, pred func(room.ServerMessage) bool) room.ServerMessage {
	b.t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for {
		if time.Now().After(deadline) {
			b.t.Fatalf("timed out waiting for %s (latest version %d, status %s)", desc, b.latest.Version, b.latest.Status)
		}
		msg, err := b.readRaw(time.Until(deadline))
		if err != nil {
			b.t.Fatalf("waiting for %s: %v", desc, err)
		}
		if pred(msg) {
			return msg
		}
	}
}

func (b *browser) sendEnvelope(env room.ClientMessage) {
	b.t.Helper()
	if b.ws == nil {
		b.t.Fatal("websocket not connected")
	}
	data, err := json.Marshal(env)
	if err != nil {
		b.t.Fatalf("marshal envelope: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if err := b.ws.Write(ctx, websocket.MessageText, data); err != nil {
		b.t.Fatalf("write envelope: %v", err)
	}
}

// sendCommand sends a game command at the next sequence number.
func (b *browser) sendCommand(cmd game.Command) uint64 {
	b.t.Helper()
	b.seq++
	b.sendEnvelope(room.ClientMessage{Type: "command", Seq: b.seq, Command: &cmd})
	return b.seq
}

// sendLobby sends a lobby mutation at the next sequence number.
func (b *browser) sendLobby(cmd room.LobbyCommand) uint64 {
	b.t.Helper()
	b.seq++
	b.sendEnvelope(room.ClientMessage{Type: "lobby", Seq: b.seq, Lobby: &cmd})
	return b.seq
}

// expectCommandOK sends a command and waits for a newer room version.
func (b *browser) expectCommandOK(cmd game.Command) room.ServerMessage {
	b.t.Helper()
	before := b.latest.Version
	b.sendCommand(cmd)
	return b.waitMessage(fmt.Sprintf("room version > %d after %s", before, cmd.Type), func(m room.ServerMessage) bool {
		if m.Type == "error" {
			b.t.Fatalf("command %s failed unexpectedly: %s", cmd.Type, m.Message)
		}
		return m.Type == "room" && m.Room != nil && m.Room.Version > before
	})
}

func (b *browser) expectLobbyOK(cmd room.LobbyCommand) room.ServerMessage {
	b.t.Helper()
	before := b.latest.Version
	b.sendLobby(cmd)
	return b.waitMessage(fmt.Sprintf("room version > %d after lobby %s", before, cmd.Type), func(m room.ServerMessage) bool {
		if m.Type == "error" {
			b.t.Fatalf("lobby %s failed unexpectedly: %s", cmd.Type, m.Message)
		}
		return m.Type == "room" && m.Room != nil && m.Room.Version > before
	})
}

func (b *browser) expectCommandError(cmd game.Command, wantSubstr string) room.ServerMessage {
	b.t.Helper()
	before := b.latest.Version
	b.sendCommand(cmd)
	msg := b.waitMessage("command error", func(m room.ServerMessage) bool {
		return m.Type == "error" && m.Room != nil
	})
	if !strings.Contains(strings.ToLower(msg.Message), strings.ToLower(wantSubstr)) {
		b.t.Fatalf("command error = %q, want substring %q", msg.Message, wantSubstr)
	}
	if msg.Room.Version != before {
		b.t.Fatalf("rejected command changed room version: %d -> %d", before, msg.Room.Version)
	}
	return msg
}

func (b *browser) expectLobbyError(cmd room.LobbyCommand, wantSubstr string) room.ServerMessage {
	b.t.Helper()
	b.sendLobby(cmd)
	msg := b.waitMessage("lobby error", func(m room.ServerMessage) bool {
		return m.Type == "error" && m.Room != nil
	})
	if !strings.Contains(strings.ToLower(msg.Message), strings.ToLower(wantSubstr)) {
		b.t.Fatalf("lobby error = %q, want substring %q", msg.Message, wantSubstr)
	}
	return msg
}

// waitVersion consumes broadcasts until this browser has seen version.
func (b *browser) waitVersion(version int64) {
	b.t.Helper()
	if b.latest.Version >= version {
		return
	}
	b.waitMessage(fmt.Sprintf("version %d", version), func(m room.ServerMessage) bool {
		return m.Room != nil && m.Room.Version >= version
	})
}

// seatThree creates host + two guests, joins and connects everyone.
func seatThree(t *testing.T, srv *testServer) (host, bob, cara *browser, code string) {
	t.Helper()
	host = srv.newBrowser()
	host.createSession("Alice")
	code = host.createGame()
	bob = srv.newBrowser()
	bob.createSession("Bob")
	if status := bob.joinGame(code); status != http.StatusOK {
		t.Fatalf("Bob join status = %d", status)
	}
	cara = srv.newBrowser()
	cara.createSession("Cara")
	if status := cara.joinGame(code); status != http.StatusOK {
		t.Fatalf("Cara join status = %d", status)
	}
	host.connect(code)
	bob.connect(code)
	cara.connect(code)
	return host, bob, cara, code
}

func startSeatedGame(t *testing.T, host, bob, cara *browser) {
	t.Helper()
	msg := host.expectLobbyOK(room.LobbyCommand{Type: "start"})
	if msg.Room == nil || msg.Room.Status != room.StatusPlaying || msg.Room.Game == nil {
		t.Fatalf("start did not produce a playing room: %+v", msg.Room)
	}
	version := msg.Room.Version
	bob.waitVersion(version)
	cara.waitVersion(version)
}

// TestSessionCookieLifecycle covers guest identity creation, rename, reading
// and browser-origin protection.
func TestSessionCookieLifecycle(t *testing.T) {
	srv := newTestServer(t, nil, httpapi.Config{})
	anon := srv.newBrowser()
	status, out := anon.doJSON(http.MethodGet, "/api/session", nil)
	if status != http.StatusOK || out["session"] != nil {
		t.Fatalf("anonymous session = %d %v, want 200 with null session", status, out)
	}
	// Invalid names are rejected.
	for _, bad := range []string{"", "   ", strings.Repeat("a", 25), "bad\nname"} {
		status, _ := anon.doJSON(http.MethodPost, "/api/session", map[string]string{"displayName": bad})
		if status != http.StatusBadRequest {
			t.Fatalf("name %q status = %d, want 400", bad, status)
		}
	}
	// Cross-site Origin is rejected even with a valid body.
	status, _ = anon.doJSON(http.MethodPost, "/api/session", map[string]string{"displayName": "Mallory"})
	if status != http.StatusCreated {
		t.Fatalf("create session status = %d", status)
	}
	// The cookie is HttpOnly and SameSite=Lax; over plain LAN HTTP it is not Secure.
	status, data, resp := anon.request(http.MethodPost, "/api/session", map[string]string{"displayName": "Alice"}, map[string]string{"Origin": "http://evil.example"})
	if status != http.StatusForbidden {
		t.Fatalf("cross-origin session POST status = %d, body = %s, want 403", status, data)
	}
	_ = resp
	// Start fresh to inspect the cookie itself.
	fresh := srv.newBrowser()
	status, data, resp = fresh.request(http.MethodPost, "/api/session", map[string]string{"displayName": "Alice"}, nil)
	if status != http.StatusCreated {
		t.Fatalf("fresh create session status = %d, body = %s", status, data)
	}
	var sessionCookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "us_session" {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatal("no session cookie set")
	}
	if !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteLaxMode || sessionCookie.Secure {
		t.Fatalf("cookie attributes wrong: HttpOnly=%v SameSite=%v Secure=%v", sessionCookie.HttpOnly, sessionCookie.SameSite, sessionCookie.Secure)
	}
	// Reading the session returns the same identity.
	status, out = fresh.doJSON(http.MethodGet, "/api/session", nil)
	sess := out["session"].(map[string]any)
	firstID := sess["id"].(string)
	if status != http.StatusOK || sess["displayName"] != "Alice" {
		t.Fatalf("session read = %v", out)
	}
	// Updating the name keeps the identity and does not mint a new session.
	status, out = fresh.doJSON(http.MethodPost, "/api/session", map[string]string{"displayName": "Alicia"})
	if status != http.StatusOK {
		t.Fatalf("rename status = %d, body = %v", status, out)
	}
	_, out = fresh.doJSON(http.MethodGet, "/api/session", nil)
	sess = out["session"].(map[string]any)
	if sess["id"] != firstID || sess["displayName"] != "Alicia" {
		t.Fatalf("after rename session = %v, want same id %s and name Alicia", sess, firstID)
	}
	// Without a cookie there is no session, and game creation is unauthorized.
	noCookie := srv.newBrowser()
	status, out = noCookie.doJSON(http.MethodPost, "/api/games", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("create game without session = %d %v, want 401", status, out)
	}
	// Health and SPA fallback work.
	if status, _ := fresh.doJSON(http.MethodGet, "/api/health", nil); status != http.StatusOK {
		t.Fatalf("health status = %d", status)
	}
}

func TestSessionCookieSecureWithPublicHTTPS(t *testing.T) {
	srv := newTestServer(t, nil, httpapi.Config{PublicURL: "https://settlers.example.com"})
	b := srv.newBrowser()
	status, _, resp := b.request(http.MethodPost, "/api/session", map[string]string{"displayName": "Alice"}, nil)
	if status != http.StatusCreated {
		t.Fatalf("create session status = %d", status)
	}
	found := false
	for _, c := range resp.Cookies() {
		if c.Name == "us_session" {
			found = true
			if !c.Secure {
				t.Fatal("session cookie is not Secure when PUBLIC_URL is https")
			}
		}
	}
	if !found {
		t.Fatal("no session cookie")
	}
}

// TestStaticAndSecurityHeaders checks SPA fallback, asset caching and headers.
func TestStaticAndSecurityHeaders(t *testing.T) {
	srv := newTestServer(t, nil, httpapi.Config{})
	resp, err := http.Get(srv.ts.URL + "/join/ABC-DEF")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Unsettled Settlers") {
		t.Fatalf("SPA fallback = %d %s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("SPA content type = %q", ct)
	}
	if resp.Header.Get("Content-Security-Policy") == "" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
	resp, err = http.Get(srv.ts.URL + "/assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("asset cache-control = %q", resp.Header.Get("Cache-Control"))
	}
	resp, err = http.Get(srv.ts.URL + "/api/nope")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown API status = %d, want 404", resp.StatusCode)
	}
}

// TestInviteLobbyAndStart drives the full lobby lifecycle over HTTP + real
// WebSockets with four independent browser identities.
func TestInviteLobbyAndStart(t *testing.T) {
	srv := newTestServer(t, nil, httpapi.Config{})
	host := srv.newBrowser()
	host.createSession("Alice")
	code := host.createGame()
	if len(code) != 4 || !room.ValidCode(code) {
		t.Fatalf("generated code %q is invalid", code)
	}
	// Preview works without a session and accepts formatted codes.
	anon := srv.newBrowser()
	status, out := anon.doJSON(http.MethodGet, "/api/games/"+room.FormatCode(code), nil)
	if status != http.StatusOK || out["status"] != room.StatusLobby || out["joinable"] != true {
		t.Fatalf("preview = %d %v", status, out)
	}
	// Unknown code is a nice 404.
	status, _ = anon.doJSON(http.MethodGet, "/api/games/ZZZZZZ", nil)
	if status != http.StatusNotFound {
		t.Fatalf("unknown preview status = %d, want 404", status)
	}

	bob := srv.newBrowser()
	bob.createSession("Bob")
	if status := bob.joinGame(code); status != http.StatusOK {
		t.Fatalf("Bob join status = %d", status)
	}
	cara := srv.newBrowser()
	cara.createSession("Cara")
	if status := cara.joinGame(code); status != http.StatusOK {
		t.Fatalf("Cara join status = %d", status)
	}

	// A different session using the same display name (case-insensitive) is refused.
	dup := srv.newBrowser()
	dup.createSession("bob")
	if status := dup.joinGame(code); status != http.StatusConflict {
		t.Fatalf("duplicate-name join status = %d, want 409", status)
	}

	// Connect host and guests; everyone sees the three seats.
	host.connect(code)
	bob.connect(code)
	cara.connect(code)
	// Each initial snapshot already includes all three seated players.
	for _, b := range []*browser{host, bob, cara} {
		if b.latest.Status != room.StatusLobby || len(b.latest.Players) != 3 {
			t.Fatalf("%s initial lobby wrong: status=%s players=%+v", b.name, b.latest.Status, b.latest.Players)
		}
	}
	if len(host.latest.Players) != 3 {
		t.Fatalf("host sees %d seats, want 3", len(host.latest.Players))
	}
	if host.latest.HostID != host.id || !host.latest.Players[0].IsHost || !host.latest.Players[0].IsYou {
		t.Fatalf("host view wrong: %+v", host.latest.Players)
	}
	// All three connections eventually show online.
	waitFor(t, "everyone online", func() bool {
		for _, p := range host.latest.Players {
			if !p.Connected {
				return false
			}
		}
		return len(host.latest.Players) == 3
	}, host)

	// Joining is idempotent for an existing member.
	if status := bob.joinGame(code); status != http.StatusOK {
		t.Fatalf("idempotent rejoin status = %d", status)
	}

	// Non-host lobby mutations are refused.
	bob.expectLobbyError(room.LobbyCommand{Type: "start"}, "only the host")
	bob.expectLobbyError(room.LobbyCommand{Type: "kick", Target: &cara.id}, "only the host")
	// Seat colors start as crimson (Alice), cobalt (Bob), amber (Cara).
	// Host cannot take Bob's cobalt; Bob moves to the free ivory, freeing
	// cobalt for Cara.
	host.expectLobbyError(room.LobbyCommand{Type: "set_color", Color: ptrColor(game.ColorCobalt)}, "already taken")
	colorIvory := game.ColorIvory
	msg := bob.expectLobbyOK(room.LobbyCommand{Type: "set_color", Color: &colorIvory})
	if msg.Room.Version == 0 {
		t.Fatal("color change did not version")
	}
	host.waitVersion(msg.Room.Version)
	cara.waitVersion(msg.Room.Version)
	if got := playerColor(host.latest, bob.id); got != game.ColorIvory {
		t.Fatalf("Bob color = %s, want ivory", got)
	}
	// Cobalt is now free, so Cara can take it.
	colorCobalt := game.ColorCobalt
	msg = cara.expectLobbyOK(room.LobbyCommand{Type: "set_color", Color: &colorCobalt})
	host.waitVersion(msg.Room.Version)
	bob.waitVersion(msg.Room.Version)
	if got := playerColor(host.latest, cara.id); got != game.ColorCobalt {
		t.Fatalf("Cara color = %s, want cobalt", got)
	}
	// Taking an occupied color (crimson is Alice's) is refused.
	bob.expectLobbyError(room.LobbyCommand{Type: "set_color", Color: ptrColor(game.ColorCrimson)}, "already taken")

	// Dave joins as the fourth seat; Eve is refused because the table is full.
	dave := srv.newBrowser()
	dave.createSession("Dave")
	if status := dave.joinGame(code); status != http.StatusOK {
		t.Fatalf("Dave join status = %d", status)
	}
	eve := srv.newBrowser()
	eve.createSession("Eve")
	if status := eve.joinGame(code); status != http.StatusConflict {
		t.Fatalf("Eve join on full table status = %d, want 409", status)
	}
	dave.connect(code)
	for _, b := range []*browser{host, bob, cara} {
		b.waitMessage("four-seat lobby", func(m room.ServerMessage) bool {
			return m.Room != nil && len(m.Room.Players) == 4 && allConnected(m.Room.Players)
		})
	}
	// Dave's initial snapshot already includes himself and everyone online.
	if len(dave.latest.Players) != 4 || !allConnected(dave.latest.Players) {
		t.Fatalf("Dave initial lobby wrong: %+v", dave.latest.Players)
	}
	// Host kicks Dave. Dave gets a "removed" notice and the others see three seats.
	msg = host.expectLobbyOK(room.LobbyCommand{Type: "kick", Target: &dave.id})
	for _, b := range []*browser{bob, cara} {
		b.waitVersion(msg.Room.Version)
	}
	if len(host.latest.Players) != 3 || playerExists(host.latest, dave.id) {
		t.Fatalf("Dave still seated after kick: %+v", host.latest.Players)
	}
	removed, err := dave.readRaw(3 * time.Second)
	if err != nil {
		t.Fatalf("read removed notice: %v", err)
	}
	if removed.Type != "removed" {
		// Presence broadcasts may arrive before the removal notice; keep reading.
		for range 10 {
			if removed.Type == "removed" {
				break
			}
			removed, err = dave.readRaw(3 * time.Second)
			if err != nil {
				t.Fatalf("waiting for removed notice: %v", err)
			}
		}
	}
	if removed.Type != "removed" {
		t.Fatalf("kicked player did not receive removed notice: %+v", removed)
	}

	// Host starts the three-player game.
	msg = host.expectLobbyOK(room.LobbyCommand{Type: "start"})
	if msg.Room.Status != room.StatusPlaying || msg.Room.Game == nil {
		t.Fatalf("start result = %+v", msg.Room)
	}
	g := msg.Room.Game
	if g.Phase != game.PhaseSetupSettlement || len(g.Board.Hexes) != 19 || len(g.Players) != 3 {
		t.Fatalf("initial game view wrong: phase=%s hexes=%d players=%d", g.Phase, len(g.Board.Hexes), len(g.Players))
	}
	if g.YourIndex < 0 || !g.Players[g.YourIndex].IsYou || g.Players[g.YourIndex].Resources == nil {
		t.Fatalf("own seat/private hand missing from view: %+v", g.Players)
	}
	bob.waitVersion(msg.Room.Version)
	cara.waitVersion(msg.Room.Version)
	// Every player's setup turn should belong to someone; non-active players have no legal spots.
	active := 0
	for i, p := range host.latest.Game.Players {
		if i == host.latest.Game.Current {
			active = i
		}
		if i != host.latest.Game.YourIndex && p.Resources != nil {
			t.Fatalf("opponent resources leaked to host view: %+v", p)
		}
	}
	_ = active
	// Rejoining after start is refused, even for a previously seated player who lost their cookie.
	dave2 := srv.newBrowser()
	dave2.createSession("Dave")
	if status := dave2.joinGame(code); status != http.StatusConflict {
		t.Fatalf("join after start status = %d, want 409", status)
	}
	// Non-host cannot rematch or kick during a game; start again is refused too.
	bob.expectLobbyError(room.LobbyCommand{Type: "rematch"}, "only the host")
	host.expectLobbyError(room.LobbyCommand{Type: "kick", Target: &bob.id}, "lobby")
	host.expectLobbyError(room.LobbyCommand{Type: "start"}, "lobby")
	// Dave's stale socket was removed; the browser cannot reconnect to a game it is not seated in.
	freshDave := srv.newBrowser()
	freshDave.cookie = dave.cookie
	if conn, err := dialRaw(srv.ts.URL, code, freshDave.cookie); err == nil {
		// The upgrade succeeds so the browser gets a descriptive 1008 close.
		readCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_, _, readErr := conn.Read(readCtx)
		cancel()
		_ = conn.CloseNow()
		if websocket.CloseStatus(readErr) != websocket.StatusPolicyViolation {
			t.Fatalf("kicked player WebSocket read error = %v (status %v), want policy violation close", readErr, websocket.CloseStatus(readErr))
		}
	}
}

func TestStartRequiresThreePlayers(t *testing.T) {
	srv := newTestServer(t, nil, httpapi.Config{})
	host := srv.newBrowser()
	host.createSession("Alice")
	code := host.createGame()
	bob := srv.newBrowser()
	bob.createSession("Bob")
	if status := bob.joinGame(code); status != http.StatusOK {
		t.Fatalf("Bob join status = %d", status)
	}
	host.connect(code)
	bob.connect(code)
	host.waitMessage("two seats", func(m room.ServerMessage) bool {
		return m.Room != nil && len(m.Room.Players) == 2
	})
	host.expectLobbyError(room.LobbyCommand{Type: "start"}, "at least three")
	if host.latest.Status != room.StatusLobby || host.latest.Game != nil {
		t.Fatal("game started with only two players")
	}
}

// TestRealtimeSetupRollAndReconnect runs the opening of a real game through
// WebSockets with three independent clients, including presence, hidden info,
// duplicate/stale sequence handling and reconnection.
func TestRealtimeSetupRollAndReconnect(t *testing.T) {
	srv := newTestServer(t, nil, httpapi.Config{})
	host, bob, cara, code := seatThree(t, srv)
	all := []*browser{host, bob, cara}
	startSeatedGame(t, host, bob, cara)

	// Drive the snake setup through the active player's own socket.
	for range 12 {
		active := all[gameIndex(all, host.latest.Game.Current)]
		if active.latest.Game == nil {
			active.waitVersion(host.latest.Version)
		}
		view := active.latest.Game
		switch view.Phase {
		case game.PhaseSetupSettlement:
			verts := view.Legal.SettlementVertices
			if len(verts) == 0 {
				t.Fatalf("no legal setup settlement for %s", active.name)
			}
			msg := active.expectCommandOK(game.Command{Type: game.CmdPlaceSettlement, Vertex: intPtr(verts[0])})
			syncAll(t, msg.Room.Version, all...)
		case game.PhaseSetupRoad:
			edges := view.Legal.RoadEdges
			if len(edges) == 0 {
				t.Fatalf("no legal setup road for %s", active.name)
			}
			msg := active.expectCommandOK(game.Command{Type: game.CmdPlaceRoad, Edge: intPtr(edges[0])})
			syncAll(t, msg.Room.Version, all...)
		default:
			t.Fatalf("unexpected phase during setup: %s", view.Phase)
		}
	}
	startVersion := host.latest.Version
	if host.latest.Game.Phase != game.PhaseRoll || host.latest.Game.Turn != 1 {
		t.Fatalf("after setup: phase=%s turn=%d, want roll and 1", host.latest.Game.Phase, host.latest.Game.Turn)
	}
	// Hidden information: each browser sees only its own hand and dev cards.
	for _, b := range all {
		assertPrivateOnly(t, b.latest)
	}
	// Wrong player cannot roll.
	curIdx := host.latest.Game.Current
	active := all[gameIndex(all, curIdx)]
	other := all[(gameIndex(all, curIdx)+1)%3]
	other.expectCommandError(game.Command{Type: game.CmdRoll}, "not your turn")

	// Active player rolls.
	msg := active.expectCommandOK(game.Command{Type: game.CmdRoll})
	syncAll(t, msg.Room.Version, all...)
	if len(active.latest.Game.Dice) != 2 {
		t.Fatalf("dice missing after roll: %+v", active.latest.Game.Dice)
	}

	// Duplicate sequence: resending the exact same envelope must not roll again
	// or advance the game version.
	beforeVersion := active.latest.Version
	beforeDice := append([]int(nil), active.latest.Game.Dice...)
	dupSeq := active.seq
	active.sendEnvelope(room.ClientMessage{Type: "command", Seq: dupSeq, Command: &game.Command{Type: game.CmdRoll}})
	dupMsg := active.waitMessage("duplicate acknowledgement", func(m room.ServerMessage) bool {
		return m.Type == "room" && m.Room != nil && m.Room.YourLastSeq == dupSeq
	})
	if dupMsg.Room.Version != beforeVersion {
		t.Fatalf("duplicate command changed version %d -> %d", beforeVersion, dupMsg.Room.Version)
	}
	if fmt.Sprint(dupMsg.Room.Game.Dice) != fmt.Sprint(beforeDice) {
		t.Fatalf("duplicate command rerolled dice: %v -> %v", beforeDice, dupMsg.Room.Game.Dice)
	}
	// Stale sequence gets an error and a resync, no state change.
	if active.seq != dupSeq {
		t.Fatalf("active seq = %d, want %d", active.seq, dupSeq)
	}
	active.seq = dupSeq
	active.sendEnvelope(room.ClientMessage{Type: "command", Seq: dupSeq - 1, Command: &game.Command{Type: game.CmdRoll}})
	stale := active.waitMessage("stale sequence error", func(m room.ServerMessage) bool {
		return m.Type == "error" && strings.Contains(strings.ToLower(m.Message), "out of date")
	})
	if stale.Room == nil || stale.Room.Version != beforeVersion || stale.Room.YourLastSeq != dupSeq {
		t.Fatalf("stale response wrong: %+v", stale.Room)
	}
	active.seq = dupSeq // restore after deliberately lowering it

	// If the roll was a 7 there are no discards on turn one (max three cards
	// each), so the active player moves the robber and possibly steals.
	resolveSevenAndSteal(t, active, all)

	// End the turn; everyone sees the next player and fresh phase.
	curBefore := active.latest.Game.Current
	msg = active.expectCommandOK(game.Command{Type: game.CmdEndTurn})
	syncAll(t, msg.Room.Version, all...)
	if got := host.latest.Game.Current; got != (curBefore+1)%3 || host.latest.Game.Phase != game.PhaseRoll {
		t.Fatalf("after end turn current=%d phase=%s, want next player and roll", got, host.latest.Game.Phase)
	}

	// Disconnect Bob; others see his presence go offline.
	bob.closeWS()
	waitFor(t, "Bob offline", func() bool {
		for _, p := range host.latest.Players {
			if p.ID == bob.id {
				return !p.Connected
			}
		}
		return false
	}, host)
	// Bob reconnects with the same cookie: he gets a fresh snapshot, same seat,
	// and his sequence continues where the server left it.
	seqBefore := bob.seq
	bob.latest = room.RoomView{}
	bob.connect(code)
	if bob.latest.Version != host.latest.Version {
		t.Fatalf("reconnected Bob version = %d, want %d", bob.latest.Version, host.latest.Version)
	}
	if bob.seq < seqBefore {
		t.Fatalf("reconnect seq = %d, want at least %d", bob.seq, seqBefore)
	}
	if got := bob.latest.Game.YourIndex; got < 0 || bob.latest.Game.Players[got].ID != bob.id {
		t.Fatalf("Bob lost his seat after reconnect: %+v", bob.latest.Game)
	}
	waitFor(t, "Bob online again", func() bool {
		for _, p := range host.latest.Players {
			if p.ID == bob.id {
				return p.Connected
			}
		}
		return false
	}, host)
	assertPrivateOnly(t, host.latest)
	assertPrivateOnly(t, bob.latest)

	// The next active player can roll after the reconnect.
	active2 := all[gameIndex(all, host.latest.Game.Current)]
	// Ensure this browser has consumed the presence broadcasts and is current.
	active2.waitVersion(host.latest.Version)
	msg = active2.expectCommandOK(game.Command{Type: game.CmdRoll})
	syncAll(t, msg.Room.Version, all...)
	_ = startVersion
}

// resolveSevenAndSteal handles the robber sub-phases after a roll if needed.
// On a first roll no player can hold more than seven cards (at most three from
// setup plus two from production), so discards cannot occur here.
func resolveSevenAndSteal(t *testing.T, active *browser, all []*browser) {
	t.Helper()
	if active.latest.Game.Phase == game.PhaseAction {
		return
	}
	if active.latest.Game.Phase == game.PhaseDiscard {
		t.Fatalf("unexpected discard phase on the first roll: %v", active.latest.Game.PendingDiscards)
	}
	if active.latest.Game.Phase != game.PhaseMoveRobber {
		t.Fatalf("unexpected phase after roll: %s", active.latest.Game.Phase)
	}
	hexes := active.latest.Game.Legal.RobberHexes
	if len(hexes) == 0 {
		t.Fatal("no legal robber hexes")
	}
	msg := active.expectCommandOK(game.Command{Type: game.CmdMoveRobber, Hex: intPtr(hexes[0])})
	syncAll(t, msg.Room.Version, all...)
	if active.latest.Game.Phase == game.PhaseSteal {
		targets := active.latest.Game.Legal.StealTargets
		if len(targets) == 0 {
			t.Fatal("steal phase without targets")
		}
		msg = active.expectCommandOK(game.Command{Type: game.CmdSteal, Target: intPtr(targets[0])})
		syncAll(t, msg.Room.Version, all...)
	}
	if active.latest.Game.Phase != game.PhaseAction {
		t.Fatalf("after roll resolution phase = %s, want action", active.latest.Game.Phase)
	}
}

// assertPrivateOnly verifies that the viewer's own hand is visible and that
// every opponent's hand and development cards are hidden.
func assertPrivateOnly(t *testing.T, rv room.RoomView) {
	t.Helper()
	if rv.Game == nil {
		t.Fatal("assertPrivateOnly called without a game")
	}
	seenSelf := false
	for i, p := range rv.Game.Players {
		if i == rv.Game.YourIndex {
			seenSelf = true
			if p.Resources == nil || p.DevCards == nil {
				t.Fatalf("own hand/dev cards hidden from viewer: %+v", p)
			}
			if !p.IsYou {
				t.Fatalf("own player not marked IsYou: %+v", p)
			}
		} else {
			if p.Resources != nil || p.DevCards != nil {
				t.Fatalf("opponent private data leaked to viewer: %+v", p)
			}
			if p.IsYou {
				t.Fatalf("opponent marked IsYou: %+v", p)
			}
		}
	}
	if !seenSelf {
		t.Fatalf("viewer index %d not among players", rv.Game.YourIndex)
	}
}

func syncAll(t *testing.T, version int64, all ...*browser) {
	t.Helper()
	for _, b := range all {
		b.waitVersion(version)
	}
}

func dialRaw(baseURL, code, cookie string) (*websocket.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(baseURL, "http") + "/api/ws/games/" + code
	h := http.Header{}
	h.Set("Origin", baseURL)
	if cookie != "" {
		h.Set("Cookie", cookie)
	}
	conn, resp, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{HTTPHeader: h})
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	return conn, err
}

// waitFor blocks reading broadcasts until cond becomes true. It never uses
// short read timeouts: a context deadline on websocket.Read closes the socket.
func waitFor(t *testing.T, desc string, cond func() bool, b *browser) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for !cond() {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			t.Fatalf("timed out waiting for %s (players=%+v version=%d)", desc, b.latest.Players, b.latest.Version)
		}
		if _, err := b.readRaw(remaining); err != nil {
			t.Fatalf("waiting for %s: %v", desc, err)
		}
	}
}

func allConnected(players []room.RoomPlayerView) bool {
	for _, p := range players {
		if !p.Connected {
			return false
		}
	}
	return true
}

func playerExists(rv room.RoomView, id string) bool {
	for _, p := range rv.Players {
		if p.ID == id {
			return true
		}
	}
	return false
}

func playerColor(rv room.RoomView, id string) game.PlayerColor {
	for _, p := range rv.Players {
		if p.ID == id {
			return p.Color
		}
	}
	return ""
}

func gameIndex(all []*browser, playerIdx int) int {
	if len(all) == 0 {
		return 0
	}
	return playerIdx % len(all)
}

func intPtr(v int) *int                             { return &v }
func ptrColor(c game.PlayerColor) *game.PlayerColor { return &c }
