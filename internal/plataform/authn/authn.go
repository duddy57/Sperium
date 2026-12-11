package authn

import (
	"context"
	"uuid"
)

type Claims struct {
	Tenant      uuid.UUID
	Subject     string
	Permissions []string
}

type tokenKey struct{}

func WithToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenKey{}, token)
}
func Token(ctx context.Context) string {
	token, _ := ctx.Value(tokenKey{}).(string)
	return token
}
