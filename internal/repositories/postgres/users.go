package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newUserRow(user *repositories.User) userRow {
	return userRow{
		ID:          user.GetId(),
		CreatedAt:   user.GetCreatedAt(),
		UpdatedAt:   user.GetUpdatedAt(),
		Version:     versionOf(user.BaseModel),
		TenantID:    user.GetTenantId(),
		OidcSubject: user.GetSubject(),
		DisplayName: user.GetDisplayName(),
		Email:       user.GetEmail(),
	}
}

func (row userRow) toUser() *repositories.User {
	return repositories.NewUserFromDB(
		row.TenantID,
		row.OidcSubject,
		row.DisplayName,
		row.Email,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type UserRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresUserRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *UserRepository {
	return &UserRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *UserRepository) query(filter *repositories.UserFilter) linq.Query[userRow] {
	query := r.db.Source[userRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row userRow) bool { return row.ID == id })
	}

	if filter.HasTenantId() {
		tenantID := filter.GetTenantId()
		query = query.Where(func(row userRow) bool { return row.TenantID == tenantID })
	}

	if filter.HasSubject() {
		subject := filter.GetSubject()
		query = query.Where(func(row userRow) bool { return row.OidcSubject == subject })
	}

	return query
}

func (r *UserRepository) First(ctx context.Context, filter *repositories.UserFilter) (*repositories.User, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toUser(), nil
}

func (r *UserRepository) Single(ctx context.Context, filter *repositories.UserFilter) (*repositories.User, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiUserNotFound)
}

func (r *UserRepository) List(ctx context.Context, filter *repositories.UserFilter) ([]*repositories.User, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var users []*repositories.User
	for _, row := range rows {
		users = append(users, row.toUser())
	}

	return users, len(rows), nil
}

func (r *UserRepository) Insert(user *repositories.User) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, user))
}

func (r *UserRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, user *repositories.User) error {
	row := newUserRow(user)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting user: %w", err)
	}

	user.SetVersion(row.Version)
	user.ClearChanges()
	return nil
}

func (r *UserRepository) Update(user *repositories.User) {
	r.changeTracker.Add(change.NewEntry(change.Updated, r.entityType, user))
}

func (r *UserRepository) ExecuteUpdate(ctx context.Context, tx *linq.DB, user *repositories.User) error {
	if !user.HasChanges() {
		return nil
	}

	row := newUserRow(user)
	nextVersion := row.Version + 1

	updatedRows, err := tx.Source[userRow]().
		Where(func(existing userRow) bool { return existing.ID == row.ID && existing.Version == row.Version }).
		ExecuteUpdate(ctx, func(existing userRow) userRow {
			return userRow{
				Version:     nextVersion,
				DisplayName: row.DisplayName,
				Email:       row.Email,
			}
		})
	err = requireUpdatedRow(updatedRows, err)
	if err != nil {
		return fmt.Errorf("updating user: %w", err)
	}

	user.SetVersion(nextVersion)
	user.ClearChanges()
	return nil
}

func (r *UserRepository) Delete(user *repositories.User) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, user))
}

func (r *UserRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, user *repositories.User) error {
	id := user.GetId()

	_, err := tx.Source[userRow]().
		Where(func(row userRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}

	return nil
}
