package main

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/steveyegge/beads/internal/testutil"
	"github.com/steveyegge/beads/internal/types"
)

// countTestMu serializes tests that mutate package-level globals (store, rootCtx, etc.).
// Cobra and the global state in main are not thread-safe.
var countTestMu sync.Mutex

// setupCountTest injects a FakeStorage and configures globals for a direct-mode
// command test. It returns a cleanup function that restores original state.
//
// This is the reference pattern for unit-testing Cobra commands with fakes:
//  1. Lock the global mutex (Cobra globals aren't thread-safe)
//  2. Save and replace globals (store, rootCtx, daemonClient, flags)
//  3. Run the command
//  4. Restore globals in cleanup
func setupCountTest(t *testing.T, fake *testutil.FakeStorage) func() {
	t.Helper()
	countTestMu.Lock()

	// Save originals
	origStore := store
	origCtx := rootCtx
	origCancel := rootCancel
	origDaemon := daemonClient
	origJSON := jsonOutput
	origStale := allowStale

	// Inject fake and configure for direct mode
	store = fake
	rootCtx, rootCancel = context.WithCancel(context.Background())
	daemonClient = nil // force direct mode (no RPC)
	allowStale = true  // skip JSONL freshness check
	jsonOutput = true  // machine-parseable output

	return func() {
		// Restore
		store = origStore
		rootCtx = origCtx
		rootCancel = origCancel
		daemonClient = origDaemon
		jsonOutput = origJSON
		allowStale = origStale
		countTestMu.Unlock()
	}
}

// resetCountFlags resets all count command flags to defaults between subtests.
func resetCountFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"by-status", "by-priority", "by-type", "by-assignee", "by-label",
	} {
		_ = countCmd.Flags().Set(name, "false")
	}
	for _, name := range []string{
		"status", "assignee", "type", "title",
	} {
		_ = countCmd.Flags().Set(name, "")
	}
}

// TestCountCmd_DirectMode_WithFake demonstrates unit-testing a Cobra command
// using a hand-written FakeStorage. The fake returns canned data so the test
// verifies command logic (filtering, formatting) without touching SQLite.
func TestCountCmd_DirectMode_WithFake(t *testing.T) {
	// Canned issues returned by the fake
	canned := []*types.Issue{
		{ID: "test-001", Title: "Fix login bug", Status: types.StatusOpen, Priority: 0, IssueType: types.TypeBug},
		{ID: "test-002", Title: "Add dark mode", Status: types.StatusOpen, Priority: 2, IssueType: types.TypeFeature},
		{ID: "test-003", Title: "Update docs", Status: types.StatusClosed, Priority: 3, IssueType: types.TypeChore},
	}

	tests := []struct {
		name      string
		issues    []*types.Issue // what SearchIssues returns
		wantCount int
	}{
		{
			name:      "counts all issues",
			issues:    canned,
			wantCount: 3,
		},
		{
			name:      "empty database returns zero",
			issues:    []*types.Issue{},
			wantCount: 0,
		},
		{
			name:      "single issue",
			issues:    canned[:1],
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &testutil.FakeStorage{
				SearchIssuesFunc: func(_ context.Context, _ string, _ types.IssueFilter) ([]*types.Issue, error) {
					return tt.issues, nil
				},
			}

			cleanup := setupCountTest(t, fake)
			defer cleanup()
			resetCountFlags(t)

			// Use existing captureStdout (from init_test.go) which takes func() error
			output := captureStdout(t, func() error {
				countCmd.Run(countCmd, []string{})
				return nil
			})

			var result struct {
				Count int `json:"count"`
			}
			if err := json.Unmarshal([]byte(output), &result); err != nil {
				t.Fatalf("failed to parse JSON output %q: %v", output, err)
			}
			if result.Count != tt.wantCount {
				t.Errorf("count = %d, want %d", result.Count, tt.wantCount)
			}
		})
	}
}

// TestCountCmd_ByStatus_WithFake verifies grouped output using a fake.
func TestCountCmd_ByStatus_WithFake(t *testing.T) {
	fake := &testutil.FakeStorage{
		SearchIssuesFunc: func(_ context.Context, _ string, _ types.IssueFilter) ([]*types.Issue, error) {
			return []*types.Issue{
				{ID: "test-001", Status: types.StatusOpen},
				{ID: "test-002", Status: types.StatusOpen},
				{ID: "test-003", Status: types.StatusClosed},
			}, nil
		},
	}

	cleanup := setupCountTest(t, fake)
	defer cleanup()
	resetCountFlags(t)
	_ = countCmd.Flags().Set("by-status", "true")

	output := captureStdout(t, func() error {
		countCmd.Run(countCmd, []string{})
		return nil
	})

	var result struct {
		Total  int `json:"total"`
		Groups []struct {
			Group string `json:"group"`
			Count int    `json:"count"`
		} `json:"groups"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("failed to parse JSON output %q: %v", output, err)
	}
	if result.Total != 3 {
		t.Errorf("total = %d, want 3", result.Total)
	}

	// Build map for flexible assertion
	groupCounts := make(map[string]int)
	for _, g := range result.Groups {
		groupCounts[g.Group] = g.Count
	}
	if groupCounts["open"] != 2 {
		t.Errorf("open count = %d, want 2", groupCounts["open"])
	}
	if groupCounts["closed"] != 1 {
		t.Errorf("closed count = %d, want 1", groupCounts["closed"])
	}
}
