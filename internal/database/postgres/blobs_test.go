package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type BlobRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestBlobRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(BlobRepositoryTestSuite))
}

func (s *BlobRepositoryTestSuite) TestInsertedBlobCanBeLoadedByDigest() {
	inserted := s.insertBlob()

	loaded, err := s.newContext().Blobs().First(
		context.Background(),
		repositories.NewBlobFilter().ByDigest(inserted.GetDigest()),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal(int64(42), loaded.GetSize())
}

func (s *BlobRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownDigest() {
	_, err := s.newContext().Blobs().Single(
		context.Background(),
		repositories.NewBlobFilter().ByDigest("unknown-"+uuid.NewString()),
	)

	s.Require().ErrorIs(err, apiError.ErrApiBlobNotFound)
}

func (s *BlobRepositoryTestSuite) TestListCountsAllRows() {
	s.insertBlob()
	s.insertBlob()

	blobs, totalCount, err := s.newContext().Blobs().List(context.Background(), repositories.NewBlobFilter())

	s.Require().NoError(err)
	s.GreaterOrEqual(totalCount, 2)
	s.Len(blobs, totalCount)
}

func (s *BlobRepositoryTestSuite) TestInsertWithTakenDigestFails() {
	inserted := s.insertBlob()

	dbContext := s.newContext()
	dbContext.Blobs().Insert(repositories.NewBlob(inserted.GetDigest(), 1))

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *BlobRepositoryTestSuite) TestDeletedBlobIsGone() {
	inserted := s.insertBlob()

	dbContext := s.newContext()
	dbContext.Blobs().Delete(inserted)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Blobs().First(
		context.Background(),
		repositories.NewBlobFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
