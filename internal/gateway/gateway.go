package gateway

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/duddy57/sperium/gen/sperium/identity/v1/identityv1connect"
	"github.com/duddy57/sperium/internal/plataform/authn"
)

type API struct {
	log     *slog.Logger
	orgs    identityv1connect.OrganizationServiceClient
	members identityv1connect.MembersServiceClient
	tokens *authn.Signer
}

func New(log *slog.Logger, orgs identityv1connect.OrganizationServiceClient, members identityv1connect.MembersServiceClient, tokens *authn.Signer) *API {
	return &API{
		log:     log,
		orgs:    orgs,
		members: members,
		tokens: tokens,
	}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/organizations", a.identify(a.createOrganization))
	mux.HandleFunc("GET /v1/organizations/{id}", a.identify(a.getOrganization))

	mux.HandleFunc("GET /v1/organizations/{org}/members", a.identify(a.listMembers))
	mux.HandleFunc("POST /v1/organizations/{org}/members", a.identify(a.addMember))

	return a.observe(mux)
}

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid body: %w", err)
	}
	if dec.More() {
		return errors.New("invalid body: one JSON object, and nothing after it")
	}
	return nil
}

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
