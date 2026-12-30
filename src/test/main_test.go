package test

import (
	"fmt"
	"os"
	"testing"

	"bible-quest/src/store"
)

// TestMain builds a seeded in-memory SQLite database from the real migration
// files, so every test — game rounds, accounts, and admin tools — runs against
// the same schema and seed data the app applies on startup.
func TestMain(m *testing.M) {
	testStore, err := store.OpenDSN(":memory:")
	if err != nil {
		fmt.Fprintln(os.Stderr, "open test database:", err)
		os.Exit(1)
	}
	// A single connection keeps the in-memory database alive for the whole run.
	testStore.DB().SetMaxOpenConns(1)

	// go test runs with the working directory set to the package directory,
	// so the repository root is two levels up.
	if err := testStore.Migrate(os.DirFS("../.."), "migrations"); err != nil {
		fmt.Fprintln(os.Stderr, "migrate test database:", err)
		testStore.Close()
		os.Exit(1)
	}

	store.SetDefault(testStore)
	code := m.Run()
	testStore.Close()
	os.Exit(code)
}

// requireStore returns the default store or fails the test.
func requireStore(t *testing.T) *store.Store {
	t.Helper()

	s := store.Default()
	if s == nil {
		t.Fatal("the test store is not configured")
	}
	return s
}
