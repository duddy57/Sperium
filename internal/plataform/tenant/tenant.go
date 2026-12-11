package tenant

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNoTenant = errors.New("tenant: no tenant in context")

type key struct{}

func With(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, key{}, id)
}

func From(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(key{}).(uuid.UUID)
	return id, ok && id != uuid.Nil()
}

func InTx(ctx context.Context, db *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	id, ok := From(ctx)
	if !ok {
		return ErrNoTenant
	}

	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		const set = "SELECT set_config('app.tenant_id', $1, true)"

		if _, err := tx.Exec(ctx, set, id.String()); err != nil {
			return fmt.Errorf("tenant: %w", err)
		}
		return fn(tx)
	})
}
