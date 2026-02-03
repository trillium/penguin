#!/usr/bin/env bash
# Create a beads issue in ~/.openclaw with a bucketed sequential ID.
#
# Usage: create-bucketed-issue.sh <bucket> <title> [extra bd create flags...]
#
# The bucket (e.g. "foo", "bar", "vrms") becomes both the ID prefix
# and a label. IDs are zero-padded to 3 digits: foo-001, bar-050, etc.
#
# Examples:
#   create-bucketed-issue.sh foo "Repair tire"
#   create-bucketed-issue.sh bar "Deploy v2" --priority=1 --type=feature
#   create-bucketed-issue.sh vrms "Fix login bug" -p 0 -t bug

set -euo pipefail

# Allow overrides for testing
OPENCLAW_DIR="${OPENCLAW_DIR:-$HOME/.openclaw}"
BD_BIN="${BD_BIN:-bd}"
PAD_WIDTH=3

bucket="${1:?Usage: create-bucketed-issue.sh <bucket> <title> [flags...]}"
title="${2:?Usage: create-bucketed-issue.sh <bucket> <title> [flags...]}"
shift 2

# Find the highest existing issue number in this bucket.
# Falls back to 0 if no issues exist yet.
highest=$(
  cd "$OPENCLAW_DIR" && \
  "$BD_BIN" list --all --label="$bucket" --sort=id --reverse --limit=1 --json \
    | jq -r '.[0].id // empty' \
    | grep -o '[0-9]*$' \
    || echo 0
)

next=$(( highest + 1 ))
padded=$(printf "%0${PAD_WIDTH}d" "$next")
new_id="${bucket}-${padded}"

# Create the issue with the sequential ID and bucket label
(cd "$OPENCLAW_DIR" && "$BD_BIN" create --id="$new_id" --title="$title" --label="$bucket" --force "$@")
