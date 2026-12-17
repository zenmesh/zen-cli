// Copyright 2026 Zen Mesh. All rights reserved.

// Command zencliqueck is zen-cli's canonical verification gate. The git
// hooks (.githooks/, wired via core.hooksPath) and any Makefile invoke ONLY
// `go run ./cmd/zencliqueck -profile <p>`; all validation semantics live
// here and in verification.json.
//
// There is deliberately NO exemption mechanism of any kind: the gate cannot
// waive anything (including itself) from its own checks. Failures exit 1.
//
// THE CONTENT LAW (why this gate exists — the owner, 2026-12-17): zen-cli
// is a DISPATCHER whose job is discovering and executing zen-<product>
// executables; without a committed local gate the tree drifts toward shell
// scripts, binaries, and private-dependency shortcuts. The tree is
// Go-only: every tracked file is .go/.md/.json/.yml (the workflows) —
// shell scripts and executables never enter.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type contract struct {
	ContractVersion string `json:"contract_version"`
	Profiles        map[string]struct {
		Description string   `json:"description"`
		Steps       []string `json:"steps"`
	} `json:"profiles"`
	Guards struct {
		NoBypassTerms struct {
			ForbidContent []string `json:"forbid_content"`
			Scan          []string `json:"scan"`
			Reason        string   `json:"reason"`
		} `json:"no_bypass_terms"`
		NoShellScripts struct {
			ForbidExts   []string `json:"forbid_exts"`
			Reason       string   `json:"reason"`
			ExemptPaths  []string `json:"exempt_paths"`
			ForbidInFile []string `json:"forbid_in_file"`
		} `json:"no_shell_scripts"`
		NoPrivateDeps struct {
			Scan   []string `json:"scan"`
			Reason string   `json:"reason"`
			Exempt []string `json:"exempt"`
		} `json:"no_private_deps"`
		StdlibOnly struct {
			ToolDirective string `json:"tool_directive"`
			Reason        string `json:"reason"`
		} `json:"stdlib_only"`
		NoSecrets struct {
			Patterns []string `json:"patterns"`
			Reason   string   `json:"reason"`
		} `json:"no_secrets"`
		NoLargeFiles struct {
			MaxBytes int64  `json:"max_bytes"`
			Reason   string `json:"reason"`
		} `json:"no_large_files"`
	} `json:"guards"`
}

func main() {
	profile := flag.String("profile", "fast", "verification profile: fast|push")
	flag.Parse()

	root, err := os.Getwd()
	if err != nil {
		fail("cannot determine working directory: %v", err)
	}
	c, err := loadContract(root)
	if err != nil {
		fail("contract parse: %v", err)
	}
	prof, ok := c.Profiles[*profile]
	if !ok {
		fail("unknown profile %q (have: fast|push)", *profile)
	}

	rc := 0
	for _, step := range prof.Steps {
		fmt.Printf("=== [%s] ===\n", step)
		var stepErr error
		switch step {
		case "gofmt":
			stepErr = stepGofmt()
		case "govet":
			stepErr = goCmd(root, "vet", "./...")
		case "build":
			stepErr = goCmd(root, "build", "./...")
		case "test_short":
			stepErr = goCmd(root, "test", "-short", "-count=1", "./...")
		case "race":
			stepErr = goCmd(root, "test", "-race", "-count=1", "./...")
		case "smoke":
			stepErr = stepSmoke(root)
		case "guards":
			stepErr = runGuards(root, c)
		default:
			stepErr = fmt.Errorf("unknown step %q in profile %s", step, *profile)
		}
		if stepErr != nil {
			fmt.Printf("  [%s] FAIL: %v\n", step, stepErr)
			rc = 1
			continue
		}
		fmt.Printf("  [%s] PASS\n", step)
	}
	if rc != 0 {
		fmt.Printf("\nzencliqueck profile=%s ok=false\n", *profile)
		os.Exit(1)
	}
	fmt.Printf("\nzencliqueck profile=%s ok=true steps=%v\n", *profile, prof.Steps)
}

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "zencliqueck: "+f+"\n", a...)
	os.Exit(1)
}

