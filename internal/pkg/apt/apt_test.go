package apt_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"tars/internal/pkg"
	"tars/internal/pkg/apt"
)

var _ = Describe("SudoAptArgs", func() {
	It("builds a non-interactive sudo apt-get argv", func() {
		Expect(apt.SudoAptArgs([]string{"install", "-y", "jq"})).To(Equal([]string{
			"sudo", "-n", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", "jq",
		}))
	})
})

var _ = Describe("EnsureSudo", func() {
	It("returns the prompt's error when sudo needs a password and the prompt fails", func() {
		var steps [][]string
		run := func(argv []string, _, _ io.Writer) error {
			steps = append(steps, argv)
			if argv[1] == "-n" {
				return errors.New("a password is required")
			}
			return errors.New("3 incorrect password attempts")
		}

		err := apt.EnsureSudo(run, &bytes.Buffer{}, &bytes.Buffer{})

		Expect(err).To(MatchError("3 incorrect password attempts"))
		Expect(steps).To(Equal([][]string{{"sudo", "-n", "true"}, {"sudo", "-v"}}))
	})

	It("does not prompt when sudo already works without a password", func() {
		var steps [][]string
		run := func(argv []string, _, _ io.Writer) error {
			steps = append(steps, argv)
			return nil
		}

		Expect(apt.EnsureSudo(run, &bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())

		Expect(steps).To(Equal([][]string{{"sudo", "-n", "true"}}))
	})
})

var _ = Describe("Package", func() {
	It("carries its name and description", func() {
		p := apt.NewPackage("byobu", "tmux sessions with a status bar", nil)
		Expect(p.Name()).To(Equal("byobu"))
		Expect(p.Description()).To(Equal("tmux sessions with a status bar"))
	})

	It("describes the Linux-only installables in place", func() {
		Expect(apt.NeovimTarball{}.Description()).NotTo(BeEmpty())
		Expect(apt.GitHubCLI{}.Description()).NotTo(BeEmpty())
		Expect(apt.GCloudCLI{}.Description()).NotTo(BeEmpty())
	})

	It("Install resolves brew-style names to their apt equivalents", func() {
		var gotArgs []string
		spy := func(args []string, _, _ io.Writer) error {
			gotArgs = args
			return nil
		}

		Expect(apt.NewPackage("go", "", spy).Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())
		Expect(gotArgs).To(Equal([]string{"install", "-y", "golang"}))

		Expect(apt.NewPackage("node", "", spy).Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())
		Expect(gotArgs).To(Equal([]string{"install", "-y", "nodejs"}))

		Expect(apt.NewPackage("python", "", spy).Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())
		Expect(gotArgs).To(Equal([]string{"install", "-y", "python3"}))
	})

	It("Install invokes the runner with [install -y <name>] for a name without mapping", func() {
		var gotArgs []string
		spy := func(args []string, _, _ io.Writer) error {
			gotArgs = args
			return nil
		}

		err := apt.NewPackage("byobu", "", spy).Install(&bytes.Buffer{}, &bytes.Buffer{})

		Expect(err).NotTo(HaveOccurred())
		Expect(gotArgs).To(Equal([]string{"install", "-y", "byobu"}))
	})
})

var _ = Describe("Package.Status", func() {
	It("reads the installed version of the resolved apt name via dpkg-query", func() {
		var gotArgv []string
		query := func(argv []string, stdout, _ io.Writer) error {
			gotArgv = argv
			_, _ = io.WriteString(stdout, "2:1.22.4-1ubuntu1")
			return nil
		}

		status, version, err := apt.NewPackage("go", "", nil, query).Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(gotArgv).To(Equal([]string{"dpkg-query", "-W", "-f=${Version}", "golang"}))
		Expect(status).To(Equal(pkg.StatusUpToDate))
		Expect(version).To(Equal("2:1.22.4-1ubuntu1"))
	})

	It("reports not installed when dpkg-query exits non-zero", func() {
		query := func(_ []string, _, _ io.Writer) error { return errors.New("exit status 1") }

		status, version, err := apt.NewPackage("byobu", "", nil, query).Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(status).To(Equal(pkg.StatusNotInstalled))
		Expect(version).To(BeEmpty())
	})
})

// fakeNvimTarball builds an in-memory tar.gz shaped like the upstream release:
// one top-level dir containing bin/nvim (0755) and a share file.
func fakeNvimTarball(topDir string) io.ReadCloser {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	write := func(name string, mode int64, body string) {
		hdr := &tar.Header{Name: name, Mode: mode, Size: int64(len(body))}
		ExpectWithOffset(1, tw.WriteHeader(hdr)).To(Succeed())
		_, err := tw.Write([]byte(body))
		ExpectWithOffset(1, err).NotTo(HaveOccurred())
	}
	ExpectWithOffset(1, tw.WriteHeader(&tar.Header{
		Name: topDir + "/", Typeflag: tar.TypeDir, Mode: 0o755,
	})).To(Succeed())
	write(topDir+"/bin/nvim", 0o755, "ELF-FAKE")
	write(topDir+"/share/nvim/runtime/doc.txt", 0o644, "DOCS")

	ExpectWithOffset(1, tw.Close()).To(Succeed())
	ExpectWithOffset(1, gz.Close()).To(Succeed())
	return io.NopCloser(&buf)
}

var _ = Describe("NeovimTarball.Status", func() {
	It("reports the version printed by ~/.local/nvim/bin/nvim once it exists", func() {
		home := GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(home, ".local", "nvim"), 0o755)).To(Succeed())
		var gotArgv []string
		spy := func(argv []string, stdout, _ io.Writer) error {
			gotArgv = argv
			_, _ = io.WriteString(stdout, "NVIM v0.12.0\nBuild type: Release\n")
			return nil
		}

		status, detail, err := apt.NeovimTarball{Home: home, Cmd: spy}.Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(gotArgv).To(Equal([]string{filepath.Join(home, ".local", "nvim", "bin", "nvim"), "--version"}))
		Expect(status).To(Equal(pkg.StatusUpToDate))
		Expect(detail).To(Equal("v0.12.0"))
	})

	It("reports not installed on a fresh home", func() {
		status, detail, err := apt.NeovimTarball{Home: GinkgoT().TempDir()}.Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(status).To(Equal(pkg.StatusNotInstalled))
		Expect(detail).To(BeEmpty())
	})
})

