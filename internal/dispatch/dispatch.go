// Copyright 2026 Zen Mesh. All rights reserved.

// Package dispatch is the zen unified CLI's product dispatcher: one thin
// binary, every product. THE KUBECTL PLUGIN MODEL — a product participates
// by shipping an executable named `zen-<product>` on PATH; `zen <product>
// <args...>` resolves and execs it with the normalized arguments.
//
// The dispatcher owns NOTHING product-specific: no product logic, no
// private dependencies. It owns the STANDARDS: the discovery convention,
// the argument normalization, the connection-context resolution (the
// config layer), and the completion delegation.
package dispatch

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Prefix is the plugin-naming convention: an executable named
// "zen-<product>" participates as "zen <product>".
const Prefix = "zen-"

// Product is one discovered product plugin.
type Product struct {
	// Name is the product slug (the binary name minus the zen- prefix).
	Name string
	// Path is the resolved executable path.
	Path string
}

// Discover scans PATH for zen-<product> executables. The result is
// name-sorted; a name collision (two PATH entries providing the same
// product) resolves FIRST-WINS in PATH order — deterministic, and
// `zen products --verbose` exposes both paths so a shadowed binary is
// never silent.
func Discover() []Product {
	pathEnv := os.Getenv("PATH")
	seen := map[string]Product{}
	order := []string{}
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue // a missing/unreadable PATH entry is normal
		}
		for _, e := range entries {
			name := e.Name()
			if !strings.HasPrefix(name, Prefix) || name == Prefix {
				continue
			}
			if !e.Type().IsRegular() {
				continue
			}
			p := filepath.Join(dir, name)
			if fi, err := os.Stat(p); err != nil || fi.Mode()&0o111 == 0 {
				continue // not executable
			}
			slug := strings.TrimPrefix(name, Prefix)
			if _, exists := seen[slug]; !exists {
				seen[slug] = Product{Name: slug, Path: p}
				order = append(order, slug)
			}
		}
	}
	sort.Strings(order)
	out := make([]Product, 0, len(order))
	for _, slug := range order {
		out = append(out, seen[slug])
	}
	return out
}

// Find resolves one product plugin by slug.
func Find(slug string) (Product, bool) {
	for _, p := range Discover() {
		if p.Name == slug {
			return p, true
		}
	}
	return Product{}, false
}

// Run executes the product plugin with args (the remaining arguments
// after `zen <product>`), wiring stdin/stdout/stderr through unchanged —
// the product owns its own output conventions, exit codes, and colors.
// Returns the product's exit code.
func Run(p Product, args []string) (int, error) {
	cmd := execCommand(p.Path, args)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exitError
		if asExit(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 1, fmt.Errorf("dispatch %s: %w", p.Name, err)
	}
	return 0, nil
}
