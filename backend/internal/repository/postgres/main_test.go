package postgres

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// testPool is connected to a real PostgreSQL shared by every test in this package.
var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	code, err := runTests(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "postgres tests (is Docker running?):", err)
		os.Exit(1)
	}
	os.Exit(code)
}

// runTests is separate from TestMain because os.Exit skips deferred calls.
func runTests(m *testing.M) (int, error) {
	ctx := context.Background()

	// Glob returns the files sorted by name, so they run in migration order.
	migrations, err := filepath.Glob("../../../migrations/*.up.sql")
	if err != nil {
		return 0, fmt.Errorf("find migrations: %w", err)
	}
	if len(migrations) == 0 {
		return 0, fmt.Errorf("no migrations found")
	}

	container, err := tcpostgres.Run(ctx, "postgres:18",
		tcpostgres.WithOrderedInitScripts(migrations...),
		tcpostgres.BasicWaitStrategies(),
	)
	defer func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			fmt.Fprintln(os.Stderr, "terminate container:", err)
		}
	}()
	if err != nil {
		return 0, fmt.Errorf("start container: %w", err)
	}

	url, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return 0, fmt.Errorf("connection string: %w", err)
	}
	testPool, err = Open(ctx, url)
	if err != nil {
		return 0, fmt.Errorf("open pool: %w", err)
	}
	defer testPool.Close()

	return m.Run(), nil
}

// resetDB empties the tables so that each test starts clean. Tests share one
// database, so they must not call t.Parallel.
func resetDB(t *testing.T) {
	t.Helper()
	if _, err := testPool.Exec(context.Background(), "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("reset database: %v", err)
	}
}