var _ = Describe("NeovimTarball", func() {
	It("downloads the arch tarball, extracts it to ~/.local/nvim, and links ~/.local/bin/nvim", func() {
		home := GinkgoT().TempDir()
		var gotURL string
		fetch := func(url string) (io.ReadCloser, error) {
			gotURL = url
			return fakeNvimTarball("nvim-linux-arm64"), nil
		}

		nv := apt.NeovimTarball{Fetch: fetch, Home: home, Arch: "arm64"}
		Expect(nv.Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())

		Expect(gotURL).To(Equal("https://github.com/neovim/neovim/releases/download/v0.12.5/nvim-linux-arm64.tar.gz"))

		bin := filepath.Join(home, ".local", "nvim", "bin", "nvim")
		data, err := os.ReadFile(bin)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(Equal("ELF-FAKE"))
		info, err := os.Stat(bin)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()&0o111).NotTo(BeZero(), "extracted nvim must keep its exec bit")

		link := filepath.Join(home, ".local", "bin", "nvim")
		target, err := os.Readlink(link)
		Expect(err).NotTo(HaveOccurred())
		Expect(target).To(Equal(bin))
	})

	It("requests the x86_64 asset for amd64", func() {
		var gotURL string
		fetch := func(url string) (io.ReadCloser, error) {
			gotURL = url
			return fakeNvimTarball("nvim-linux-x86_64"), nil
		}

		nv := apt.NeovimTarball{Fetch: fetch, Home: GinkgoT().TempDir(), Arch: "amd64"}
		Expect(nv.Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())

		Expect(gotURL).To(ContainSubstring("nvim-linux-x86_64.tar.gz"))
	})

	It("propagates a fetch failure", func() {
		fetch := func(string) (io.ReadCloser, error) { return nil, errors.New("HTTP 404") }
		nv := apt.NeovimTarball{Fetch: fetch, Home: GinkgoT().TempDir(), Arch: "amd64"}

		Expect(nv.Install(&bytes.Buffer{}, &bytes.Buffer{})).To(MatchError(ContainSubstring("404")))
	})

	It("rejects a body that is not a gzipped tarball", func() {
		fetch := func(string) (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewBufferString("definitely not gzip")), nil
		}
		nv := apt.NeovimTarball{Fetch: fetch, Home: GinkgoT().TempDir(), Arch: "amd64"}

		Expect(nv.Install(&bytes.Buffer{}, &bytes.Buffer{})).To(MatchError(ContainSubstring("extracting neovim")))
	})

	It("rejects tar entries that escape the destination (zip-slip)", func() {
		evil := func() io.ReadCloser {
			var buf bytes.Buffer
			gz := gzip.NewWriter(&buf)
			tw := tar.NewWriter(gz)
			body := "pwned"
			Expect(tw.WriteHeader(&tar.Header{Name: "top/../../evil", Mode: 0o644, Size: int64(len(body))})).To(Succeed())
			_, err := tw.Write([]byte(body))
			Expect(err).NotTo(HaveOccurred())
			Expect(tw.Close()).To(Succeed())
			Expect(gz.Close()).To(Succeed())
			return io.NopCloser(&buf)
		}
		home := GinkgoT().TempDir()
		nv := apt.NeovimTarball{Fetch: func(string) (io.ReadCloser, error) { return evil(), nil }, Home: home, Arch: "amd64"}

		Expect(nv.Install(&bytes.Buffer{}, &bytes.Buffer{})).To(MatchError(ContainSubstring("escapes destination")))
	})

	It("recreates symlink entries and skips top-level files outside the wrapper dir", func() {
		tarball := func() io.ReadCloser {
			var buf bytes.Buffer
			gz := gzip.NewWriter(&buf)
			tw := tar.NewWriter(gz)
			write := func(name string, body string) {
				Expect(tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))})).To(Succeed())
				_, err := tw.Write([]byte(body))
				Expect(err).NotTo(HaveOccurred())
			}
			write("top/bin/nvim", "ELF")
			write("stray-root-file", "IGNORED") // no top dir — stripped to nothing
			Expect(tw.WriteHeader(&tar.Header{
				Name: "top/bin/vi", Typeflag: tar.TypeSymlink, Linkname: "nvim", Mode: 0o777,
			})).To(Succeed())
			Expect(tw.Close()).To(Succeed())
			Expect(gz.Close()).To(Succeed())
			return io.NopCloser(&buf)
		}
		home := GinkgoT().TempDir()
		nv := apt.NeovimTarball{Fetch: func(string) (io.ReadCloser, error) { return tarball(), nil }, Home: home, Arch: "amd64"}

		Expect(nv.Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())

		target, err := os.Readlink(filepath.Join(home, ".local", "nvim", "bin", "vi"))
		Expect(err).NotTo(HaveOccurred())
		Expect(target).To(Equal("nvim"))
		_, err = os.Stat(filepath.Join(home, ".local", "nvim", "stray-root-file"))
		Expect(os.IsNotExist(err)).To(BeTrue(), "entries without a wrapper dir must be skipped")
	})
})

