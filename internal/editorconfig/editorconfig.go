// Package editorconfig finds the settings that .editorconfig files give a file,
// as version 0.17.2 of the EditorConfig specification describes.
package editorconfig

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

const configName = ".editorconfig"

// Limits on what is read, so that a file which is not really a configuration
// file costs little. The specification asks for sections of at least 1024
// characters.
const (
	maxConfigSize    = 1 << 20
	maxSectionLength = 4096
)

// Properties are the settings of one file, by name. Names are in lower case, as
// are the values of the properties the specification defines. A value may be
// "unset", which is as if the property had none. An indent_size of "tab" is left
// for the caller to replace with the tab width it uses, which need not be
// tab_width.
type Properties map[string]string

// For returns the properties of the file that path, an absolute name, is for.
// They come from the .editorconfig files in its directory and those above it, up
// to one that says it is the root. The file itself need not exist. Whatever in
// an .editorconfig file cannot be read or understood is passed over.
func For(path string) Properties {
	return find(configName, path)
}

func find(configName, path string) Properties {
	var configs []*config
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if c := readConfig(filepath.Join(dir, configName)); c != nil {
			c.dir = dir
			configs = append(configs, c)
			if c.root {
				break
			}
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}

	properties := Properties{}
	for i := len(configs) - 1; i >= 0; i-- {
		configs[i].apply(path, properties)
	}
	properties.setDefaults()
	return properties
}

// setDefaults gives indent_size and tab_width the values that they take from
// each other and from indent_style.
func (p Properties) setDefaults() {
	if p["indent_style"] == "tab" && p["indent_size"] == "" {
		p["indent_size"] = "tab"
	}
	if size := p["indent_size"]; size != "" && size != "tab" && p["tab_width"] == "" {
		p["tab_width"] = size
	}
}

// config is what one .editorconfig file says.
type config struct {
	dir      string
	root     bool
	sections []section
}

type section struct {
	glob  string
	pairs []pair
}

type pair struct{ key, value string }

// readConfig returns the configuration in the file called name, or nil if there
// is none.
func readConfig(name string) *config {
	// Opening something other than a file, such as a pipe, could wait for ever.
	if info, err := os.Stat(name); err != nil || !info.Mode().IsRegular() || info.Size() > maxConfigSize {
		return nil
	}
	file, err := os.Open(name)
	if err != nil {
		return nil
	}
	defer file.Close()
	contents, err := io.ReadAll(io.LimitReader(file, maxConfigSize))
	if err != nil {
		return nil
	}
	return parse(string(contents))
}

func parse(contents string) *config {
	c := &config{}
	var current *section
	for line := range strings.Lines(strings.TrimPrefix(contents, "\uFEFF")) {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		if line[0] == '[' && line[len(line)-1] == ']' {
			c.sections = append(c.sections, section{glob: line[1 : len(line)-1]})
			current = &c.sections[len(c.sections)-1]
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		switch {
		case current != nil:
			if ignoresCase[key] {
				value = strings.ToLower(value)
			}
			current.pairs = append(current.pairs, pair{key, value})
		case key == "root":
			c.root = strings.EqualFold(value, "true")
		}
	}
	return c
}

var ignoresCase = map[string]bool{
	"charset":                  true,
	"end_of_line":              true,
	"indent_size":              true,
	"indent_style":             true,
	"insert_final_newline":     true,
	"tab_width":                true,
	"trim_trailing_whitespace": true,
}

// apply adds to properties those that the configuration gives the file called
// path, in place of any there already.
func (c *config) apply(path string, properties Properties) {
	relative, err := filepath.Rel(c.dir, path)
	if err != nil {
		return
	}
	name := "/" + filepath.ToSlash(relative)
	for _, s := range c.sections {
		if len(s.pairs) == 0 || !matches(s.glob, name) {
			continue
		}
		for _, p := range s.pairs {
			properties[p.key] = p.value
		}
	}
}
