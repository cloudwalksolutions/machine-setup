package projects

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"tars/internal/sessions"
)

// Template is what a new session for a project looks like; window dirs are project-relative.
type Template struct {
	Windows []sessions.Window `yaml:"windows"`
}

// Entry is one project in the file: its name and the windows of a new session.
type Entry struct {
	Name string
	Template
}

// Entries are the file's projects in file order; the YAML is a mapping keyed by name.
type Entries []Entry

// UnmarshalYAML reads the `name: template` mapping, keeping the file's order.
func (e *Entries) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: projects must be a mapping of name to windows", n.Line)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i]
		if strings.ContainsAny(key.Value, ".:") {
			return fmt.Errorf("line %d: project %q: '.' and ':' are not allowed", key.Line, key.Value)
		}
		var t Template
		if err := n.Content[i+1].Decode(&t); err != nil {
			return err
		}
		*e = append(*e, Entry{Name: key.Value, Template: t})
	}
	return nil
}

// Find returns the template named name, if the file has one.
func (e Entries) Find(name string) (Template, bool) {
	for _, entry := range e {
		if entry.Name == name {
			return entry.Template, true
		}
	}
	return Template{}, false
}

// File is the parsed projects config.
type File struct {
	Projects Entries `yaml:"projects"`
}

// String writes one `name | dir | command` window per line, as ParseTemplate reads them.
func (t Template) String() string {
	var b strings.Builder
	for _, w := range t.Windows {
		fmt.Fprintf(&b, "%s | %s | %s\n", w.Name, w.Dir, w.Command)
	}
	return b.String()
}

// ParseTemplate reads one `name | dir | command` window per line.
func ParseTemplate(text string) (Template, error) {
	var t Template
	for n, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var fields [3]string
		for i, f := range strings.SplitN(line, "|", 3) {
			fields[i] = strings.TrimSpace(f)
		}
		switch name := fields[0]; {
		case name == "":
			return Template{}, fmt.Errorf("line %d: window needs a name", n+1)
		case strings.ContainsAny(name, ".:"):
			return Template{}, fmt.Errorf("line %d: window %q: '.' and ':' are not allowed", n+1, name)
		}
		t.Windows = append(t.Windows, sessions.Window{Name: fields[0], Dir: fields[1], Command: fields[2]})
	}
	return t, nil
}

// Declared appends to found every project in the file that is no discovered repo, rooted at projectsDir.
func (f File) Declared(found []Project, projectsDir string) []Project {
	all := slices.Clone(found)
	for _, e := range f.Projects {
		if !slices.ContainsFunc(found, func(p Project) bool { return p.Name == e.Name }) {
			all = append(all, Project{Name: e.Name, Dir: projectsDir, Declared: true})
		}
	}
	return all
}

// Template is p's configured template, or one window at its root.
func (f File) Template(p Project) Template {
	if t, ok := f.Projects.Find(p.Name); ok && len(t.Windows) > 0 {
		return t
	}
	return Template{Windows: []sessions.Window{{Name: sessions.WindowName(p.Dir)}}}
}

// Windows resolves the windows of a new session for p.
func (f File) Windows(p Project) []sessions.Window {
	t := f.Template(p)
	windows := make([]sessions.Window, len(t.Windows))
	for i, w := range t.Windows {
		w.Dir = filepath.Join(p.Dir, w.Dir)
		windows[i] = w
	}
	return windows
}
