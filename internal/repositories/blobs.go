package repositories

import (
	"context"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type Blob struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	Digest string `index:"ix_blobs_digest,unique"`
	Size   int64
}

func (Blob) TableName() string { return "blobs" }

func NewBlob(digest string, size int64) *Blob {
	now := time.Now()
	return &Blob{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Digest:    digest,
		Size:      size,
	}
}

type BlobFilter struct {
	id     *uuid.UUID
	digest *string
}

func NewBlobFilter() *BlobFilter {
	return &BlobFilter{}
}

func (f *BlobFilter) clone() *BlobFilter {
	cloned := *f
	return &cloned
}

func (f *BlobFilter) ById(id uuid.UUID) *BlobFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *BlobFilter) HasId() bool {
	return f.id != nil
}

func (f *BlobFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *BlobFilter) ByDigest(digest string) *BlobFilter {
	cloned := f.clone()
	cloned.digest = &digest
	return cloned
}

func (f *BlobFilter) HasDigest() bool {
	return f.digest != nil
}

func (f *BlobFilter) GetDigest() string {
	return pointer.DerefOrZero(f.digest)
}

type BlobRepository interface {
	Single(ctx context.Context, filter *BlobFilter) (*Blob, error)
	First(ctx context.Context, filter *BlobFilter) (*Blob, error)
	List(ctx context.Context, filter *BlobFilter) ([]*Blob, int, error)
	Insert(blob *Blob) error
	Delete(blob *Blob) error
}
