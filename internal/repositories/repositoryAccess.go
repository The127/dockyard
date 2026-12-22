package repositories

import (
	"context"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type RepositoryAccessRole string

const (
	RepositoryAccessRoleAdmin RepositoryAccessRole = "admin"
	RepositoryAccessRoleUser  RepositoryAccessRole = "user"
	RepositoryAccessRoleGuest RepositoryAccessRole = "reader"
)

func (r RepositoryAccessRole) AllowPush() bool {
	return r != RepositoryAccessRoleGuest
}

func (r RepositoryAccessRole) AllowPull() bool {
	// all roles can pull
	return true
}

type RepositoryAccess struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	RepositoryID uuid.UUID `index:"ix_repository_accesses_repository_id_user_id,unique"`
	Repository   linq.ManyToOne[Repository]
	UserID       uuid.UUID `index:"ix_repository_accesses_repository_id_user_id,unique"`
	User         linq.ManyToOne[User]

	Role RepositoryAccessRole
}

func (RepositoryAccess) TableName() string { return "repository_accesses" }

func NewRepositoryAccess(repositoryID uuid.UUID, userID uuid.UUID, role RepositoryAccessRole) *RepositoryAccess {
	now := time.Now()
	return &RepositoryAccess{
		ID:           uuid.New(),
		CreatedAt:    now,
		UpdatedAt:    now,
		RepositoryID: repositoryID,
		UserID:       userID,
		Role:         role,
	}
}

type RepositoryAccessFilter struct {
	id           *uuid.UUID
	repositoryId *uuid.UUID
	userId       *uuid.UUID
}

func NewRepositoryAccessFilter() *RepositoryAccessFilter {
	return &RepositoryAccessFilter{}
}

func (f *RepositoryAccessFilter) clone() *RepositoryAccessFilter {
	cloned := *f
	return &cloned
}

func (f *RepositoryAccessFilter) ById(id uuid.UUID) *RepositoryAccessFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *RepositoryAccessFilter) HasId() bool {
	return f.id != nil
}

func (f *RepositoryAccessFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *RepositoryAccessFilter) ByRepositoryId(id uuid.UUID) *RepositoryAccessFilter {
	cloned := f.clone()
	cloned.repositoryId = &id
	return cloned
}

func (f *RepositoryAccessFilter) HasRepositoryId() bool {
	return f.repositoryId != nil
}

func (f *RepositoryAccessFilter) GetRepositoryId() uuid.UUID {
	return pointer.DerefOrZero(f.repositoryId)
}

func (f *RepositoryAccessFilter) ByUserId(id uuid.UUID) *RepositoryAccessFilter {
	cloned := f.clone()
	cloned.userId = &id
	return cloned
}

func (f *RepositoryAccessFilter) HasUserId() bool {
	return f.userId != nil
}

func (f *RepositoryAccessFilter) GetUserId() uuid.UUID {
	return pointer.DerefOrZero(f.userId)
}

type RepositoryAccessRepository interface {
	First(ctx context.Context, filter *RepositoryAccessFilter) (*RepositoryAccess, error)
	Insert(entity *RepositoryAccess) error
	Delete(entity *RepositoryAccess) error
}
