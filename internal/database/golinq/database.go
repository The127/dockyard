// Package golinq is the database that both modes use. The postgres and in
// memory packages only open the connection.
package golinq

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"

	db "github.com/the127/dockyard/internal/database"
	"github.com/the127/dockyard/internal/logging"
	"github.com/the127/dockyard/internal/repositories"

	// The migrations register themselves when their package is imported.
	_ "github.com/the127/dockyard/internal/database/golinq/schema"
)

type database struct {
	db *linq.DB
}

func NewDatabase(linqDB *linq.DB) (db.Database, error) {
	err := repositories.ConfigureModel(linqDB)
	if err != nil {
		return nil, fmt.Errorf("configuring the model: %w", err)
	}

	return &database{db: linqDB}, nil
}

func (d *database) Migrate() error {
	logging.Logger.Infof("Applying migrations...")

	err := d.db.Migrate(context.Background())
	if err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	logging.Logger.Infof("Migrations are up to date")
	return nil
}

func (d *database) NewContext(_ context.Context) (db.Context, error) {
	return newContext(d.db), nil
}
