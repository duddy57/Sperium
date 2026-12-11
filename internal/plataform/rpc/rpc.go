package rpc

import (
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/duddy57/sperium/internal/plataform/authn"
)

const DefaultTimeout = 2 * time.Second

func HandlerOptions(log *slog.Logger, tokens *authn.Verifier) connect.HandlerOption {
	return connect.WithHandlerOptions(
		connect.WithInterceptors(requestID(), authenticate(log, tokens), logging(log)),

		recovered(log),
	)
}

func NewClient[T any](
	newClient func(connect.HTTPClient, string, ...connect.ClientOption) T, baseURL string, log *slog.Logger,
) T {
	return newClient(httpClient, baseURL, connect.WithInterceptors(requestID(), bearer(), logging(log), deadline(DefaultTimeout)))
}

var httpClient = newHTTPClient()

func newHTTPClient() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Protocols = new(http.Protocols)
	t.Protocols.SetUnencryptedHTTP2(true)
	return &http.Client{
		Transport: t,
	}
}
