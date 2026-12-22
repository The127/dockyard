package repositories

import (
	"context"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type User struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	TenantID uuid.UUID `index:"ix_users_tenant_id_subject,unique"`
	Tenant   linq.ManyToOne[Tenant]

	Subject     string `index:"ix_users_tenant_id_subject,unique"`
	DisplayName *string
	Email       *string
}

func (User) TableName() string { return "users" }

func NewUser(tenantID uuid.UUID, subject string) *User {
	now := time.Now()
	return &User{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		TenantID:  tenantID,
		Subject:   subject,
	}
}

type UserFilter struct {
	tenantId *uuid.UUID
	id       *uuid.UUID
	subject  *string
}

func NewUserFilter() *UserFilter {
	return &UserFilter{}
}

func (f *UserFilter) clone() *UserFilter {
	cloned := *f
	return &cloned
}

func (f *UserFilter) ById(id uuid.UUID) *UserFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *UserFilter) HasId() bool {
	return f.id != nil
}

func (f *UserFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *UserFilter) ByTenantId(id uuid.UUID) *UserFilter {
	cloned := f.clone()
	cloned.tenantId = &id
	return cloned
}

func (f *UserFilter) HasTenantId() bool {
	return f.tenantId != nil
}

func (f *UserFilter) GetTenantId() uuid.UUID {
	return pointer.DerefOrZero(f.tenantId)
}

func (f *UserFilter) BySubject(subject string) *UserFilter {
	cloned := f.clone()
	cloned.subject = &subject
	return cloned
}

func (f *UserFilter) HasSubject() bool {
	return f.subject != nil
}

func (f *UserFilter) GetSubject() string {
	return pointer.DerefOrZero(f.subject)
}

type UserRepository interface {
	Single(ctx context.Context, filter *UserFilter) (*User, error)
	First(ctx context.Context, filter *UserFilter) (*User, error)
	List(ctx context.Context, filter *UserFilter) ([]*User, int, error)
	Insert(user *User) error
	Delete(user *User) error
}
