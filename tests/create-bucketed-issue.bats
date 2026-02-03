#!/usr/bin/env bats

# Tests for create-bucketed-issue.sh
# Runs against an isolated beads DB in a temp directory so we never
# touch the real ~/.openclaw database.

SCRIPT_DIR="$(cd "$(dirname "$BATS_TEST_FILENAME")/../scripts" && pwd)"
# Use the forked Go binary, not Homebrew bd
PENGUIN_BD="${PENGUIN_BD:-$(go env GOPATH)/bin/bd}"

setup() {
  # Create an isolated beads environment per test
  TEST_OPENCLAW="$(mktemp -d)"
  cd "$TEST_OPENCLAW"
  git init --quiet
  "$PENGUIN_BD" init --prefix=penguin --quiet
}

teardown() {
  rm -rf "$TEST_OPENCLAW"
}

# Helper: run the script with overrides for test isolation
run_create() {
  OPENCLAW_DIR="$TEST_OPENCLAW" BD_BIN="$PENGUIN_BD" bash "$SCRIPT_DIR/create-bucketed-issue.sh" "$@"
}

@test "creates first issue in a bucket with ID 001" {
  run run_create foo "First task"
  [ "$status" -eq 0 ]

  # Verify the issue exists with the right ID
  local id
  id=$(cd "$TEST_OPENCLAW" && "$PENGUIN_BD" list --all --json | jq -r '.[0].id')
  [ "$id" = "foo-001" ]
}

@test "increments ID sequentially" {
  run_create bar "Task one"
  run_create bar "Task two"
  run_create bar "Task three"

  # Highest ID should be bar-003
  local highest
  highest=$(cd "$TEST_OPENCLAW" && "$PENGUIN_BD" list --all --label=bar --sort=id --reverse --limit=1 --json | jq -r '.[0].id')
  [ "$highest" = "bar-003" ]
}

@test "different buckets have independent sequences" {
  run_create foo "Foo task"
  run_create bar "Bar task"
  run_create foo "Another foo task"

  local foo_highest
  foo_highest=$(cd "$TEST_OPENCLAW" && "$PENGUIN_BD" list --all --label=foo --sort=id --reverse --limit=1 --json | jq -r '.[0].id')
  [ "$foo_highest" = "foo-002" ]

  local bar_highest
  bar_highest=$(cd "$TEST_OPENCLAW" && "$PENGUIN_BD" list --all --label=bar --sort=id --reverse --limit=1 --json | jq -r '.[0].id')
  [ "$bar_highest" = "bar-001" ]
}

@test "applies the bucket as a label" {
  run_create vrms "Fix login"

  local label
  label=$(cd "$TEST_OPENCLAW" && "$PENGUIN_BD" list --all --label=vrms --json | jq -r '.[0].id')
  [ "$label" = "vrms-001" ]
}

@test "passes extra flags through to bd create" {
  run_create foo "Urgent thing" --priority=0 --type=bug

  local result
  result=$(cd "$TEST_OPENCLAW" && "$PENGUIN_BD" show foo-001 --json)
  local priority
  priority=$(echo "$result" | jq -r 'if type == "array" then .[0].priority else .priority end')
  local type
  type=$(echo "$result" | jq -r 'if type == "array" then .[0].issue_type else .issue_type end')

  [ "$priority" -eq 0 ]
  [ "$type" = "bug" ]
}

@test "fails with no arguments" {
  run bash "$SCRIPT_DIR/create-bucketed-issue.sh"
  [ "$status" -ne 0 ]
}

@test "fails with only bucket, no title" {
  run bash "$SCRIPT_DIR/create-bucketed-issue.sh" foo
  [ "$status" -ne 0 ]
}
