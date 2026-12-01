package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/pqrad1se/medbooking/internal/domain"
)

// DBTX реализуют и *pgxpool.Pool, и pgx.Tx.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
}

const (
	defaultLimit = 20
	maxLimit     = 100
)

func mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.NewError(domain.ErrAlreadyExists, "duplicate value violates %s", pgErr.ConstraintName)
		case "23503":
			return domain.NewError(domain.ErrConflict, "related records exist (%s)", pgErr.ConstraintName)
		case "23514", "22P02":
			return domain.NewError(domain.ErrInvalidInput, "%s", pgErr.Message)
		}
	}
	return fmt.Errorf("database error: %w", err)
}

// checkID отсекает строки, которые не являются UUID, до запроса в базу:
// pgx всё равно не смог бы передать такое значение в параметр типа uuid.
func checkID(ids ...string) error {
	for _, id := range ids {
		var u pgtype.UUID
		if err := u.Scan(id); err != nil {
			return domain.NewError(domain.ErrInvalidInput, "invalid id %q", id)
		}
	}
	return nil
}

func normalizePage(limit, offset int) (int, int) {
	if limit <= 0 || limit > maxLimit {
		limit = defaultLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func WithTx(ctx context.Context, db DBTX, fn func(tx pgx.Tx) error) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func toPgTime(d time.Duration) pgtype.Time {
	return pgtype.Time{Microseconds: d.Microseconds(), Valid: true}
}

func fromPgTime(t pgtype.Time) time.Duration {
	return time.Duration(t.Microseconds) * time.Microsecond
}
