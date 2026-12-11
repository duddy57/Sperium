package identity

import (
	"connectrpc.com/connect"
	"github.com/duddy57/sperium/gen/sperium/identity/v1/identityv1connect"
	"github.com/duddy57/sperium/internal/plataform/server"
)

func Mount(srv *server.Server, orgs Store, members MemberStore, opts connect.HandlerOption) {
	srv.Handle(identityv1connect.NewOrganizationServiceHandler(NewHandler(orgs), opts))
	srv.Handle(identityv1connect.NewMembersServiceHandler(NewMemberHandler(members), opts))
}
