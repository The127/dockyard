package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

// versionOf returns the version a row had when it was read, or 0 for an
// entity that wasn't saved yet.
func versionOf(baseModel repositories.BaseModel) int {
	version, isNumber := baseModel.GetVersion().(int)
	if !isNumber {
		return 0
	}

	return version
}

// insertRow inserts the row. golinq sets its version to 1.
func insertRow[T any](ctx context.Context, tx *linq.DB, row *T) error {
	session := tx.NewSession()

	err := session.Add(row)
	if err != nil {
		return fmt.Errorf("adding the row: %w", err)
	}

	return session.SaveChanges(ctx)
}

// requireUpdatedRow turns an update that matched no row into a concurrent
// update error. The update matches the id and the version, so a row that is
// gone or was changed by someone else since it was read matches nothing.
func requireUpdatedRow(updatedRows int64, err error) error {
	if err != nil {
		return err
	}

	if updatedRows == 0 {
		return apiError.ErrApiConcurrentUpdate
	}

	return nil
}

// firstOrNil turns "no rows" into a nil result.
func firstOrNil[T any](row T, err error) (*T, error) {
	switch {
	case errors.Is(err, linq.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return &row, nil
}

// singleOrError turns "no rows" into the given not found error.
func singleOrError[T any](row *T, err error, notFound error) (*T, error) {
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, notFound
	}

	return row, nil
}
