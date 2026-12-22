package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type UserRepository struct {
	session *linq.Session
}

func NewUserRepository(session *linq.Session) *UserRepository {
	return &UserRepository{session: session}
}

func (r *UserRepository) query(filter *repositories.UserFilter) linq.Set[repositories.User] {
	query := r.session.Source[repositories.User]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.User) bool { return row.ID == id })
	}

	if filter.HasTenantId() {
		tenantId := filter.GetTenantId()
		query = query.Where(func(row repositories.User) bool { return row.TenantID == tenantId })
	}

	if filter.HasSubject() {
		subject := filter.GetSubject()
		query = query.Where(func(row repositories.User) bool { return row.Subject == subject })
	}

	return query
}

func (r *UserRepository) First(ctx context.Context, filter *repositories.UserFilter) (*repositories.User, error) {
	user, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return user, nil
}

func (r *UserRepository) Single(ctx context.Context, filter *repositories.UserFilter) (*repositories.User, error) {
	user, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apiError.ErrApiUserNotFound
	}

	return user, nil
}

func (r *UserRepository) List(ctx context.Context, filter *repositories.UserFilter) ([]*repositories.User, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *UserRepository) Insert(user *repositories.User) error {
	return r.session.Add(user)
}

func (r *UserRepository) Delete(user *repositories.User) error {
	return r.session.Remove(user)
}
