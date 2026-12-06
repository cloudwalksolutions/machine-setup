package projects_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"tars/internal/projects"
	"tars/internal/sessions"
)

var _ = Describe("DefaultPath", func() {
	It("honors the TARS_PROJECTS_PATH override", func() {
		GinkgoT().Setenv("TARS_PROJECTS_PATH", "/tmp/custom.yaml")
		Expect(projects.DefaultPath()).To(Equal("/tmp/custom.yaml"))
	})

	It("defaults to ~/.config/tars/projects.yaml", func() {
		GinkgoT().Setenv("TARS_PROJECTS_PATH", "")
		GinkgoT().Setenv("HOME", "/fake/home")
		Expect(projects.DefaultPath()).To(Equal("/fake/home/.config/tars/projects.yaml"))
	})
})

var _ = Describe("Load", func() {
	It("has no templates when the file does not exist yet", func() {
		Expect(projects.Load(filepath.Join(GinkgoT().TempDir(), "projects.yaml"))).To(Equal(projects.File{}))
	})

	It("parses each project's windows, in file order", func() {
		path := filepath.Join(GinkgoT().TempDir(), "projects.yaml")
		Expect(os.WriteFile(path, []byte(`projects:
  web:
    windows:
      - {name: code, command: nvim}
      - {name: app, dir: frontend}
  api:
    windows:
      - {name: shell}
`), 0o644)).To(Succeed())

		Expect(projects.Load(path)).To(Equal(projects.File{Projects: projects.Entries{
			{Name: "web", Template: projects.Template{Windows: []sessions.Window{{Name: "code", Command: "nvim"}, {Name: "app", Dir: "frontend"}}}},
			{Name: "api", Template: projects.Template{Windows: []sessions.Window{{Name: "shell"}}}},
		}}))
	})

	It("rejects a project name tmux cannot target", func() {
		path := filepath.Join(GinkgoT().TempDir(), "projects.yaml")
		Expect(os.WriteFile(path, []byte("projects:\n  api.v2:\n    windows: [{name: shell}]\n"), 0o644)).To(Succeed())

		_, err := projects.Load(path)

		Expect(err).To(MatchError(`line 2: project "api.v2": '.' and ':' are not allowed`))
	})
})

var _ = Describe("SaveTemplate", func() {
	It("replaces one project's windows and leaves comments, order and the other projects as they were", func() {
		path := filepath.Join(GinkgoT().TempDir(), "projects.yaml")
		Expect(os.WriteFile(path, []byte(`# my projects
projects:
  web:
    windows:
      - {name: code, command: nvim} # editor first
  api:
    windows:
      - {name: shell}
`), 0o644)).To(Succeed())

		Expect(projects.SaveTemplate(path, "api", projects.Template{Windows: []sessions.Window{
			{Name: "code", Dir: "src", Command: "nvim"},
			{Name: "logs"},
		}})).To(Succeed())

		Expect(os.ReadFile(path)).To(BeEquivalentTo(`# my projects
projects:
  web:
    windows:
      - {name: code, command: nvim} # editor first
  api:
    windows:
      - name: code
        dir: src
        command: nvim
      - name: logs
`))
	})

	It("appends a project the file does not have yet, keeping the seed's comments", func() {
		path := filepath.Join(GinkgoT().TempDir(), "projects.yaml")
		Expect(projects.Seed(path)).To(Succeed())

		Expect(projects.SaveTemplate(path, "work", projects.Template{Windows: []sessions.Window{{Name: "shell"}}})).To(Succeed())

		Expect(os.ReadFile(path)).To(MatchRegexp(`(?s)^# tars projects.*\nprojects:\n  work:\n    windows:\n      - name: shell\n$`))
		Expect(projects.Load(path)).To(Equal(projects.File{Projects: projects.Entries{
			{Name: "work", Template: projects.Template{Windows: []sessions.Window{{Name: "shell"}}}},
		}}))
	})

	It("creates the file and its parent dirs when there is none", func() {
		path := filepath.Join(GinkgoT().TempDir(), "nested", "projects.yaml")

		Expect(projects.SaveTemplate(path, "work", projects.Template{Windows: []sessions.Window{{Name: "shell"}}})).To(Succeed())

		Expect(os.ReadFile(path)).To(BeEquivalentTo("projects:\n  work:\n    windows:\n      - name: shell\n"))
	})

	It("refuses to touch a file it cannot parse", func() {
		path := filepath.Join(GinkgoT().TempDir(), "projects.yaml")
		Expect(os.WriteFile(path, []byte(":\tnot yaml {{{"), 0o644)).To(Succeed())

		Expect(projects.SaveTemplate(path, "work", projects.Template{})).To(HaveOccurred())

		Expect(os.ReadFile(path)).To(BeEquivalentTo(":\tnot yaml {{{"))
	})
})

var _ = Describe("Seed", func() {
	It("writes a commented example that loads with no templates", func() {
		path := filepath.Join(GinkgoT().TempDir(), "nested", "projects.yaml")

		Expect(projects.Seed(path)).To(Succeed())

		Expect(os.ReadFile(path)).To(ContainSubstring("# "))
		Expect(projects.Load(path)).To(Equal(projects.File{}))
	})

	It("does not overwrite an existing file", func() {
		path := filepath.Join(GinkgoT().TempDir(), "projects.yaml")
		Expect(os.WriteFile(path, []byte("keep me"), 0o644)).To(Succeed())

		Expect(projects.Seed(path)).To(Succeed())

		Expect(os.ReadFile(path)).To(BeEquivalentTo("keep me"))
	})
})
