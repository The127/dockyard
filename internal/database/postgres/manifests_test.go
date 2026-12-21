package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type ManifestRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestManifestRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(ManifestRepositoryTestSuite))
}

func (s *ManifestRepositoryTestSuite) TestInsertedManifestCanBeLoadedByRepositoryAndDigest() {
	repository, inserted := s.repositoryWithManifest()

	loaded, err := s.newContext().Manifests().First(
		context.Background(),
		repositories.NewManifestFilter().ByRepositoryId(repository.GetId()).ByDigest(inserted.GetDigest()),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal(inserted.GetBlobId(), loaded.GetBlobId())
	s.Equal("application/vnd.oci.image.manifest.v1+json", loaded.GetMediaType())
}

func (s *ManifestRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownID() {
	_, err := s.newContext().Manifests().Single(
		context.Background(),
		repositories.NewManifestFilter().ById(uuid.New()),
	)

	s.Require().ErrorIs(err, apiError.ErrApiManifestNotFound)
}

func (s *ManifestRepositoryTestSuite) TestListOnlyReturnsManifestsOfTheRepository() {
	repository, _ := s.repositoryWithManifest()
	s.insertManifest(repository.GetId(), s.insertBlob().GetId())
	s.repositoryWithManifest()

	manifests, totalCount, err := s.newContext().Manifests().List(
		context.Background(),
		repositories.NewManifestFilter().ByRepositoryId(repository.GetId()),
	)

	s.Require().NoError(err)
	s.Equal(2, totalCount)
	s.Len(manifests, 2)
}

func (s *ManifestRepositoryTestSuite) TestInsertWithTakenDigestInTheSameRepositoryFails() {
	repository, inserted := s.repositoryWithManifest()

	dbContext := s.newContext()
	dbContext.Manifests().Insert(repositories.NewManifest(
		repository.GetId(),
		s.insertBlob().GetId(),
		inserted.GetDigest(),
		"application/json",
	))

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *ManifestRepositoryTestSuite) TestDeletedManifestIsGone() {
	_, inserted := s.repositoryWithManifest()

	dbContext := s.newContext()
	dbContext.Manifests().Delete(inserted)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Manifests().First(
		context.Background(),
		repositories.NewManifestFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
