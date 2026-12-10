package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestConnect_Errors(t *testing.T) {
	ctx := context.Background()

	t.Run("invalid DSN", func(t *testing.T) {
		pool, err := Open(ctx, "postgres://invalid uri:::", "teste_service")
		assert.Error(t, err)
		assert.Nil(t, pool)
		assert.Contains(t, err.Error(), "failed to parse dsn")
	})

	t.Run("unreachable connection error", func(t *testing.T) {
		ctxTimeout, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()

		pool, err := Open(ctxTimeout, "postgres://postgres:postgres@127.0.0.1:59999/testdb?sslmode=disable", "teste_service")
		assert.Error(t, err)
		assert.Nil(t, pool)
	})
}

func TestConnect_Success_And_Metrics(t *testing.T) {
	ctx := context.Background()
	pgContainer, err := tcpostgres.Run(ctx, "postgres:18.7-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Skipf("skipping testcontainer test: %v", err)
	}
	defer func() {
		_ = pgContainer.Terminate(ctx)
	}()

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := Open(ctx, connStr, "teste_service" )
	require.NoError(t, err)
	require.NotNil(t, pool)
	defer pool.Close()

	assert.NoError(t, pool.Ping(ctx))
}
