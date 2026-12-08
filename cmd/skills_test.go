package cmd_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"tars/cmd"
)

var _ = Describe("tars skills install (temp HOME)", func() {
	var home string

	run := func(args ...string) error {
		orig := os.Args
		DeferCleanup(func() { os.Args = orig })
		os.Args = append([]string{"tars"}, args...)
		return cmd.Execute()
	}

	BeforeEach(func() {
		home = GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("TARS_CONFIG_PATH", filepath.Join(home, "config.yaml"))
		GinkgoT().Setenv("TARS_BACKUP_ROOT", filepath.Join(home, "backups"))
	})

	It("installs the shipped skills for Claude Code and pi, and nothing else", func() {
		Expect(run("skills", "install")).To(Succeed())

		Expect(filepath.Join(home, ".claude", "skills", "tdd", "SKILL.md")).To(BeARegularFile())
		Expect(filepath.Join(home, ".agents", "skills", "tdd", "SKILL.md")).To(BeARegularFile())
		Expect(filepath.Join(home, ".claude", "rules")).NotTo(BeADirectory())
	})
})
