package repositories

import (
	"context"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type Tenant struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	Slug        string `index:"ix_tenants_slug,unique"`
	DisplayName string

	OidcClient          string
	OidcIssuer          string
	OidcRoleClaim       string
	OidcRoleClaimFormat string
	OidcRoleMapping     map[string]string `db:",json"`
}

func (Tenant) TableName() string { return "tenants" }

type TenantOidcConfig struct {
	Client           string
	Issuer           string
	RoleClaim        string
	RoleClaimFormat  string
	RoleClaimMapping map[string]string
}

func NewTenantOidcConfig(
	client string,
	issuer string,
	roleClaim string,
	roleClaimFormat string,
	roleClaimMapping map[string]string,
) TenantOidcConfig {
	return TenantOidcConfig{
		Client:           client,
		Issuer:           issuer,
		RoleClaim:        roleClaim,
		RoleClaimFormat:  roleClaimFormat,
		RoleClaimMapping: roleClaimMapping,
	}
}

func NewTenant(slug string, displayName string, oidcConfig TenantOidcConfig) *Tenant {
	now := time.Now()
	return &Tenant{
		ID:                  uuid.New(),
		CreatedAt:           now,
		UpdatedAt:           now,
		Slug:                slug,
		DisplayName:         displayName,
		OidcClient:          oidcConfig.Client,
		OidcIssuer:          oidcConfig.Issuer,
		OidcRoleClaim:       oidcConfig.RoleClaim,
		OidcRoleClaimFormat: oidcConfig.RoleClaimFormat,
		OidcRoleMapping:     oidcConfig.RoleClaimMapping,
	}
}

type TenantFilter struct {
	id   *uuid.UUID
	slug *string
}

func NewTenantFilter() *TenantFilter {
	return &TenantFilter{}
}

func (f *TenantFilter) clone() *TenantFilter {
	cloned := *f
	return &cloned
}

func (f *TenantFilter) ById(id uuid.UUID) *TenantFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *TenantFilter) HasId() bool {
	return f.id != nil
}

func (f *TenantFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *TenantFilter) BySlug(slug string) *TenantFilter {
	cloned := f.clone()
	cloned.slug = &slug
	return cloned
}

func (f *TenantFilter) HasSlug() bool {
	return f.slug != nil
}

func (f *TenantFilter) GetSlug() string {
	return pointer.DerefOrZero(f.slug)
}

type TenantRepository interface {
	Single(ctx context.Context, filter *TenantFilter) (*Tenant, error)
	First(ctx context.Context, filter *TenantFilter) (*Tenant, error)
	List(ctx context.Context, filter *TenantFilter) ([]*Tenant, int, error)
	Insert(tenant *Tenant) error
	Delete(tenant *Tenant) error
}
