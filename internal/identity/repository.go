package identity

import (
	"context"
	"errors"
	"uuid"

	"github.com/duddy57/sperium/internal/identity/db"
	"github.com/duddy57/sperium/internal/plataform/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	db *pgxpool.Pool
	q  *db.Queries
}

const (
	uniqueViolation   = "23505"
	foreigKeyViolatio = "23503"
)

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{db: pool, q: db.New(pool)}
}

func (s *PostgresStore) Create(ctx context.Context, org Organization) error {
	err := s.q.CreateOrganization(ctx, db.CreateOrganizationParams(org))
	if pgCode(err) == uniqueViolation {
		return ErrSlugTaken
	}

	return nil

}

func (s *PostgresStore) Get(ctx context.Context, id uuid.UUID) (Organization, error) {
	row, err := s.q.GetOrganization(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Organization{}, ErrNotFound
	}

	return Organization(row), nil
}

// func (s *PostgresStore) AddMember(ctx context.Context, email, role string) (Member, error) {
// 	org, ok := tenant.From(ctx)
// 	if !ok {
// 		return Member{}, tenant.ErrNoTenant
// 	}
//
// 	row, err := s.q.AddMember(ctx, db.AddMemberParams{
// 		TenantID: org,
// 		Email:    email,
// 		Role:     role,
// 	})
// 	if err != nil {
// 		return Member{}, ErrNotFound
// 	}
//
// 	return Member(row), nil
//
// }

func (s *PostgresStore) ListMember(ctx context.Context) ([]Member, error) {
	org, ok := tenant.From(ctx)
	if !ok {
		return nil, tenant.ErrNoTenant
	}
	rows, err := s.q.ListMembers(ctx, org)

	members := make([]Member, 0, len(rows))
	for _, row := range rows {
		members = append(members, Member(row))
	}

	return members, err

}

func pgCode(err error) string {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code
	}
	return ""
}
