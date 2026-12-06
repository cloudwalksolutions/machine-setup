package projects

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// DefaultPath is ~/.config/tars/projects.yaml unless TARS_PROJECTS_PATH overrides it.
func DefaultPath() string {
	if envPath := os.Getenv("TARS_PROJECTS_PATH"); envPath != "" {
		return envPath
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "tars/projects.yaml"
	}
	return filepath.Join(home, ".config", "tars", "projects.yaml")
}

// Load reads the templates at path; a missing file means every project uses the default.
func Load(path string) (File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, nil
	}
	if err != nil {
		return File{}, err
	}
	var f File
	err = yaml.Unmarshal(data, &f)
	return f, err
}

const seedContent = `# tars projects: what a new byobu session looks like for each project.
# A project is a git repo under projects_dir (see profiles.yaml), or one you
# add here. Window dirs are relative to the repo, or to projects_dir for a
# project that is no repo. A repo without an entry opens one window at its root.
# "tars s up" starts every project below that is not running.
#
# projects:
#   api:
#     windows:
#       - {name: code, command: nvim}
#       - {name: server, command: make dev}
#       - {name: web, dir: frontend}
#   work:
#     windows:
#       - {name: API, dir: api, command: nvim}
#       - {name: INFRA, dir: infra}
`

// Seed writes a commented example config if none exists.
func Seed(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(seedContent), 0o644)
}

// SaveTemplate sets the windows of one project in the file at path, leaving every
// other line (comments, order, the other projects) as it was.
func SaveTemplate(path, name string, t Template) error {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return err
	}
	var out bytes.Buffer
	if doc.Kind == 0 { // nothing but comments, which the parser drops
		out.Write(data)
	}
	var windows yaml.Node
	if err := windows.Encode(t); err != nil {
		return err
	}
	setMapping(setMapping(document(&doc), "projects"), name).Content = windows.Content

	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}

// document returns the mapping at the root of doc, making one when the file is empty.
func document(doc *yaml.Node) *yaml.Node {
	if doc.Kind != yaml.DocumentNode {
		*doc = yaml.Node{Kind: yaml.DocumentNode}
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		doc.Content = []*yaml.Node{{Kind: yaml.MappingNode}}
	}
	return doc.Content[0]
}

// setMapping returns the mapping under key in m, appending an empty one when missing.
func setMapping(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			if m.Content[i+1].Kind != yaml.MappingNode {
				m.Content[i+1] = &yaml.Node{Kind: yaml.MappingNode}
			}
			return m.Content[i+1]
		}
	}
	value := &yaml.Node{Kind: yaml.MappingNode}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, value)
	return value
}
