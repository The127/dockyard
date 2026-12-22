package database

import (
	"context"

	"github.com/the127/dockyard/internal/repositories"
)

type Context interface {
	Tenants() repositories.TenantRepository
	Projects() repositories.ProjectRepository
	ProjectAccess() repositories.ProjectAccessRepository
	Users() repositories.UserRepository
	Pats() repositories.PatRepository
	Repositories() repositories.RepositoryRepository
	RepositoryAccess() repositories.RepositoryAccessRepository
	Manifests() repositories.ManifestRepository
	Tags() repositories.TagRepository
	Blobs() repositories.BlobRepository
	RepositoryBlobs() repositories.RepositoryBlobRepository
	Files() repositories.FileRepository

	SaveChanges(ctx context.Context) error
}
