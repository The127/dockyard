package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type TenantRepository struct {
	session *linq.Session
}

func NewTenantRepository(session *linq.Session) *TenantRepository {
	return &TenantRepository{session: session}
}

func (r *TenantRepository) query(filter *repositories.TenantFilter) linq.Set[repositories.Tenant] {
	query := r.session.Source[repositories.Tenant]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.Tenant) bool { return row.ID == id })
	}

	if filter.HasSlug() {
		slug := filter.GetSlug()
		query = query.Where(func(row repositories.Tenant) bool { return row.Slug == slug })
	}

	return query
}

func (r *TenantRepository) First(ctx context.Context, filter *repositories.TenantFilter) (*repositories.Tenant, error) {
	tenant, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return tenant, nil
}

func (r *TenantRepository) Single(ctx context.Context, filter *repositories.TenantFilter) (*repositories.Tenant, error) {
	tenant, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, apiError.ErrApiTenantNotFound
	}

	return tenant, nil
}

func (r *TenantRepository) List(ctx context.Context, filter *repositories.TenantFilter) ([]*repositories.Tenant, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *TenantRepository) Insert(tenant *repositories.Tenant) error {
	return r.session.Add(tenant)
}

func (r *TenantRepository) Delete(tenant *repositories.Tenant) error {
	return r.session.Remove(tenant)
}
