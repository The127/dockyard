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

type UserRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestUserRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(UserRepositoryTestSuite))
}

func (s *UserRepositoryTestSuite) loadUser(dbContext database.Context, id uuid.UUID) *repositories.User {
	user, err := dbContext.Users().Single(context.Background(), repositories.NewUserFilter().ById(id))
	s.Require().NoError(err)
	return user
}

func (s *UserRepositoryTestSuite) TestInsertedUserCanBeLoadedBySubjectInItsTenant() {
	tenant := s.insertTenant()
	inserted := s.insertUser(tenant.GetId())

	loaded, err := s.newContext().Users().First(
		context.Background(),
		repositories.NewUserFilter().ByTenantId(tenant.GetId()).BySubject(inserted.GetSubject()),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Nil(loaded.GetDisplayName())
	s.Nil(loaded.GetEmail())
}

func (s *UserRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownID() {
	_, err := s.newContext().Users().Single(context.Background(), repositories.NewUserFilter().ById(uuid.New()))

	s.Require().ErrorIs(err, apiError.ErrApiUserNotFound)
}

func (s *UserRepositoryTestSuite) TestListOnlyReturnsUsersOfTheTenant() {
	tenant := s.insertTenant()
	s.insertUser(tenant.GetId())
	s.insertUser(tenant.GetId())
	s.insertUser(s.insertTenant().GetId())

	users, totalCount, err := s.newContext().Users().List(
		context.Background(),
		repositories.NewUserFilter().ByTenantId(tenant.GetId()),
	)

	s.Require().NoError(err)
	s.Equal(2, totalCount)
	s.Len(users, 2)
}

func (s *UserRepositoryTestSuite) TestUpdateWritesDisplayNameAndEmail() {
	inserted := s.insertUser(s.insertTenant().GetId())

	dbContext := s.newContext()
	user := s.loadUser(dbContext, inserted.GetId())
	displayName, email := "Ada", "ada@example.com"
	user.SetDisplayName(&displayName)
	user.SetEmail(&email)
	dbContext.Users().Update(user)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded := s.loadUser(s.newContext(), inserted.GetId())
	s.Require().NotNil(loaded.GetDisplayName())
	s.Equal("Ada", *loaded.GetDisplayName())
	s.Require().NotNil(loaded.GetEmail())
	s.Equal("ada@example.com", *loaded.GetEmail())
}

func (s *UserRepositoryTestSuite) TestUpdateCanSetAFieldBackToNull() {
	inserted := s.insertUser(s.insertTenant().GetId())
	email := "ada@example.com"
	dbContext := s.newContext()
	user := s.loadUser(dbContext, inserted.GetId())
	user.SetEmail(&email)
	dbContext.Users().Update(user)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	dbContext = s.newContext()
	user = s.loadUser(dbContext, inserted.GetId())
	user.SetEmail(nil)
	dbContext.Users().Update(user)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	s.Nil(s.loadUser(s.newContext(), inserted.GetId()).GetEmail())
}

func (s *UserRepositoryTestSuite) TestSecondConcurrentUpdateIsRefused() {
	inserted := s.insertUser(s.insertTenant().GetId())
	firstContext, secondContext := s.newContext(), s.newContext()
	first := s.loadUser(firstContext, inserted.GetId())
	second := s.loadUser(secondContext, inserted.GetId())
	firstName, secondName := "First", "Second"

	first.SetDisplayName(&firstName)
	firstContext.Users().Update(first)
	s.Require().NoError(firstContext.SaveChanges(context.Background()))
	second.SetDisplayName(&secondName)
	secondContext.Users().Update(second)
	err := secondContext.SaveChanges(context.Background())

	s.Require().ErrorIs(err, apiError.ErrApiConcurrentUpdate)
}

func (s *UserRepositoryTestSuite) TestInsertWithTakenSubjectInTheSameTenantFails() {
	tenant := s.insertTenant()
	inserted := s.insertUser(tenant.GetId())

	dbContext := s.newContext()
	dbContext.Users().Insert(repositories.NewUser(tenant.GetId(), inserted.GetSubject()))

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *UserRepositoryTestSuite) TestDeletedUserIsGone() {
	inserted := s.insertUser(s.insertTenant().GetId())

	dbContext := s.newContext()
	dbContext.Users().Delete(s.loadUser(dbContext, inserted.GetId()))
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Users().First(
		context.Background(),
		repositories.NewUserFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
