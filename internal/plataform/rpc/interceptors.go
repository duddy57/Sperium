package rpc

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"connectrpc.com/connect"
	"github.com/duddy57/sperium/internal/plataform/tenant"
)

func requestID() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			id := cmp.Or(req.Header().Get(HeaderRequestID), RequestID(ctx))
			if id == "" {
				id = NewRequestID()
			}
			req.Header().Set(HeaderRequestID, id)
			return next(WithRequestID(ctx, id), req)
		}
	}
}

func logging(log *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			res, err := next(ctx, req)
			code, failed := classify(err)
			attrs := []any{
				"procedure", req.Spec().Procedure,
				"code", code,
				"ms", time.Since(start).Milliseconds(),
				"request_id", RequestID(ctx),
			}

			if id, ok := tenant.From(ctx); ok {
				attrs = append(attrs, "tenant", id)
			}
			server := !req.Spec().IsClient
			switch {
			case failed:
				log.ErrorContext(ctx, "rpc failed", append(attrs, "err", err.Error())...)
			case server:
				log.InfoContext(ctx, "rpc", attrs...)
			}
			if server && code == connect.CodeInternal.String() {
				err = internal()
			}

			if server && errors.Is(err, context.DeadlineExceeded) {
				err = connect.NewError(connect.CodeDeadlineExceeded, err)
			}
			return res, err
		}
	}
}

func classify(err error) (code string, failed bool) {
	switch c := connect.CodeOf(err); {
	case err == nil:
		return "ok", false
	case errors.Is(err, context.Canceled):
		return connect.CodeCanceled.String(), false
	case errors.Is(err, context.DeadlineExceeded):
		return connect.CodeDeadlineExceeded.String(), true
	case c == connect.CodeUnknown, c == connect.CodeInternal:
		return connect.CodeInternal.String(), true
	case c == connect.CodeUnavailable, c == connect.CodeDeadlineExceeded:
		return c.String(), true
	default:
		return c.String(), false
	}
}

func internal() error {
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

func recovered(log *slog.Logger) connect.HandlerOption {
	return connect.WithRecover(func(ctx context.Context, spec connect.Spec, _ http.Header, p any) error {
		log.ErrorContext(ctx, "panic",
			"procedure", spec.Procedure,
			"panic", fmt.Sprint(p),
			"stack", string(debug.Stack()),
			"request_id", RequestID(ctx),
		)
		return internal()
	})
}

func deadline(d time.Duration) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			ctx, cancel := context.WithTimeout(ctx, d)
			defer cancel()
			return next(ctx, req)
		}
	}
}