var _ = Describe("multi-step installer failures", func() {
	It("wraps a failing step with the installer name", func() {
		boom := errors.New("boom")
		run := func(argv []string, _, _ io.Writer) error {
			if len(argv) > 0 && argv[0] == "sh" {
				return boom
			}
			return nil
		}

		Expect(apt.NewGitHubCLI(run).Install(&bytes.Buffer{}, &bytes.Buffer{})).
			To(MatchError(ContainSubstring("gh install step")))
		Expect(apt.NewGCloudCLI(run).Install(&bytes.Buffer{}, &bytes.Buffer{})).
			To(MatchError(ContainSubstring("gcloud install step")))
	})
})

var _ = Describe("GitHubCLI", func() {
	It("reports the name gh", func() {
		Expect(apt.GitHubCLI{}.Name()).To(Equal("gh"))
	})

	It("reads the installed gh version via dpkg-query on its runner", func() {
		var gotArgv []string
		spy := func(argv []string, stdout, _ io.Writer) error {
			gotArgv = argv
			_, _ = io.WriteString(stdout, "2.60.1")
			return nil
		}

		status, version, err := apt.NewGitHubCLI(spy).Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(gotArgv).To(Equal([]string{"dpkg-query", "-W", "-f=${Version}", "gh"}))
		Expect(status).To(Equal(pkg.StatusUpToDate))
		Expect(version).To(Equal("2.60.1"))
	})

	It("adds GitHub's apt repo non-interactively, then installs gh", func() {
		var steps [][]string
		spy := func(argv []string, _, _ io.Writer) error {
			steps = append(steps, argv)
			return nil
		}

		Expect(apt.NewGitHubCLI(spy).Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())

		Expect(steps).NotTo(BeEmpty())
		joined := ""
		for _, s := range steps {
			joined += " " + fmt.Sprint(s)
		}
		Expect(joined).To(ContainSubstring("cli.github.com/packages"))
		Expect(joined).To(ContainSubstring("arch=$(dpkg --print-architecture)"))
		Expect(joined).To(ContainSubstring("DEBIAN_FRONTEND=noninteractive"))
		last := steps[len(steps)-1]
		Expect(last[len(last)-1]).To(Equal("gh"))
	})
})

