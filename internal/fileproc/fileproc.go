package fileproc

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Result struct {
	Path     string
	Lines    int
	Bytes    int
	Err      error // non-nil if the file failed
	Panicked bool  // true if a panic was recovered for this file
}

func Process(paths []string) []Result {
	out := make([]Result, 0, len(paths))
	for _, p := range paths {
		out = append(out, processFile(p))
	}
	return out
}

func processFile(path string) (res Result) {
	defer func() {
		if r := recover(); r != nil {
			res = Result{Path: path, Err: fmt.Errorf("process panic: %s", r), Panicked: true}
		}
	}()
	f, err := os.Open(path)
	if err != nil {
		return Result{Path: path, Err: err}
	}
	defer f.Close()
	inf, err := f.Stat()
	if err != nil {
		return Result{Path: path, Err: err}
	}
	if inf.Size() == 0 {
		return Result{Path: path}
	}
	sc := bufio.NewScanner(f)
	sc.Scan()
	if err := sc.Err(); err != nil {
		return Result{Path: path, Err: err}
	}
	line := sc.Text()
	line = strings.TrimSpace(line)
	if line == "PANIC" {
		panic("fileproc: boom")
	}
	c := 1
	for sc.Scan() {
		c++
	}
	if err := sc.Err(); err != nil {
		return Result{Path: path, Err: err}
	}
	return Result{Path: path, Lines: c, Bytes: int(inf.Size())}
}
