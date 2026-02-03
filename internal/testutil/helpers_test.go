package testutil

import (
	"context"
	"errors"
	"testing"

	"github.com/steveyegge/beads/internal/types"
)

func TestAssertNoError_PassesOnNil(t *testing.T) {
	// Should not panic or fail
	AssertNoError(t, nil)
}

func TestAssertError_PassesOnError(t *testing.T) {
	AssertError(t, errors.New("something broke"))
}

func TestCreateTestStore_ReturnsWorkingStore(t *testing.T) {
	store := CreateTestStore(t)
	ctx := context.Background()

	// Verify the store is functional by creating and retrieving an issue
	issue := &types.Issue{
		Title:     "test issue",
		Status:    types.StatusOpen,
		Priority:  2,
		IssueType: types.TypeTask,
	}
	if err := store.CreateIssue(ctx, issue, "test-user"); err != nil {
		t.Fatalf("CreateIssue failed: %v", err)
	}

	got, err := store.GetIssue(ctx, issue.ID)
	if err != nil {
		t.Fatalf("GetIssue(%q) failed: %v", issue.ID, err)
	}
	if got.Title != "test issue" {
		t.Errorf("GetIssue(%q).Title = %q, want %q", issue.ID, got.Title, "test issue")
	}
}

func TestCreateTestStore_IsolatesBetweenCalls(t *testing.T) {
	store1 := CreateTestStore(t)
	store2 := CreateTestStore(t)
	ctx := context.Background()

	// Create issue in store1
	issue := &types.Issue{
		Title:     "only in store1",
		Status:    types.StatusOpen,
		Priority:  2,
		IssueType: types.TypeTask,
	}
	if err := store1.CreateIssue(ctx, issue, "test-user"); err != nil {
		t.Fatalf("CreateIssue in store1 failed: %v", err)
	}

	// store2 should have no issues
	issues, err := store2.SearchIssues(ctx, "", types.IssueFilter{})
	if err != nil {
		t.Fatalf("SearchIssues in store2 failed: %v", err)
	}
	if len(issues) != 0 {
		t.Errorf("store2 has %d issues, want 0 (stores not isolated)", len(issues))
	}
}
