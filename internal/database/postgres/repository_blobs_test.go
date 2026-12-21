package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type RepositoryBlobRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestRepositoryBlobRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(RepositoryBlobRepositoryTestSuite))
}

func (s *RepositoryBlobRepositoryTestSuite) insertRepositoryBlob(repositoryID uuid.UUID, blobID uuid.UUID) *repositories.RepositoryBlob {
	repositoryBlob := repositories.NewRepositoryBlob(repositoryID, blobID)

	dbContext := s.newContext()
	dbContext.RepositoryBlobs().Insert(repositoryBlob)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return repositoryBlob
}

func (s *RepositoryBlobRepositoryTestSuite) newRepositoryID() uuid.UUID {
	return s.insertRepository(s.insertProject(s.insertTenant().GetId()).GetId()).GetId()
}

func (s *RepositoryBlobRepositoryTestSuite) TestInsertedLinkCanBeLoadedByRepositoryAndBlob() {
	repositoryID, blobID := s.newRepositoryID(), s.insertBlob().GetId()
	inserted := s.insertRepositoryBlob(repositoryID, blobID)

	loaded, err := s.newContext().RepositoryBlobs().First(
		context.Background(),
		repositories.NewRepositoryBlobFilter().ByRepositoryId(repositoryID).ByBlobId(blobID),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
}

func (s *RepositoryBlobRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownID() {
	_, err := s.newContext().RepositoryBlobs().Single(
		context.Background(),
		repositories.NewRepositoryBlobFilter().ById(uuid.New()),
	)

	s.Require().ErrorIs(err, apiError.ErrApiRepositoryBlobNotFound)
}

func (s *RepositoryBlobRepositoryTestSuite) TestListOnlyReturnsLinksOfTheRepository() {
	repositoryID := s.newRepositoryID()
	s.insertRepositoryBlob(repositoryID, s.insertBlob().GetId())
	s.insertRepositoryBlob(repositoryID, s.insertBlob().GetId())
	s.insertRepositoryBlob(s.newRepositoryID(), s.insertBlob().GetId())

	links, totalCount, err := s.newContext().RepositoryBlobs().List(
		context.Background(),
		repositories.NewRepositoryBlobFilter().ByRepositoryId(repositoryID),
	)

	s.Require().NoError(err)
	s.Equal(2, totalCount)
	s.Len(links, 2)
}

func (s *RepositoryBlobRepositoryTestSuite) TestInsertingTheSameLinkAgainKeepsTheFirstOne() {
	repositoryID, blobID := s.newRepositoryID(), s.insertBlob().GetId()
	first := s.insertRepositoryBlob(repositoryID, blobID)

	s.insertRepositoryBlob(repositoryID, blobID)

	links, totalCount, err := s.newContext().RepositoryBlobs().List(
		context.Background(),
		repositories.NewRepositoryBlobFilter().ByRepositoryId(repositoryID).ByBlobId(blobID),
	)
	s.Require().NoError(err)
	s.Equal(1, totalCount)
	s.Equal(first.GetId(), links[0].GetId())
}

func (s *RepositoryBlobRepositoryTestSuite) TestDeletedLinkIsGone() {
	inserted := s.insertRepositoryBlob(s.newRepositoryID(), s.insertBlob().GetId())

	dbContext := s.newContext()
	dbContext.RepositoryBlobs().Delete(inserted)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().RepositoryBlobs().First(
		context.Background(),
		repositories.NewRepositoryBlobFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
