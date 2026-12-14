package ludwig

import (
	"regexp"

	"ludwig-go/internal/highlight"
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
	"fsharp":      {"forth"},
	"puppet":      {"perl"},
	"objective-c": {"groff"},
	"ebuild":      {"shell"},
	"zsh":         {"shell"},
}

func addExtraSignature(hdr *highlight.Header) {
	if hdr.SignatureRegex == nil {
		hdr.SignatureRegex = syntaxExtraSignatures[hdr.FileType]
	}
}

// syntaxDetect returns a highlighter for a file, chosen much as micro
// chooses one: by the file's name, or if no name matches, by its first line,
// and if nothing matches, the default syntax. lines holds the file's first
// lines, as many as there are up to syntaxSignatureLines.
func syntaxDetect(filename string, lines [][]byte) *highlight.Highlighter {
	if !syntaxEnabled {
		return nil
	}
	var matches []*syntaxFile
	if filename != "" {
		for _, sf := range syntaxFiles {
			if sf.header.MatchFileName(filename) {
				matches = append(matches, sf)
			}
		}
	}
	if len(matches) == 0 && len(lines) > 0 {
		for _, sf := range syntaxFiles {
			if sf.header.MatchFileHeader(lines[0]) {
				matches = append(matches, sf)
			}
		}
	}
	chosen := syntaxDefault
	if len(matches) > 0 {
		chosen = syntaxBySignature(matches, lines)
	}
	if chosen == nil {
		return nil
	}
	def := chosen.definition()
	if def == nil {
		return nil
	}
	return highlight.NewHighlighter(def)
}

// syntaxBySignature chooses among the languages a file's name fits. The one
// whose signature matches the most of lines wins. Where that leaves a tie,
// syntaxTieBreaks decides, and failing that, the first. micro takes the
// first whose signature matches at all, but where languages share keywords,
// as Fortran and F# share "type", counting is needed to tell them apart.
func syntaxBySignature(matches []*syntaxFile, lines [][]byte) *syntaxFile {
	best, bestScore := matches[0], signatureScore(matches[0], lines)
	for _, sf := range matches[1:] {
		score := signatureScore(sf, lines)
		if score > bestScore || score == bestScore && preferredTo(sf, best) {
			best, bestScore = sf, score
		}
	}
	return best
}

func signatureScore(sf *syntaxFile, lines [][]byte) int {
	if !sf.header.HasFileSignature() {
		return 0
	}
	score := 0
	for _, line := range lines {
		if sf.header.MatchFileSignature(line) {
			score++
		}
	}
	return score
}

func preferredTo(sf, other *syntaxFile) bool {
	for _, fileType := range syntaxTieBreaks[sf.header.FileType] {
		if fileType == other.header.FileType {
			return true
		}
	}
	return false
}
