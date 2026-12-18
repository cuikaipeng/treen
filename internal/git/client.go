// Package git wraps the local git executable in pure Go without cgo.
// Using the user's git binary preserves SSH agents, credential helpers,
// GPG signing, hooks, and existing .gitconfig settings across platforms.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Client invokes git commands with non-interactive defaults.
type Client struct {
	GitBin string
}

// New returns a Client backed by the git binary on PATH.
func New() *Client {
	return &Client{GitBin: "git"}
}

// Error describes a failed git invocation with trimmed stderr output.
type Error struct {
	Args     []string
	Stderr   string
	ExitCode int
	Err      error
}

func (e *Error) Error() string {
	if s := strings.TrimSpace(e.Stderr); s != "" {
		return s
	}
	if e.Err != nil {
		return fmt.Sprintf("git %s: %v", strings.Join(e.Args, " "), e.Err)
	}
	return fmt.Sprintf("git %s exited with code %d", strings.Join(e.Args, " "), e.ExitCode)
}

func (e *Error) Unwrap() error { return e.Err }

func (c *Client) bin() string {
	if c != nil && c.GitBin != "" {
		return c.GitBin
	}
	return "git"
}

func (c *Client) run(ctx context.Context, dir string, stdin string, args ...string) ([]byte, []byte, error) {
	return c.runEnv(ctx, dir, stdin, nil, args...)
}

func (c *Client) runEnv(ctx context.Context, dir string, stdin string, extraEnv []string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, c.bin(), args...)
	hideWindow(cmd)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"LC_ALL=C",
		"LANG=C",
	)
	if len(extraEnv) > 0 {
		cmd.Env = append(cmd.Env, extraEnv...)
	}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		code := -1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		}
		return stdout.Bytes(), stderr.Bytes(), &Error{
			Args:     args,
			Stderr:   stderr.String(),
			ExitCode: code,
			Err:      err,
		}
	}
	return stdout.Bytes(), stderr.Bytes(), nil
}

// Version returns the installed git version string.
func (c *Client) Version(ctx context.Context) (string, error) {
	out, _, err := c.run(ctx, "", "", "--version")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// chunkPaths splits paths so commands stay well below OS argument length limits.
func chunkPaths(paths []string, size int) [][]string {
	if len(paths) == 0 {
		return nil
	}
	if size <= 0 {
		size = 100
	}
	var out [][]string
	for i := 0; i < len(paths); i += size {
		end := min(i+size, len(paths))
		out = append(out, paths[i:end])
	}
	return out
}
