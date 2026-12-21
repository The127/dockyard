package postgres_test

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/config"
	db "github.com/the127/dockyard/internal/database"
	"github.com/the127/dockyard/internal/database/postgres"
	"github.com/the127/dockyard/internal/logging"
	"github.com/the127/dockyard/internal/repositories"
)

// testDatabaseEnv names the environment variable with the "host:port" of a
// PostgreSQL server for these tests. Without it the tests are skipped.
const testDatabaseEnv = "DOCKYARD_TEST_POSTGRES"

// DatabaseTestSuite connects to the test database and builds the rows that
// other rows need, like the tenant of a project. Every test uses its own
// random slugs and digests, so the tests don't affect each other.
type DatabaseTestSuite struct {
	suite.Suite
	database db.Database
}

// testPostgresConfig returns the connection to the given database of the test
// server, and skips the test if there is no test server.
func testPostgresConfig(t *testing.T, databaseName string) config.PostgresConfig {
	t.Helper()

	address := os.Getenv(testDatabaseEnv)
	if address == "" {
		t.Skipf("%s is not set", testDatabaseEnv)
	}

	host, portText, found := strings.Cut(address, ":")
	require.True(t, found, "%s must be host:port", testDatabaseEnv)
	port, err := strconv.Atoi(portText)
	require.NoError(t, err)

	logging.Init()

	return config.PostgresConfig{
		Host:     host,
		Port:     port,
		Username: "user",
		Password: "password",
		Database: databaseName,
		SslMode:  "disable",
	}
}

func (s *DatabaseTestSuite) SetupSuite() {
	var err error
	s.database, err = postgres.NewPostgresDatabase(testPostgresConfig(s.T(), "dockyard"))
	s.Require().NoError(err)
	s.Require().NoError(s.database.Migrate())
}

func (s *DatabaseTestSuite) newContext() db.Context {
	dbContext, err := s.database.NewContext(context.Background())
	s.Require().NoError(err)
	return dbContext
}

func (s *DatabaseTestSuite) randomName(prefix string) string {
	return prefix + "-" + uuid.NewString()
}

func (s *DatabaseTestSuite) insertTenant() *repositories.Tenant {
	tenant := repositories.NewTenant(
		s.randomName("tenant"),
		"Display name",
		repositories.NewTenantOidcConfig(
			"client",
			"https://issuer.example.com",
			"roles",
			"flat",
			map[string]string{"admins": "admin", "readers": "reader"},
		),
	)

	dbContext := s.newContext()
	dbContext.Tenants().Insert(tenant)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return tenant
}

func (s *DatabaseTestSuite) insertProject(tenantID uuid.UUID) *repositories.Project {
	project := repositories.NewProject(tenantID, s.randomName("project"), "Project")

	dbContext := s.newContext()
	dbContext.Projects().Insert(project)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return project
}

func (s *DatabaseTestSuite) insertUser(tenantID uuid.UUID) *repositories.User {
	user := repositories.NewUser(tenantID, s.randomName("subject"))

	dbContext := s.newContext()
	dbContext.Users().Insert(user)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return user
}

func (s *DatabaseTestSuite) insertRepository(projectID uuid.UUID) *repositories.Repository {
	repository := repositories.NewRepository(projectID, s.randomName("repository"), "Repository")

	dbContext := s.newContext()
	dbContext.Repositories().Insert(repository)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return repository
}

func (s *DatabaseTestSuite) insertBlob() *repositories.Blob {
	blob := repositories.NewBlob(s.randomName("sha256"), 42)

	dbContext := s.newContext()
	dbContext.Blobs().Insert(blob)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return blob
}

func (s *DatabaseTestSuite) insertManifest(repositoryID uuid.UUID, blobID uuid.UUID) *repositories.Manifest {
	manifest := repositories.NewManifest(
		repositoryID,
		blobID,
		s.randomName("sha256"),
		"application/vnd.oci.image.manifest.v1+json",
	)

	dbContext := s.newContext()
	dbContext.Manifests().Insert(manifest)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return manifest
}

// repositoryWithManifest builds the chain of rows a repository, a blob and a
// manifest need: tenant, project, repository and blob.
func (s *DatabaseTestSuite) repositoryWithManifest() (*repositories.Repository, *repositories.Manifest) {
	tenant := s.insertTenant()
	project := s.insertProject(tenant.GetId())
	repository := s.insertRepository(project.GetId())
	blob := s.insertBlob()
	manifest := s.insertManifest(repository.GetId(), blob.GetId())

	return repository, manifest
}
