package authn

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)



const (
	issuer   = "sperium-gateway"
	audience = "sperium-services"
	TTL      = 60 * time.Second
	leeway   = 5 * time.Second
)

type payload struct {
	jwt.RegisteredClaims
	Tenant      string   `json:"tenant,omitempty"`
	Permissions []string `json:"permissions"`
}

type Signer struct {
	key ed25519.PrivateKey
	kid string
	now func() time.Time
}

type KeySource interface {
	Key(ctx context.Context, kid string) (ed25519.PublicKey, error)
}

type Verifier struct {
	keys   KeySource
	parser *jwt.Parser
}

func (s *Signer) Keys() Keys {
	return Keys{s.kid: public(s.key)}
}
func (s *Signer) Sign(c Claims) (string, error) {
	now := s.now()
	p := payload{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			Subject:   c.Subject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TTL)),
		},
		Permissions: append([]string{}, c.Permissions...),
	}

	if c.Tenant != uuid.Nil() {
		p.Tenant = c.Tenant.String()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, p)
	token.Header["kid"] = s.kid
	return token.SignedString(s.key)
}
func NewVerifier(keys KeySource) *Verifier {
	return &Verifier{
		keys: keys,
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{"EdDSA"}),
			jwt.WithIssuer(issuer),
			jwt.WithAudience(audience),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
			jwt.WithLeeway(leeway),
		),
	}
}
func NewSigner(key ed25519.PrivateKey) *Signer {
	return &Signer{key: key, kid: KeyID(public(key)),  now: time.Now}
}
func (v *Verifier) Verify(ctx context.Context, token string) (Claims, error) {
	var p payload

	_, err := v.parser.ParseWithClaims(token, &p, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)

		return v.keys.Key(ctx, kid)
	})
	if err != nil {
		return Claims{}, err
	}

	c := Claims{
		Subject:     p.Subject,
		Permissions: p.Permissions,
	}

	if p.Tenant != "" {
		if c.Tenant, err = uuid.Parse(p.Tenant); err != nil {
			return Claims{}, fmt.Errorf("token: tenant: %w", err)
		}
	}

	return c, nil
}
