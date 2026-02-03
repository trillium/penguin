// Package testutil provides shared test helpers for the beads codebase.
//
// These helpers reduce boilerplate across test files and establish
// consistent patterns for error checking and test store creation.
package testutil

import (
	"context"
	"testing"

	"github.com/steveyegge/beads/internal/storage/sqlite"
)

// AssertNoError fails the test immediately if err is non-nil.
// Use this for setup operations where an error means the test cannot proceed.
//
//	store := testutil.CreateTestStore(t)
//	err := store.CreateIssue(ctx, issue, "test")
//	testutil.AssertNoError(t, err)
func AssertNoError(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// AssertError fails the test if err is nil. Use this when an operation
// is expected to return an error.
func AssertError(t testing.TB, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

// CreateTestStore creates an isolated SQLiteStorage backed by a temp file
// in t.TempDir(). The store is configured with issue_prefix "test" and
// is automatically closed when the test ends.
//
// Each call returns a completely independent database, safe for use
// with t.Parallel().
func CreateTestStore(t testing.TB) *sqlite.SQLiteStorage {
	t.Helper()

	dbPath := t.TempDir() + "/test.db"
	ctx := context.Background()

	store, err := sqlite.New(ctx, dbPath)
	if err != nil {
		t.Fatalf("CreateTestStore: failed to open database: %v", err)
	}

	t.Cleanup(func() {
		if cerr := store.Close(); cerr != nil {
			t.Errorf("CreateTestStore: failed to close database: %v", cerr)
		}
	})

	// Set issue_prefix to prevent "database not initialized" errors (bd-166)
	if err := store.SetConfig(ctx, "issue_prefix", "test"); err != nil {
		_ = store.Close()
		t.Fatalf("CreateTestStore: failed to set issue_prefix: %v", err)
	}

	return store
}
