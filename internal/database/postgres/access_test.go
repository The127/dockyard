package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type ProjectAccessRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestProjectAccessRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(ProjectAccessRepositoryTestSuite))
}

func (s *ProjectAccessRepositoryTestSuite) insertAccess() (*repositories.ProjectAccess, uuid.UUID, uuid.UUID) {
	tenantID := s.insertTenant().GetId()
	projectID := s.insertProject(tenantID).GetId()
	userID := s.insertUser(tenantID).GetId()
	access := repositories.NewProjectAccess(projectID, userID, repositories.ProjectAccessRoleUser)

	dbContext := s.newContext()
	dbContext.ProjectAccess().Insert(access)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return access, projectID, userID
}

func (s *ProjectAccessRepositoryTestSuite) TestInsertedAccessCanBeLoadedByProjectAndUser() {
	inserted, projectID, userID := s.insertAccess()

	loaded, err := s.newContext().ProjectAccess().First(
		context.Background(),
		repositories.NewProjectAccessFilter().ByProjectId(projectID).ByUserId(userID),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal(repositories.ProjectAccessRoleUser, loaded.GetRole())
}

func (s *ProjectAccessRepositoryTestSuite) TestFirstReturnsNilWithoutAccess() {
	loaded, err := s.newContext().ProjectAccess().First(
		context.Background(),
		repositories.NewProjectAccessFilter().ById(uuid.New()),
	)

	s.Require().NoError(err)
	s.Nil(loaded)
}

func (s *ProjectAccessRepositoryTestSuite) TestUpdateWritesTheRole() {
	inserted, _, _ := s.insertAccess()

	dbContext := s.newContext()
	access, err := dbContext.ProjectAccess().First(
		context.Background(),
		repositories.NewProjectAccessFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	access.SetRole(repositories.ProjectAccessRoleAdmin)
	dbContext.ProjectAccess().Update(access)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().ProjectAccess().First(
		context.Background(),
		repositories.NewProjectAccessFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Equal(repositories.ProjectAccessRoleAdmin, loaded.GetRole())
}

func (s *ProjectAccessRepositoryTestSuite) TestSecondConcurrentUpdateIsRefused() {
	inserted, _, _ := s.insertAccess()
	filter := repositories.NewProjectAccessFilter().ById(inserted.GetId())
	firstContext, secondContext := s.newContext(), s.newContext()
	first, err := firstContext.ProjectAccess().First(context.Background(), filter)
	s.Require().NoError(err)
	second, err := secondContext.ProjectAccess().First(context.Background(), filter)
	s.Require().NoError(err)

	first.SetRole(repositories.ProjectAccessRoleAdmin)
	firstContext.ProjectAccess().Update(first)
	s.Require().NoError(firstContext.SaveChanges(context.Background()))
	second.SetRole(repositories.ProjectAccessRoleAdmin)
	secondContext.ProjectAccess().Update(second)
	err = secondContext.SaveChanges(context.Background())

	s.Require().ErrorIs(err, apiError.ErrApiConcurrentUpdate)
}

func (s *ProjectAccessRepositoryTestSuite) TestSecondAccessForTheSameProjectAndUserFails() {
	_, projectID, userID := s.insertAccess()

	dbContext := s.newContext()
	dbContext.ProjectAccess().Insert(repositories.NewProjectAccess(projectID, userID, repositories.ProjectAccessRoleAdmin))

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *ProjectAccessRepositoryTestSuite) TestDeletedAccessIsGone() {
	inserted, _, _ := s.insertAccess()
	filter := repositories.NewProjectAccessFilter().ById(inserted.GetId())

	dbContext := s.newContext()
	access, err := dbContext.ProjectAccess().First(context.Background(), filter)
	s.Require().NoError(err)
	dbContext.ProjectAccess().Delete(access)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().ProjectAccess().First(context.Background(), filter)
	s.Require().NoError(err)
	s.Nil(loaded)
}

type RepositoryAccessRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestRepositoryAccessRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(RepositoryAccessRepositoryTestSuite))
}

func (s *RepositoryAccessRepositoryTestSuite) insertAccess() (*repositories.RepositoryAccess, uuid.UUID, uuid.UUID) {
	tenantID := s.insertTenant().GetId()
	repositoryID := s.insertRepository(s.insertProject(tenantID).GetId()).GetId()
	userID := s.insertUser(tenantID).GetId()
	access := repositories.NewRepositoryAccess(repositoryID, userID, repositories.RepositoryAccessRoleGuest)

	dbContext := s.newContext()
	dbContext.RepositoryAccess().Insert(access)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return access, repositoryID, userID
}

func (s *RepositoryAccessRepositoryTestSuite) TestInsertedAccessCanBeLoadedByRepositoryAndUser() {
	inserted, repositoryID, userID := s.insertAccess()

	loaded, err := s.newContext().RepositoryAccess().First(
		context.Background(),
		repositories.NewRepositoryAccessFilter().ByRepositoryId(repositoryID).ByUserId(userID),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal(repositories.RepositoryAccessRoleGuest, loaded.GetRole())
}

func (s *RepositoryAccessRepositoryTestSuite) TestFirstReturnsNilWithoutAccess() {
	loaded, err := s.newContext().RepositoryAccess().First(
		context.Background(),
		repositories.NewRepositoryAccessFilter().ById(uuid.New()),
	)

	s.Require().NoError(err)
	s.Nil(loaded)
}

func (s *RepositoryAccessRepositoryTestSuite) TestUpdateWritesTheRole() {
	inserted, _, _ := s.insertAccess()
	filter := repositories.NewRepositoryAccessFilter().ById(inserted.GetId())

	dbContext := s.newContext()
	access, err := dbContext.RepositoryAccess().First(context.Background(), filter)
	s.Require().NoError(err)
	access.SetRole(repositories.RepositoryAccessRoleAdmin)
	dbContext.RepositoryAccess().Update(access)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().RepositoryAccess().First(context.Background(), filter)
	s.Require().NoError(err)
	s.Equal(repositories.RepositoryAccessRoleAdmin, loaded.GetRole())
}

func (s *RepositoryAccessRepositoryTestSuite) TestSecondConcurrentUpdateIsRefused() {
	inserted, _, _ := s.insertAccess()
	filter := repositories.NewRepositoryAccessFilter().ById(inserted.GetId())
	firstContext, secondContext := s.newContext(), s.newContext()
	first, err := firstContext.RepositoryAccess().First(context.Background(), filter)
	s.Require().NoError(err)
	second, err := secondContext.RepositoryAccess().First(context.Background(), filter)
	s.Require().NoError(err)

	first.SetRole(repositories.RepositoryAccessRoleAdmin)
	firstContext.RepositoryAccess().Update(first)
	s.Require().NoError(firstContext.SaveChanges(context.Background()))
	second.SetRole(repositories.RepositoryAccessRoleUser)
	secondContext.RepositoryAccess().Update(second)
	err = secondContext.SaveChanges(context.Background())

	s.Require().ErrorIs(err, apiError.ErrApiConcurrentUpdate)
}

func (s *RepositoryAccessRepositoryTestSuite) TestSecondAccessForTheSameRepositoryAndUserFails() {
	_, repositoryID, userID := s.insertAccess()

	dbContext := s.newContext()
	dbContext.RepositoryAccess().Insert(repositories.NewRepositoryAccess(repositoryID, userID, repositories.RepositoryAccessRoleAdmin))

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *RepositoryAccessRepositoryTestSuite) TestDeletedAccessIsGone() {
	inserted, _, _ := s.insertAccess()
	filter := repositories.NewRepositoryAccessFilter().ById(inserted.GetId())

	dbContext := s.newContext()
	access, err := dbContext.RepositoryAccess().First(context.Background(), filter)
	s.Require().NoError(err)
	dbContext.RepositoryAccess().Delete(access)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().RepositoryAccess().First(context.Background(), filter)
	s.Require().NoError(err)
	s.Nil(loaded)
}
