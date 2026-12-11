package rpc

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"connectrpc.com/connect"
	"github.com/duddy57/sperium/internal/plataform/authn"
	"github.com/duddy57/sperium/internal/plataform/tenant"
)

const (
	headerAuthorization = "Authorization"
	bearerPrefix        = "Bearer "
)
var errNoCaller = errors.New("no service token")

func authenticate(log *slog.Logger, tokens *authn.Verifier) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			token, ok := strings.CutPrefix(req.Header().Get(headerAuthorization), bearerPrefix)
			if !ok {
				return nil, refuse(ctx, log, req, errors.New("no token"))
			}

			claims, err := tokens.Verify(ctx, token)
			if err != nil {
				return nil, refuse(ctx, log, req, err)
			}

			ctx = authn.WithToken(authn.With(ctx, claims), token)
			ctx = tenant.With(ctx, claims.Tenant)

			return next(ctx, req)
		}
	}
}

func bearer() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if token := authn.Token(ctx); token != "" {
				req.Header().Set(headerAuthorization, bearerPrefix+token)
			}
			return next(ctx, req)
		}
	}
}

func refuse(ctx context.Context, log *slog.Logger, spec connect.Spec, why error) error {
	log.WarnContext(ctx, "rpc refused", "procedure", spec.Procedure,
		"why", why.Error(), "request_id", RequestID(ctx))
	if errors.Is(why, errNoCaller) {
		return connect.NewError(connect.CodeUnauthenticated,
			errors.New("only our own services may call this"))
	}
	if errors.Is(why, authn.ErrNotACaller) {
		return connect.NewError(connect.CodePermissionDenied, errors.New("this service may not call this"))
	}
	if errors.Is(why, authn.ErrNoKeys) {
		return connect.NewError(connect.CodeUnavailable, errors.New("can't check tokens right now"))
	}
	return connect.NewError(connect.CodeUnauthenticated, errors.New("a valid internal token is required"))
}
