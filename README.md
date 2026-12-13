TS# tars

[![release](https://github.com/cloudwalksolutions/machine-setup/actions/workflows/release.yml/badge.svg?branch=main)](https://github.com/cloudwalksolutions/machine-setup/actions/workflows/release.yml)
[![release](https://img.shields.io/github/v/release/cloudwalksolutions/machine-setup)](https://github.com/cloudwalksolutions/machine-setup/releases/latest)
![coverage](https://raw.githubusercontent.com/cloudwalksolutions/machine-setup/badges/.badges/main/coverage.svg)
[![go](https://img.shields.io/github/go-mod/go-version/cloudwalksolutions/machine-setup)](go.mod)
[![license](https://img.shields.io/github/license/cloudwalksolutions/machine-setup)](LICENSE)

Provision a development machine — dotfiles, dev tools, fonts, terminal, byobu
sessions, git identities — from a single binary, with a versioned backup of
everything it replaces.

![tars demo](vhs/demo.gif)

*`tars pull --dry-run` previews every write, `tars pull` applies them, and a second
dry run finds nothing left to do.*

## Why tars

- **One binary, no clone.** The Neovim, Zsh, Byobu and Vim configs are embedded;
  with a clone present, tars prefers it.
- **Nothing is lost.** Every file it replaces is archived first, per user, and never
  auto-deleted. `--dry-run` shows the plan before anything is written.
- **Idempotent and offline.** `pull` touches only files that differ, needs no network,
  and exits non-zero if any component fails.
- **macOS and Linux**, including shared bastions: read-only clones, per-user
  backups, unattended mode.

## Install

```bash
curl -fsSL https://cloudwalksolutions.dev/tars | sh
```

The script installs the latest release, checked against its published checksums, into
`~/.local/bin` (`TARS_INSTALL_DIR` to change it), and offers to add that to your `PATH` if it isn't
there. Check with `tars --version`.

```bash
# Homebrew (macOS)
brew install --cask cloudwalksolutions/tap/tars

# From source
git clone https://github.com/cloudwalksolutions/machine-setup.git && cd machine-setup/cli && go build -o tars .
```

## Getting started

1. **Bootstrap the machine.**
   ```bash
   tars init                  # interactive; or: TARS_NO_FORM=1 tars init  (installs what is missing)
   ```
   One screen from start to finish: a tool checklist (installed tools show their
   version and start unchecked), brew or apt installs with a live output pane, oh-my-zsh
   and Powerlevel10k, then the config components. Finished steps scroll up as ✓/✗ lines,
   so the terminal history is the log. Only apt installs on Linux need sudo, so `init`
   asks for your password once before the first screen; fonts go into your user font
   dir. A failed step is marked and setup continues; fix the cause and run `tars pull`.
   Ctrl+C stops after the current item; at a picker it skips that choice.

   ![tars init demo](vhs/init.gif)
2. **Start a new shell** so the configs load.
   ```bash
   exec zsh
   ```
   Put API keys in `~/.zshrc_secret` and per-machine `PATH` entries in
   `~/.zprofile_local`. Both were seeded for you and are never overwritten.
3. **Confirm nothing is pending.**
   ```bash
   tars pull --dry-run        # every line reads "unchanged"
   ```
4. Optional: [byobu sessions](#sessions) and [git profiles](#profiles).

## Commands

| Command | Alias | What it does |
|---|---|---|
| `tars init` | `i` | Full bootstrap: pick tools (installed ones show their version and start unchecked), install them, install oh-my-zsh + Powerlevel10k, apply all configs, then run the agent setups you pick |
| `tars pull` | | Apply configs only: no installs, no network. Opens a colored review of every change first (`-y` skips it); `--diff` / `--dry-run` preview |
| `tars push` | | Capture local config edits back into a repo clone |
| `tars sessions` | `s`, `by` | Manage live byobu sessions; start one per project, discovered or declared, from its template; `up` starts them all (`-i` for a full-screen manager) |
| `tars profiles` | `p` | Switch git, GitHub and SSH identity per project dir |
| `tars skills install` | `sk i` | Install the `/tdd` and `/pr` skills for Claude Code (`~/.claude/skills`) and pi (`~/.agents/skills`); `pull` and `init` do this too |
| `tars init agents` | `i a` | Pick which shared rules every coding agent renders (`CLAUDE.md`, `AGENTS.md`) |
| `tars init claude` | `i c` | Pick and apply Claude Code pieces: hooks, settings |
| `tars init pi` | `i pi` | Set up the pi coding agent: packages, local ollama models, baseline agent |
| `tars init project [dir]` | `i p` | Scaffold a project `AGENTS.md` plus `CLAUDE.md`/`GEMINI.md` pointers for the agents you pick (`--force` to replace) |

`tars --version` prints the build; `--config <file>` overrides the tool-selection
config. `pull` and `push` exit non-zero when any component fails; `setup` tolerates
config failures so a partial bootstrap stays recoverable.

## What it changes

Every file below is archived to `~/.local/state/tars/backups/<component>/vN`
(override with `TARS_BACKUP_ROOT`) before it is replaced:

- `~/.zshrc`, `~/.zshrc_aliases`, and the login profile (`~/.zprofile` on macOS, `~/.profile` on Linux)
- `~/.config/nvim/` (replaced wholesale), `~/.vimrc`, `~/.vim/colors/`
- `~/.byobu/` configs and status scripts, including byobu-quiet's `status.disable` flag:
  the status bar shows only windows and the clock (`byobu-quiet --undo` or delete the
  file to bring the indicators back; `tars pull` puts it back)
- Hack Nerd Font into `~/Library/Fonts` (macOS) or `~/.local/share/fonts` (Linux)
- macOS only: the iTerm2 and Terminal.app font and profile
- With profiles configured: the managed block in `~/.gitconfig` and `~/.config/tars/profiles/<alias>.gitconfig`
- `~/.claude/`: the `block-unreviewable-edits.sh` hook with its `edit-guard.json` rule
  table, the `require-pr-link.sh` Stop hook, the `block-secret-reads.sh` and
  `ask-before-tickets.sh` hooks, the rules from `agents/rules/` under
  `rules/tars/`, and a merge of `claude/settings.json` into `settings.json`. Machine-local keys such as `autoMode` and `permissions` are left
  alone; `~/.claude.json` is never touched
- The `/tdd` and `/pr` skills from `agents/skills/`, into `~/.claude/skills` (Claude Code) and
  `~/.agents/skills` (pi), next to your own skills; `tars skills install` does this step alone

Never overwritten, seeded once when absent: `~/.zshrc_secret`, `~/.zprofile_local`,
`~/.config/tars/profiles/<alias>.env`. `~/.zshrc_funcs` is yours entirely.

## Sessions

`tars sessions` works on the byobu sessions that are actually running. A project is a
git repo under `projects_dir` (from `profiles.yaml`, default `~/Desktop/projects`), at
`<projects_dir>/<repo>` or `<projects_dir>/<group>/<repo>`, or one you add to
`projects.yaml` yourself. Opening a project starts a session named after it, or attaches
if one is already running. Repos that share a name become `<group>-<repo>`.

A project's entry describes what a new session looks like: its windows, each with a dir
relative to the repo, or to `projects_dir` for a project that is no repo. A repo without
an entry opens a single window at its root. `tars s e` seeds the file and opens it;
`tars s up` starts every project in it that is not running, then attaches to the first:

```yaml
# ~/.config/tars/projects.yaml
projects:
  api:                                    # a repo: dirs are relative to it
    windows:                              # no '.' or ':' in names
      - {name: code, command: nvim}
      - {name: server, command: make dev}
      - {name: web, dir: frontend}
  work:                                   # no repo: dirs are relative to projects_dir
    windows:
      - {name: API, dir: api, command: nvim}
      - {name: INFRA, dir: infra}
```

![tars sessions demo](vhs/sessions.gif)

| Command | Does |
|---|---|
| `tars s` | picker over running sessions and projects not yet running |
| `tars s -i` | full-screen manager: `enter` open, `x` kill, `r` rename, `t` edit template, `/` filter |
| `tars s o [name]` | attach to a session or start a project's (default: the project you're in) |
| `tars s up` | start every project in `projects.yaml` that is not running, then attach to the first |
| `tars s l` | running sessions, `*` marks the attached one, plus their project |
| `tars s p` | projects, `●` marks running ones, and whether each has a template |
| `tars s k <name>` / `tars s r <old> <new>` | kill / rename a running session |
| `tars s e` | edit the templates in `$EDITOR` |

Inside byobu it switches sessions instead of nesting.

## Profiles

One machine, several accounts. A profile is a name, an alias, an email and a GitHub
user. It owns `<projects_dir>/<name>` and signs with `~/.ssh/id_rsa.<alias>`.

```yaml
# ~/.config/tars/profiles.yaml
projects_dir: ~/Desktop/projects   # optional, this is the default
full_name: Your Name               # required; a profile may set its own
profiles:
  - name: cloudwalk                # owns ~/Desktop/projects/cloudwalk
    alias: cws                     # signs with ~/.ssh/id_rsa.cws
    email: you@cloudwalk.example
    github: your-github-user
```

![tars profiles demo](vhs/profiles.gif)

`tars pull`, `tars p apply`, and every `use`, `add` and `edit` render:

| File | Purpose |
|---|---|
| `~/.config/tars/profiles/<alias>.gitconfig` | `user.name`, `user.email`, `core.sshCommand -i <key>`, `github.user` |
| `~/.gitconfig`, managed `# BEGIN/END tars profiles` block only | `includeIf gitdir:<dir>/` per profile; a plain `include` for the active one |
| `~/.config/tars/profiles/<alias>.env` | seeded once, then yours: exports `TARS_PROFILE` and `GITHUB_USER`; put `GITHUB_TOKEN` and per-account aliases here. `~/.zshrc` sources the active one |
| `~/.config/tars/profiles/active` | the alias `use` chose |

Nothing else in `~/.gitconfig` is touched, and it is backed up before every change.
Keys are never generated or copied; a missing key is reported as a warning.

| Command | Does |
|---|---|
| `tars p` | interactive picker → `use` |
| `tars p use <alias\|name>` | default identity outside any profile dir; runs `gh auth switch --user` |
| `tars p list` / `tars p show [alias\|name]` | list (active marked `*`) / one profile's derived paths (default: the active one) |
| `tars p add` / `tars p edit` / `tars p apply` | add interactively / edit the yaml, then re-render / re-render only |

### Walkthrough

For each account (example: name `cloudwalk`, alias `cws`):

1. Have an SSH key named for the alias, with its public half on that GitHub account:
   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/id_rsa.cws -C you@cloudwalk.example   # the file name must be id_rsa.<alias>
   ```
2. Log `gh` into that account once (repeat per account; `gh auth status` lists them):
   ```bash
   gh auth login
   ```
3. Declare the profile. Saving renders the files above; a missing key prints
   `profiles: cws has no key at ~/.ssh/id_rsa.cws`.
   ```bash
   tars p e                   # seeds ~/.config/tars/profiles.yaml and opens $EDITOR
   ```
4. Keep that account's repos under its dir. The directory is what selects the identity.
   ```bash
   mkdir -p ~/Desktop/projects/cloudwalk && cd ~/Desktop/projects/cloudwalk && git clone ...
   ```
5. Pick the default for everything outside a profile dir:
   ```bash
   tars p use cws
   ```
   If it prints `GITHUB_TOKEN is exported`, move that export from `~/.zshrc_secret`
   into `~/.config/tars/profiles/cws.env` and open a new shell.
6. Verify:
   ```bash
   exec zsh && tars p list                                  # active marked *
   git -C ~/Desktop/projects/cloudwalk/<repo> config user.email   # you@cloudwalk.example
   gh auth status                                           # active: your-github-user
   ```
- `~/.zshrc`, `~/.zshrc_aliases`, and the login profile (`~/.zprofile` on macOS,
  `~/.profile` on Linux)
- `~/.config/nvim/` (replaced wholesale), `~/.vimrc`, `~/.vim/colors/`
- `~/.byobu/` configs and status scripts, plus the quiet-status flag
- Fonts: Hack Nerd Font → `~/Library/Fonts` (macOS) or `~/.local/share/fonts`
  (Linux); per-user, no sudo
- macOS only: sets the iTerm2 + Terminal.app font/profile
- With a profiles config: the managed block in `~/.gitconfig` and
  `~/.config/tars/profiles/<alias>.gitconfig`
- `~/.claude/`: the `block-unreviewable-edits.sh` hook with its `edit-guard.json` rule
  table, the `require-pr-link.sh` Stop hook, the `block-secret-reads.sh` and
  `ask-before-tickets.sh` hooks, the rules from `agents/rules/` under
  `rules/tars/`, and a merge of `claude/settings.json` (model, theme, plugins, the hook entries) into
  `settings.json`. Machine-local keys such as
  `autoMode` and `permissions` are left alone; `~/.claude.json` is never touched.
- `~/.claude/skills` and `~/.agents/skills`: the `/tdd` and `/pr` skills, for Claude Code and pi.
- `~/.pi/agent/`: the `tars` agent, the `/plan` prompt, the edit-guard
  extension over the same `edit-guard.json` table, a permission baseline, `AGENTS.md`
  rendered from the same rules as Claude, and a merge of `pi/settings.json` (packages, thinking off). The only
  provider tars touches is local ollama (models chosen in `tars init pi`); other
  providers and keys stay pi's own. See [docs/pi.md](docs/pi.md).

Never overwritten: `~/.zshrc_secret` (seeded from a template when absent — put
API keys and per-account aliases there), `~/.zprofile_local` (seeded once from
`zsh/zprofile_local.template` — per-machine PATH and env for the login shell) and
`~/.zshrc_funcs` (yours entirely), and the per-profile `~/.config/tars/profiles/<alias>.env`.
Machine-specific bits belong in these git-ignored files, which the shared configs source.

On a terminal, `tars pull` opens a review before writing anything: the changed
components and their files on the left (`✓`/`✗`, create/modify/remove, `+N −M`),
the selected file's colored diff on the right, and a `Plan:` footer. `↑/↓` move,
`space` toggles a component, `a`/`d` accept or skip them all, `n`/`N` and `]`/`[`
jump between hunks and files, `tab` moves the keyboard to the diff, `enter`
applies the accepted components and `q` quits with nothing written. Every write
is then listed as it happens and the run ends with
`Pull complete: N created, N overwritten, N removed, N components unchanged.`
When nothing would change, the review is skipped and only that line is printed.

![tars pull review](vhs/pull.gif)

`-y/--yes`, `TARS_NO_FORM=1` or no terminal skips the review and applies
everything. `tars pull --diff` prints a header per changed component, its
changes and unified diffs (new and removed files are one line each, binaries
are named only) and the `Plan:` line, writing nothing; `tars pull --dry-run`
lists the writes only.

## Coding agents

The rules every agent works by live once, in `agents/rules/`. `tars init agents`
asks which of them to render; the choice is saved under `agents:` in the tars
config. Every later `tars pull` copies the selection into `~/.claude/rules/tars/`, one
file per rule, and renders it into `~/.pi/agent/AGENTS.md`, picking up newly added rules as
it goes. A rule you skip later is backed up and removed from `~/.claude/rules/tars/`. Your
own files in `~/.claude/rules/` are never touched. A `~/.claude/CLAUDE.md` that tars wrote
before rules moved there is backed up and removed, and one you wrote yourself is left as is. Add a rule by
dropping a short `NN-slug.md` into `agents/rules/`.

The edit guard is shared the same way: `agents/edit-guard.json` lists the command
patterns that are denied (`sed -i`, heredoc and interpreter writes, redirects onto
source files, so every change is a reviewable edit), and both Claude Code's hook and
pi's extension evaluate that one table. Claude Code blocks the command if the hook itself
fails to run.

Claude Code also gets a Stop hook. It reads the session's transcript for every PR that
`gh pr create` opened, in any repo or worktree. If one of those PRs is still open, the turn
can't end until the reply contains its link. PRs that only came up in a lookup don't count.
It asks once per turn, and lets the stop through when `gh` is missing or can't reach GitHub.

Two more hooks back the secrets and tracker rules. `block-secret-reads.sh` denies any
read, edit, grep or command that names a local secret file (`.env`, `.env.*` except
`.env.example`, `.envs/`, `secrets/`, `*-creds.json`, `*credentials*.json`).
`ask-before-tickets.sh` makes Claude Code ask you before it files a ticket with
`twg`/`acli jira workitem create`, `gh issue create`, or a tracker MCP tool.

`tars init claude` asks two things in a form: install the hooks and merge the shared
settings fragment. Choices are saved under `claude:` and honored by every later
`tars pull`; `tars push` carries hook edits and the shareable settings keys back
into the repo.

`tars init project [dir]` writes one starter `AGENTS.md` (overview, philosophy,
constraints, commands, architecture, testing, secrets, gotchas) from
`agents/templates/AGENTS.project.md`, asking which agents the project uses plus
the name, a one-line description and the canonical test command. Claude Code
gets a `CLAUDE.md` that imports it (`@AGENTS.md`), Gemini CLI a `GEMINI.md`
(`@./AGENTS.md`), and pi reads `AGENTS.md` directly, so there is one file to edit.

## Environment variables

| Variable | Effect |
|---|---|
| `TARS_REPO` | Use this clone as the config source (beats discovery) |
| `TARS_NO_FORM` | Skip all TUIs: `init` installs every tool not yet installed, pickers take the first entry, `s -i` prints `s l`. `p add` is interactive only |
| `TARS_BACKUP_ROOT` | Backup location (default `~/.local/state/tars/backups`) |
| `TARS_CONFIG_PATH` | Tool-selection config (default `~/.config/tars/config.yaml`) |
| `TARS_PROJECTS_PATH` | Project session templates (default `~/.config/tars/projects.yaml`) |
| `TARS_PROFILES_PATH` | Profiles file (default `~/.config/tars/profiles.yaml`) |
| `TARS_INSTALL_DIR` | Where the install script puts the binary |

The active profile's env file additionally exports `TARS_PROFILE` and `GITHUB_USER`.

## Development

The CLI is Go (`cmd/` and `internal/`, module at the repo root), tested with
Ginkgo/Gomega and strict TDD; see [AGENTS.md](AGENTS.md). Targets: `make check` (lint +
build + tests), `make unit`, `make e2e` (Docker: three users, a root-owned read-only
clone, a no-clone install), `make demos` (re-record the GIFs; `vhs/bin/gh` stands in for
gh). The binary embeds the dotfile dirs (`nvim/ zsh/ byobu/ vim/ fonts/ terminal/ claude/
pi/ agents/`) straight from the repo, so an edit ships on the next build with no sync
step. Every PR runs the race-enabled unit suite on Ubuntu,
golangci-lint with gofmt, a `go mod tidy` check, the coverage gate, the Docker
e2e on amd64 and arm64, the Neovim smoke tests, and `goreleaser check`. Every merge to
`main` then releases a new patch version: [docs/releasing.md](docs/releasing.md).

## Known limitations

- The Linux package list is thinner than macOS's (no eza/lazygit/k9s/terraform yet)
- Neovim and tree-sitter on Linux install pinned upstream release binaries (v0.12.5, v0.27.0) without checksum pinning
- `tars push` writes into the clone it finds; keep shared clones read-only

## License

[Apache-2.0](LICENSE)
