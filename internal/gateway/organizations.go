package gateway

import (
	"net/http"
	"time"

	"connectrpc.com/connect"
	identityv1 "github.com/duddy57/sperium/gen/sperium/identity/v1"
)

type organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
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
	respond(w, http.StatusCreated, publicOrganization(res.GetOrganization()))
}

func (a *API) getOrganization(w http.ResponseWriter, r *http.Request) {
	req := &identityv1.GetOrganizationRequest{Id: r.PathValue("id")}
	res, err := a.orgs.GetOrganization(r.Context(), req)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	respond(w, http.StatusOK, map[string]any{
		"organization": publicOrganization(res.Organization),
	})
}

func publicOrganization(o *identityv1.OrganizationResponse) organization {
	return organization{
		ID:        o.GetId(),
		Name:      o.GetName(),
		Slug:      o.GetSlug(),
		CreatedAt: o.GetCreatedAt().AsTime(),
	}
}
