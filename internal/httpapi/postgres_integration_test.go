package httpapi_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kalebsmith/unsettled-settlers/internal/game"
	"github.com/kalebsmith/unsettled-settlers/internal/httpapi"
	"github.com/kalebsmith/unsettled-settlers/internal/room"
	"github.com/kalebsmith/unsettled-settlers/internal/store"
)

// TestPostgresPersistenceAcrossRestart needs a real PostgreSQL instance via
// TEST_DATABASE_URL (for example postgres://postgres:postgres@127.0.0.1:55432/unsettled_test?sslmode=disable).
// It is skipped in plain `go test ./...` so the suite stays zero-dependency,
// and runs in CI with a postgres service container.
func TestPostgresPersistenceAcrossRestart(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pg, err := store.OpenPostgres(ctx, dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(pg.Close)
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open admin pool: %v", err)
	}
	t.Cleanup(admin.Close)
	reset := func() {
		if _, err := admin.Exec(context.Background(), "TRUNCATE game_actions, games, sessions RESTART IDENTITY CASCADE"); err != nil {
			t.Fatalf("truncate tables: %v", err)
		}
	}
	reset()
	t.Cleanup(reset)

	cfg := httpapi.Config{}
	srv1 := newTestServer(t, pg, cfg)
	host, bob, cara, code := seatThree(t, srv1)
	all := []*browser{host, bob, cara}
	startSeatedGame(t, host, bob, cara)

	// Complete the snake setup through real WebSocket commands.
	for range 12 {
		active := all[gameIndex(all, host.latest.Game.Current)]
		view := active.latest.Game
		switch view.Phase {
		case game.PhaseSetupSettlement:
			msg := active.expectCommandOK(game.Command{Type: game.CmdPlaceSettlement, Vertex: intPtr(view.Legal.SettlementVertices[0])})
			syncAll(t, msg.Room.Version, all...)
		case game.PhaseSetupRoad:
			msg := active.expectCommandOK(game.Command{Type: game.CmdPlaceRoad, Edge: intPtr(view.Legal.RoadEdges[0])})
			syncAll(t, msg.Room.Version, all...)
		default:
			t.Fatalf("unexpected setup phase %s", view.Phase)
		}
	}
	beforeVersion := host.latest.Version
	beforePhase := host.latest.Game.Phase
	beforeCurrent := host.latest.Game.Current
	beforeTurn := host.latest.Game.Turn
	beforeBoard := append([]string(nil), host.latest.Game.Settlements...)

	// Confirm the accepted commands were audited transactionally.
	var actionCount int
	if err := admin.QueryRow(ctx, "SELECT count(*) FROM game_actions WHERE game_code = $1", code).Scan(&actionCount); err != nil {
		t.Fatalf("count actions: %v", err)
	}
	if actionCount != 12 {
		t.Fatalf("audited actions after setup = %d, want 12", actionCount)
	}
	var storedVersion int64
	var storedStatus string
	if err := admin.QueryRow(ctx, "SELECT version, status FROM games WHERE code = $1", code).Scan(&storedVersion, &storedStatus); err != nil {
		t.Fatalf("read game row: %v", err)
	}
	if storedVersion != beforeVersion || storedStatus != "playing" {
		t.Fatalf("stored game = version %d status %s, want %d playing", storedVersion, storedStatus, beforeVersion)
	}

	// Shut the first server down completely: sockets close and in-memory rooms vanish.
	srv1.hub.Close()
	srv1.ts.Close()

	// A brand-new process: new store handle, new hub, new HTTP server, same database.
	pg2, err := store.OpenPostgres(ctx, dsn)
	if err != nil {
		t.Fatalf("reopen postgres: %v", err)
	}
	t.Cleanup(pg2.Close)
	srv2 := newTestServer(t, pg2, cfg)

	// The guest session cookie still resolves to the same identity.
	host.srv = srv2
	status, out := host.doJSON("GET", "/api/session", nil)
	if status != 200 {
		t.Fatalf("session lookup after restart status = %d body=%v", status, out)
	}
	sess, _ := out["session"].(map[string]any)
	if sess == nil || sess["id"] != host.id || sess["displayName"] != "Alice" {
		t.Fatalf("session after restart = %v, want Alice/%s", out["session"], host.id)
	}

	// Every player reconnects with the same cookie and lands back in their seat
	// at the exact persisted version.
	for _, b := range all {
		b.srv = srv2
		b.latest = room.RoomView{}
		b.connect(code)
		if b.latest.Version != beforeVersion {
			t.Fatalf("%s version after restart = %d, want %d", b.name, b.latest.Version, beforeVersion)
		}
		if b.latest.Game == nil || b.latest.Game.Phase != beforePhase || b.latest.Game.Current != beforeCurrent || b.latest.Game.Turn != beforeTurn {
			t.Fatalf("%s game state after restart = %+v", b.name, b.latest.Game)
		}
		if b.latest.Game.YourIndex < 0 || b.latest.Game.Players[b.latest.Game.YourIndex].ID != b.id {
			t.Fatalf("%s lost their seat after restart", b.name)
		}
		for i, owner := range beforeBoard {
			if b.latest.Game.Settlements[i] != owner {
				t.Fatalf("%s sees different settlement at %d after restart", b.name, i)
			}
		}
		assertPrivateOnly(t, b.latest)
	}

	// The player whose turn it is can roll with the next sequence number; the
	// sequence counters survived the restart too.
	active := all[gameIndex(all, host.latest.Game.Current)]
	msg := active.expectCommandOK(game.Command{Type: game.CmdRoll})
	syncAll(t, msg.Room.Version, all...)
	afterVersion := msg.Room.Version
	if afterVersion != beforeVersion+1 {
		t.Fatalf("version after first post-restart roll = %d, want %d", afterVersion, beforeVersion+1)
	}
	if len(active.latest.Game.Dice) != 2 {
		t.Fatalf("dice missing after post-restart roll: %+v", active.latest.Game.Dice)
	}

	// The roll is appended to the audit trail with the same version as the snapshot.
	var lastType, lastPlayer string
	var lastVersion int64
	var lastSeq int64
	if err := admin.QueryRow(ctx, `
		SELECT version, player_id, client_seq, command->>'type'
		FROM game_actions WHERE game_code = $1 ORDER BY version DESC LIMIT 1`, code,
	).Scan(&lastVersion, &lastPlayer, &lastSeq, &lastType); err != nil {
		t.Fatalf("read last action: %v", err)
	}
	if lastVersion != afterVersion || lastPlayer != active.id || lastType != string(game.CmdRoll) || lastSeq <= 0 {
		t.Fatalf("last action = version %d player %s seq %d type %s, want version %d player %s seq>0 type roll",
			lastVersion, lastPlayer, lastSeq, lastType, afterVersion, active.id)
	}
	if err := admin.QueryRow(ctx, "SELECT version, status FROM games WHERE code = $1", code).Scan(&storedVersion, &storedStatus); err != nil {
		t.Fatalf("read game row after roll: %v", err)
	}
	if storedVersion != afterVersion || storedStatus != "playing" {
		t.Fatalf("stored game after roll = version %d status %s, want %d playing", storedVersion, storedStatus, afterVersion)
	}
}
