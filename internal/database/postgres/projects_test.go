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

type ProjectRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestProjectRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(ProjectRepositoryTestSuite))
}

func (s *ProjectRepositoryTestSuite) loadProject(dbContext database.Context, id uuid.UUID) *repositories.Project {
	project, err := dbContext.Projects().Single(context.Background(), repositories.NewProjectFilter().ById(id))
	s.Require().NoError(err)
	return project
}

func (s *ProjectRepositoryTestSuite) TestInsertedProjectCanBeLoadedBySlugInItsTenant() {
	tenant := s.insertTenant()
	inserted := s.insertProject(tenant.GetId())

	loaded, err := s.newContext().Projects().First(
		context.Background(),
		repositories.NewProjectFilter().ByTenantId(tenant.GetId()).BySlug(inserted.GetSlug()),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal(tenant.GetId(), loaded.GetTenantId())
	s.Equal("Project", loaded.GetDisplayName())
	s.Nil(loaded.GetDescription())
}

func (s *ProjectRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownID() {
	_, err := s.newContext().Projects().Single(
		context.Background(),
		repositories.NewProjectFilter().ById(uuid.New()),
	)

	s.Require().ErrorIs(err, apiError.ErrApiProjectNotFound)
}

func (s *ProjectRepositoryTestSuite) TestListOnlyReturnsProjectsOfTheTenant() {
	tenant := s.insertTenant()
	s.insertProject(tenant.GetId())
	s.insertProject(tenant.GetId())
	s.insertProject(s.insertTenant().GetId())

	projects, totalCount, err := s.newContext().Projects().List(
		context.Background(),
		repositories.NewProjectFilter().ByTenantId(tenant.GetId()),
	)

	s.Require().NoError(err)
	s.Equal(2, totalCount)
	s.Len(projects, 2)
}

func (s *ProjectRepositoryTestSuite) TestUpdateWritesDisplayNameAndDescription() {
	inserted := s.insertProject(s.insertTenant().GetId())

	dbContext := s.newContext()
	project := s.loadProject(dbContext, inserted.GetId())
	description := "A description"
	project.SetDisplayName("New name")
	project.SetDescription(&description)
	dbContext.Projects().Update(project)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded := s.loadProject(s.newContext(), inserted.GetId())
	s.Equal("New name", loaded.GetDisplayName())
	s.Require().NotNil(loaded.GetDescription())
	s.Equal("A description", *loaded.GetDescription())
}

func (s *ProjectRepositoryTestSuite) TestSecondConcurrentUpdateIsRefused() {
	inserted := s.insertProject(s.insertTenant().GetId())
	firstContext, secondContext := s.newContext(), s.newContext()
	first := s.loadProject(firstContext, inserted.GetId())
	second := s.loadProject(secondContext, inserted.GetId())

	first.SetDisplayName("First")
	firstContext.Projects().Update(first)
	s.Require().NoError(firstContext.SaveChanges(context.Background()))
	second.SetDisplayName("Second")
	secondContext.Projects().Update(second)
	err := secondContext.SaveChanges(context.Background())

	s.Require().ErrorIs(err, apiError.ErrApiConcurrentUpdate)
}

func (s *ProjectRepositoryTestSuite) TestInsertWithTakenSlugInTheSameTenantFails() {
	tenant := s.insertTenant()
	inserted := s.insertProject(tenant.GetId())

	dbContext := s.newContext()
	dbContext.Projects().Insert(repositories.NewProject(tenant.GetId(), inserted.GetSlug(), "Duplicate"))

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *ProjectRepositoryTestSuite) TestInsertWithUnknownTenantFails() {
	dbContext := s.newContext()
	dbContext.Projects().Insert(repositories.NewProject(uuid.New(), s.randomName("project"), "Orphan"))

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *ProjectRepositoryTestSuite) TestDeletedProjectIsGone() {
	inserted := s.insertProject(s.insertTenant().GetId())

	dbContext := s.newContext()
	dbContext.Projects().Delete(s.loadProject(dbContext, inserted.GetId()))
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Projects().First(
		context.Background(),
		repositories.NewProjectFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
