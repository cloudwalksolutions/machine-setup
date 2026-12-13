// Package rvm provides the Ruby Version Manager installer. RVM is not in
// brew; its canonical install is the official curl-pipe script at get.rvm.io.
// This package wraps that install so it composes alongside brew/apt entries
// in the dev-tool registry via the pkg.Installable interface.
package rvm

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"tars/internal/pkg"
)

// installScript is the official RVM bootstrap command. Piped through bash with
// the `stable` channel — same as the canonical instructions on rvm.io.
const installScript = `\curl -sSL https://get.rvm.io | bash -s stable`

// importKeysScript imports RVM's release signing keys when gpg is installed.
const importKeysScript = `gpg=$(command -v gpg2 || command -v gpg) || exit 0
for key in mpapis pkuczynski; do
  \curl -sSL "https://rvm.io/$key.asc" | "$gpg" --import - || exit 1
done`

// Runner runs one argv; tests replace it.
type Runner func(argv []string, stdout, stderr io.Writer) error

// Installer installs RVM by running its official curl-pipe bootstrap.
type Installer struct {
	// Dir is rvm's home (typically ~/.rvm); its VERSION file signals "already installed".
	Dir    string
	Runner Runner
}

// NewInstaller binds an Installer to a target Dir and a Runner.
func NewInstaller(dir string, run Runner) Installer {
	return Installer{Dir: dir, Runner: run}
}

// Name reports "rvm" for registry/log display.
func (Installer) Name() string { return "rvm" }

// Description returns the picker blurb.
func (Installer) Description() string { return "Ruby Version Manager" }

// Install imports the signing keys and runs the bootstrap unless rvm is already installed.
func (i Installer) Install(stdout, stderr io.Writer) error {
	if _, err := os.Stat(filepath.Join(i.Dir, "VERSION")); err == nil {
		return nil
	}
	if err := i.Runner([]string{"bash", "-c", importKeysScript}, stdout, stderr); err != nil {
		return fmt.Errorf("importing rvm signing keys: %w", err)
	}
	return i.Runner([]string{"bash", "-c", installScript}, stdout, stderr)
}

// Status reports the version rvm records in <Dir>/VERSION; without that file rvm is not installed.
func (i Installer) Status() (pkg.InstallStatus, string, error) {
	raw, err := os.ReadFile(filepath.Join(i.Dir, "VERSION"))
	if err != nil {
		return pkg.StatusNotInstalled, "", nil
	}
	return pkg.StatusUpToDate, strings.TrimSpace(string(raw)), nil
}

// DefaultRunner returns the production Runner.
func DefaultRunner() Runner {
	return func(argv []string, stdout, stderr io.Writer) error {
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		return cmd.Run()
	}
}
