package repositories

import (
	"context"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type Manifest struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	RepositoryID uuid.UUID `index:"ix_manifests_repository_id_digest,unique"`
	Repository   linq.ManyToOne[Repository]
	BlobID       uuid.UUID
	Blob         linq.ManyToOne[Blob]

	Digest    string `index:"ix_manifests_repository_id_digest,unique"`
	MediaType string
}

func (Manifest) TableName() string { return "manifests" }

func NewManifest(repositoryID uuid.UUID, blobID uuid.UUID, digest string, mediaType string) *Manifest {
	now := time.Now()
	return &Manifest{
		ID:           uuid.New(),
		CreatedAt:    now,
		UpdatedAt:    now,
		RepositoryID: repositoryID,
		BlobID:       blobID,
		Digest:       digest,
		MediaType:    mediaType,
	}
}

type ManifestFilter struct {
	id           *uuid.UUID
	repositoryId *uuid.UUID
	blobId       *uuid.UUID
	digest       *string
}

func NewManifestFilter() *ManifestFilter {
	return &ManifestFilter{}
}

func (f *ManifestFilter) clone() *ManifestFilter {
	cloned := *f
	return &cloned
}

func (f *ManifestFilter) ById(id uuid.UUID) *ManifestFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *ManifestFilter) HasId() bool {
	return f.id != nil
}

func (f *ManifestFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *ManifestFilter) ByBlobId(id uuid.UUID) *ManifestFilter {
	cloned := f.clone()
	cloned.blobId = &id
	return cloned
}

func (f *ManifestFilter) HasBlobId() bool {
	return f.blobId != nil
}

func (f *ManifestFilter) GetBlobId() uuid.UUID {
	return pointer.DerefOrZero(f.blobId)
}

func (f *ManifestFilter) ByRepositoryId(id uuid.UUID) *ManifestFilter {
	cloned := f.clone()
	cloned.repositoryId = &id
	return cloned
}

func (f *ManifestFilter) HasRepositoryId() bool {
	return f.repositoryId != nil
}

func (f *ManifestFilter) GetRepositoryId() uuid.UUID {
	return pointer.DerefOrZero(f.repositoryId)
}

func (f *ManifestFilter) ByDigest(digest string) *ManifestFilter {
	cloned := f.clone()
	cloned.digest = &digest
	return cloned
}

func (f *ManifestFilter) HasDigest() bool {
	return f.digest != nil
}

func (f *ManifestFilter) GetDigest() string {
	return pointer.DerefOrZero(f.digest)
}

type ManifestRepository interface {
	Single(ctx context.Context, filter *ManifestFilter) (*Manifest, error)
	First(ctx context.Context, filter *ManifestFilter) (*Manifest, error)
	List(ctx context.Context, filter *ManifestFilter) ([]*Manifest, int, error)
	Insert(manifest *Manifest) error
	Delete(manifest *Manifest) error
}
