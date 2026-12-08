package components_test

import (
	"bytes"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"tars/internal/components"
)

var _ = Describe("Skills.Pull", func() {
	var (
		home string
		opts components.Options
	)

	BeforeEach(func() {
		tmp := GinkgoT().TempDir()
		repoRoot := filepath.Join(tmp, "repo")
		home = filepath.Join(tmp, "home")
		shipped := filepath.Join(repoRoot, "agents", "skills", "tdd", "SKILL.md")
		Expect(os.MkdirAll(filepath.Dir(shipped), 0o755)).To(Succeed())
		Expect(os.WriteFile(shipped, []byte("tdd skill\n"), 0o644)).To(Succeed())

		opts = components.Options{
			RepoRoot:   repoRoot,
			Home:       home,
			BackupRoot: filepath.Join(tmp, "backups"),
			Stdout:     &bytes.Buffer{},
			Stderr:     &bytes.Buffer{},
		}
	})

	It("copies every shipped skill into ~/.claude/skills and ~/.agents/skills, leaving the user's own skills alone", func() {
		own := filepath.Join(home, ".claude", "skills", "mine", "SKILL.md")
		Expect(os.MkdirAll(filepath.Dir(own), 0o755)).To(Succeed())
		Expect(os.WriteFile(own, []byte("mine\n"), 0o644)).To(Succeed())

		Expect(components.NewSkills(opts).Pull()).To(Succeed())

		for _, dir := range []string{".claude", ".agents"} {
			b, err := os.ReadFile(filepath.Join(home, dir, "skills", "tdd", "SKILL.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(b)).To(Equal("tdd skill\n"))
		}
		Expect(own).To(BeARegularFile())
	})
})
