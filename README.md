<div align="center">
  <img src="assets/grove.svg" width="160" alt="grove logo"/>
  <h1>grove</h1>
  <p><strong>Git worktree manager — parallel branches without the friction.</strong></p>

  <a href="https://github.com/jteer/grove/actions/workflows/ci.yml">
    <img src="https://github.com/jteer/grove/actions/workflows/ci.yml/badge.svg" alt="CI"/>
  </a>
  <a href="https://github.com/jteer/grove/releases/latest">
    <img src="https://img.shields.io/github/v/release/jteer/grove" alt="Latest release"/>
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT license"/>
  </a>
  <a href="https://pkg.go.dev/github.com/jteer/grove">
    <img src="https://pkg.go.dev/badge/github.com/jteer/grove.svg" alt="Go reference"/>
  </a>
</div>

---

One command to spin up an isolated worktree on a new branch. One command to tear it down. No stashing, no branch juggling, no context switching overhead.

```
$ groven auth-refactor     # new worktree, instantly cd'd in
  → branch: wt/0423-1530-auth-refactor
  → path:   /my-project/.worktrees/0423-1530-auth-refactor

$ groved                   # done — removes worktree, cd back to main
```

## Install

### go install (fastest)

```sh
go install github.com/jteer/grove/cmd/grove@latest
```

Requires Go 1.22+. The binary lands in `$GOPATH/bin` (make sure it's on your `$PATH`).

### Homebrew

```sh
brew tap jteer/tap
brew install grove
```

### Download binary

Grab the latest release for your platform from [GitHub Releases](https://github.com/jteer/grove/releases/latest), extract, and move `grove` somewhere on your `$PATH`.

---

## Shell setup (required for `cd`)

`grove new` and `grove done` print the target path to stdout so your shell can `cd` there. Thin wrapper functions handle this transparently:

```sh
# Add to ~/.bashrc, ~/.zshrc, or ~/.config/fish/config.fish
eval "$(grove shell-init)"
```

> **Tip:** For fish shell, `grove shell-init` outputs bash syntax. See [Fish shell](#fish-shell) below.

This gives you three commands:

| Command | What it does |
|---------|-------------|
| `groven [hint]` | Create new worktree + `cd` into it |
| `groved` | Remove current worktree + `cd` back to repo root |
| `grovea` | Archive current worktree + `cd` back to repo root |

---

## Commands

```
grove new [hint]    Create a worktree on a new branch. hint is optional
                    and becomes part of the branch name.

grove done          Remove the current worktree. Must be run from inside
                    a worktree. Prints repo root for shell wrapper to cd.

grove archive       Move current worktree to .worktrees-archive/ instead
                    of deleting it.

grove list          List active worktrees and any archives.

grove shell-init    Print shell wrapper functions.
```

Aliases: `new` → `n`, `done` → `rm`/`remove`, `archive` → `arc`, `list` → `ls`

---

## Branch naming

```
Auto:         wt/MMDD-HHmm-XXXX       e.g. wt/0423-1530-a3f2
With hint:    wt/MMDD-HHmm-<hint>     e.g. wt/0423-1530-auth-refactor
```

Hints are lowercased, spaces become hyphens, non-alphanumeric chars are dropped, capped at 30 chars.

---

## Copying secrets into new worktrees

Create `.worktreeinclude` in your repo root with glob patterns (one per line). grove copies these files on every `grove new`:

```
# .worktreeinclude
.env
.env.local
config/secrets.yml
infra/*.tfvars
```

> If no `.worktreeinclude` exists, grove automatically copies `.env` if found.

---

## Worktree layout

```
my-project/
├── .worktrees/                         ← active worktrees (gitignored)
│   ├── 0423-1530-auth-refactor/
│   └── 0423-1445-a3f2/
└── .worktrees-archive/                 ← archived worktrees (gitignored)
    └── 0423-1200-old-spike-20250423-152301/
```

Both directories are added to `.gitignore` automatically on first `grove new`.

---

## Dependency setup

Pass `--deps` (or `-d`) to `grove new` to run the appropriate install command after creating a worktree:

```sh
groven -d auth-refactor
grove new --deps auth-refactor
```

| Detected file | Command run |
|--------------|-------------|
| `package-lock.json` | `npm ci` |
| `yarn.lock` | `yarn install --frozen-lockfile` |
| `pnpm-lock.yaml` | `pnpm install --frozen-lockfile` |
| `package.json` (no lock) | `npm install` |
| `go.mod` | `go mod download` |
| `uv.lock` | `uv sync` |
| `Cargo.toml` | `cargo fetch` |
| `requirements.txt` | `pip install -r requirements.txt` |

Only the first match runs. If the required binary isn't found, it's skipped with a warning.

---

## Fish shell

`grove shell-init` outputs bash/zsh syntax. For fish, add this to `~/.config/fish/config.fish`:

```fish
function groven
  set path (grove new $argv)
  or return 1
  cd $path
end

function groved
  set dest (grove done)
  or return 1
  cd $dest
end

function grovea
  set dest (grove archive)
  or return 1
  cd $dest
end
```

---

## NO_COLOR support

grove respects the [`NO_COLOR`](https://no-color.org/) environment variable and degrades gracefully when `TERM=dumb`.

---

## Contributing

```sh
git clone https://github.com/jteer/grove
cd grove
go build ./...
go test ./...
```

PRs welcome. Please use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages.

---

## License

[MIT](LICENSE)
