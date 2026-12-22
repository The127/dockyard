package inmemory

import (
	"database/sql"
	"fmt"

	"github.com/The127/golinq/dialect/sqlite"
	"github.com/The127/golinq/linq"

	db "github.com/the127/dockyard/internal/database"
	golinqdatabase "github.com/the127/dockyard/internal/database/golinq"

	_ "modernc.org/sqlite"
)

// NewInMemoryDatabase keeps everything in an SQLite database in memory, so
// the data is gone when the process ends.
func NewInMemoryDatabase() (db.Database, error) {
	connection, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("opening the in memory database: %w", err)
	}

	// Every connection to an in memory database has its own empty database,
	// so there must be only one.
	connection.SetMaxOpenConns(1)

	return golinqdatabase.NewDatabase(linq.Open(connection, sqlite.Dialect{}))
}
