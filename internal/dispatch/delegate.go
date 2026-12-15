// Copyright 2026 Zen Mesh. All rights reserved.

package dispatch

import (
	"io"
	"os"
)

// Delegate execs the product plugin with args and returns its STDOUT for
// the caller to consume (the completion delegation: `zen __complete
// <product> ...` proxies the product's own `__complete` when it supports
// one). stderr passes through to the process stderr.
func Delegate(p Product, args []string) (io.ReadCloser, error) {
	cmd := execCommand(p.Path, args)
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go func() { _ = cmd.Wait() }()
	return out, nil
}
