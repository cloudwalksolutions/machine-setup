package cmd

import (
	"github.com/spf13/cobra"

	"tars/internal/components"
	"tars/internal/report"
)

var skillsCmd = &cobra.Command{
	Use:     "skills",
	Aliases: []string{"sk"},
	Short:   "Skills that teach your coding agent tars's workflows (alias: sk)",
}

var skillsInstallCmd = &cobra.Command{
	Use:     "install",
	Aliases: []string{"i"},
	Short:   "Install tars's skills for Claude Code (~/.claude/skills) and pi (~/.agents/skills), backing up older copies (alias: i)",
	Example: "  tars skills install",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		stdout, stderr := cmd.OutOrStdout(), cmd.ErrOrStderr()
		opts, err := buildOptions(stdout, stderr)
		if err != nil {
			return err
		}
		return (&SequentialPuller{
			Components: []components.Component{components.NewSkills(opts)},
			Report:     report.Text{Stdout: stdout, Stderr: stderr},
		}).PullAll()
	},
	SilenceUsage: true,
}

func init() {
	skillsCmd.AddCommand(skillsInstallCmd)
	rootCmd.AddCommand(skillsCmd)
}
