package gateway

import (
	"errors"
	"net/http"
	"uuid"

	"connectrpc.com/connect"
	"github.com/duddy57/sperium/internal/plataform/authn"
)

const anonymous = "anonymous"

func (a *API) identify(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := authn.Claims{Subject: anonymous}
		if org := r.PathValue("org"); org != "" {
			id, err := uuid.Parse(org)
			if err != nil {
				err = errors.New("the organization on the path must be a UUID")
				a.fail(w, r, connect.NewError(connect.CodeInvalidArgument, err))
				return
			}

			claims.Tenant = id
		}
		token, err := a.tokens.Sign(claims)
		if err != nil {
			a.fail(w, r, err)
			return
		}

		next(w, r.WithContext(authn.WithToken(r.Context(), token)))
	}
}
