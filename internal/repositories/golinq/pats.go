package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type PatRepository struct {
	session *linq.Session
}

func NewPatRepository(session *linq.Session) *PatRepository {
	return &PatRepository{session: session}
}

func (r *PatRepository) query(filter *repositories.PatFilter) linq.Set[repositories.Pat] {
	query := r.session.Source[repositories.Pat]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.Pat) bool { return row.ID == id })
	}

	if filter.HasUserId() {
		userId := filter.GetUserId()
		query = query.Where(func(row repositories.Pat) bool { return row.UserID == userId })
	}

	return query
}

func (r *PatRepository) First(ctx context.Context, filter *repositories.PatFilter) (*repositories.Pat, error) {
	pat, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return pat, nil
}

func (r *PatRepository) Single(ctx context.Context, filter *repositories.PatFilter) (*repositories.Pat, error) {
	pat, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if pat == nil {
		return nil, apiError.ErrApiPatNotFound
	}

	return pat, nil
}

func (r *PatRepository) List(ctx context.Context, filter *repositories.PatFilter) ([]*repositories.Pat, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *PatRepository) Insert(pat *repositories.Pat) error {
	return r.session.Add(pat)
}

func (r *PatRepository) Delete(pat *repositories.Pat) error {
	return r.session.Remove(pat)
}
