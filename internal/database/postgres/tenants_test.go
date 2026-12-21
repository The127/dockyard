package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type TenantRepositoryTestSuite struct {
	DatabaseTestSuite
}

func TestTenantRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(TenantRepositoryTestSuite))
}

func (s *TenantRepositoryTestSuite) loadTenantByID(id uuid.UUID) *repositories.Tenant {
	tenant, err := s.newContext().Tenants().Single(
		context.Background(),
		repositories.NewTenantFilter().ById(id),
	)
	s.Require().NoError(err)
	return tenant
}

func (s *TenantRepositoryTestSuite) TestInsertedTenantCanBeLoadedBySlug() {
	inserted := s.insertTenant()

	loaded, err := s.newContext().Tenants().First(
		context.Background(),
		repositories.NewTenantFilter().BySlug(inserted.GetSlug()),
	)

	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Equal(inserted.GetId(), loaded.GetId())
	s.Equal("Display name", loaded.GetDisplayName())
	s.Equal("client", loaded.GetOidcClient())
	s.Equal("https://issuer.example.com", loaded.GetOidcIssuer())
	s.Equal("roles", loaded.GetOidcRoleClaim())
	s.Equal("flat", loaded.GetOidcRoleClaimFormat())
	s.Equal(map[string]string{"admins": "admin", "readers": "reader"}, loaded.GetOidcRoleMapping())
}

func (s *TenantRepositoryTestSuite) TestFirstReturnsNilForUnknownSlug() {
	loaded, err := s.newContext().Tenants().First(
		context.Background(),
		repositories.NewTenantFilter().BySlug("unknown-"+uuid.NewString()),
	)

	s.Require().NoError(err)
	s.Nil(loaded)
}

func (s *TenantRepositoryTestSuite) TestSingleReturnsTenantNotFoundForUnknownSlug() {
	_, err := s.newContext().Tenants().Single(
		context.Background(),
		repositories.NewTenantFilter().BySlug("unknown-"+uuid.NewString()),
	)

	s.Require().ErrorIs(err, apiError.ErrApiTenantNotFound)
}

func (s *TenantRepositoryTestSuite) TestListCountsAllRows() {
	s.insertTenant()
	s.insertTenant()

	tenants, totalCount, err := s.newContext().Tenants().List(
		context.Background(),
		repositories.NewTenantFilter(),
	)

	s.Require().NoError(err)
	s.GreaterOrEqual(totalCount, 2)
	s.Len(tenants, totalCount)
}

func (s *TenantRepositoryTestSuite) TestUpdateWritesOnlyTheChangedFields() {
	inserted := s.insertTenant()

	dbContext := s.newContext()
	tenant, err := dbContext.Tenants().Single(
		context.Background(),
		repositories.NewTenantFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	tenant.SetDisplayName("New name")
	tenant.SetOidcRoleMapping(map[string]string{"owners": "owner"})
	dbContext.Tenants().Update(tenant)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded := s.loadTenantByID(inserted.GetId())
	s.Equal("New name", loaded.GetDisplayName())
	s.Equal(map[string]string{"owners": "owner"}, loaded.GetOidcRoleMapping())
	s.Equal("client", loaded.GetOidcClient())
}

func (s *TenantRepositoryTestSuite) TestSecondConcurrentUpdateIsRefused() {
	inserted := s.insertTenant()

	firstContext := s.newContext()
	first, err := firstContext.Tenants().Single(
		context.Background(),
		repositories.NewTenantFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)

	secondContext := s.newContext()
	second, err := secondContext.Tenants().Single(
		context.Background(),
		repositories.NewTenantFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)

	first.SetDisplayName("First")
	firstContext.Tenants().Update(first)
	s.Require().NoError(firstContext.SaveChanges(context.Background()))

	second.SetDisplayName("Second")
	secondContext.Tenants().Update(second)
	err = secondContext.SaveChanges(context.Background())

	s.Require().ErrorIs(err, apiError.ErrApiConcurrentUpdate)
	s.Equal("First", s.loadTenantByID(inserted.GetId()).GetDisplayName())
}

func (s *TenantRepositoryTestSuite) TestUpdateAfterUpdateInTheSameContextSucceeds() {
	inserted := s.insertTenant()

	dbContext := s.newContext()
	tenant, err := dbContext.Tenants().Single(
		context.Background(),
		repositories.NewTenantFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)

	tenant.SetDisplayName("One")
	dbContext.Tenants().Update(tenant)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	tenant.SetDisplayName("Two")
	dbContext.Tenants().Update(tenant)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	s.Equal("Two", s.loadTenantByID(inserted.GetId()).GetDisplayName())
}

func (s *TenantRepositoryTestSuite) TestInsertWithTakenSlugFails() {
	inserted := s.insertTenant()

	duplicate := repositories.NewTenant(
		inserted.GetSlug(),
		"Duplicate",
		repositories.NewTenantOidcConfig("c", "i", "r", "f", map[string]string{}),
	)
	dbContext := s.newContext()
	dbContext.Tenants().Insert(duplicate)

	s.Require().Error(dbContext.SaveChanges(context.Background()))
}

func (s *TenantRepositoryTestSuite) TestDeletedTenantIsGone() {
	inserted := s.insertTenant()

	dbContext := s.newContext()
	tenant, err := dbContext.Tenants().Single(
		context.Background(),
		repositories.NewTenantFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	dbContext.Tenants().Delete(tenant)
	s.Require().NoError(dbContext.SaveChanges(context.Background()))

	loaded, err := s.newContext().Tenants().First(
		context.Background(),
		repositories.NewTenantFilter().ById(inserted.GetId()),
	)
	s.Require().NoError(err)
	s.Nil(loaded)
}
