// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

// Make trusted fixtures from this test's static probe only.
package main

import (
	"github.com/kuasar-sandbox/go-erofs"
	"os"
)

func main() {
	for _, name := range []string{"bundle", "lower"} {
		f, err := os.Create(name + ".raw")
		if err != nil {
			panic(err)
		}
		w := erofs.Create(f)
		if err := w.CopyFrom(os.DirFS(name)); err != nil {
			panic(err)
		}
		if err := w.Close(); err != nil {
			panic(err)
		}
		if err := f.Close(); err != nil {
			panic(err)
		}
	}
}
