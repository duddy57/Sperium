package gateway

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/duddy57/sperium/gen/sperium/identity/v1/identityv1connect"
)

type API struct {
	log     *slog.Logger
	orgs    identityv1connect.OrganizationServiceClient
	members identityv1connect.MembersServiceClient
}

func New(log *slog.Logger, orgs identityv1connect.OrganizationServiceClient, members identityv1connect.MembersServiceClient) *API {
	return &API{
		log:     log,
		orgs:    orgs,
		members: members,
	}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/organizations", a.createOrganization)
	mux.HandleFunc("GET /v1/organizations/{id}", a.getOrganization)

	mux.HandleFunc("GET /v1/organizations/{org}/members", a.listMembers)
	mux.HandleFunc("POST /v1/organizations/{org}/members", a.addMember)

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
