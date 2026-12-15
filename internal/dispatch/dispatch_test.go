// Copyright 2026 Zen Mesh. All rights reserved.

package dispatch

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDiscover finds plugins by the naming convention, resolves
// first-wins on PATH order, and skips non-executables.
func TestDiscover(t *testing.T) {
	dir := t.TempDir()
	mk := func(name string, exec bool) {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		if !exec {
			if err := os.Chmod(p, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	mk("zen-alpha", true)
	mk("zen-beta", true)
	mk("zen-notexec", false)
	mk("notzen", true) // wrong prefix
	t.Setenv("PATH", dir)

	found := Discover()
	if len(found) != 2 {
		t.Fatalf("discovered %d, want 2: %+v", len(found), found)
	}
	if found[0].Name != "alpha" || found[1].Name != "beta" {
		t.Fatalf("order = %s,%s, want alpha,beta (sorted)", found[0].Name, found[1].Name)
	}
	if _, ok := Find("alpha"); !ok {
		t.Fatal("Find(alpha) missing")
	}
	if _, ok := Find("notexec"); ok {
		t.Fatal("a non-executable discovered")
	}
	if _, ok := Find("ghost"); ok {
		t.Fatal("ghost discovered")
	}
}

// TestDiscover_PathOrderFirstWins — two PATH entries providing the same
// product resolve first-wins, deterministically.
func TestDiscover_PathOrderFirstWins(t *testing.T) {
	d1, d2 := t.TempDir(), t.TempDir()
	for _, d := range []string{d1, d2} {
		if err := os.WriteFile(filepath.Join(d, "zen-duo"), []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", d1+string(os.PathListSeparator)+d2)
	found := Discover()
	if len(found) != 1 || found[0].Path != filepath.Join(d1, "zen-duo") {
		t.Fatalf("first-wins broken: %+v", found)
	}
}
