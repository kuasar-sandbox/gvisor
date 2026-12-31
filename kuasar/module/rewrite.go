// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0
// Operates only on a temporary, generated Go release tree.
package main

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const old = "gvisor.dev/gvisor"
const dest = "github.com/kuasar-sandbox/gvisor"

func main() {
	root := os.Args[1]
	count, files := 0, 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Contains(data, []byte(old)) {
			return nil
		}
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, path, data, parser.ImportsOnly)
		if err != nil {
			return err
		}
		var out bytes.Buffer
		pos := 0
		for _, im := range f.Imports {
			name, err := strconv.Unquote(im.Path.Value)
			if err != nil {
				return err
			}
			if name != old && !strings.HasPrefix(name, old+"/") {
				continue
			}
			out.Write(data[pos:fs.Position(im.Path.Pos()).Offset])
			out.WriteString(strconv.Quote(dest + name[len(old):]))
			pos = fs.Position(im.Path.End()).Offset
			count++
		}
		out.Write(data[pos:])
		if filepath.ToSlash(path) == filepath.ToSlash(filepath.Join(root, "tools/checklocks/analysis.go")) {
			src := []byte(strconv.Quote(old + "/pkg/atomicbitops"))
			if bytes.Count(out.Bytes(), src) != 3 {
				return fmt.Errorf("checklocks path audit drifted")
			}
			out2 := bytes.ReplaceAll(out.Bytes(), src, []byte(strconv.Quote(dest+"/pkg/atomicbitops")))
			out.Reset()
			out.Write(out2)
			pos = 1
		}
		if bytes.Contains(out.Bytes(), []byte(old)) {
			return fmt.Errorf("unclassified legacy path: %s", path)
		}
		if pos == 0 {
			return nil
		}
		files++
		return os.WriteFile(path, out.Bytes(), 0644)
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Go files %d, imports %d\n", files, count)
}
