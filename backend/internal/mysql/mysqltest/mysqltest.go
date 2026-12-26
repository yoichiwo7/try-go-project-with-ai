// Package mysqltest gives tests a migrated, empty database on a real MySQL server.
package mysqltest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"strings"
	"testing"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/mysql"
)

// Open creates a database that exists only for this test. The test fails when
// TEST_DATABASE_DSN is not set, so a missing server never looks like a pass.
func Open(t *testing.T) *sql.DB {
	t.Helper()
	serverDSN := os.Getenv("TEST_DATABASE_DSN")
	if serverDSN == "" {
		t.Fatal("TEST_DATABASE_DSN is not set: run the tests with `make test-backend`")
	}
	server, err := mysql.Open(t.Context(), serverDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })

	name := "test_" + strings.ToLower(rand.Text())
	if _, err := server.ExecContext(t.Context(), "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// t.Context is already canceled during cleanup.
		ctx := context.WithoutCancel(t.Context())
		if _, err := server.ExecContext(ctx, "DROP DATABASE "+name); err != nil {
			t.Error(err)
		}
	})

	db, err := mysql.Open(t.Context(), serverDSN+name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := mysql.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	return db
}
