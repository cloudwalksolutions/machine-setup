// Package paths defines the repo→local file mappings for every component.
package paths

import (
	"path/filepath"
	"runtime"
)

// Paths holds all repo→local file mappings for each component.
type Paths struct {
	Nvim     NvimPaths
	Zsh      ZshPaths
	Byobu    ByobuPaths
	Vim      VimPaths
	Fonts    FontsPaths
	Terminal TerminalPaths
	Profiles ProfilesPaths
	Claude   ClaudePaths
	Pi       PiPaths
	Agents   AgentsPaths
	Skills   SkillsPaths
}

// AgentsPaths locates the agent-neutral content under agents/.
type AgentsPaths struct {
	RulesRepo           string
	ProjectTemplateRepo string
	EditGuardRepo       string
}

// PiPaths maps the repo pi/ dir onto ~/.pi/agent; models.json and AGENTS.md are
// rendered locally and have no repo counterpart.
type PiPaths struct {
	SettingsRepo     string
	SettingsLocal    string
	ModelsLocal      string
	AgentRepo        string
	AgentLocal       string
	PromptsRepo      string
	PromptsLocal     string
	ExtensionRepo    string
	ExtensionLocal   string
	PermissionsRepo  string
	PermissionsLocal string
	KeybindingsRepo  string
	KeybindingsLocal string
	AgentsMDLocal    string
	EditGuardLocal   string
}

// ClaudePaths maps the repo claude/ dir onto ~/.claude.
type ClaudePaths struct {
	SettingsRepo   string
	SettingsLocal  string
	HooksRepo      string
	HooksLocal     string
	ClaudeMDLocal  string
	RulesLocal     string
	EditGuardLocal string
}

// SkillsPaths maps the repo's agent skills onto each agent's skills dir.
type SkillsPaths struct {
	Repo        string
	ClaudeLocal string
	AgentsLocal string
}

// ProfilesPaths locates the rendered per-profile files and the gitconfig they hook into.
type ProfilesPaths struct {
	Dir       string
	Gitconfig string
}

// TerminalPaths locates the font string applied to iTerm2's default profile.
type TerminalPaths struct {
	FontRepo    string
	ProfileRepo string
}

// FontsPaths holds the font repo→local mapping. Local destination is the
// per-user font dir: ~/Library/Fonts on darwin, ~/.local/share/fonts elsewhere.
type FontsPaths struct {
	Repo  string
	Local string
}

// VimPaths holds the vim repo→local mappings.
type VimPaths struct {
	VimrcRepo   string
	VimrcLocal  string
	ColorsRepo  string
	ColorsLocal string
}

// NvimPaths holds the neovim repo→local mappings; Exclude names the tree entries
// that stay put on either side (runtime state locally, docs and tests in the repo).
type NvimPaths struct {
	Repo         string
	Local        string
	MonokaiRepo  string
	MonokaiLocal string
	Exclude      []string
}

// ZshPaths holds the zsh repo→local mappings, plus the two create-only
// templates setup seeds into ~/.zshrc_secret and ~/.zprofile_local.
type ZshPaths struct {
	ZshrcRepo            string
	ZshrcLocal           string
	AliasesRepo          string
	AliasesLocal         string
	FuncsRepo            string
	FuncsLocal           string
	ProfileRepo          string
	ProfileLocal         string
	ProfileLocalTemplate string
	ProfileLocalOverride string
	SecretTemplate       string
	SecretLocal          string
}

// ByobuPaths holds the byobu repo→local mappings.
type ByobuPaths struct {
	BinRepo          string
	BinLocal         string
	TmuxConfRepo     string
	TmuxConfLocal    string
	KeybindingsRepo  string
	KeybindingsLocal string
	DatetimeRepo     string
	DatetimeLocal    string
	StatusrcRepo     string
	StatusrcLocal    string
	ColorRepo        string
	ColorLocal       string
	// StatusDisable is byobu-quiet's flag: its presence hides the status indicators.
	StatusDisableRepo  string
	StatusDisableLocal string
}

func piPaths(repoRoot, agent string) PiPaths {
	return PiPaths{
		SettingsRepo:     filepath.Join(repoRoot, "pi", "settings.json"),
		SettingsLocal:    filepath.Join(agent, "settings.json"),
		ModelsLocal:      filepath.Join(agent, "models.json"),
		AgentRepo:        filepath.Join(repoRoot, "pi", "agents", "tars.md"),
		AgentLocal:       filepath.Join(agent, "agents", "tars.md"),
		PromptsRepo:      filepath.Join(repoRoot, "pi", "prompts"),
		PromptsLocal:     filepath.Join(agent, "prompts"),
		ExtensionRepo:    filepath.Join(repoRoot, "pi", "extensions", "block-unreviewable-edits.ts"),
		ExtensionLocal:   filepath.Join(agent, "extensions", "block-unreviewable-edits.ts"),
		PermissionsRepo:  filepath.Join(repoRoot, "pi", "permissions.json"),
		PermissionsLocal: filepath.Join(agent, "extensions", "pi-permission-system", "config.json"),
		KeybindingsRepo:  filepath.Join(repoRoot, "pi", "keybindings.json"),
		KeybindingsLocal: filepath.Join(agent, "keybindings.json"),
		AgentsMDLocal:    filepath.Join(agent, "AGENTS.md"),
		EditGuardLocal:   filepath.Join(agent, "edit-guard.json"),
	}
}

// For builds a Paths bundle rooted at the given repo and home directories,
// using the current OS for OS-dependent fields (fonts).
func For(repoRoot, home string) Paths {
	return ForOS(repoRoot, home, runtime.GOOS)
}