var _ = Describe("GCloudCLI", func() {
	It("reports the name gcloud", func() {
		Expect(apt.GCloudCLI{}.Name()).To(Equal("gcloud"))
	})

	It("reads the installed google-cloud-cli version via dpkg-query on its runner", func() {
		var gotArgv []string
		spy := func(argv []string, stdout, _ io.Writer) error {
			gotArgv = argv
			_, _ = io.WriteString(stdout, "540.0.0-0")
			return nil
		}

		status, version, err := apt.NewGCloudCLI(spy).Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(gotArgv).To(Equal([]string{"dpkg-query", "-W", "-f=${Version}", "google-cloud-cli"}))
		Expect(status).To(Equal(pkg.StatusUpToDate))
		Expect(version).To(Equal("540.0.0-0"))
	})

	It("drives the injected runner through the documented apt steps", func() {
		var steps [][]string
		spy := func(argv []string, _, _ io.Writer) error {
			steps = append(steps, argv)
			return nil
		}

		err := apt.NewGCloudCLI(spy).Install(&bytes.Buffer{}, &bytes.Buffer{})

		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(6))
		Expect(steps[0]).To(Equal(apt.SudoAptArgs([]string{"update"})))
		Expect(steps[5]).To(Equal(apt.SudoAptArgs([]string{"install", "-y", "google-cloud-cli"})))
		joined := fmt.Sprint(steps)
		Expect(joined).To(ContainSubstring("arch=$(dpkg --print-architecture)"))
	})
})

var _ = Describe("TreeSitterCLI", func() {
	gzipped := func(body string) io.ReadCloser {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		_, err := gz.Write([]byte(body))
		Expect(err).NotTo(HaveOccurred())
		Expect(gz.Close()).To(Succeed())
		return io.NopCloser(&buf)
	}

	It("downloads the arch release binary to an executable ~/.local/bin/tree-sitter", func() {
		home := GinkgoT().TempDir()
		var gotURL string
		fetch := func(url string) (io.ReadCloser, error) {
			gotURL = url
			return gzipped("ELF-TS"), nil
		}

		ts := apt.TreeSitterCLI{Fetch: fetch, Home: home, Arch: "arm64"}
		Expect(ts.Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())

		Expect(gotURL).To(Equal("https://github.com/tree-sitter/tree-sitter/releases/download/v0.27.0/tree-sitter-linux-arm64.gz"))
		bin := filepath.Join(home, ".local", "bin", "tree-sitter")
		data, err := os.ReadFile(bin)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(Equal("ELF-TS"))
		info, err := os.Stat(bin)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm() & 0o111).NotTo(BeZero())
	})

	It("requests the x64 asset for amd64", func() {
		var gotURL string
		fetch := func(url string) (io.ReadCloser, error) {
			gotURL = url
			return gzipped("ELF-TS"), nil
		}

		ts := apt.TreeSitterCLI{Fetch: fetch, Home: GinkgoT().TempDir(), Arch: "amd64"}
		Expect(ts.Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())

		Expect(gotURL).To(HaveSuffix("/tree-sitter-linux-x64.gz"))
	})

	It("reports the version ~/.local/bin/tree-sitter prints once it exists", func() {
		home := GinkgoT().TempDir()
		bin := filepath.Join(home, ".local", "bin", "tree-sitter")
		Expect(os.MkdirAll(filepath.Dir(bin), 0o755)).To(Succeed())
		Expect(os.WriteFile(bin, nil, 0o755)).To(Succeed())
		var gotArgv []string
		spy := func(argv []string, stdout, _ io.Writer) error {
			gotArgv = argv
			_, _ = io.WriteString(stdout, "tree-sitter 0.27.0 (a1b2c3d)\n")
			return nil
		}

		status, detail, err := apt.TreeSitterCLI{Home: home, Cmd: spy}.Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(gotArgv).To(Equal([]string{bin, "--version"}))
		Expect(status).To(Equal(pkg.StatusUpToDate))
		Expect(detail).To(Equal("0.27.0"))
	})

	It("reports installed without a version when --version prints nothing", func() {
		home := GinkgoT().TempDir()
		bin := filepath.Join(home, ".local", "bin", "tree-sitter")
		Expect(os.MkdirAll(filepath.Dir(bin), 0o755)).To(Succeed())
		Expect(os.WriteFile(bin, nil, 0o755)).To(Succeed())
		silent := func([]string, io.Writer, io.Writer) error { return nil }

		status, detail, err := apt.TreeSitterCLI{Home: home, Cmd: silent}.Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(status).To(Equal(pkg.StatusUpToDate))
		Expect(detail).To(BeEmpty())
	})

	It("reports not installed on a fresh home", func() {
		status, detail, err := apt.TreeSitterCLI{Home: GinkgoT().TempDir()}.Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(status).To(Equal(pkg.StatusNotInstalled))
		Expect(detail).To(BeEmpty())
	})
})

