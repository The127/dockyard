package postgres_test

import (
	"context"
	"database/sql"
	_ "embed"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/the127/dockyard/internal/database/postgres"
	"github.com/the127/dockyard/internal/repositories"
)

// sqlMigrateSchema is the schema an older version of dockyard made with
// sql-migrate, with a few rows.
//
//go:embed testdata/sql_migrate_schema.sql
var sqlMigrateSchema string

// createScratchDatabase makes an empty database that the test drops at its end.
func createScratchDatabase(t *testing.T) string {
	t.Helper()

	admin, err := postgres.ConnectToDatabase(testPostgresConfig(t, "postgres"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })

	name := "scratch_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, err = admin.Exec("CREATE DATABASE " + name)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = admin.Exec("DROP DATABASE " + name + " WITH (FORCE)") })

	return name
}

// describeSchema lists the columns, indexes and constraints of the database as
// text, so two databases can be compared.
func describeSchema(t *testing.T, conn *sql.DB) []string {
	t.Helper()

	queries := []string{
		`SELECT 'column ' || table_name || '.' || column_name || ' ' || data_type || ' null=' || is_nullable ||
		        ' default=' || coalesce(column_default, '')
		 FROM information_schema.columns
		 WHERE table_schema = 'public' AND table_name NOT IN ('gorp_migrations')`,
		`SELECT 'index ' || indexdef FROM pg_indexes WHERE schemaname = 'public' AND tablename NOT IN ('gorp_migrations')`,
		`SELECT 'constraint ' || conrelid::regclass || ' ' || conname || ' ' || pg_get_constraintdef(oid)
		 FROM pg_constraint
		 WHERE connamespace = 'public'::regnamespace AND conrelid::regclass::text NOT IN ('gorp_migrations')`,
	}

	var described []string
	for _, query := range queries {
		rows, err := conn.Query(query)
		require.NoError(t, err)

		for rows.Next() {
			var line string
			require.NoError(t, rows.Scan(&line))
			described = append(described, line)
		}
		require.NoError(t, rows.Err())
		require.NoError(t, rows.Close())
	}

	return described
}

func TestMigrateAdoptsADatabaseOfAnOlderVersion(t *testing.T) {
	oldName, freshName := createScratchDatabase(t), createScratchDatabase(t)

	oldConn, err := postgres.ConnectToDatabase(testPostgresConfig(t, oldName))
	require.NoError(t, err)
	t.Cleanup(func() { _ = oldConn.Close() })
	_, err = oldConn.Exec(sqlMigrateSchema)
	require.NoError(t, err)

	oldDatabase, err := postgres.NewPostgresDatabase(testPostgresConfig(t, oldName))
	require.NoError(t, err)
	require.NoError(t, oldDatabase.Migrate())

	freshDatabase, err := postgres.NewPostgresDatabase(testPostgresConfig(t, freshName))
	require.NoError(t, err)
	require.NoError(t, freshDatabase.Migrate())
	freshConn, err := postgres.ConnectToDatabase(testPostgresConfig(t, freshName))
	require.NoError(t, err)
	t.Cleanup(func() { _ = freshConn.Close() })

	t.Run("the schema is the one of a new database", func(t *testing.T) {
		require.ElementsMatch(t, describeSchema(t, freshConn), describeSchema(t, oldConn))
	})

	t.Run("it forgets the history of sql-migrate", func(t *testing.T) {
		var historyTable sql.NullString
		require.NoError(t, oldConn.QueryRow("SELECT to_regclass('gorp_migrations')::text").Scan(&historyTable))
		require.False(t, historyTable.Valid)
	})

	t.Run("it keeps the rows and works with them", func(t *testing.T) {
		ctx := context.Background()
		dbContext, err := oldDatabase.NewContext(ctx)
		require.NoError(t, err)

		tenant, err := dbContext.Tenants().Single(ctx, repositories.NewTenantFilter().BySlug("old-tenant"))
		require.NoError(t, err)
		require.Equal(t, map[string]string{"admins": "admin"}, tenant.GetOidcRoleMapping())

		tenant.SetDisplayName("Renamed")
		dbContext.Tenants().Update(tenant)
		require.NoError(t, dbContext.SaveChanges(ctx))

		file, err := dbContext.Files().Single(ctx, repositories.NewFileFilter().ByDigest("sha256:file"))
		require.NoError(t, err)
		require.Equal(t, int64(len("readme")), file.GetSize(), "a missing size is filled in from the data")
	})

	t.Run("a second start changes nothing", func(t *testing.T) {
		before := describeSchema(t, oldConn)

		require.NoError(t, oldDatabase.Migrate())

		require.ElementsMatch(t, before, describeSchema(t, oldConn))
	})

	t.Run("it refuses a database that missed a migration of the older version", func(t *testing.T) {
		incompleteName := createScratchDatabase(t)
		incompleteConn, err := postgres.ConnectToDatabase(testPostgresConfig(t, incompleteName))
		require.NoError(t, err)
		t.Cleanup(func() { _ = incompleteConn.Close() })
		_, err = incompleteConn.Exec(sqlMigrateSchema)
		require.NoError(t, err)
		_, err = incompleteConn.Exec("DELETE FROM gorp_migrations WHERE id = '002_manifest_media_type.sql'")
		require.NoError(t, err)

		incompleteDatabase, err := postgres.NewPostgresDatabase(testPostgresConfig(t, incompleteName))
		require.NoError(t, err)

		err = incompleteDatabase.Migrate()

		require.ErrorContains(t, err, "002_manifest_media_type.sql")
	})
}
