package sqlite_test

import (
	"context"
	"testing"

	"github.com/steveyegge/beads/internal/testutil"
	"github.com/steveyegge/beads/internal/types"
)

// TestStore_SearchIssues_ByNotes verifies that the general query parameter
// matches text in the notes field, not just title/description/id (user story #4).
func TestStore_SearchIssues_ByNotes(t *testing.T) {
	t.Parallel()

	store := testutil.CreateTestStore(t)
	ctx := context.Background()

	// Create an issue with distinctive notes but no matching title/description
	issue := &types.Issue{
		Title:       "API integration task",
		Description: "Connect to the payment gateway",
		Status:      types.StatusOpen,
		Priority:    2,
		IssueType:   types.TypeTask,
	}
	err := store.CreateIssue(ctx, issue, "test-user")
	testutil.AssertNoError(t, err)

	// Add notes with a unique phrase
	err = store.UpdateIssue(ctx, issue.ID, map[string]interface{}{
		"notes": "blocked by API rate limiting from upstream vendor",
	}, "test-user")
	testutil.AssertNoError(t, err)

	// Search by a phrase only in notes — should find the issue
	results, err := store.SearchIssues(ctx, "rate limiting", types.IssueFilter{})
	testutil.AssertNoError(t, err)

	if len(results) != 1 {
		t.Fatalf("SearchIssues(\"rate limiting\") returned %d results, want 1", len(results))
	}
	if results[0].ID != issue.ID {
		t.Errorf("SearchIssues returned issue %q, want %q", results[0].ID, issue.ID)
	}
}

// TestStore_SearchIssues_ByLabels verifies that the general query parameter
// matches label text, not just title/description/id (user story #3).
func TestStore_SearchIssues_ByLabels(t *testing.T) {
	t.Parallel()

	store := testutil.CreateTestStore(t)
	ctx := context.Background()

	// Create an issue with no matching title/description but a matching label
	issue := &types.Issue{
		Title:       "Weekly standup automation",
		Description: "Automate standup report generation",
		Status:      types.StatusOpen,
		Priority:    3,
		IssueType:   types.TypeTask,
	}
	err := store.CreateIssue(ctx, issue, "test-user")
	testutil.AssertNoError(t, err)

	// Add a label
	err = store.AddLabel(ctx, issue.ID, "vrms", "test-user")
	testutil.AssertNoError(t, err)

	// Search by label text — should find the issue
	results, err := store.SearchIssues(ctx, "vrms", types.IssueFilter{})
	testutil.AssertNoError(t, err)

	if len(results) != 1 {
		t.Fatalf("SearchIssues(\"vrms\") returned %d results, want 1", len(results))
	}
	if results[0].ID != issue.ID {
		t.Errorf("SearchIssues returned issue %q, want %q", results[0].ID, issue.ID)
	}
}

// TestStore_SearchIssues_MultiField verifies that a single query matches across
// title, description, notes, and labels simultaneously (user story #9).
func TestStore_SearchIssues_MultiField(t *testing.T) {
	t.Parallel()

	store := testutil.CreateTestStore(t)
	ctx := context.Background()

	// Issue matched by title
	titleIssue := &types.Issue{
		Title: "Tax filing deadline reminder", Description: "Set up calendar alerts",
		Status: types.StatusOpen, Priority: 1, IssueType: types.TypeTask,
	}
	// Issue matched by description
	descIssue := &types.Issue{
		Title: "Financial planning Q1", Description: "Review tax obligations for the quarter",
		Status: types.StatusOpen, Priority: 2, IssueType: types.TypeTask,
	}
	// Issue matched by notes only
	notesIssue := &types.Issue{
		Title: "Vendor contract review", Description: "Check SLA compliance",
		Status: types.StatusOpen, Priority: 3, IssueType: types.TypeTask,
	}
	// Issue matched by label only
	labelIssue := &types.Issue{
		Title: "Annual compliance audit", Description: "Review regulatory requirements",
		Status: types.StatusOpen, Priority: 2, IssueType: types.TypeTask,
	}

	for _, iss := range []*types.Issue{titleIssue, descIssue, notesIssue, labelIssue} {
		err := store.CreateIssue(ctx, iss, "test-user")
		testutil.AssertNoError(t, err)
	}

	// Add notes to notesIssue
	err := store.UpdateIssue(ctx, notesIssue.ID, map[string]interface{}{
		"notes": "vendor charges include tax surcharge",
	}, "test-user")
	testutil.AssertNoError(t, err)

	// Add label to labelIssue
	err = store.AddLabel(ctx, labelIssue.ID, "tax", "test-user")
	testutil.AssertNoError(t, err)

	// Search for "tax" — should find all 4 issues (title, description, notes, label)
	results, err := store.SearchIssues(ctx, "tax", types.IssueFilter{})
	testutil.AssertNoError(t, err)

	if len(results) != 4 {
		ids := make([]string, len(results))
		for i, r := range results {
			ids[i] = r.ID
		}
		t.Errorf("SearchIssues(\"tax\") returned %d results %v, want 4 (title+desc+notes+label matches)",
			len(results), ids)
	}
}

// TestStore_SearchIssues_CaseInsensitive verifies that search is case-insensitive
// by default (user story #6).
func TestStore_SearchIssues_CaseInsensitive(t *testing.T) {
	t.Parallel()

	store := testutil.CreateTestStore(t)
	ctx := context.Background()

	issue := &types.Issue{
		Title:     "GTD Weekly Review Process",
		Status:    types.StatusOpen,
		Priority:  2,
		IssueType: types.TypeTask,
	}
	err := store.CreateIssue(ctx, issue, "test-user")
	testutil.AssertNoError(t, err)

	// Search with different cases — all should return the same result
	for _, query := range []string{"gtd", "GTD", "Gtd", "gTd"} {
		results, err := store.SearchIssues(ctx, query, types.IssueFilter{})
		testutil.AssertNoError(t, err)

		if len(results) != 1 {
			t.Errorf("SearchIssues(%q) returned %d results, want 1", query, len(results))
		}
	}
}

// TestStore_SearchIssues_SubstringMatch verifies that search uses substring
// matching — "tax" matches "taxes", "taxation", "tax-filing" (user story #10).
func TestStore_SearchIssues_SubstringMatch(t *testing.T) {
	t.Parallel()

	store := testutil.CreateTestStore(t)
	ctx := context.Background()

	issues := []*types.Issue{
		{Title: "File taxes for 2025", Status: types.StatusOpen, Priority: 1, IssueType: types.TypeTask},
		{Title: "Research taxation rules", Status: types.StatusOpen, Priority: 2, IssueType: types.TypeTask},
		{Title: "Set up tax-filing system", Status: types.StatusOpen, Priority: 3, IssueType: types.TypeTask},
	}
	for _, iss := range issues {
		err := store.CreateIssue(ctx, iss, "test-user")
		testutil.AssertNoError(t, err)
	}

	// "tax" should match all three via substring matching
	results, err := store.SearchIssues(ctx, "tax", types.IssueFilter{})
	testutil.AssertNoError(t, err)

	if len(results) != 3 {
		t.Errorf("SearchIssues(\"tax\") returned %d results, want 3 (substring match)", len(results))
	}
}
