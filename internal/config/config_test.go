// Copyright 2026 Zen Mesh. All rights reserved.

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE SECURITY LAW under test: the config carries token REFERENCES, never
// token material; the platform context pre-seeds; the context laws
// (use-context existence, current resolution) hold.

func TestLoad_MissingFilePreSeedsPlatform(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CurrentContext != "platform" {
		t.Fatalf("current = %q, want the pre-seeded platform", cfg.CurrentContext)
	}
	if cfg.Contexts["platform"].Endpoint != DefaultEndpoint {
		t.Fatalf("platform endpoint = %q", cfg.Contexts["platform"].Endpoint)
	}
}

func TestSaveLoadRoundTrip_NeverCarriesTokenMaterial(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := &Config{Schema: Schema, CurrentContext: "platform", Contexts: map[string]Context{
		"platform": {Endpoint: DefaultEndpoint, Token: &TokenSource{EnvVar: "ZEN_PLATFORM_TOKEN"}},
		"local":    {Endpoint: "http://localhost:8080", Token: &TokenSource{File: "/run/zen/token"}},
	}}
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	// THE LAW: the secret material itself must not appear — only references
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if containsAny(b, "ZEN_PLATFORM_TOKEN_VALUE", "the-actual-token") {
		t.Fatal("token material leaked into the config")
	}
	if !containsAny(b, "env_var") || !containsAny(b, "file") {
		t.Fatal("the token source references are missing")
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Contexts["local"].Token.File != "/run/zen/token" {
		t.Fatalf("round-trip lost the token reference: %+v", got.Contexts["local"].Token)
	}
}

func TestUseContext_Laws(t *testing.T) {
	cfg := &Config{Schema: Schema, CurrentContext: "a", Contexts: map[string]Context{
		"a": {Endpoint: "https://a"}, "b": {Endpoint: "https://b"},
	}}
	if err := cfg.UseContext("b"); err != nil {
		t.Fatal(err)
	}
	name, ctx, err := cfg.Current()
	if err != nil || name != "b" || ctx.Endpoint != "https://b" {
		t.Fatalf("current = %q/%+v/%v", name, ctx, err)
	}
	if err := cfg.UseContext("ghost"); err == nil {
		t.Fatal("use-context of an unknown context accepted")
	}
}

func containsAny(b []byte, subs ...string) bool {
	for _, s := range subs {
		if strings.Contains(string(b), s) {
			return true
		}
	}
	return false
}
