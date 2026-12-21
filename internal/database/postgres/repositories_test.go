package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/database"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type RepositoryRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestRepositoryRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(RepositoryRepositoryTestSuite))
}

func (s *RepositoryRepositoryTestSuite) insertProjectID() uuid.UUID {
	return s.insertProject(s.insertTenant().GetId()).GetId()
}

func (s *RepositoryRepositoryTestSuite) loadRepository(dbContext database.Context, id uuid.UUID) *repositories.Repository {
	repository, err := dbContext.Repositories().Single(context.Background(), repositories.NewRepositoryFilter().ById(id))
	s.Require().NoError(err)
	return repository
}

func (s *RepositoryRepositoryTestSuite) TestInsertedRepositoryCanBeLoadedBySlugInItsProject() {
	projectID := s.insertProjectID()
	inserted := s.insertRepository(projectID)

	loaded, err := s.newContext().Repositories().First(
		context.Background(),
		repositories.NewRepositoryFilter().ByProjectId(projectID).BySlug(inserted.GetSlug()),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal(projectID, loaded.GetProjectId())
	s.Equal("Repository", loaded.GetDisplayName())
	s.Nil(loaded.GetDescription())
	s.Nil(loaded.GetReadmeFileId())
	s.False(loaded.GetIsPublic())
}

func (s *RepositoryRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownID() {
	_, err := s.newContext().Repositories().Single(
		context.Background(),
		repositories.NewRepositoryFilter().ById(uuid.New()),
	)

	s.Require().ErrorIs(err, apiError.ErrApiRepositoryNotFound)
}

func (s *RepositoryRepositoryTestSuite) TestListOnlyReturnsRepositoriesOfTheProject() {
	projectID := s.insertProjectID()
	s.insertRepository(projectID)
	s.insertRepository(projectID)
	s.insertRepository(s.insertProjectID())

	found, totalCount, err := s.newContext().Repositories().List(
		context.Background(),
		repositories.NewRepositoryFilter().ByProjectId(projectID),
	)

	s.Require().NoError(err)
	s.Equal(2, totalCount)
	s.Len(found, 2)
}

func (s *RepositoryRepositoryTestSuite) TestUpdateWritesEveryMutableField() {
	inserted := s.insertRepository(s.insertProjectID())
	file := repositories.NewFile(s.randomName("sha256"), "text/markdown", []byte("# Readme"))
	fileContext := s.newContext()
	fileContext.Files().Insert(file)
	s.Require().NoError(fileContext.SaveChanges(context.Background()))

	dbContext := s.newContext()
	repository := s.loadRepository(dbContext, inserted.GetId())
	description, readmeFileID := "A description", file.GetId()
	repository.SetDisplayName("New name")
	repository.SetDescription(&description)
	repository.SetReadmeFileId(&readmeFileID)
	repository.SetIsPublic(true)
	dbContext.Repositories().Update(repository)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded := s.loadRepository(s.newContext(), inserted.GetId())
	s.Equal("New name", loaded.GetDisplayName())
	s.Require().NotNil(loaded.GetDescription())
	s.Equal("A description", *loaded.GetDescription())
	s.Require().NotNil(loaded.GetReadmeFileId())
	s.Equal(file.GetId(), *loaded.GetReadmeFileId())
	s.True(loaded.GetIsPublic())
}

func (s *RepositoryRepositoryTestSuite) TestSecondConcurrentUpdateIsRefused() {
	inserted := s.insertRepository(s.insertProjectID())
	firstContext, secondContext := s.newContext(), s.newContext()
	first := s.loadRepository(firstContext, inserted.GetId())
	second := s.loadRepository(secondContext, inserted.GetId())

	first.SetDisplayName("First")
	firstContext.Repositories().Update(first)
	s.Require().NoError(firstContext.SaveChanges(context.Background()))
	second.SetDisplayName("Second")
	secondContext.Repositories().Update(second)
	err := secondContext.SaveChanges(context.Background())

	s.Require().ErrorIs(err, apiError.ErrApiConcurrentUpdate)
}

func (s *RepositoryRepositoryTestSuite) TestInsertWithTakenSlugInTheSameProjectFails() {
	projectID := s.insertProjectID()
	inserted := s.insertRepository(projectID)

	dbContext := s.newContext()
	dbContext.Repositories().Insert(repositories.NewRepository(projectID, inserted.GetSlug(), "Duplicate"))

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *RepositoryRepositoryTestSuite) TestDeletedRepositoryIsGone() {
	inserted := s.insertRepository(s.insertProjectID())

	dbContext := s.newContext()
	dbContext.Repositories().Delete(s.loadRepository(dbContext, inserted.GetId()))
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Repositories().First(
		context.Background(),
		repositories.NewRepositoryFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
