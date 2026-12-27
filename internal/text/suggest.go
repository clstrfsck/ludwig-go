package text

import "strings"

// Suggestion returns the one of names most like name, as " (NAME?)", or
// nothing if none is much like it. Case does not count.
func Suggestion(name string, names []string) string {
	wanted := []rune(strings.ToLower(name))
	// A mistake for every three characters is as unlike as is still likely
	// to be a slip.
	least := len(wanted)/3 + 1
	best := ""
	for _, candidate := range names {
		found := []rune(strings.ToLower(candidate))
		if Abs(len(found)-len(wanted)) >= least {
			continue
		}
		if n := slips(wanted, found); n < least {
			least, best = n, candidate
		}
	}
	if best == "" {
		return ""
	}
	return " (" + best + "?)"
}

// slips counts the fewest characters added, left out, changed, or swapped
// with the next that turn a into b.
func slips(a, b []rune) int {
	var before, last []int
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range a {
		before, last, row = last, row, make([]int, len(b)+1)
		row[0] = i + 1
		for j := range b {
			changed := last[j]
			if a[i] != b[j] {
				changed++
			}
			row[j+1] = min(changed, last[j+1]+1, row[j]+1)
			if i > 0 && j > 0 && a[i] == b[j-1] && a[i-1] == b[j] {
				row[j+1] = min(row[j+1], before[j-1]+1)
			}
		}
	}
	return row[len(b)]
}
