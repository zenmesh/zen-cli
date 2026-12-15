// Copyright 2026 Zen Mesh. All rights reserved.

// Package config is the zen CLI's connection-config layer — the kubectl
// context model generalized across the fleet's THREE connection worlds:
//
//   - the PLATFORM (the SaaS: api.zen-mesh.io — app|api, the tenant model)
//   - OSS SELF-HOSTED products (a local meerkat/cleaner deployment)
//   - CLIENT-DEPLOYED products (a customer's own mon/maestro instance —
//     the future path, kept open by design)
//
// A context names ONE endpoint + ONE token SOURCE REFERENCE. THE SECURITY
// LAW: the config NEVER carries token material — it carries a REFERENCE
// (an env-var name, a file path, or a named credential mechanism) and the
// products resolve the secret through their own custody flows. This file
// is safe to commit to a dotfiles repo.
//
// Wire schema: zen-cli/config-v1 (JSON — every consumer reads it with the
// stdlib, no dependency).

package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Schema is the config wire-schema identifier.
const Schema = "zen-cli/config-v1"

// DefaultEndpoint is the platform context's endpoint (the prod app|api
// surface). The auth acquisition for the platform context is the
// products' SSO flow — the config only names the endpoint.
const DefaultEndpoint = "https://api.zen-mesh.io"

// TokenSource is a REFERENCE to secret material — never the material.
type TokenSource struct {
	// EnvVar names the environment variable holding the token.
	EnvVar string `json:"env_var,omitempty"`
	// File names a file path holding the token (0600 by convention).
	File string `json:"file,omitempty"`
}

// Context is one connection: an endpoint + a token source reference.
type Context struct {
	Endpoint string       `json:"endpoint"`
	Token    *TokenSource `json:"token,omitempty"`
}

// Config is the zen connection config.
type Config struct {
	Schema         string             `json:"schema"`
	CurrentContext string             `json:"current_context"`
	Contexts       map[string]Context `json:"contexts"`
}

// DefaultPath returns the config path ($ZEN_CONFIG or ~/.zen/config.json).
func DefaultPath() string {
	if p := os.Getenv("ZEN_CONFIG"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".zen", "config.json")
}

// Load reads and validates the config (a missing file = an empty config
// with the platform context pre-seeded).
func Load(path string) (*Config, error) {
	cfg := &Config{
		Schema:   Schema,
		Contexts: map[string]Context{},
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg.CurrentContext = "platform"
			cfg.Contexts["platform"] = Context{Endpoint: DefaultEndpoint}
			return cfg, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(b, cfg); err != nil {
		return nil, fmt.Errorf("config %s does not parse: %w", path, err)
	}
	if cfg.Schema != Schema {
		return nil, fmt.Errorf("config schema must be %q, got %q", Schema, cfg.Schema)
	}
	if len(cfg.Contexts) == 0 {
		return nil, fmt.Errorf("config has no contexts")
	}
	if cfg.CurrentContext == "" {
		names := make([]string, 0, len(cfg.Contexts))
		for name := range cfg.Contexts {
			names = append(names, name)
		}
		sort.Strings(names)
		cfg.CurrentContext = names[0]
	}
	if _, ok := cfg.Contexts[cfg.CurrentContext]; !ok {
		return nil, fmt.Errorf("current_context %q does not exist", cfg.CurrentContext)
	}
	return cfg, nil
}

// Save writes the config (0600 — it carries endpoint topology even though
// it never carries token material).
func (c *Config) Save(path string) error {
	c.Schema = Schema
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// Current returns the active context.
func (c *Config) Current() (string, Context, error) {
	ctx, ok := c.Contexts[c.CurrentContext]
	if !ok {
		return "", Context{}, fmt.Errorf("current_context %q missing", c.CurrentContext)
	}
	return c.CurrentContext, ctx, nil
}

// UseContext switches the active context.
func (c *Config) UseContext(name string) error {
	if _, ok := c.Contexts[name]; !ok {
		names := make([]string, 0, len(c.Contexts))
		for n := range c.Contexts {
			names = append(names, n)
		}
		sort.Strings(names)
		return fmt.Errorf("context %q does not exist; known: %v", name, names)
	}
	c.CurrentContext = name
	return nil
}

// SetContext creates or updates one context.
func (c *Config) SetContext(name string, ctx Context) {
	if c.Contexts == nil {
		c.Contexts = map[string]Context{}
	}
	c.Contexts[name] = ctx
}
