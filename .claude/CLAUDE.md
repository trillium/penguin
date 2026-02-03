# TDD Workflow — Red Green Refactor

This project follows strict test-driven development. Every behavior change goes through the 🔴🟢🔵 cycle.

## Session Startup — Determine Phase

On every fresh session, recover TDD state before doing anything:

```bash
git log --oneline -10    # Read recent commits for phase tags
penguin list --status=in_progress   # Find active story
```

| Last commit tag | You are in | Next action |
|---|---|---|
| 🔴 RED | RED | Write implementation to make the failing test pass |
| 🟢 GREEN | GREEN | Refactor or start next story |
| 🔵 REFACTOR | REFACTOR | Continue refactoring or start next story |
| No tag / other | Between cycles | Pick next story from `penguin ready` |

## The Cycle

### 🔴 RED — Write a failing test

1. Pick a story from `penguin ready` or continue active work
2. `penguin update <id> --status=in_progress`
3. Write the test — describe the behavior you want
4. Run it — confirm it **fails**:
   ```bash
   go test ./path/to/package/ -run TestName -v -count=1
   ```
5. Commit the failing test:
   ```bash
   git add <test_file>
   git commit -m "🔴 test(<scope>): <what behavior is being tested> (<penguin-id>)"
   ```

**Rules:**
- The test MUST fail. If it passes, you're not testing new behavior.
- Only commit test files. No implementation code.
- The commit message describes the *behavior*, not the test mechanics.

### 🟢 GREEN — Make it pass

1. Write the **minimum** code to make the test pass
2. Run the test — confirm it **passes**:
   ```bash
   go test ./path/to/package/ -run TestName -v -count=1
   ```
3. Run the broader suite to check for regressions:
   ```bash
   ./scripts/test.sh ./path/to/package/
   ```
4. Commit the implementation:
   ```bash
   git add <implementation_files>
   git commit -m "🟢 feat|fix(<scope>): <what was implemented> (<penguin-id>)"
   ```

**Rules:**
- Minimum code only. Don't optimize, don't add extras.
- Only commit implementation files, not new tests.
- All tests must pass before committing.

### 🔵 REFACTOR — Clean up under green

1. Improve code quality (extract helpers, rename, simplify)
2. Run tests after **every** change — they must stay green:
   ```bash
   ./scripts/test.sh ./path/to/package/
   ```
3. Commit the refactoring:
   ```bash
   git add <changed_files>
   git commit -m "🔵 refactor(<scope>): <what was cleaned up> (<penguin-id>)"
   ```
4. Close the story if behavior is complete:
   ```bash
   penguin close <id> --reason="<summary>"
   ```

**Rules:**
- Refactor test code OR implementation code, not both in one commit.
- Tests must pass at every commit. If they break, revert and try smaller steps.
- This phase is optional — go straight to the next 🔴 if the code is clean.

## Commit Message Format

```
<emoji> <type>(<scope>): <description> (<penguin-id>)
```

| Phase | Emoji | Typical type | Example |
|---|---|---|---|
| RED | 🔴 | `test` | `🔴 test(storage): close issue with open dependents returns error (.openclaw-xyz)` |
| GREEN | 🟢 | `feat`, `fix` | `🟢 feat(storage): reject closing issues with open blockers (.openclaw-xyz)` |
| REFACTOR | 🔵 | `refactor` | `🔵 refactor(storage): extract blocker validation helper (.openclaw-xyz)` |

## Test Infrastructure

Use the shared helpers in `internal/testutil/`:

```go
store := testutil.CreateTestStore(t)     // Isolated SQLite per test
testutil.AssertNoError(t, err)           // Fatal on unexpected error
testutil.AssertError(t, err)             // Fatal if error expected but nil

// For command tests — inject fake, bypass SQLite:
fake := &testutil.FakeStorage{
    SearchIssuesFunc: func(...) ([]*types.Issue, error) {
        return cannedData, nil
    },
}
```

See `internal/storage/sqlite/create_get_test.go` for reference table-driven test pattern.
See `cmd/bd/count_unit_test.go` for reference command test with fakes.

## Continuous Feedback

Run in a separate terminal:
```bash
make test-watch
```
