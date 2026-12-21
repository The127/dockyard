package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type TagRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestTagRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(TagRepositoryTestSuite))
}

func (s *TagRepositoryTestSuite) insertTag(repositoryID uuid.UUID, manifestID uuid.UUID, name string) *repositories.Tag {
	tag := repositories.NewTag(repositoryID, manifestID, name)

	dbContext := s.newContext()
	dbContext.Tags().Insert(tag)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return tag
}

func (s *TagRepositoryTestSuite) TestInsertedTagCanBeLoadedByRepositoryAndName() {
	repository, manifest := s.repositoryWithManifest()
	inserted := s.insertTag(repository.GetId(), manifest.GetId(), "latest")

	loaded, err := s.newContext().Tags().First(
		context.Background(),
		repositories.NewTagFilter().ByRepositoryId(repository.GetId()).ByName("latest"),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal(manifest.GetId(), loaded.GetRepositoryManifestId())
	s.Nil(loaded.GetManifestInfo())
}

func (s *TagRepositoryTestSuite) TestWithManifestInfoLoadsTheDigestOfTheManifest() {
	repository, manifest := s.repositoryWithManifest()
	inserted := s.insertTag(repository.GetId(), manifest.GetId(), "latest")

	loaded, err := s.newContext().Tags().Single(
		context.Background(),
		repositories.NewTagFilter().ById(inserted.GetId()).WithManifestInfo(),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded.GetManifestInfo())
	s.Equal(manifest.GetDigest(), loaded.GetManifestInfo().Digest)
}

func (s *TagRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownID() {
	_, err := s.newContext().Tags().Single(context.Background(), repositories.NewTagFilter().ById(uuid.New()))

	s.Require().ErrorIs(err, apiError.ErrApiTagNotFound)
}

func (s *TagRepositoryTestSuite) TestListOnlyReturnsTagsOfTheRepository() {
	repository, manifest := s.repositoryWithManifest()
	s.insertTag(repository.GetId(), manifest.GetId(), "one")
	s.insertTag(repository.GetId(), manifest.GetId(), "two")
	otherRepository, otherManifest := s.repositoryWithManifest()
	s.insertTag(otherRepository.GetId(), otherManifest.GetId(), "one")

	tags, totalCount, err := s.newContext().Tags().List(
		context.Background(),
		repositories.NewTagFilter().ByRepositoryId(repository.GetId()),
	)

	s.Require().NoError(err)
	s.Equal(2, totalCount)
	s.Len(tags, 2)
}

func (s *TagRepositoryTestSuite) TestInsertingAnExistingNameMovesTheTagToTheNewManifest() {
	repository, manifest := s.repositoryWithManifest()
	s.insertTag(repository.GetId(), manifest.GetId(), "latest")
	newManifest := s.insertManifest(repository.GetId(), s.insertBlob().GetId())

	s.insertTag(repository.GetId(), newManifest.GetId(), "latest")

	tags, totalCount, err := s.newContext().Tags().List(
		context.Background(),
		repositories.NewTagFilter().ByRepositoryId(repository.GetId()).ByName("latest"),
	)
	s.Require().NoError(err)
	s.Equal(1, totalCount)
	s.Equal(newManifest.GetId(), tags[0].GetRepositoryManifestId())
}

func (s *TagRepositoryTestSuite) TestDeletedTagIsGone() {
	repository, manifest := s.repositoryWithManifest()
	inserted := s.insertTag(repository.GetId(), manifest.GetId(), "latest")

	dbContext := s.newContext()
	dbContext.Tags().Delete(inserted)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Tags().First(
		context.Background(),
		repositories.NewTagFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
