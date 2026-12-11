package identity

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"uuid"

	identityv1 "github.com/duddy57/sperium/gen/sperium/identity/v1"
	"github.com/duddy57/sperium/internal/identity/db"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var ErrMemberExists = errors.New("member already exists")

type Member struct {
	ID        uuid.UUID
	Email     string
	Role      string // the role's name
	CreatedAt time.Time
}

type MemberStore interface {
	ListMember(ctx context.Context) ([]Member, error)
	AddMember(ctx context.Context, req *identityv1.AddMemberRequest) (Member, error)
}

type MemberHandler struct {
	store *PostgresStore
	log   *slog.Logger
}

func NewMemberHandler(store *PostgresStore, log *slog.Logger) *MemberHandler {
	return &MemberHandler{store: store}
}

func (h *MemberHandler) AddMember(ctx context.Context, req *identityv1.AddMemberRequest) (*identityv1.AddMemberResponse, error) {
	panic("Not implemented")
}

func (h *MemberHandler) ListMember(
	ctx context.Context, req *identityv1.ListMemberRequest,
) (*identityv1.ListMemberResponse, error) {
	var rows []db.Member
	err := tenant.
	
	members, err := h.store.ListMember(ctx)
	if err != nil {
		return nil, coded(err)
	}
	res := &identityv1.ListMemberResponse{}
	for _, m := range members {
		res.Members = append(res.Members, memberToProto(m))
	}
	return res, nil
}

func memberToProto(m Member) *identityv1.Member {
	return &identityv1.Member{
		Id:        m.ID.String(),
		Email:     m.Email,
		Role:      m.Role,
		CreatedAt: timestamppb.New(m.CreatedAt),
	}
}
