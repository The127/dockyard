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

type PatRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestPatRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(PatRepositoryTestSuite))
}

func (s *PatRepositoryTestSuite) insertPat(userID uuid.UUID) *repositories.Pat {
	pat, _ := repositories.NewPat(userID, "Laptop")

	dbContext := s.newContext()
	dbContext.Pats().Insert(pat)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	return pat
}

func (s *PatRepositoryTestSuite) loadPat(dbContext database.Context, id uuid.UUID) *repositories.Pat {
	pat, err := dbContext.Pats().Single(context.Background(), repositories.NewPatFilter().ById(id))
	s.Require().NoError(err)
	return pat
}

func (s *PatRepositoryTestSuite) TestInsertedPatKeepsItsHashedSecret() {
	user := s.insertUser(s.insertTenant().GetId())
	inserted := s.insertPat(user.GetId())

	loaded := s.loadPat(s.newContext(), inserted.GetId())

	s.Equal(user.GetId(), loaded.GetUserId())
	s.Equal("Laptop", loaded.GetDisplayName())
	s.Equal(inserted.GetHashedSecret(), loaded.GetHashedSecret())
}

func (s *PatRepositoryTestSuite) TestSingleReturnsNotFoundForUnknownID() {
	_, err := s.newContext().Pats().Single(context.Background(), repositories.NewPatFilter().ById(uuid.New()))

	s.Require().ErrorIs(err, apiError.ErrApiPatNotFound)
}

func (s *PatRepositoryTestSuite) TestListOnlyReturnsPatsOfTheUser() {
	tenantID := s.insertTenant().GetId()
	user := s.insertUser(tenantID)
	s.insertPat(user.GetId())
	s.insertPat(user.GetId())
	s.insertPat(s.insertUser(tenantID).GetId())

	pats, totalCount, err := s.newContext().Pats().List(
		context.Background(),
		repositories.NewPatFilter().ByUserId(user.GetId()),
	)

	s.Require().NoError(err)
	s.Equal(2, totalCount)
	s.Len(pats, 2)
}

func (s *PatRepositoryTestSuite) TestUpdateWritesDisplayName() {
	inserted := s.insertPat(s.insertUser(s.insertTenant().GetId()).GetId())

	dbContext := s.newContext()
	pat := s.loadPat(dbContext, inserted.GetId())
	pat.SetDisplayName("Desktop")
	dbContext.Pats().Update(pat)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	s.Equal("Desktop", s.loadPat(s.newContext(), inserted.GetId()).GetDisplayName())
}

func (s *PatRepositoryTestSuite) TestSecondConcurrentUpdateIsRefused() {
	inserted := s.insertPat(s.insertUser(s.insertTenant().GetId()).GetId())
	firstContext, secondContext := s.newContext(), s.newContext()
	first := s.loadPat(firstContext, inserted.GetId())
	second := s.loadPat(secondContext, inserted.GetId())

	first.SetDisplayName("First")
	firstContext.Pats().Update(first)
	s.Require().NoError(firstContext.SaveChanges(context.Background()))
	second.SetDisplayName("Second")
	secondContext.Pats().Update(second)
	err := secondContext.SaveChanges(context.Background())

	s.Require().ErrorIs(err, apiError.ErrApiConcurrentUpdate)
}

func (s *PatRepositoryTestSuite) TestDeletedPatIsGone() {
	inserted := s.insertPat(s.insertUser(s.insertTenant().GetId()).GetId())

	dbContext := s.newContext()
	dbContext.Pats().Delete(s.loadPat(dbContext, inserted.GetId()))
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Pats().First(
		context.Background(),
		repositories.NewPatFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
