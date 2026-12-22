package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"

	"github.com/the127/dockyard/internal/repositories"
	repositoryimplementations "github.com/the127/dockyard/internal/repositories/golinq"
	"github.com/the127/dockyard/internal/utils/apiError"
)

// Context reads and writes through one golinq session. The session tracks
// what the repositories return and writes the changes in SaveChanges.
type Context struct {
	session *linq.Session

	tenants          *repositoryimplementations.TenantRepository
	projects         *repositoryimplementations.ProjectRepository
	projectAccess    *repositoryimplementations.ProjectAccessRepository
	users            *repositoryimplementations.UserRepository
	pats             *repositoryimplementations.PatRepository
	repos            *repositoryimplementations.RepositoryRepository
	repositoryAccess *repositoryimplementations.RepositoryAccessRepository
	manifests        *repositoryimplementations.ManifestRepository
	tags             *repositoryimplementations.TagRepository
	blobs            *repositoryimplementations.BlobRepository
	repositoryBlobs  *repositoryimplementations.RepositoryBlobRepository
	files            *repositoryimplementations.FileRepository
}

func newContext(db *linq.DB) *Context {
	session := db.NewSession()

	return &Context{
		session:          session,
		tenants:          repositoryimplementations.NewTenantRepository(session),
		projects:         repositoryimplementations.NewProjectRepository(session),
		projectAccess:    repositoryimplementations.NewProjectAccessRepository(session),
		users:            repositoryimplementations.NewUserRepository(session),
		pats:             repositoryimplementations.NewPatRepository(session),
		repos:            repositoryimplementations.NewRepositoryRepository(session),
		repositoryAccess: repositoryimplementations.NewRepositoryAccessRepository(session),
		manifests:        repositoryimplementations.NewManifestRepository(session),
		tags:             repositoryimplementations.NewTagRepository(session),
		blobs:            repositoryimplementations.NewBlobRepository(session),
		repositoryBlobs:  repositoryimplementations.NewRepositoryBlobRepository(session),
		files:            repositoryimplementations.NewFileRepository(session),
	}
}

func (c *Context) Tenants() repositories.TenantRepository { return c.tenants }

func (c *Context) Projects() repositories.ProjectRepository { return c.projects }

func (c *Context) ProjectAccess() repositories.ProjectAccessRepository { return c.projectAccess }

func (c *Context) Users() repositories.UserRepository { return c.users }

func (c *Context) Pats() repositories.PatRepository { return c.pats }

func (c *Context) Repositories() repositories.RepositoryRepository { return c.repos }

func (c *Context) RepositoryAccess() repositories.RepositoryAccessRepository {
	return c.repositoryAccess
}

func (c *Context) Manifests() repositories.ManifestRepository { return c.manifests }

func (c *Context) Tags() repositories.TagRepository { return c.tags }

func (c *Context) Blobs() repositories.BlobRepository { return c.blobs }

func (c *Context) RepositoryBlobs() repositories.RepositoryBlobRepository {
	return c.repositoryBlobs
}

func (c *Context) Files() repositories.FileRepository { return c.files }

func (c *Context) SaveChanges(ctx context.Context) error {
	err := c.session.SaveChanges(ctx)
	if errors.Is(err, linq.ErrConcurrencyConflict) {
		return fmt.Errorf("failed to save changes: %w", apiError.ErrApiConcurrentUpdate)
	}
	if err != nil {
		return fmt.Errorf("failed to save changes: %w", err)
	}

	return nil
}
