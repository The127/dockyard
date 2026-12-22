package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type FileRepository struct {
	session *linq.Session
}

func NewFileRepository(session *linq.Session) *FileRepository {
	return &FileRepository{session: session}
}

func (r *FileRepository) query(filter *repositories.FileFilter) linq.Set[repositories.File] {
	query := r.session.Source[repositories.File]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.File) bool { return row.ID == id })
	}

	if filter.HasDigest() {
		digest := filter.GetDigest()
		query = query.Where(func(row repositories.File) bool { return row.Digest == digest })
	}

	return query
}

func (r *FileRepository) First(ctx context.Context, filter *repositories.FileFilter) (*repositories.File, error) {
	file, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return file, nil
}

func (r *FileRepository) Single(ctx context.Context, filter *repositories.FileFilter) (*repositories.File, error) {
	file, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if file == nil {
		return nil, apiError.ErrApiFileNotFound
	}

	return file, nil
}

func (r *FileRepository) List(ctx context.Context, filter *repositories.FileFilter) ([]*repositories.File, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *FileRepository) Insert(file *repositories.File) error {
	return r.session.Add(file)
}

func (r *FileRepository) Delete(file *repositories.File) error {
	return r.session.Remove(file)
}
