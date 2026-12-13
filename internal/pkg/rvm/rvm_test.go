package rvm_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"tars/internal/pkg"
	"tars/internal/pkg/rvm"
)

var _ = Describe("rvm.Installer", func() {
	It("describes itself in place", func() {
		Expect(rvm.Installer{}.Name()).To(Equal("rvm"))
		Expect(rvm.Installer{}.Description()).To(Equal("Ruby Version Manager"))
	})
})

var _ = Describe("rvm.Installer.Status", func() {
	It("reports the version from <dir>/VERSION when the rvm dir exists", func() {
		dir := filepath.Join(GinkgoT().TempDir(), ".rvm")
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "VERSION"), []byte("1.29.12\n"), 0o644)).To(Succeed())

		status, detail, err := rvm.NewInstaller(dir, nil).Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(status).To(Equal(pkg.StatusUpToDate))
		Expect(detail).To(Equal("1.29.12"))
	})

	It("reports not installed when a failed install left the rvm dir without a VERSION", func() {
		dir := filepath.Join(GinkgoT().TempDir(), ".rvm")
		Expect(os.MkdirAll(filepath.Join(dir, "archives"), 0o755)).To(Succeed())

		status, _, err := rvm.NewInstaller(dir, nil).Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(status).To(Equal(pkg.StatusNotInstalled))
	})

	It("reports not installed when the rvm dir is missing", func() {
		status, detail, err := rvm.NewInstaller(filepath.Join(GinkgoT().TempDir(), ".rvm"), nil).Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(status).To(Equal(pkg.StatusNotInstalled))
		Expect(detail).To(BeEmpty())
	})
})

var _ = Describe("rvm.Installer.Install", func() {
	var (
		dir    string
		stdout *bytes.Buffer
		stderr *bytes.Buffer
	)

	BeforeEach(func() {
		tmp := GinkgoT().TempDir()
		dir = filepath.Join(tmp, ".rvm")
		stdout = &bytes.Buffer{}
		stderr = &bytes.Buffer{}
	})

	It("is a no-op when rvm is already installed", func() {
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "VERSION"), []byte("1.29.12\n"), 0o644)).To(Succeed())

		installer := rvm.NewInstaller(dir, func(_ []string, _, _ io.Writer) error {
			panic("runner must not be called when rvm is installed")
		})

		Expect(installer.Install(stdout, stderr)).To(Succeed())
	})

	It("imports rvm's signing keys, then runs the installer, with the caller's writers", func() {
		var (
			scripts   []string
			gotStdout io.Writer
			gotStderr io.Writer
		)
		installer := rvm.NewInstaller(dir, func(argv []string, o, e io.Writer) error {
			scripts = append(scripts, argv[len(argv)-1])
			gotStdout, gotStderr = o, e
			return nil
		})

		Expect(installer.Install(stdout, stderr)).To(Succeed())

		Expect(scripts).To(HaveExactElements(
			And(ContainSubstring("https://rvm.io/"), ContainSubstring("--import")),
			ContainSubstring("https://get.rvm.io"),
		))
		Expect(gotStdout).To(BeIdenticalTo(io.Writer(stdout)))
		Expect(gotStderr).To(BeIdenticalTo(io.Writer(stderr)))
	})

	It("installs again when a failed install left the rvm dir without a VERSION", func() {
		Expect(os.MkdirAll(filepath.Join(dir, "archives"), 0o755)).To(Succeed())
		calls := 0
		installer := rvm.NewInstaller(dir, func(_ []string, _, _ io.Writer) error {
			calls++
			return nil
		})

		Expect(installer.Install(stdout, stderr)).To(Succeed())

		Expect(calls).To(Equal(2))
	})

	It("does not run the installer when importing the signing keys fails", func() {
		calls := 0
		installer := rvm.NewInstaller(dir, func(_ []string, _, _ io.Writer) error {
			calls++
			return errors.New("keys unreachable")
		})

		Expect(installer.Install(stdout, stderr)).To(MatchError(ContainSubstring("keys unreachable")))

		Expect(calls).To(Equal(1))
	})
})
