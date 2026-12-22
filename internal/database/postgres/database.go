package postgres

import (
	"database/sql"
	"fmt"

	"github.com/The127/golinq/dialect/postgres"
	"github.com/The127/golinq/linq"

	"github.com/the127/dockyard/internal/config"
	db "github.com/the127/dockyard/internal/database"
	golinqdatabase "github.com/the127/dockyard/internal/database/golinq"
	"github.com/the127/dockyard/internal/logging"

	_ "github.com/lib/pq"
)

func NewPostgresDatabase(pc config.PostgresConfig) (db.Database, error) {
	dbConnection, err := ConnectToDatabase(pc)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %v", err)
	}

	return golinqdatabase.NewDatabase(linq.Open(dbConnection, postgres.Dialect{}))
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
