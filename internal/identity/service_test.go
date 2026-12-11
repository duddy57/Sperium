package identity

import (
	"log/slog"
	"testing"

	"github.com/duddy57/sperium/internal/plataform/authn"
	"github.com/duddy57/sperium/internal/plataform/rpc"
	"github.com/duddy57/sperium/internal/plataform/server"
)

func TestEveryCallNeedsToken(t *testing.T) {
log := slog.New(slog.DiscardHandler)
srv := server.New(log)
Mount(srv, nil, nil, rpc.HandlerOptions(log, authn.NewVerifier(authn.Keys{})))


}
