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

// TestSearchCmd_IncludesClosedByDefault_WithFake verifies that search returns both
// open and closed issues when no --status flag is given (user story #5).
func TestSearchCmd_IncludesClosedByDefault_WithFake(t *testing.T) {
	openIssue := &types.Issue{
		ID: "test-020", Title: "Auth login flow", Status: types.StatusOpen,
		Priority: 1, IssueType: types.TypeFeature,
	}
	closedIssue := &types.Issue{
		ID: "test-021", Title: "Auth token refresh", Status: types.StatusClosed,
		Priority: 2, IssueType: types.TypeBug,
	}

	var receivedFilter types.IssueFilter

	fake := &testutil.FakeStorage{
		SearchIssuesFunc: func(_ context.Context, _ string, filter types.IssueFilter) ([]*types.Issue, error) {
			receivedFilter = filter
			return []*types.Issue{openIssue, closedIssue}, nil
		},
		GetLabelsForIssuesFunc: func(_ context.Context, _ []string) (map[string][]string, error) {
			return map[string][]string{}, nil
		},
	}

	cleanup := setupSearchTest(t, fake)
	defer cleanup()
	resetSearchFlags(t)

	output := captureStdout(t, func() error {
		searchCmd.Run(searchCmd, []string{"auth"})
		return nil
	})

	// Filter should NOT have Status set (no default filtering)
	if receivedFilter.Status != nil {
		t.Errorf("search should not set default Status filter, got %q", *receivedFilter.Status)
	}

	// Filter should NOT exclude any statuses (unlike list which excludes closed)
	if len(receivedFilter.ExcludeStatus) > 0 {
		t.Errorf("search should not exclude any statuses by default, got ExcludeStatus=%v", receivedFilter.ExcludeStatus)
	}

	// Both open and closed issues should appear in output
	if !strings.Contains(output, "test-020") {
		t.Errorf("output should contain open issue 'test-020'\nfull output:\n%s", output)
	}
	if !strings.Contains(output, "test-021") {
		t.Errorf("output should contain closed issue 'test-021'\nfull output:\n%s", output)
	}
	if !strings.Contains(output, "Found 2 issues") {
		t.Errorf("output should show both issues\nfull output:\n%s", output)
	}
}

// TestSearchCmd_StatusFilter_WithFake verifies that --status flag correctly
// narrows search results (user story #7).
func TestSearchCmd_StatusFilter_WithFake(t *testing.T) {
	var receivedFilter types.IssueFilter

	fake := &testutil.FakeStorage{
		SearchIssuesFunc: func(_ context.Context, _ string, filter types.IssueFilter) ([]*types.Issue, error) {
			receivedFilter = filter
			return []*types.Issue{
				{ID: "test-030", Title: "Resume parser", Status: types.StatusInProgress, Priority: 1, IssueType: types.TypeFeature},
			}, nil
		},
		GetLabelsForIssuesFunc: func(_ context.Context, _ []string) (map[string][]string, error) {
			return map[string][]string{}, nil
		},
	}

	cleanup := setupSearchTest(t, fake)
	defer cleanup()
	resetSearchFlags(t)
	_ = searchCmd.Flags().Set("status", "in_progress")

	output := captureStdout(t, func() error {
		searchCmd.Run(searchCmd, []string{"resume"})
		return nil
	})

	// Filter should have Status set to in_progress
	if receivedFilter.Status == nil {
		t.Fatal("search with --status should set Status filter")
	}
	if *receivedFilter.Status != types.StatusInProgress {
		t.Errorf("Status filter = %q, want %q", *receivedFilter.Status, types.StatusInProgress)
	}

	// Result should appear
	if !strings.Contains(output, "test-030") {
		t.Errorf("output should contain matching issue\nfull output:\n%s", output)
	}
	if !strings.Contains(output, "Resume parser") {
		t.Errorf("output should contain issue title\nfull output:\n%s", output)
	}
}

// TestSearchCmd_CompactFormat_WithFake verifies that search output uses the same
// compact format as `bd list` — status icon, ID, priority, type, title (user story #8).
//
// Current search format: "test-001 [P0] [bug] open - Title"
// Expected list format:  "○ test-001 [● P0] [bug] - Title"
func TestSearchCmd_CompactFormat_WithFake(t *testing.T) {
	fake := &testutil.FakeStorage{
		SearchIssuesFunc: func(_ context.Context, _ string, _ types.IssueFilter) ([]*types.Issue, error) {
			return []*types.Issue{
				{ID: "test-040", Title: "Fix auth bug", Status: types.StatusOpen, Priority: 0, IssueType: types.TypeBug},
				{ID: "test-041", Title: "Add auth cache", Status: types.StatusInProgress, Priority: 2, IssueType: types.TypeFeature},
			}, nil
		},
		GetLabelsForIssuesFunc: func(_ context.Context, _ []string) (map[string][]string, error) {
			return map[string][]string{}, nil
		},
	}

	cleanup := setupSearchTest(t, fake)
	defer cleanup()
	resetSearchFlags(t)

	output := captureStdout(t, func() error {
		searchCmd.Run(searchCmd, []string{"auth"})
		return nil
	})

	// Verify output uses formatIssueCompact style (same as list):
	// Each issue line should contain "- Title" (compact format uses " - " separator)
	// and should NOT contain status text like "open" or "in_progress" as words
	// (list compact format shows status via icon, not text)

	// The compact format should NOT include raw status text after type
	if strings.Contains(output, "[bug] open") {
		t.Errorf("output should not contain raw status text '[bug] open' (use status icon instead)\nfull output:\n%s", output)
	}
	if strings.Contains(output, "[feature] in_progress") {
		t.Errorf("output should not contain raw status text '[feature] in_progress' (use status icon instead)\nfull output:\n%s", output)
	}

	// Should still contain the issue data
	if !strings.Contains(output, "test-040") || !strings.Contains(output, "Fix auth bug") {
		t.Errorf("output missing issue test-040\nfull output:\n%s", output)
	}
	if !strings.Contains(output, "test-041") || !strings.Contains(output, "Add auth cache") {
		t.Errorf("output missing issue test-041\nfull output:\n%s", output)
	}
}
