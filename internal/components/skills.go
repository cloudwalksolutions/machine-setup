package components

import (
	"os"
	"path/filepath"

	"tars/internal/paths"
)

// Skills installs the agent skills the repo ships for Claude Code and pi,
// next to the user's own skills.
type Skills struct {
	opts Options
	p    paths.SkillsPaths
}

// NewSkills builds the component from opts.
func NewSkills(opts Options) *Skills {
	return &Skills{opts: opts, p: paths.For(opts.RepoRoot, opts.Home).Skills}
}

func (s *Skills) Name() string { return "skills" }

// Pull copies every shipped skill into ~/.claude/skills and ~/.agents/skills.
func (s *Skills) Pull() error {
	return filepath.WalkDir(s.p.Repo, func(src string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(s.p.Repo, src)
		if err != nil {
			return err
		}
		for _, dst := range []string{s.p.ClaudeLocal, s.p.AgentsLocal} {
			if err := s.opts.copier().SafeCopy(src, filepath.Join(dst, rel), s.Name(), s.opts.BackupRoot); err != nil {
				return err
			}
		}
		return nil
	})
}
