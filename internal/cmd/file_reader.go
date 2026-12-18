package cmd

import (
	"os"
)

func ReadWords() string {
	words, _ := os.ReadFile("./internal/testdata/words.txt")
	return string(words)
}

func ReadStoplist() string {
	list, _ := os.ReadFile("./internal/testdata/stoplist.txt")
	return string(list)
}

func ReadAccessLog() string {
	list, _ := os.ReadFile("./internal/testdata/access.log")
	return string(list)
}
