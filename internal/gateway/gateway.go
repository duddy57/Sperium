package gateway

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
	identityv1 "github.com/duddy57/sperium/gen/sperium/identity/v1"
	"github.com/duddy57/sperium/gen/sperium/identity/v1/identityv1connect"
)

type API struct {
	log *slog.Logger
	orgs identityv1connect.OrganizationServiceClient
}

func New(log *slog.Logger, orgs identityv1connect.OrganizationServiceClient) *API {
	return &API {
	log: log,
	orgs: orgs,
	}
}

func (a *API) Handler() http.Handler {
mux := http.NewServeMux()
mux.HandleFunc("POST /v1/organizations", a.createOrganization)
mux.HandleFunc("GET /v1/organizations", a.getOrganization)

return a.observe(mux)
}


func (a *API) createOrganization(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}

	if err := decode(w, r, &in); err != nil {
		a.fail(w, r, connect.NewError(connect.CodeInvalidArgument, err))
		return
	}

	req := &identityv1.CreateOrganizationRequest{
		Name: in.Name,
		Slug: in.Slug,
	}

	res, err := a.orgs.CreateOrganization(r.Context(), req)
	if err != nil {
		a.fail(w, r, connect.NewError(connect.CodeInvalidArgument, err))
		return
	}

	w.Header().Set("Location", "/v1/organizations/"+res.GetOrganization().GetId())
	respond(w, http.StatusCreated, public(res.GetOrganization()))
}

func (a *API) getOrganization(w http.ResponseWriter, r *http.Request) {}

type organization struct {
ID string `json:"id"`
Name string `json:"name"`
Slug string `json:"slug"`
CreatedAt time.Time `json:"created_at"`
}

func public(o *identityv1.OrganizationResponse) organization {
	return organization{
		ID: o.GetId(),
		Name: o.GetName(),
		Slug: o.GetSlug(),
		CreatedAt: o.GetCreatedAt().AsTime(),
	}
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
