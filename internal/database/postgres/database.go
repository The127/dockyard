package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/The127/golinq/dialect/postgres"
	"github.com/The127/golinq/linq"

	"github.com/the127/dockyard/internal/config"
	db "github.com/the127/dockyard/internal/database"
	"github.com/the127/dockyard/internal/logging"
	repositories "github.com/the127/dockyard/internal/repositories/postgres"

	_ "github.com/lib/pq"

	// The migrations register themselves when their package is imported.
	_ "github.com/the127/dockyard/internal/database/postgres/schema"
)

type database struct {
	db *linq.DB
}

func NewPostgresDatabase(pc config.PostgresConfig) (db.Database, error) {
	dbConnection, err := ConnectToDatabase(pc)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %v", err)
	}

	linqDB := linq.Open(dbConnection, postgres.Dialect{})
	err = repositories.ConfigureModel(linqDB)
	if err != nil {
		return nil, fmt.Errorf("configuring the model: %w", err)
	}

	return &database{
		db: linqDB,
	}, nil
}

func ConnectToDatabase(pc config.PostgresConfig) (*sql.DB, error) {
	logging.Logger.Infof("Connecting to database %s via %s:%d",
		pc.Database,
		pc.Host,
		pc.Port)

	connectionString := fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s sslmode=%s",
		pc.Host,
		pc.Port,
		pc.Database,
		pc.Username,
		pc.Password,
		pc.SslMode)

	dbConnection, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("opening database connection: %v", err)
	}

	return dbConnection, nil
}

func (d *database) Migrate() error {
	ctx := context.Background()

	logging.Logger.Infof("Applying migrations...")

	err := d.db.Migrate(ctx)
	if err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	logging.Logger.Infof("Migrations are up to date")
	return nil
}

func (d *database) NewContext(_ context.Context) (db.Context, error) {
	return newContext(d.db), nil
}
