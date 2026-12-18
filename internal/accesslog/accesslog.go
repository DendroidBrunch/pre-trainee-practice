package accesslog

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type Line struct {
	IP     string
	Method string
	Path   string
	Status int
	Bytes  int
}

type Summary struct {
	Parsed    int
	Skipped   int
	UniqueIPs int
	ByStatus  map[int]int
	TopPaths  []PathCount // up to N, count desc, path asc on ties
}

type PathCount struct {
	Path  string
	Count int
}

func NewSummary(pathN int) Summary {
	return Summary{ByStatus: make(map[int]int), TopPaths: make([]PathCount, 0, pathN)}
}

// ParseLine parses one line.
// Returns ok=false for blank lines, comments, and malformed lines.
func ParseLine(s string) (Line, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Line{}, false
	}
	if s[0] == '#' {
		return Line{}, false
	}
	parts := strings.Split(s, " ")
	if len(parts) != 5 {
		return Line{}, false
	}
	if parts[2][0] != '/' {
		return Line{}, false
	}
	st, err := strconv.Atoi(parts[3])
	if err != nil {
		return Line{}, false
	}
	bt, err := strconv.Atoi(parts[4])
	if err != nil {
		return Line{}, false
	}
	return Line{parts[0], parts[1], parts[2], st, bt}, true
}

// Summarize parses all lines (newline-separated).
// topN is the maximum length of TopPaths. If topN <= 0, TopPaths is empty.
func Summarize(text string, topN int) Summary {
	s := NewSummary(topN)
	if text == "" {
		return s
	}
	lines := strings.Split(text, "\n")
	ips := make(map[string]int)
	paths := make(map[string]int)
	for _, l := range lines {
		line, ok := ParseLine(l)
		if !ok {
			s.Skipped++
			continue
		}
		ips[line.IP]++
		if ips[line.IP] == 1 {
			s.UniqueIPs++
		}
		s.ByStatus[line.Status]++
		paths[line.Path]++
		s.Parsed++
	}
	if topN <= 0 {
		return s
	}
	srt := make([]PathCount, 0, len(paths))
	for p, c := range paths {
		srt = append(srt, PathCount{Path: p, Count: c})
	}
	slices.SortFunc(srt, func(a, b PathCount) int {
		if a.Count != b.Count {
			return cmp.Compare(b.Count, a.Count)
		}
		return cmp.Compare(a.Path, b.Path)
	})
	s.TopPaths = srt[:topN]
	return s
}
