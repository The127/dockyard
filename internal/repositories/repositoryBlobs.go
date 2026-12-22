package repositories

import (
	"context"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type RepositoryBlob struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	RepositoryID uuid.UUID `index:"ix_repository_blobs_repository_id_blob_id,unique"`
	Repository   linq.ManyToOne[Repository]
	BlobID       uuid.UUID `index:"ix_repository_blobs_repository_id_blob_id,unique"`
	Blob         linq.ManyToOne[Blob]
}

func (RepositoryBlob) TableName() string { return "repository_blobs" }

func NewRepositoryBlob(repositoryID uuid.UUID, blobID uuid.UUID) *RepositoryBlob {
	now := time.Now()
	return &RepositoryBlob{
		ID:           uuid.New(),
		CreatedAt:    now,
		UpdatedAt:    now,
		RepositoryID: repositoryID,
		BlobID:       blobID,
	}
}

type RepositoryBlobFilter struct {
	id           *uuid.UUID
	blobId       *uuid.UUID
	repositoryId *uuid.UUID
}

func NewRepositoryBlobFilter() *RepositoryBlobFilter {
	return &RepositoryBlobFilter{}
}

func (f *RepositoryBlobFilter) clone() *RepositoryBlobFilter {
	cloned := *f
	return &cloned
}

func (f *RepositoryBlobFilter) ById(id uuid.UUID) *RepositoryBlobFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *RepositoryBlobFilter) HasId() bool {
	return f.id != nil
}

func (f *RepositoryBlobFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *RepositoryBlobFilter) ByBlobId(id uuid.UUID) *RepositoryBlobFilter {
	cloned := f.clone()
	cloned.blobId = &id
	return cloned
}

func (f *RepositoryBlobFilter) HasBlobId() bool {
	return f.blobId != nil
}

func (f *RepositoryBlobFilter) GetBlobId() uuid.UUID {
	return pointer.DerefOrZero(f.blobId)
}

func (f *RepositoryBlobFilter) ByRepositoryId(id uuid.UUID) *RepositoryBlobFilter {
	cloned := f.clone()
	cloned.repositoryId = &id
	return cloned
}

func (f *RepositoryBlobFilter) HasRepositoryId() bool {
	return f.repositoryId != nil
}

func (f *RepositoryBlobFilter) GetRepositoryId() uuid.UUID {
	return pointer.DerefOrZero(f.repositoryId)
}

type RepositoryBlobRepository interface {
	Single(ctx context.Context, filter *RepositoryBlobFilter) (*RepositoryBlob, error)
	First(ctx context.Context, filter *RepositoryBlobFilter) (*RepositoryBlob, error)
	List(ctx context.Context, filter *RepositoryBlobFilter) ([]*RepositoryBlob, int, error)
	Insert(repositoryBlob *RepositoryBlob) error
	Delete(repositoryBlob *RepositoryBlob) error
}