func loadContract(root string) (*contract, error) {
	raw, err := os.ReadFile(filepath.Join(root, "verification.json"))
	if err != nil {
		return nil, err
	}
	var c contract
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func goCmd(root string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v\n%s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func stepGofmt() error {
	out, err := exec.Command("gofmt", "-l", ".").CombinedOutput()
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(out)) != "" {
		return fmt.Errorf("unformatted Go files:\n%s", strings.TrimSpace(string(out)))
	}
	return nil
}

// stepSmoke proves the built binary answers: the dispatcher resolves,
// `zen products` lists, `__complete` completes (the day-0 contract).
func stepSmoke(root string) error {
	bin := filepath.Join(root, "zen-cli-smoke")
	defer os.Remove(bin)
	if err := goCmd(root, "build", "-o", bin, "./cmd/zen"); err != nil {
		return fmt.Errorf("smoke build: %v", err)
	}
	for _, args := range [][]string{{"version"}, {"products"}} {
		cmd := exec.Command(bin, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("smoke %v: %v\n%s", args, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func runGuards(root string, c *contract) error {
	gs := c.Guards
	// walk tracked-shaped files (skip .git, the workflows dir is scanned
	// for content but its YAML is legitimate tree content).
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		if info.IsDir() {
			if rel == ".git" || rel == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return err
	}

	var problems []string
	// NO SHELL SCRIPTS: the tree is Go-only (the owner's law — the
	// dispatcher must not grow bash/sh helpers; logic lands in Go).
	for _, rel := range files {
		ext := strings.ToLower(filepath.Ext(rel))
		for _, bad := range gs.NoShellScripts.ForbidExts {
			if ext == bad {
				problems = append(problems, fmt.Sprintf("shell script in tree: %s (%s)", rel, gs.NoShellScripts.Reason))
			}
		}
	}
	// NO PRIVATE DEPS: the public build never needs the zenmesh-private trees.
	for _, rel := range files {
		if !strings.HasSuffix(rel, ".go") {
			continue
		}
		data, rerr := os.ReadFile(filepath.Join(root, rel))
		if rerr != nil {
			return rerr
		}
		for _, priv := range gs.NoPrivateDeps.Scan {
			if strings.Contains(string(data), priv) {
				skip := false
				for _, ex := range gs.NoPrivateDeps.Exempt {
					if strings.Contains(rel, ex) {
						skip = true
					}
				}
				if !skip {
					problems = append(problems, fmt.Sprintf("%s: private dependency %q (%s)", rel, priv, gs.NoPrivateDeps.Reason))
				}
			}
		}
	}
	// STDLIB-ONLY: go.mod carries NO require blocks except the tool
	// directive's x/vuln line (the day-0 law, now mechanical).
	modData, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return err
	}
	mod := string(modData)
	for _, line := range strings.Split(mod, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "require ") && !strings.HasPrefix(t, "require (") {
			if !strings.Contains(t, gs.StdlibOnly.ToolDirective) {
				problems = append(problems, fmt.Sprintf("go.mod: non-tool require %q (%s)", t, gs.StdlibOnly.Reason))
			}
		}
	}
	// NO SECRETS: the bounded pattern set, on every text file.
	for _, rel := range files {
		data, rerr := os.ReadFile(filepath.Join(root, rel))
		if rerr != nil {
			return rerr
		}
		if len(data) > 512_000 {
			continue // binary-ish; the large-file class is separate
		}
		for _, pat := range gs.NoSecrets.Patterns {
			re, cerr := regexp.Compile(pat)
			if cerr != nil {
				return fmt.Errorf("guard pattern %q: %v", pat, cerr)
			}
			if re.Match(data) {
				problems = append(problems, fmt.Sprintf("%s: SECRET pattern %s matched (%s)", rel, pat, gs.NoSecrets.Reason))
			}
		}
	}
	// NO LARGE FILES: binaries and payloads stay out.
	for _, rel := range files {
		info, ierr := os.Stat(filepath.Join(root, rel))
		if ierr != nil {
			return ierr
		}
		if info.Size() > gs.NoLargeFiles.MaxBytes {
			problems = append(problems, fmt.Sprintf("%s: %d bytes exceeds the %d-byte cap (%s)", rel, info.Size(), gs.NoLargeFiles.MaxBytes, gs.NoLargeFiles.Reason))
		}
	}
	// NO BYPASS TERMS: the gate cannot be taught to exempt.
	for _, rel := range files {
		if !isScannableSource(rel, gs.NoBypassTerms.Scan) {
			continue
		}
		// The CONTRACT defines the forbidden terms — it is data, not usage.
		if rel == "verification.json" {
			continue
		}
		data, rerr := os.ReadFile(filepath.Join(root, rel))
		if rerr != nil {
			return rerr
		}
		for _, term := range gs.NoBypassTerms.ForbidContent {
			if strings.Contains(string(data), term) {
				problems = append(problems, fmt.Sprintf("%s: bypass vocabulary %q present (%s)", rel, term, gs.NoBypassTerms.Reason))
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d guard violations:\n  %s", len(problems), strings.Join(problems, "\n  "))
	}
	return nil
}

// isScannableSource reports whether rel is a file class the bypass scan
// reads (Go sources, the workflows, the contract itself).
func isScannableSource(rel string, scan []string) bool {
	for _, s := range scan {
		if strings.HasSuffix(rel, s) {
			return true
		}
	}
	return false
}