var _ = Describe("ReleaseBinary", func() {
	zipped := func(member, body string) io.ReadCloser {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.Create(member)
		Expect(err).NotTo(HaveOccurred())
		_, err = w.Write([]byte(body))
		Expect(err).NotTo(HaveOccurred())
		Expect(zw.Close()).To(Succeed())
		return io.NopCloser(&buf)
	}

	kubelogin := func(home string, fetch apt.Fetcher) apt.ReleaseBinary {
		return apt.ReleaseBinary{
			Tool:      "kubelogin",
			Bin:       "kubectl-oidc_login",
			URL:       "https://example.test/v1/kubelogin_linux_%s.zip",
			ZipMember: "kubelogin",
			Fetch:     fetch,
			Home:      home,
			Arch:      "arm64",
		}
	}

	It("fails without writing the binary when the zip has no such member", func() {
		home := GinkgoT().TempDir()
		fetch := func(string) (io.ReadCloser, error) { return zipped("README.md", "docs"), nil }

		err := kubelogin(home, fetch).Install(&bytes.Buffer{}, &bytes.Buffer{})

		Expect(err).To(MatchError(ContainSubstring(`no "kubelogin" in the kubelogin download`)))
		Expect(filepath.Join(home, ".local", "bin", "kubectl-oidc_login")).NotTo(BeAnExistingFile())
	})

	It("downloads the arch asset and writes the zip member as an executable ~/.local/bin/<bin>", func() {
		home := GinkgoT().TempDir()
		var gotURL string
		fetch := func(url string) (io.ReadCloser, error) {
			gotURL = url
			return zipped("kubelogin", "ELF-KL"), nil
		}

		Expect(kubelogin(home, fetch).Install(&bytes.Buffer{}, &bytes.Buffer{})).To(Succeed())

		Expect(gotURL).To(Equal("https://example.test/v1/kubelogin_linux_arm64.zip"))
		bin := filepath.Join(home, ".local", "bin", "kubectl-oidc_login")
		data, err := os.ReadFile(bin)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(Equal("ELF-KL"))
		info, err := os.Stat(bin)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm() & 0o111).NotTo(BeZero())
	})

	It("counts as installed when its binary is anywhere on PATH, with the version it prints", func() {
		var asked string
		probe := pkg.PathProbe{
			LookPath: func(file string) (string, error) {
				asked = file
				return "/opt/elsewhere/" + file, nil
			},
			Run: func(_ []string, stdout, _ io.Writer) error {
				_, _ = io.WriteString(stdout, "kubelogin version v1.36.5\n")
				return nil
			},
		}
		tool := kubelogin(GinkgoT().TempDir(), nil)
		tool.Probe = probe

		status, version, err := tool.Status()

		Expect(err).NotTo(HaveOccurred())
		Expect(asked).To(Equal("kubectl-oidc_login"))
		Expect(status).To(Equal(pkg.StatusUpToDate))
		Expect(version).To(Equal("1.36.5"))
	})
})
