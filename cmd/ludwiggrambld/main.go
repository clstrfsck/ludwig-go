// Command ludwiggrambld converts micro's syntax files into the TextMate
// grammars and the detection table that the editor embeds.
//
// Usage:
//
//	ludwiggrambld syntax-dir out-dir
//
// It reads every syntax file in syntax-dir, and writes to out-dir:
//
//   - for each file type in convertedFileTypes, its grammar, gzipped, named
//     after the grammar's scope, such as source.micro.crontab.json.gz;
//   - languages.json, how to detect each file type, and the scope of its
//     grammar if it is converted.
//
// It fails, and writes nothing, if a syntax file cannot be read, or if a
// grammar would have a regular expression that textmate-go cannot compile
// exactly, that can match an empty string, or that lets text match it in
// more than one way; see checkRules.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// convertedFileTypes are the file types highlighted by a grammar converted
// from their syntax files, as no real TextMate grammar suits them.
var convertedFileTypes = []string{
	"ada", "apacheconf", "asciidoc", "ATS", "B", "caddyfile", "colortest",
	"conky", "crontab", "cython", "dot", "ebuild", "erb", "etc-portage",
	"forth", "gemini", "git-config", "glsl", "gnuplot", "godoc", "golo",
	"gomod", "groff", "hare", "hc", "inputrc", "keymap", "kickstart",
	"kvlang", "ledger", "lfe", "lilypond", "mail", "man", "mc", "meson",
	"micro", "mpd", "nanorc", "nftables", "nginx", "nim", "octave", "pc",
	"peg", "po", "pony", "pov", "privoxy-action", "privoxy-config",
	"privoxy-filter", "prql", "renpy", "rpmspec", "salt", "sed", "tcl",
	"unknown", "xresources", "yum", "zscript",
}

// defaultSyntaxFile is the syntax file for a file of no known language.
const defaultSyntaxFile = "default.yaml"

type syntaxFile struct {
	FileType string `yaml:"filetype"`
	Detect   struct {
		Filename  string `yaml:"filename"`
		Header    string `yaml:"header"`
		Signature string `yaml:"signature"`
	} `yaml:"detect"`
	Rules []any `yaml:"rules"`
}

// language is an entry of languages.json.
type language struct {
	FileType  string `json:"fileType"`
	Filename  string `json:"filename,omitempty"`
	Header    string `json:"header,omitempty"`
	Signature string `json:"signature,omitempty"`
	Grammar   string `json:"grammar,omitempty"`
}

type languageTable struct {
	Default   language   `json:"default"`
	Languages []language `json:"languages"`
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: ludwiggrambld syntax-dir out-dir")
		os.Exit(2)
	}
	outputs, problems := build(os.Args[1])
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, p)
		}
		os.Exit(1)
	}
	if err := write(os.Args[2], outputs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// build reads the syntax files in dir and returns the contents of each file
// to write, by name, or the problems that stop it.
func build(dir string) (map[string][]byte, []string) {
	names, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil || len(names) == 0 {
		return nil, []string{fmt.Sprintf("%s: no syntax files", dir)}
	}
	var problems []string
	c := &converter{files: map[string]microRules{}}
	var table languageTable
	sourceOf := map[string]string{}
	for _, name := range names {
		sf, rules, err := readSyntaxFile(name)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		c.files[sf.FileType] = rules
		sourceOf[sf.FileType] = filepath.Base(name)
		lang := language{FileType: sf.FileType, Filename: sf.Detect.Filename,
			Header: sf.Detect.Header, Signature: sf.Detect.Signature}
		if slices.Contains(convertedFileTypes, sf.FileType) {
			lang.Grammar = grammarScope(sf.FileType)
		}
		if filepath.Base(name) == defaultSyntaxFile {
			table.Default = lang
		} else {
			table.Languages = append(table.Languages, lang)
		}
	}

	outputs := map[string][]byte{}
	for _, fileType := range convertedFileTypes {
		source, ok := sourceOf[fileType]
		if !ok {
			problems = append(problems, fmt.Sprintf("no syntax file for file type %s", fileType))
			continue
		}
		var found []string
		for _, p := range checkRules(c.files[fileType]) {
			found = append(found, fmt.Sprintf("%s: %s", source, p))
		}
		g := c.convert(fileType)
		for _, p := range checkCompiles(g) {
			found = append(found, fmt.Sprintf("%s: converted grammar: %s", source, p))
		}
		problems = append(problems, found...)
		if len(found) > 0 {
			continue
		}
		data, err := gzipJSON(g)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", source, err))
			continue
		}
		outputs[g.ScopeName+".json.gz"] = data
	}
	data, err := json.MarshalIndent(table, "", "  ")
	if err != nil {
		problems = append(problems, err.Error())
	}
	outputs["languages.json"] = append(data, '\n')
	return outputs, problems
}

func readSyntaxFile(name string) (*syntaxFile, microRules, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, microRules{}, err
	}
	var sf syntaxFile
	if err := yaml.Unmarshal(data, &sf); err != nil {
		return nil, microRules{}, err
	}
	if sf.FileType == "" {
		return nil, microRules{}, fmt.Errorf("no filetype")
	}
	rules, err := parseMicroRules(sf.Rules)
	return &sf, rules, err
}

// gzipJSON compresses the compact JSON of v, with no timestamp, so that the
// same grammar always gives the same bytes.
func gzipJSON(v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// write replaces the grammars and table in dir with outputs.
func write(dir string, outputs map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	old, err := filepath.Glob(filepath.Join(dir, "*.json.gz"))
	if err != nil {
		return err
	}
	for _, name := range old {
		if _, keep := outputs[filepath.Base(name)]; !keep {
			if err := os.Remove(name); err != nil {
				return err
			}
		}
	}
	for name, data := range outputs {
		if strings.ContainsRune(name, filepath.Separator) {
			return fmt.Errorf("bad output name %s", name)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
