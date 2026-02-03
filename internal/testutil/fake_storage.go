package testutil

import (
	"context"
	"database/sql"

	"github.com/steveyegge/beads/internal/storage"
	"github.com/steveyegge/beads/internal/types"
)

// FakeStorage is a hand-written fake implementing storage.Storage for unit tests.
//
// It embeds the storage.Storage interface so it satisfies the contract without
// implementing every method. Any method not explicitly overridden via a function
// field will panic with a nil pointer dereference — this is intentional: it
// surfaces unexpected calls during tests rather than silently returning zero values.
//
// Usage:
//
//	fake := &testutil.FakeStorage{
//	    SearchIssuesFunc: func(ctx context.Context, query string, filter types.IssueFilter) ([]*types.Issue, error) {
//	        return []*types.Issue{{Title: "test", Status: types.StatusOpen}}, nil
//	    },
//	}
//	// pass fake as storage.Storage to the code under test
type FakeStorage struct {
	storage.Storage // embedded interface; nil → panics on unoverridden methods

	CreateIssueFunc      func(ctx context.Context, issue *types.Issue, actor string) error
	GetIssueFunc         func(ctx context.Context, id string) (*types.Issue, error)
	SearchIssuesFunc     func(ctx context.Context, query string, filter types.IssueFilter) ([]*types.Issue, error)
	GetStatisticsFunc    func(ctx context.Context) (*types.Statistics, error)
	GetReadyWorkFunc     func(ctx context.Context, filter types.WorkFilter) ([]*types.Issue, error)
	GetLabelsForIssuesFunc func(ctx context.Context, issueIDs []string) (map[string][]string, error)
	CloseFunc            func() error
	PathFunc             func() string
}

func (f *FakeStorage) CreateIssue(ctx context.Context, issue *types.Issue, actor string) error {
	return f.CreateIssueFunc(ctx, issue, actor)
}

func (f *FakeStorage) GetIssue(ctx context.Context, id string) (*types.Issue, error) {
	return f.GetIssueFunc(ctx, id)
}

func (f *FakeStorage) SearchIssues(ctx context.Context, query string, filter types.IssueFilter) ([]*types.Issue, error) {
	return f.SearchIssuesFunc(ctx, query, filter)
}

func (f *FakeStorage) GetStatistics(ctx context.Context) (*types.Statistics, error) {
	return f.GetStatisticsFunc(ctx)
}

func (f *FakeStorage) GetReadyWork(ctx context.Context, filter types.WorkFilter) ([]*types.Issue, error) {
	return f.GetReadyWorkFunc(ctx, filter)
}

func (f *FakeStorage) GetLabelsForIssues(ctx context.Context, issueIDs []string) (map[string][]string, error) {
	return f.GetLabelsForIssuesFunc(ctx, issueIDs)
}

func (f *FakeStorage) Close() error {
	if f.CloseFunc != nil {
		return f.CloseFunc()
	}
	return nil
}

func (f *FakeStorage) Path() string {
	if f.PathFunc != nil {
		return f.PathFunc()
	}
	return "/fake/path"
}

func (f *FakeStorage) UnderlyingDB() *sql.DB { return nil }

func (f *FakeStorage) UnderlyingConn(ctx context.Context) (*sql.Conn, error) { return nil, nil }

func (f *FakeStorage) RunInTransaction(ctx context.Context, fn func(tx storage.Transaction) error) error {
	return nil
}

// SetConfig and GetConfig are frequently called during command setup.
func (f *FakeStorage) SetConfig(ctx context.Context, key, value string) error { return nil }

func (f *FakeStorage) GetConfig(ctx context.Context, key string) (string, error) { return "", nil }

func (f *FakeStorage) GetMetadata(ctx context.Context, key string) (string, error) { return "", nil }

func (f *FakeStorage) SetMetadata(ctx context.Context, key, value string) error { return nil }
