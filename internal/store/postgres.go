package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	rootdb "github.com/kalebsmith/unsettled-settlers/db"
	"github.com/kalebsmith/unsettled-settlers/internal/db"
)

// Postgres is the durable Store implementation.
type Postgres struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

// OpenPostgres connects to PostgreSQL and runs embedded migrations. The
// connection string uses the standard postgres:// URL form.
func OpenPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	if err := runMigrations(ctx, dsn); err != nil {
		return nil, fmt.Errorf("migrate postgres: %w", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &Postgres{pool: pool, queries: db.New(pool)}, nil
}

func runMigrations(ctx context.Context, dsn string) error {
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()
	goose.SetBaseFS(rootdb.Migrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.UpContext(ctx, sqlDB, "migrations")
}

// Close releases the connection pool.
func (p *Postgres) Close() { p.pool.Close() }

// Ping verifies database connectivity.
func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

func ts(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

// CreateSession implements Store.
func (p *Postgres) CreateSession(ctx context.Context, s Session) error {
	return p.queries.CreateSession(ctx, db.CreateSessionParams{
		ID: s.ID, TokenHash: s.TokenHash, DisplayName: s.DisplayName,
		CreatedAt: ts(s.CreatedAt), UpdatedAt: ts(s.UpdatedAt), ExpiresAt: ts(s.ExpiresAt),
	})
}

// SessionByTokenHash implements Store.
func (p *Postgres) SessionByTokenHash(ctx context.Context, hash []byte, now time.Time) (Session, error) {
	row, err := p.queries.SessionByTokenHash(ctx, db.SessionByTokenHashParams{TokenHash: hash, ExpiresAt: ts(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, err
	}
	return Session{
		ID: row.ID, TokenHash: row.TokenHash, DisplayName: row.DisplayName,
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, ExpiresAt: row.ExpiresAt.Time,
	}, nil
}

// UpdateSessionName implements Store.
func (p *Postgres) UpdateSessionName(ctx context.Context, id, name string, now, expiresAt time.Time) error {
	n, err := p.queries.UpdateSessionName(ctx, db.UpdateSessionNameParams{
		ID: id, ExpiresAt: ts(now), DisplayName: name, UpdatedAt: ts(now), ExpiresAt_2: ts(expiresAt),
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateGame implements Store.
func (p *Postgres) CreateGame(ctx context.Context, rec GameRecord) error {
	return p.queries.CreateGame(ctx, db.CreateGameParams{
		Code: rec.Code, HostSessionID: rec.HostID, Status: rec.Status, Version: rec.Version,
		State: rec.Data, CreatedAt: ts(rec.CreatedAt), UpdatedAt: ts(rec.UpdatedAt), ExpiresAt: ts(rec.ExpiresAt),
	})
}

// GameByCode implements Store.
func (p *Postgres) GameByCode(ctx context.Context, code string) (GameRecord, error) {
	row, err := p.queries.GameByCode(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return GameRecord{}, ErrNotFound
	}
	if err != nil {
		return GameRecord{}, err
	}
	return GameRecord{
		Code: row.Code, HostID: row.HostSessionID, Status: row.Status, Version: row.Version,
		Data: row.State, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, ExpiresAt: row.ExpiresAt.Time,
	}, nil
}

// SaveGame implements Store.
func (p *Postgres) SaveGame(ctx context.Context, rec GameRecord, action *GameAction) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	if err := q.UpdateGame(ctx, db.UpdateGameParams{
		Code: rec.Code, Status: rec.Status, Version: rec.Version, State: rec.Data,
		UpdatedAt: ts(rec.UpdatedAt), ExpiresAt: ts(rec.ExpiresAt),
	}); err != nil {
		return err
	}
	if action != nil {
		cmd := action.Command
		if len(cmd) == 0 {
			cmd = []byte("{}")
		}
		if err := q.InsertGameAction(ctx, db.InsertGameActionParams{
			GameCode: action.GameCode, Version: action.Version, PlayerID: action.PlayerID,
			ClientSeq: int64(action.ClientSeq), Command: cmd, CreatedAt: ts(action.CreatedAt),
		}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// DeleteExpired implements Store.
func (p *Postgres) DeleteExpired(ctx context.Context, now time.Time) error {
	if err := p.queries.DeleteExpiredGames(ctx, ts(now)); err != nil {
		return err
	}
	return p.queries.DeleteExpiredSessions(ctx, ts(now))
}
