// Command layout breaks Go's long lines, which gofmt leaves to people. It is
// run after gofmt, by make fmt, and checked by make lint:
//
//	go run ./cmd/layout -w cmd db internal   # rewrite
//	go run ./cmd/layout cmd db internal      # name the files that would change
//
// It adds and removes only line breaks, and the comma before a closing bracket.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	write := flag.Bool("w", false, "rewrite the files")
	flag.Parse()
	changed := 0
	for _, root := range flag.Args() {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil || bytes.HasPrefix(src, []byte("// Code generated")) {
				return err
			}
			out, err := Layout(src)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			if bytes.Equal(src, out) {
				return nil
			}
			changed++
			fmt.Println(path)
			if *write {
				return os.WriteFile(path, out, 0o600) // the file is there, and keeps its mode
			}
			return nil
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	if changed > 0 && !*write {
		os.Exit(1)
	}
}
