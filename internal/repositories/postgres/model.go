package postgres

import (
	"fmt"
	"time"

	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
)

// The row types describe the tables for golinq. They map to the tables by
// their TableName and by field names, so renaming a field changes the schema.
// The migrations in internal/database/postgres/migrations follow from them.

type tenantRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	Slug        string `index:"ix_tenants_slug,unique"`
	DisplayName string

	OidcClient          string
	OidcIssuer          string
	OidcRoleClaim       string
	OidcRoleClaimFormat string
	OidcRoleMapping     linq.Hstore
}

func (tenantRow) TableName() string { return "tenants" }

type projectRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	TenantID uuid.UUID `index:"ix_projects_tenant_id_slug,unique"`
	Tenant   linq.ManyToOne[tenantRow]

	Slug        string `index:"ix_projects_tenant_id_slug,unique"`
	DisplayName string
	Description *string
}

func (projectRow) TableName() string { return "projects" }

type userRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	TenantID uuid.UUID `index:"ix_users_tenant_id_oidc_subject,unique"`
	Tenant   linq.ManyToOne[tenantRow]

	OidcSubject string `index:"ix_users_tenant_id_oidc_subject,unique"`
	DisplayName *string
	Email       *string
}

func (userRow) TableName() string { return "users" }

type patRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	UserID uuid.UUID
	User   linq.ManyToOne[userRow]

	DisplayName  string
	HashedSecret []byte
}

func (patRow) TableName() string { return "pats" }

type projectAccessRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	ProjectID uuid.UUID `index:"ix_project_accesses_project_id_user_id,unique"`
	Project   linq.ManyToOne[projectRow]
	UserID    uuid.UUID `index:"ix_project_accesses_project_id_user_id,unique"`
	User      linq.ManyToOne[userRow]

	Role string
}

func (projectAccessRow) TableName() string { return "project_accesses" }

type fileRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	Digest      string
	ContentType string
	Data        []byte
	Size        int64
}

func (fileRow) TableName() string { return "files" }

type repositoryRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	ProjectID uuid.UUID `index:"ix_repositories_project_id_slug,unique"`
	Project   linq.ManyToOne[projectRow]

	Slug        string `index:"ix_repositories_project_id_slug,unique"`
	DisplayName string
	Description *string

	ReadmeFileID *uuid.UUID
	ReadmeFile   linq.ManyToOne[fileRow] `fk:"ReadmeFileID"`

	IsPublic bool
}

func (repositoryRow) TableName() string { return "repositories" }

type repositoryAccessRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	RepositoryID uuid.UUID `index:"ix_repository_accesses_repository_id_user_id,unique"`
	Repository   linq.ManyToOne[repositoryRow]
	UserID       uuid.UUID `index:"ix_repository_accesses_repository_id_user_id,unique"`
	User         linq.ManyToOne[userRow]

	Role string
}

func (repositoryAccessRow) TableName() string { return "repository_accesses" }

type blobRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	Digest string `index:"ix_blobs_digest,unique"`
	Size   int64
}

func (blobRow) TableName() string { return "blobs" }

type repositoryBlobRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	RepositoryID uuid.UUID `index:"ix_repository_blobs_repository_id_blob_id,unique"`
	Repository   linq.ManyToOne[repositoryRow]
	BlobID       uuid.UUID `index:"ix_repository_blobs_repository_id_blob_id,unique"`
	Blob         linq.ManyToOne[blobRow]
}

func (repositoryBlobRow) TableName() string { return "repository_blobs" }

type manifestRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	RepositoryID uuid.UUID `index:"ix_manifests_repository_id_digest,unique"`
	Repository   linq.ManyToOne[repositoryRow]
	BlobID       uuid.UUID
	Blob         linq.ManyToOne[blobRow]

	Digest    string `index:"ix_manifests_repository_id_digest,unique"`
	MediaType string
}

func (manifestRow) TableName() string { return "manifests" }

type tagRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	RepositoryID uuid.UUID `index:"ix_tags_repository_id_name,unique"`
	Repository   linq.ManyToOne[repositoryRow]
	ManifestID   uuid.UUID
	Manifest     linq.ManyToOne[manifestRow]

	Name string `index:"ix_tags_repository_id_name,unique"`
}

func (tagRow) TableName() string { return "tags" }

// ConfigureModel tells golinq about every table. The golinq command calls it
// to write migrations, and the database calls it before the first query.
func ConfigureModel(db *linq.DB) error {
	db.Entity[tenantRow]()
	db.Entity[projectRow]()
	db.Entity[userRow]()
	db.Entity[patRow]()
	db.Entity[projectAccessRow]()
	db.Entity[fileRow]()
	db.Entity[repositoryRow]()
	db.Entity[repositoryAccessRow]()
	db.Entity[blobRow]()
	db.Entity[repositoryBlobRow]()
	db.Entity[manifestRow]()
	db.Entity[tagRow]()

	err := db.Validate(
		linq.EntityOf[tenantRow](),
		linq.EntityOf[projectRow](),
		linq.EntityOf[userRow](),
		linq.EntityOf[patRow](),
		linq.EntityOf[projectAccessRow](),
		linq.EntityOf[fileRow](),
		linq.EntityOf[repositoryRow](),
		linq.EntityOf[repositoryAccessRow](),
		linq.EntityOf[blobRow](),
		linq.EntityOf[repositoryBlobRow](),
		linq.EntityOf[manifestRow](),
		linq.EntityOf[tagRow](),
	)
	if err != nil {
		return fmt.Errorf("validating the model: %w", err)
	}

	return nil
}
