penguin_go_tdd() {
  local beads_dir="/Users/trilliumsmith/.openclaw"
  local penguin_bd="/Users/trilliumsmith/code/worktrees/penguin/go_tdd/bd"

  if [[ "$*" == *"--help"* ]] || [[ "$*" == *"-h"* ]] || [[ "$1" == "help" ]] || [[ $# -eq 0 ]]; then
    (cd "$beads_dir" && "$penguin_bd" "$@") 2>&1 | perl -pe 's/\bbd\b/penguin/g'
  else
    (cd "$beads_dir" && "$penguin_bd" "$@")
  fi
}
