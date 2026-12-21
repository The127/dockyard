package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	"github.com/The127/golinq/dialect/postgres"
	"github.com/The127/golinq/linq"
	"github.com/The127/golinq/migrate"

	"github.com/the127/dockyard/internal/config"
	db "github.com/the127/dockyard/internal/database"
	"github.com/the127/dockyard/internal/logging"
	repositories "github.com/the127/dockyard/internal/repositories/postgres"

	_ "github.com/lib/pq"

	// The migrations register themselves when their package is imported.
	_ "github.com/the127/dockyard/internal/database/postgres/schema"
)

type database struct {
	conn *sql.DB
	db   *linq.DB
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
		conn: dbConnection,
		db:   linqDB,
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

	err := adoptSqlMigrateDatabase(ctx, d.conn)
	if err != nil {
		return fmt.Errorf("adopting the database of an older version: %w", err)
	}

	err = d.db.Migrate(ctx)
	if err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	logging.Logger.Infof("Migrations are up to date")
	return nil
}

func (d *database) NewContext(_ context.Context) (db.Context, error) {
	return newContext(d.db), nil
}

// An older version of dockyard created its tables with sql-migrate. The
// script changes them to what the first golinq migration makes, so a database
// of that version goes on with the golinq migrations.
//
//go:embed adopt_sql_migrate.sql
var adoptSqlMigrateScript string

const (
	sqlMigrateHistoryTable = "gorp_migrations"

	// firstGolinqMigrationID is the migration that creates the tables the script
	// leaves behind. The adopted database has it applied without running it.
	firstGolinqMigrationID = "20261221170513_init"

	// adoptLockKey is the key of the advisory lock that keeps two instances from
	// adopting the same database at once.
	adoptLockKey = 7243918650123
)

// sqlMigrateMigrationIDs are the migrations of the older version. The script
// only fits a database that has all of them.
var sqlMigrateMigrationIDs = []string{"001_initial.sql", "002_manifest_media_type.sql"}

func adoptSqlMigrateDatabase(ctx context.Context, conn *sql.DB) error {
	// Asking for the applied migrations also creates the history table of golinq.
	_, err := migrate.NewMigrator(conn, postgres.Dialect{}, migrate.Registered()).Applied(ctx)
	if err != nil {
		return fmt.Errorf("reading the applied migrations: %w", err)
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("starting the transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", adoptLockKey)
	if err != nil {
		return fmt.Errorf("taking the lock: %w", err)
	}

	var isOlderVersion bool
	err = tx.QueryRowContext(ctx, "SELECT to_regclass($1) IS NOT NULL", sqlMigrateHistoryTable).Scan(&isOlderVersion)
	if err != nil {
		return fmt.Errorf("looking for the history of sql-migrate: %w", err)
	}

	if !isOlderVersion {
		return nil
	}

	err = requireAllSqlMigrateMigrations(ctx, tx)
	if err != nil {
		return err
	}

	logging.Logger.Infof("Adopting the database of an older version")

	_, err = tx.ExecContext(ctx, adoptSqlMigrateScript)
	if err != nil {
		return fmt.Errorf("running the script: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		fmt.Sprintf("INSERT INTO %s (id, applied_at) VALUES ($1, now())", migrate.HistoryTable),
		firstGolinqMigrationID,
	)
	if err != nil {
		return fmt.Errorf("marking the first migration as applied: %w", err)
	}

	_, err = tx.ExecContext(ctx, "DROP TABLE "+sqlMigrateHistoryTable)
	if err != nil {
		return fmt.Errorf("dropping the history of sql-migrate: %w", err)
	}

	return tx.Commit()
}

func requireAllSqlMigrateMigrations(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, "SELECT id FROM "+sqlMigrateHistoryTable)
	if err != nil {
		return fmt.Errorf("reading the history of sql-migrate: %w", err)
	}
	defer func() { _ = rows.Close() }()

	applied := make(map[string]bool)
	for rows.Next() {
		var id string
		err = rows.Scan(&id)
		if err != nil {
			return fmt.Errorf("reading the history of sql-migrate: %w", err)
		}
		applied[id] = true
	}
	err = rows.Err()
	if err != nil {
		return fmt.Errorf("reading the history of sql-migrate: %w", err)
	}

	for _, id := range sqlMigrateMigrationIDs {
		if !applied[id] {
			return fmt.Errorf("the database has not applied the migration %s of the older version. Start the older version once to apply it", id)
		}
	}

	return nil
}
