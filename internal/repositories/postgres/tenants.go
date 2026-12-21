package postgres

import (
	"context"
	"fmt"
	"maps"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newTenantRow(tenant *repositories.Tenant) tenantRow {
	// A tenant with no role mapping stores an empty one, because the column can't be NULL.
	roleMapping := linq.Hstore{}
	maps.Copy(roleMapping, tenant.GetOidcRoleMapping())

	return tenantRow{
		ID:                  tenant.GetId(),
		CreatedAt:           tenant.GetCreatedAt(),
		UpdatedAt:           tenant.GetUpdatedAt(),
		Version:             versionOf(tenant.BaseModel),
		Slug:                tenant.GetSlug(),
		DisplayName:         tenant.GetDisplayName(),
		OidcClient:          tenant.GetOidcClient(),
		OidcIssuer:          tenant.GetOidcIssuer(),
		OidcRoleClaim:       tenant.GetOidcRoleClaim(),
		OidcRoleClaimFormat: tenant.GetOidcRoleClaimFormat(),
		OidcRoleMapping:     roleMapping,
	}
}

func (row tenantRow) toTenant() *repositories.Tenant {
	oidcRoleMapping := make(map[string]string, len(row.OidcRoleMapping))
	maps.Copy(oidcRoleMapping, row.OidcRoleMapping)

	return repositories.NewTenantFromDB(
		row.Slug,
		row.DisplayName,
		repositories.NewTenantOidcConfig(
			row.OidcClient,
			row.OidcIssuer,
			row.OidcRoleClaim,
			row.OidcRoleClaimFormat,
			oidcRoleMapping,
		),
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type TenantRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresTenantRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *TenantRepository {
	return &TenantRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *TenantRepository) query(filter *repositories.TenantFilter) linq.Query[tenantRow] {
	query := r.db.Source[tenantRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row tenantRow) bool { return row.ID == id })
	}

	if filter.HasSlug() {
		slug := filter.GetSlug()
		query = query.Where(func(row tenantRow) bool { return row.Slug == slug })
	}

	return query
}

func (r *TenantRepository) First(ctx context.Context, filter *repositories.TenantFilter) (*repositories.Tenant, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toTenant(), nil
}

func (r *TenantRepository) Single(ctx context.Context, filter *repositories.TenantFilter) (*repositories.Tenant, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiProjectNotFound)
}

func (r *TenantRepository) List(ctx context.Context, filter *repositories.TenantFilter) ([]*repositories.Tenant, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var tenants []*repositories.Tenant
	for _, row := range rows {
		tenants = append(tenants, row.toTenant())
	}

	return tenants, len(rows), nil
}

func (r *TenantRepository) Insert(tenant *repositories.Tenant) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, tenant))
}

func (r *TenantRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, tenant *repositories.Tenant) error {
	row := newTenantRow(tenant)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting tenant: %w", err)
	}

	tenant.SetVersion(row.Version)
	tenant.ClearChanges()
	return nil
}

func (r *TenantRepository) Update(tenant *repositories.Tenant) {
	r.changeTracker.Add(change.NewEntry(change.Updated, r.entityType, tenant))
}

func (r *TenantRepository) ExecuteUpdate(ctx context.Context, tx *linq.DB, tenant *repositories.Tenant) error {
	if !tenant.HasChanges() {
		return nil
	}

	row := newTenantRow(tenant)
	nextVersion := row.Version + 1

	// Writing every column is the same as writing the changed ones, because the
	// version in the condition makes sure nobody else changed the row meanwhile.
	updatedRows, err := tx.Source[tenantRow]().
		Where(func(existing tenantRow) bool { return existing.ID == row.ID && existing.Version == row.Version }).
		ExecuteUpdate(ctx, func(existing tenantRow) tenantRow {
			return tenantRow{
				Version:             nextVersion,
				DisplayName:         row.DisplayName,
				OidcClient:          row.OidcClient,
				OidcIssuer:          row.OidcIssuer,
				OidcRoleClaim:       row.OidcRoleClaim,
				OidcRoleClaimFormat: row.OidcRoleClaimFormat,
				OidcRoleMapping:     row.OidcRoleMapping,
			}
		})
	err = requireUpdatedRow(updatedRows, err)
	if err != nil {
		return fmt.Errorf("updating tenant: %w", err)
	}

	tenant.SetVersion(nextVersion)
	tenant.ClearChanges()
	return nil
}

func (r *TenantRepository) Delete(tenant *repositories.Tenant) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, tenant))
}

func (r *TenantRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, tenant *repositories.Tenant) error {
	id := tenant.GetId()

	_, err := tx.Source[tenantRow]().
		Where(func(row tenantRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting tenant: %w", err)
	}

	return nil
}
