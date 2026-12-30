package ludwig

import (
	"regexp"
	"slices"
)

// syntaxSignatureLines is how many of a file's first lines are searched for
// a signature, as micro's default "detectlimit".
const syntaxSignatureLines = 100

// syntaxExtraSignatures are signatures for languages that share a file name
// with another language, such as .fs for Forth and F#, but whose micro
// syntax files have none, so that the file's contents can decide.
var syntaxExtraSignatures = map[string]*regexp.Regexp{
	"forth":   regexp.MustCompile(`^\s*:\s+\S+|\b(?i:dup|swap|drop|over|rot|nip|tuck|variable|constant|cells|allot|create|does>|recurse)\b`),
	"fsharp":  regexp.MustCompile(`^\s*(module|namespace|open|let|type|member|match)\b|^\s*\[<|\|>`),
	"fortran": regexp.MustCompile(`(?i)^\s*(program|subroutine|implicit\s+none|integer|real|double\s+precision|logical|character|dimension|common|call|continue|end\s*(program|subroutine|function|do|if|module)?\s*$)\b|(?i)^\s*(print|read)\s*\*|(?i)^\s*(write|format)\s*\(`),
	"perl":    regexp.MustCompile(`^#!.*perl|^\s*(my|our|local)\s+[$@%]|^\s*use\s+(strict|warnings|[A-Z][\w:]*)|^\s*sub\s+\w+|^\s*package\s+[\w:]+\s*;|^\s*1;\s*$`),
	"puppet":  regexp.MustCompile(`^\s*(class|define|node)\s+[\w:'"]+.*\{|^\s*(include|contain)\s+[\w:]+\s*$|^\s*(ensure|require|notify|before|subscribe|source|content|owner|group|mode)\s*=>`),
	"octave":  regexp.MustCompile(`^\s*(function\s+.*=|endfunction|endif|endfor|endwhile|end_try_catch|disp\s*\()|^\s*%|^\s*end\s*;?\s*$`),
	"groff":   regexp.MustCompile(`^\.[A-Za-z]{1,2}(\s|$)|^\.\\"|\\f[BIRP]`),
	"ebuild":  regexp.MustCompile(`^\s*(EAPI|SRC_URI|KEYWORDS|IUSE|SLOT|R?DEPEND|inherit)\b`),
	"zsh":     regexp.MustCompile(`^#!.*\bzsh\b|\b(setopt|unsetopt|autoload|zstyle|bindkey|compinit|zmodload)\b`),
}

// syntaxTieBreaks names, for a language, the languages it is preferred to
// when the file's contents do not decide between them, as with a new, empty
// file: each is the likelier meaning of the file name they share.
var syntaxTieBreaks = map[string][]string{
	"fortran-fixed-form": {"fortran"},
	"fsharp":             {"forth"},
	"puppet":             {"perl"},
	"objective-c":        {"groff", "octave"},
	"ebuild":             {"shell"},
	"zsh":                {"shell"},
}

// syntaxDetect returns a highlighter for a file of the language that
// detectLanguage finds, or nil if nothing is to be highlighted.
func syntaxDetect(filename string, lines [][]byte) *textMateEngine {
	if !syntaxEnabled {
		return nil
	}
	def := detectLanguage(filename, lines)
	if def == nil {
		return nil
	}
	return newTextMateEngine(def)
}

// detectLanguage returns the language of a file, chosen much as micro
// chooses one, by the rules of its syntax files: by the file's name, or if
// no name matches, by its first line. If nothing matches, the file names
// textmate-go knows and the grammars' first-line patterns have a say, and
// failing them, the default language. lines holds the file's first
// lines, as many as there are up to syntaxSignatureLines. It needs neither a
// theme nor highlighting to be on.
func detectLanguage(filename string, lines [][]byte) *languageDef {
	var matches []*languageDef
	if filename != "" {
		for _, def := range allLanguageDefs() {
			if def.matchFileName(filename) {
				matches = append(matches, def)
			}
		}
	}
	if len(matches) == 0 && len(lines) > 0 {
		for _, def := range allLanguageDefs() {
			if def.matchFileHeader(lines[0]) {
				matches = append(matches, def)
			}
		}
	}
	if len(matches) > 0 {
		return syntaxBySignature(matches, lines)
	}
	if def := textMateDetect(filename, lines); def != nil {
		return def
	}
	_, unknown := readLanguageDefs()
	return unknown
}

// syntaxBySignature chooses among the languages a file's name fits. The one
// whose signature matches the most of lines wins. Where that leaves a tie,
// syntaxTieBreaks decides, and failing that, the first. micro takes the
// first whose signature matches at all, but where languages share keywords,
// as Fortran and F# share "type", counting is needed to tell them apart.
func syntaxBySignature(matches []*languageDef, lines [][]byte) *languageDef {
	best, bestScore := matches[0], signatureScore(matches[0], lines)
	for _, def := range matches[1:] {
		score := signatureScore(def, lines)
		if score > bestScore || score == bestScore && preferredTo(def, best) {
			best, bestScore = def, score
		}
	}
	return best
}

func signatureScore(def *languageDef, lines [][]byte) int {
	score := 0
	for _, line := range lines {
		if def.matchSignature(line) {
			score++
		}
	}
	return score
}

func preferredTo(def, other *languageDef) bool {
	return slices.Contains(syntaxTieBreaks[def.fileType], other.fileType)
}
