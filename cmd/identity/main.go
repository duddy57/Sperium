package main

import (
	"context"
	"fmt"

	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/duddy57/sperium/internal/identity"
	"github.com/duddy57/sperium/internal/plataform/authn"
	"github.com/duddy57/sperium/internal/plataform/config"
	"github.com/duddy57/sperium/internal/plataform/logs"
	"github.com/duddy57/sperium/internal/plataform/postgres"
	"github.com/duddy57/sperium/internal/plataform/rpc"
	"github.com/duddy57/sperium/internal/plataform/server"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Fprintln(os.Stderr, "identity: ", err)
		os.Exit(1)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "identity: ", err)
		os.Exit(1)
	}
}

func run() error {
	log := logs.New("identity")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	//
	dsnDb := config.String("DATABASE_URL",
		"postgres://postgres:postgres@localhost:5432/identity?sslmode=disable")
	//        dsnRedis := config.String("REDIS_URL",
	//            "redis://localhost:6379")
	//
	pool, err := postgres.Open(ctx, dsnDb, "identity")
	if err != nil {
		return err
	}
	defer pool.Close()
	//        postgres.RegisterPoolMetrics(pool)
	//
	//        redisClient, err := redis.Connect(dsnRedis)
	//        if err != nil {
	//            return err
	//        }
	//        redis.RegisterRedisMetrics(redisClient.PoolStats())
	//

	srv := server.New(log)
	srv.AddCheck("postgres", pool.Ping)

	store := identity.NewPostgresStore(pool)
	tokens := authn.NewVerifier(authn.NewRemote(
		config.MustString("JWKS_URL"),
		log,
	))

	// orgs := identity.NewHandler(store)
	// srv.Handle(identityv1connect.NewOrganizationServiceHandler(orgs, rpc.HandlerOptions(log)))
	// members := identity.NewMemberHandler(store, log)
	// srv.Handle(identityv1connect.NewMembersServiceHandler(members, rpc.HandlerOptions(log)))
	//

	identity.Mount(srv, store, store, rpc.HandlerOptions(log, tokens))

	return srv.Run(ctx, config.String("IDENTITY_PORT", "8081"), config.Duration("SHUTDOWN_TIMEOUT", 10*time.Second))

}
