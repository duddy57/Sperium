package main

import (
	"context"
	"fmt"

	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/duddy57/sperium/gen/sperium/identity/v1/identityv1connect"
	"github.com/duddy57/sperium/internal/gateway"
	"github.com/duddy57/sperium/internal/plataform/authn"
	"github.com/duddy57/sperium/internal/plataform/config"
	"github.com/duddy57/sperium/internal/plataform/logs"
	"github.com/duddy57/sperium/internal/plataform/rpc"
	"github.com/duddy57/sperium/internal/plataform/server"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Fprintln(os.Stderr, "gateway: ", err)
		os.Exit(1)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gateway: ", err)
		os.Exit(1)
	}
}

func run() error {
	log := logs.New("gateway")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	orgs := rpc.NewClient(identityv1connect.NewOrganizationServiceClient, "localhost:8081", log)
	members := rpc.NewClient(identityv1connect.NewMembersServiceClient, "localhost:8081", log)
	key := authn.NewKey()
	if key, err := authn.ParseKey(config.MustString("TOKEN_SIGNING_KEY")); err != nil {
		return err
	}

	tokens := authn.NewSigner(key)


	srv := server.New(log)

	srv.Handle("GET "+authn.JWKSPath, tokens.Keys())

	srv.Handle("/v1/", gateway.New(
	log,
	orgs,
	members,
	tokens,
	).Handler())

	return srv.Run(ctx, config.String("GATEWAY_PORT", "8080"), config.Duration("SHUTDOWN_TIMEOUT", 10*time.Second))
}
