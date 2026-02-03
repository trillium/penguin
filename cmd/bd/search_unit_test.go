package main

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/steveyegge/beads/internal/testutil"
	"github.com/steveyegge/beads/internal/types"
)

// searchTestMu serializes tests that mutate package-level globals (store, rootCtx, etc.).
var searchTestMu sync.Mutex

// setupSearchTest injects a FakeStorage and configures globals for a direct-mode
// search command test. Returns a cleanup function that restores original state.
func setupSearchTest(t *testing.T, fake *testutil.FakeStorage) func() {
	t.Helper()
	searchTestMu.Lock()

	origStore := store
	origCtx := rootCtx
	origCancel := rootCancel
	origDaemon := daemonClient
	origJSON := jsonOutput
	origStale := allowStale
	origNoAutoImport := noAutoImport

	store = fake
	rootCtx, rootCancel = context.WithCancel(context.Background())
	daemonClient = nil
	allowStale = true
	jsonOutput = false
	noAutoImport = true

	return func() {
		store = origStore
		rootCtx = origCtx
		rootCancel = origCancel
		daemonClient = origDaemon
		jsonOutput = origJSON
		allowStale = origStale
		noAutoImport = origNoAutoImport
		searchTestMu.Unlock()
	}
}

// resetSearchFlags resets all search command flags to defaults between subtests.
func resetSearchFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{"query", "status", "assignee", "type", "sort"} {
		_ = searchCmd.Flags().Set(name, "")
	}
	for _, name := range []string{"long", "reverse"} {
		_ = searchCmd.Flags().Set(name, "false")
	}
	_ = searchCmd.Flags().Set("limit", "50")
}

// TestSearchCmd_ByTitle_WithFake verifies that `bd search "GTD"` passes the query
// to SearchIssues and displays matching results (user story #1).
func TestSearchCmd_ByTitle_WithFake(t *testing.T) {
	canned := []*types.Issue{
		{ID: "test-001", Title: "GTD workflow setup", Status: types.StatusOpen, Priority: 2, IssueType: types.TypeTask},
		{ID: "test-002", Title: "GTD weekly review", Status: types.StatusOpen, Priority: 1, IssueType: types.TypeTask},
	}

	tests := []struct {
		name       string
		query      string
		issues     []*types.Issue
		wantQuery  string
		wantInOut  []string // substrings expected in output
		wantNotOut []string // substrings NOT expected in output
	}{
		{
			name:      "search by title returns matching issues",
			query:     "GTD",
			issues:    canned,
			wantQuery: "GTD",
			wantInOut: []string{
				"Found 2 issues matching 'GTD'",
				"test-001",
				"GTD workflow setup",
				"test-002",
				"GTD weekly review",
			},
		},
		{
			name:      "search with no matches",
			query:     "nonexistent",
			issues:    []*types.Issue{},
			wantQuery: "nonexistent",
			wantInOut: []string{
				"No issues found matching 'nonexistent'",
			},
		},
		{
			name:   "search returns single match",
			query:  "weekly",
			issues: canned[1:],
			wantQuery: "weekly",
			wantInOut: []string{
				"Found 1 issues matching 'weekly'",
				"test-002",
				"GTD weekly review",
			},
			wantNotOut: []string{
				"test-001",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var receivedQuery string

			fake := &testutil.FakeStorage{
				SearchIssuesFunc: func(_ context.Context, query string, _ types.IssueFilter) ([]*types.Issue, error) {
					receivedQuery = query
					return tt.issues, nil
				},
				GetLabelsForIssuesFunc: func(_ context.Context, _ []string) (map[string][]string, error) {
					return map[string][]string{}, nil
				},
			}

			cleanup := setupSearchTest(t, fake)
			defer cleanup()
			resetSearchFlags(t)

			output := captureStdout(t, func() error {
				searchCmd.Run(searchCmd, []string{tt.query})
				return nil
			})

			// Verify the query was passed through to SearchIssues
			if receivedQuery != tt.wantQuery {
				t.Errorf("SearchIssues received query %q, want %q", receivedQuery, tt.wantQuery)
			}

			// Verify expected substrings in output
			for _, want := range tt.wantInOut {
				if !strings.Contains(output, want) {
					t.Errorf("output missing expected substring %q\nfull output:\n%s", want, output)
				}
			}

			// Verify unexpected substrings NOT in output
			for _, notWant := range tt.wantNotOut {
				if strings.Contains(output, notWant) {
					t.Errorf("output should not contain %q\nfull output:\n%s", notWant, output)
				}
			}
		})
	}
}

// TestSearchCmd_ByDescription_WithFake verifies that search finds issues where the
// query matches description text even when titles don't match (user story #2).
func TestSearchCmd_ByDescription_WithFake(t *testing.T) {
	// The fake simulates the storage layer returning a match on description content.
	// At the command layer we verify the query is passed through and results display.
	descriptionMatch := &types.Issue{
		ID:          "test-010",
		Title:       "Productivity system research",
		Description: "Review David Allen's Getting Things Done methodology",
		Status:      types.StatusOpen,
		Priority:    2,
		IssueType:   types.TypeTask,
	}

	var receivedQuery string

	fake := &testutil.FakeStorage{
		SearchIssuesFunc: func(_ context.Context, query string, _ types.IssueFilter) ([]*types.Issue, error) {
			receivedQuery = query
			// Simulate storage finding the match in description
			return []*types.Issue{descriptionMatch}, nil
		},
		GetLabelsForIssuesFunc: func(_ context.Context, _ []string) (map[string][]string, error) {
			return map[string][]string{}, nil
		},
	}

	cleanup := setupSearchTest(t, fake)
	defer cleanup()
	resetSearchFlags(t)

	output := captureStdout(t, func() error {
		searchCmd.Run(searchCmd, []string{"David", "Allen"})
		return nil
	})

	// Query should be joined from positional args
	if receivedQuery != "David Allen" {
		t.Errorf("SearchIssues received query %q, want %q", receivedQuery, "David Allen")
	}

	// Result should appear even though title doesn't contain "David Allen"
	if !strings.Contains(output, "test-010") {
		t.Errorf("output should contain issue ID 'test-010'\nfull output:\n%s", output)
	}
	if !strings.Contains(output, "Productivity system research") {
		t.Errorf("output should contain issue title\nfull output:\n%s", output)
	}
	if !strings.Contains(output, "Found 1 issues matching 'David Allen'") {
		t.Errorf("output should show match count\nfull output:\n%s", output)
	}
}
