// Command ludwiggrambld builds the TextMate grammars and the detection
// table that the editor embeds, from micro's syntax files and the grammars
// vendored into the repository, and the TextMate themes it embeds.
//
// Usage:
//
//	ludwiggrambld syntax-dir grammar-dir out-dir
//	ludwiggrambld -themes theme-dir out-dir
//
// It reads every syntax file in syntax-dir and every grammar in
// grammar-dir, and writes to out-dir, each grammar gzipped and named after
// its scope:
//
//   - for each file type in convertedFileTypes, its grammar, converted
//     from its syntax file, such as source.micro.crontab.json.gz;
//   - each grammar of grammar-dir, such as source.nim.json.gz;
//   - languages.json, how to detect each file type, and the scope of the
//     grammar that highlights it, followed by the languages that only
//     TextMate grammars highlight.
//
// It fails, and writes nothing, if a syntax file or grammar cannot be read,
// if a vendored grammar does not give its source and licence, if a file
// type has not exactly one grammar chosen for it (see checkLanguageChoices),
// if a syntax file to convert uses a group that microgroups gives no scope,
// or if a converted grammar would have a regular expression that
// textmate-go cannot compile exactly, that can match an empty string, or
// that lets text match it in more than one way; see checkRules.
//
// With -themes, it reads every theme in theme-dir and writes each to
// out-dir gzipped, such as dracula.json.gz, keeping only what the editor
// reads: its notes, name, type, rules, and editor foreground and
// background. It fails, and writes nothing, if a theme cannot be read, does
// not give its source and licence, or is not self-contained.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

// convertedFileTypes are the file types highlighted by a grammar converted
// from their syntax files, as no real TextMate grammar with a suitable
// licence was found for them.
var convertedFileTypes = []string{
	"ada", "ATS", "B", "caddyfile", "colortest", "conky", "crontab",
	"cython", "dot", "ebuild", "etc-portage", "forth", "freebsd-kernel",
	"gemini", "git-config", "glsl", "gnuplot", "godoc", "golo", "groff",
	"hare", "hc", "inputrc", "keymap", "kickstart", "kvlang", "ledger",
	"lfe", "lilypond", "mail", "man", "mc", "meson", "micro", "mpd",
	"nanorc", "nftables", "nginx", "octave", "pc", "peg", "pony", "pov",
	"privoxy-action", "privoxy-config", "privoxy-filter", "prql", "renpy",
	"rpmspec", "salt", "sed", "tcl", "unknown", "xresources", "yum",
	"zscript",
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

// language is an entry of languages.json, as grammar.Language describes.
type language struct {
	FileType  string `json:"fileType"`
	Filename  string `json:"filename,omitempty"`
	Header    string `json:"header,omitempty"`
	Signature string `json:"signature,omitempty"`
	Grammar   string `json:"grammar,omitempty"`
	Converted bool   `json:"converted,omitempty"`
	FirstLine string `json:"firstLine,omitempty"`
}

type languageTable struct {
	Default      language   `json:"default"`
	Languages    []language `json:"languages"`
	TextMateOnly []language `json:"textMateOnly"`
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: ludwiggrambld syntax-dir grammar-dir out-dir")
		fmt.Fprintln(os.Stderr, "       ludwiggrambld -themes theme-dir out-dir")
		os.Exit(2)
	}
	var outputs map[string][]byte
	var problems []string
	if os.Args[1] == "-themes" {
		outputs, problems = buildThemes(os.Args[2])
	} else {
		outputs, problems = build(os.Args[1], os.Args[2])
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, p)
		}
		os.Exit(1)
	}
	if err := write(os.Args[3], outputs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// build reads the syntax files in dir and the grammars in grammarDir, and
// returns the contents of each file to write, by name, or the problems that
// stop it.
func build(dir, grammarDir string) (map[string][]byte, []string) {
	names, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil || len(names) == 0 {
		return nil, []string{fmt.Sprintf("%s: no syntax files", dir)}
	}
	vendored, problems := readVendoredGrammars(grammarDir)
	c := &converter{files: map[string]microRules{}}
	var table languageTable
	sourceOf := map[string]string{}
	var fileTypes []string
	taken := map[string]bool{}
	for _, name := range names {
		sf, rules, err := readSyntaxFile(name)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		c.files[sf.FileType] = rules
		sourceOf[sf.FileType] = filepath.Base(name)
		fileTypes = append(fileTypes, sf.FileType)
		taken[strings.ToLower(sf.FileType)] = true
		lang := language{FileType: sf.FileType, Filename: sf.Detect.Filename,
			Header: sf.Detect.Header, Signature: sf.Detect.Signature}
		lang.Grammar, lang.Converted, _ = grammarFor(sf.FileType)
		if filepath.Base(name) == defaultSyntaxFile {
			table.Default = lang
		} else {
			table.Languages = append(table.Languages, lang)
		}
	}
	problems = append(problems, checkLanguageChoices(fileTypes, vendored)...)
	problems = append(problems, addFirstLines(table.Languages, vendored)...)
	var found []string
	table.TextMateOnly, found = textMateOnlyLanguages(taken, vendored)
	problems = append(problems, found...)
	problems = append(problems, addFirstLines(table.TextMateOnly, vendored)...)

	outputs := map[string][]byte{}
	for scope, g := range vendored {
		data, err := gzipBytes(g.compact)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s.json: %v", g.name, err))
			continue
		}
		outputs[scope+".json.gz"] = data
	}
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
		g, unscoped := c.convert(fileType)
		for _, group := range unscoped {
			found = append(found, fmt.Sprintf("%s: group %s has no TextMate scope", source, group))
		}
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

// gzipJSON compresses the compact JSON of v; see gzipBytes.
func gzipJSON(v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return gzipBytes(data)
}

// gzipBytes compresses data with no timestamp, so that the same grammar
// always gives the same bytes.
func gzipBytes(data []byte) ([]byte, error) {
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

// write replaces the gzipped files in dir, and writes outputs to it.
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
