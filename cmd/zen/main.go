// Copyright 2026 Zen Mesh. All rights reserved.

// Command zen is the unified CLI dispatcher: one entry point, every
// product. THE KUBECTL PLUGIN MODEL — `zen <product> <args...>` resolves
// the product's `zen-<product>` executable on PATH and execs it; the
// dispatcher owns the standards (the discovery convention, the
// connection-context layer, the completion delegation), never the product
// logic.
//
// SURFACES:
//
//	zen <product> [args...]     dispatch to the product plugin
//	zen products [--verbose]    list the discovered plugins
//	zen config show|use-context|set-context   the connection layer
//	zen completion bash|zsh|fish  emit the shell completion script
//	zen __complete <args...>    the dynamic completion entry (machine-only)
//	zen version                 the dispatcher version
//
// EXIT CODES (the fleet law): 0 ok, 1 transport/failure, 2 usage,
// 3 non-2xx from a remote product.
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/zenmesh/zen-cli/internal/completion"
	"github.com/zenmesh/zen-cli/internal/config"
	"github.com/zenmesh/zen-cli/internal/dispatch"
)

// version is overridden at build time.
var version = "dev"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	switch args[0] {
	case "help", "--help", "-h":
		usage()
		return
	case "version", "--version", "-v":
		fmt.Println("zen", version)
		return
	case "products":
		products(len(args) > 1 && args[1] == "--verbose")
		return
	case "config":
		configCmd(args[1:])
		return
	case "completion":
		completionCmd(args[1:])
		return
	case "__complete":
		complete(args[1:])
		return
	default:
		// the product dispatch (the plugin model)
		slug := args[0]
		p, ok := dispatch.Find(slug)
		if !ok {
			fmt.Fprintf(os.Stderr, "zen: no plugin %q — install the product's zen-%s binary on PATH\n", slug, slug)
			fmt.Fprintf(os.Stderr, "discovered products:")
			for _, dp := range dispatch.Discover() {
				fmt.Fprintf(os.Stderr, " %s", dp.Name)
			}
			fmt.Fprintln(os.Stderr)
			os.Exit(2)
		}
		code, err := dispatch.Run(p, args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(code)
	}
}

func products(verbose bool) {
	found := dispatch.Discover()
	fmt.Println("discovered products:")
	for _, p := range found {
		if verbose {
			fmt.Printf("  %-16s %s\n", p.Name, p.Path)
		} else {
			fmt.Printf("  %s\n", p.Name)
		}
	}
	if len(found) == 0 {
		fmt.Println("  (none — install a product's zen-<name> binary on PATH)")
	}
	fmt.Printf("\nrun 'zen <product> --help' for the product's commands.\n")
	fmt.Printf("connection: run 'zen config show' (the context layer: platform, local, ...).\n")
}

func usage() {
	fmt.Print(`zen — the unified CLI: one dispatcher, every product.

usage:
  zen <product> [args...]      run a product plugin (zen-<product> on PATH)
  zen products [--verbose]     list the discovered products
  zen config show              show the connection config
  zen config use-context NAME  switch the active connection context
  zen config set-context NAME ENDPOINT [--token-env VAR | --token-file PATH]
  zen completion bash|zsh|fish emit the completion script (source it in your rc)
  zen version                  the dispatcher version

the grammar: zen <product> <resource> <verb> [flags] — kubectl-aligned verbs
(get | list | describe | create | apply | delete | status | logs).

connection: contexts name an endpoint + a token SOURCE REFERENCE — token
material never lives in the config. The platform context targets
https://api.zen-mesh.io; self-hosted and client-deployed products are just
other contexts.
`)
}

func configCmd(args []string) {
	cfgPath := config.DefaultPath()
	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "zen:", err)
		os.Exit(1)
	}
	if len(args) == 0 || args[0] == "show" {
		fmt.Printf("config: %s\n", cfgPath)
		fmt.Printf("current-context: %s\n", cfg.CurrentContext)
		names := make([]string, 0, len(cfg.Contexts))
		for n := range cfg.Contexts {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			c := cfg.Contexts[n]
			marker := " "
			if n == cfg.CurrentContext {
				marker = "*"
			}
			token := "(none)"
			if c.Token != nil {
				switch {
				case c.Token.EnvVar != "":
					token = "env:" + c.Token.EnvVar
				case c.Token.File != "":
					token = "file:" + c.Token.File
				}
			}
			fmt.Printf("%s %-16s %-32s token: %s\n", marker, n, c.Endpoint, token)
		}
		return
	}
	switch args[0] {
	case "use-context":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: zen config use-context NAME")
			os.Exit(2)
		}
		if err := cfg.UseContext(args[1]); err != nil {
			fmt.Fprintln(os.Stderr, "zen:", err)
			os.Exit(2)
		}
		if err := cfg.Save(cfgPath); err != nil {
			fmt.Fprintln(os.Stderr, "zen:", err)
			os.Exit(1)
		}
		fmt.Printf("context switched to %q\n", args[1])
	case "set-context":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: zen config set-context NAME ENDPOINT [--token-env VAR | --token-file PATH]")
			os.Exit(2)
		}
		ctx := config.Context{Endpoint: args[2]}
		rest := args[3:]
		for i := 0; i < len(rest); i++ {
			switch rest[i] {
			case "--token-env":
				if i+1 >= len(rest) {
					fmt.Fprintln(os.Stderr, "--token-env needs a value")
					os.Exit(2)
				}
				i++
				ctx.Token = &config.TokenSource{EnvVar: rest[i]}
			case "--token-file":
				if i+1 >= len(rest) {
					fmt.Fprintln(os.Stderr, "--token-file needs a value")
					os.Exit(2)
				}
				i++
				ctx.Token = &config.TokenSource{File: rest[i]}
			default:
				fmt.Fprintf(os.Stderr, "unknown flag %q\n", rest[i])
				os.Exit(2)
			}
		}
		cfg.SetContext(args[1], ctx)
		if err := cfg.Save(cfgPath); err != nil {
			fmt.Fprintln(os.Stderr, "zen:", err)
			os.Exit(1)
		}
		fmt.Printf("context %q set\n", args[1])
	default:
		fmt.Fprintf(os.Stderr, "unknown config command %q (show | use-context | set-context)\n", args[0])
		os.Exit(2)
	}
}

func completionCmd(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: zen completion bash|zsh|fish")
		os.Exit(2)
	}
	switch args[0] {
	case "bash":
		fmt.Print(completion.Bash)
	case "zsh":
		fmt.Print(completion.Zsh)
	case "fish":
		fmt.Print(completion.Fish)
	default:
		fmt.Fprintf(os.Stderr, "unknown shell %q\n", args[0])
		os.Exit(2)
	}
}

// complete is the machine-only completion entry: position 1 completes the
// discovered products; deeper positions DELEGATE to the product's own
// `zen-<product> __complete` when it supports one (the kubectl plugin
// completion pattern).
func complete(args []string) {
	toComplete := ""
	if len(args) > 0 {
		toComplete = args[len(args)-1]
	}
	if len(args) <= 1 {
		for _, p := range dispatch.Discover() {
			if strings.HasPrefix(p.Name, toComplete) {
				fmt.Printf("%s\tproduct\n", p.Name)
			}
		}
		return
	}
	slug := args[0]
	p, ok := dispatch.Find(slug)
	if !ok {
		return
	}
	sub, err := dispatch.Delegate(p, append([]string{"__complete"}, args[1:]...))
	if err != nil {
		return
	}
	sc := bufio.NewScanner(sub)
	for sc.Scan() {
		fmt.Println(sc.Text())
	}
}
