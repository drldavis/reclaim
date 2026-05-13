package service

import (
	"context"
	"fmt"
	"log/slog"

	clerkuser "github.com/clerk/clerk-sdk-go/v2/user"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
)

type UserService struct {
	q *store.Queries
}

func NewUserService(q *store.Queries) *UserService {
	return &UserService{q: q}
}

type MeResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Company string `json:"company"`
}

func (s *UserService) GetMe(ctx context.Context, tenantID, userID string) (*MeResponse, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid userID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	user, err := s.q.GetUser(ctx, uid)
	if err != nil {
		return nil, ErrNotFound
	}
	tenant, err := s.q.GetTenant(ctx, tid)
	if err != nil {
		return nil, ErrNotFound
	}

	return &MeResponse{
		ID:      uuid.UUID(user.ID.Bytes).String(),
		Name:    user.Name,
		Email:   user.Email,
		Company: tenant.Name,
	}, nil
}

func (s *UserService) UpdateMe(ctx context.Context, tenantID, userID, clerkUserID, name string) (*MeResponse, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid userID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	user, err := s.q.UpdateUserName(ctx, &store.UpdateUserNameParams{
		ID:       uid,
		TenantID: tid,
		Name:     name,
	})
	if err != nil {
		return nil, ErrNotFound
	}

	tenant, err := s.q.GetTenant(ctx, tid)
	if err != nil {
		return nil, ErrNotFound
	}

	if _, err := clerkuser.Update(ctx, clerkUserID, &clerkuser.UpdateParams{
		FirstName: &name,
	}); err != nil {
		slog.Warn("clerk name sync failed", "clerkUserID", clerkUserID, "error", err)
	}

	return &MeResponse{
		ID:      uuid.UUID(user.ID.Bytes).String(),
		Name:    user.Name,
		Email:   user.Email,
		Company: tenant.Name,
	}, nil
}
