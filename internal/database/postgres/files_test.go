package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type FileRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestFileRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(FileRepositoryTestSuite))
}

func (s *FileRepositoryTestSuite) insertFile() *repositories.File {
	file := repositories.NewFile(s.randomName("sha256"), "text/markdown", []byte("# Readme"))

	dbContext := s.newContext()
	dbContext.Files().Insert(file)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return file
}

func (s *FileRepositoryTestSuite) TestInsertedFileKeepsItsContent() {
	inserted := s.insertFile()

	loaded, err := s.newContext().Files().Single(
		context.Background(),
		repositories.NewFileFilter().ByDigest(inserted.GetDigest()),
	)

	s.Require().NoError(err)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal("text/markdown", loaded.GetContentType())
	s.Equal([]byte("# Readme"), loaded.GetData())
	s.Equal(int64(len("# Readme")), loaded.GetSize())
}

func (s *FileRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownID() {
	_, err := s.newContext().Files().Single(context.Background(), repositories.NewFileFilter().ById(uuid.New()))

	s.Require().ErrorIs(err, apiError.ErrApiFileNotFound)
}

func (s *FileRepositoryTestSuite) TestListCountsAllRows() {
	s.insertFile()
	s.insertFile()

	files, totalCount, err := s.newContext().Files().List(context.Background(), repositories.NewFileFilter())

	s.Require().NoError(err)
	s.GreaterOrEqual(totalCount, 2)
	s.Len(files, totalCount)
}

func (s *FileRepositoryTestSuite) TestDeletedFileIsGone() {
	inserted := s.insertFile()

	dbContext := s.newContext()
	dbContext.Files().Delete(inserted)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Files().First(
		context.Background(),
		repositories.NewFileFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
