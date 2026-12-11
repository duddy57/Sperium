package tenant

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestInTxFailsClosed(t *testing.T) {
	ran := false
	err := InTx(t.Context(), nil, func(tx pgx.Tx) error {
		ran = true
		return nil
	})

	if !errors.Is(err, ErrNoTenant) || ran {
		t.Fatalf("got %w, ran %w, want ErrNoTenant and nothing run", err, ran)
	}
}
