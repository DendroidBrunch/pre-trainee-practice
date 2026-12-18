package wordcount

import (
	"cmp"
	"slices"
	"unicode"
)

type Pair struct {
	Word  string
	Count int
}

// Tokens splits s into words using the tokenizer rules below.
func Tokens(s string) []string {
	out := make([]string, 0)
	buf := make([]rune, 0, len(s))
	for _, r := range s {
		if unicode.IsDigit(r) || unicode.IsLetter(r) {
			buf = append(buf, unicode.ToLower(r))
		} else if len(buf) > 0 {
			out = append(out, string(buf))
			buf = buf[:0]
		}
	}
	return out
}

// Count returns frequency of each token.
func Count(tokens []string) map[string]int {
	out := make(map[string]int)
	if tokens == nil {
		return out
	}
	for _, t := range tokens {
		out[t]++
	}
	return out
}

// TopN returns up to n pairs, highest count first.
// Ties: alphabetical ascending by Word.
// If n <= 0, return an empty slice.
func TopN(freq map[string]int, n int) []Pair {
	if freq == nil {
		return make([]Pair, 0)
	}
	if n <= 0 {
		return make([]Pair, 0)
	}
	srt := make([]Pair, 0, len(freq))
	for s, c := range freq {
		srt = append(srt, Pair{Word: s, Count: c})
	}
	slices.SortFunc(srt, func(a, b Pair) int {
		if a.Count != b.Count {
			return cmp.Compare(b.Count, a.Count)
		}
		return cmp.Compare(a.Word, b.Word)
	})
	var out []Pair
	if n <= len(srt) {
		out = srt[:n]
	} else {
		out = srt[:]
	}
	return out
}

// DropStop removes tokens that appear in stop (lowercase keys).
func DropStop(tokens []string, stop map[string]struct{}) []string {
	if tokens == nil {
		return make([]string, 0)
	}
	if stop == nil {
		out := make([]string, len(tokens))
		copy(out, tokens)
		return out
	}
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		_, ok := stop[t]
		if !ok {
			out = append(out, t)
		}
	}
	return out
}
