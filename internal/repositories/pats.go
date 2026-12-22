package repositories

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type Pat struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	UserID uuid.UUID
	User   linq.ManyToOne[User]

	DisplayName  string
	HashedSecret []byte
}

func (Pat) TableName() string { return "pats" }

func NewPat(userID uuid.UUID, displayName string) (*Pat, []byte) {
	secret := make([]byte, 32)
	n, err := rand.Read(secret)
	if err != nil || n != len(secret) {
		panic("failed to generate random secret")
	}

	hashedSecret := sha256.New().Sum(secret)

	now := time.Now()
	return &Pat{
		ID:           uuid.New(),
		CreatedAt:    now,
		UpdatedAt:    now,
		UserID:       userID,
		DisplayName:  displayName,
		HashedSecret: hashedSecret,
	}, secret
}

type PatFilter struct {
	id     *uuid.UUID
	userId *uuid.UUID
}

func NewPatFilter() *PatFilter {
	return &PatFilter{}
}

func (f *PatFilter) clone() *PatFilter {
	cloned := *f
	return &cloned
}

func (f *PatFilter) ById(id uuid.UUID) *PatFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *PatFilter) HasId() bool {
	return f.id != nil
}

func (f *PatFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *PatFilter) ByUserId(id uuid.UUID) *PatFilter {
	cloned := f.clone()
	cloned.userId = &id
	return cloned
}

func (f *PatFilter) HasUserId() bool {
	return f.userId != nil
}

func (f *PatFilter) GetUserId() uuid.UUID {
	return pointer.DerefOrZero(f.userId)
}

type PatRepository interface {
	Single(ctx context.Context, filter *PatFilter) (*Pat, error)
	First(ctx context.Context, filter *PatFilter) (*Pat, error)
	List(ctx context.Context, filter *PatFilter) ([]*Pat, int, error)
	Insert(entity *Pat) error
	Delete(entity *Pat) error
}
