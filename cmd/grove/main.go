package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/jteer/grove/internal/ui"
	"github.com/jteer/grove/internal/worktree"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printUsage()
		os.Exit(0)
	}

	var err error
	switch args[0] {
	case "new", "n":
		hint, installDeps := parseNewArgs(args[1:])
		err = worktree.New(hint, installDeps)
	case "done", "rm", "remove":
		err = worktree.Done(false)
	case "archive", "arc":
		err = worktree.Archive()
	case "list", "ls":
		err = worktree.List()
	case "shell-init":
		printShellInit()
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		ui.Errorf("%v", err)
		os.Exit(1)
	}
}

// parseNewArgs splits the sub-args for "grove new" into a hint string and a
// --deps/-d flag. All other flags are ignored with a warning.
func parseNewArgs(args []string) (hint string, installDeps bool) {
	for _, a := range args {
		switch a {
		case "--deps", "-d":
			installDeps = true
		default:
			if strings.HasPrefix(a, "-") {
				fmt.Fprintf(os.Stderr, "unknown flag: %s\n", a)
			} else if hint == "" {
				hint = a
			}
		}
	}
	return
}

func printShellInit() {
	fmt.Print(`# grove shell functions — add to your ~/.bashrc or ~/.zshrc
# Usage: groven [hint]   — create worktree and cd into it
#        groved          — remove current worktree and cd back to repo root
#        grovea          — archive current worktree and cd back to repo root

groven() {
  local wt_path
  wt_path=$(grove new "$@") || return 1
  cd "$wt_path" || return 1
}

groved() {
  local dest
  dest=$(grove done) || return 1
  cd "$dest" || return 1
}

grovea() {
  local dest
  dest=$(grove archive) || return 1
  cd "$dest" || return 1
}
`)
}

func printUsage() {
	fmt.Fprint(os.Stderr, ui.Bold+`grove — git worktree manager`+ui.Reset+`

`+ui.Cyan+`Commands:`+ui.Reset+`
  new [hint] [--deps|-d]
                Create a new worktree with an auto-generated branch.
                Optional hint becomes part of the branch name.
                --deps/-d  Run dependency install after creation
                           (npm ci / go mod download / cargo fetch / etc.)
                Prints the worktree path to stdout (use shell wrappers below).

  done          Remove the current worktree and print the repo root.
                Must be run from inside a worktree directory.

  archive       Move the current worktree to .worktrees-archive/ and
                print the repo root. Useful when you want to keep the work.

  list          List all worktrees and archived worktrees.

  shell-init    Print shell functions to add to your ~/.bashrc or ~/.zshrc.

`+ui.Cyan+`Shell wrappers (recommended):`+ui.Reset+`
  Run `+ui.Bold+`grove shell-init`+ui.Reset+` and paste the output into your shell config.
  This gives you:

    `+ui.Bold+`groven`+ui.Reset+` [hint]   → create worktree + cd into it
    `+ui.Bold+`groved`+ui.Reset+`          → remove worktree + cd back to repo root
    `+ui.Bold+`grovea`+ui.Reset+`          → archive worktree + cd back to repo root

`+ui.Cyan+`Branch naming:`+ui.Reset+`
  Auto:          wt/MMDD-HHmm-XXXX  (e.g. wt/0423-1530-a3f2)
  With hint:     wt/MMDD-HHmm-auth-flow

`+ui.Cyan+`Include files (.worktreeinclude):`+ui.Reset+`
  Create a .worktreeinclude in your repo root to auto-copy gitignored
  files (like secrets) into every new worktree. One glob per line:

    .env
    .env.local
    config/secrets.yml

  If no .worktreeinclude exists, .env is copied automatically if found.

`+ui.Cyan+`Worktree location:`+ui.Reset+`
  <repo-root>/.worktrees/<slug>/
  Archives: <repo-root>/.worktrees-archive/<slug>-<timestamp>/
  Both are added to .gitignore automatically.

`+ui.Cyan+`Example session:`+ui.Reset+`
  $ groven auth-refactor       # new worktree, cd in
  $ groven -d auth-refactor    # same + run dep install
  $ groven                     # another terminal — new worktree, cd in
  $ grove list                 # see all worktrees
  $ groved                     # done — remove + cd back
`)
}