// ForOS is the OS-explicit form of For, used by tests.
func ForOS(repoRoot, home, goos string) Paths {
	fontsLocal := filepath.Join(home, ".local", "share", "fonts")
	if goos == "darwin" {
		fontsLocal = filepath.Join(home, "Library", "Fonts")
	}

	// zsh login shells read ~/.zprofile and never ~/.profile, so on macOS
	// (zsh by default) the login profile must target ~/.zprofile. Other OSes
	// keep ~/.profile.
	profileLocal := filepath.Join(home, ".profile")
	if goos == "darwin" {
		profileLocal = filepath.Join(home, ".zprofile")
	}
	return Paths{
		Fonts: FontsPaths{
			Repo:  filepath.Join(repoRoot, "fonts"),
			Local: fontsLocal,
		},
		Nvim: NvimPaths{
			Repo:         filepath.Join(repoRoot, "nvim"),
			Local:        filepath.Join(home, ".config", "nvim"),
			MonokaiRepo:  filepath.Join(repoRoot, "monokai.lua"),
			MonokaiLocal: filepath.Join(home, ".local", "share", "nvim", "site", "pack", "packer", "start", "monokai.nvim", "lua"),
			Exclude:      []string{".undo", ".netrwhist", "*.swp", "CLAUDE.md", "README.md", "tests"},
		},
		Zsh: ZshPaths{
			ZshrcRepo:            filepath.Join(repoRoot, "zsh", "zshrc"),
			ZshrcLocal:           filepath.Join(home, ".zshrc"),
			AliasesRepo:          filepath.Join(repoRoot, "zsh", "zshrc_aliases"),
			AliasesLocal:         filepath.Join(home, ".zshrc_aliases"),
			FuncsRepo:            filepath.Join(repoRoot, "zsh", "zshrc_funcs"),
			FuncsLocal:           filepath.Join(home, ".zshrc_funcs"),
			ProfileRepo:          filepath.Join(repoRoot, "zsh", "profile"),
			ProfileLocal:         profileLocal,
			ProfileLocalTemplate: filepath.Join(repoRoot, "zsh", "zprofile_local.template"),
			ProfileLocalOverride: filepath.Join(home, ".zprofile_local"),
			SecretTemplate:       filepath.Join(repoRoot, "zsh", "zshrc_secret.template"),
			SecretLocal:          filepath.Join(home, ".zshrc_secret"),
		},
		Byobu: ByobuPaths{
			BinRepo:            filepath.Join(repoRoot, "byobu", "bin"),
			BinLocal:           filepath.Join(home, ".byobu", "bin"),
			TmuxConfRepo:       filepath.Join(repoRoot, "byobu", ".tmux.conf"),
			TmuxConfLocal:      filepath.Join(home, ".byobu", ".tmux.conf"),
			KeybindingsRepo:    filepath.Join(repoRoot, "byobu", "keybindings.tmux"),
			KeybindingsLocal:   filepath.Join(home, ".byobu", "keybindings.tmux"),
			DatetimeRepo:       filepath.Join(repoRoot, "byobu", "datetime.tmux"),
			DatetimeLocal:      filepath.Join(home, ".byobu", "datetime.tmux"),
			StatusrcRepo:       filepath.Join(repoRoot, "byobu", "statusrc"),
			StatusrcLocal:      filepath.Join(home, ".byobu", "statusrc"),
			ColorRepo:          filepath.Join(repoRoot, "byobu", "color.tmux"),
			ColorLocal:         filepath.Join(home, ".byobu", "color.tmux"),
			StatusDisableRepo:  filepath.Join(repoRoot, "byobu", "status.disable"),
			StatusDisableLocal: filepath.Join(home, ".byobu", "status.disable"),
		},
		Vim: VimPaths{
			VimrcRepo:   filepath.Join(repoRoot, "vim", "vimrc"),
			VimrcLocal:  filepath.Join(home, ".vimrc"),
			ColorsRepo:  filepath.Join(repoRoot, "vim", "colors", "sublimemonokai.vim"),
			ColorsLocal: filepath.Join(home, ".vim", "colors", "sublimemonokai.vim"),
		},
		Terminal: TerminalPaths{
			FontRepo:    filepath.Join(repoRoot, "terminal", "font"),
			ProfileRepo: filepath.Join(repoRoot, "terminal", "tars.terminal"),
		},
		Profiles: ProfilesPaths{
			Dir:       filepath.Join(home, ".config", "tars", "profiles"),
			Gitconfig: filepath.Join(home, ".gitconfig"),
		},
		Claude: ClaudePaths{
			SettingsRepo:   filepath.Join(repoRoot, "claude", "settings.json"),
			SettingsLocal:  filepath.Join(home, ".claude", "settings.json"),
			HooksRepo:      filepath.Join(repoRoot, "claude", "hooks"),
			HooksLocal:     filepath.Join(home, ".claude", "hooks"),
			ClaudeMDLocal:  filepath.Join(home, ".claude", "CLAUDE.md"),
			RulesLocal:     filepath.Join(home, ".claude", "rules", "tars"),
			EditGuardLocal: filepath.Join(home, ".claude", "edit-guard.json"),
		},
		Skills: SkillsPaths{
			Repo:        filepath.Join(repoRoot, "agents", "skills"),
			ClaudeLocal: filepath.Join(home, ".claude", "skills"),
			AgentsLocal: filepath.Join(home, ".agents", "skills"),
		},
		Pi: piPaths(repoRoot, filepath.Join(home, ".pi", "agent")),
		Agents: AgentsPaths{
			RulesRepo:           filepath.Join(repoRoot, "agents", "rules"),
			ProjectTemplateRepo: filepath.Join(repoRoot, "agents", "templates", "AGENTS.project.md"),
			EditGuardRepo:       filepath.Join(repoRoot, "agents", "edit-guard.json"),
		},
	}
}
