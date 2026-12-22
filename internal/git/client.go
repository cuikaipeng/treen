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
	"strconv"
	"strings"
)

// Client invokes git commands with non-interactive defaults.
type Client struct {
	GitBin string
	// GitHubToken optionally returns the user's active GitHub OAuth/PAT token.
	// When non-empty, network git commands supply it via a https://github.com-scoped
	// credential helper so GitHub HTTPS operations work seamlessly without triggering
	// external browser OAuth popups (such as Windows GCM 127.0.0.1 callbacks).
	GitHubToken func() string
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

const githubCredentialHelper = `!f() { if [ "$1" = get ] && [ -n "$TREEN_GH_TOKEN" ]; then printf 'username=x-access-token\npassword=%s\n' "$TREEN_GH_TOKEN"; fi; }; f`

// runNetwork runs a git command that communicates with a remote.
// When Client.GitHubToken returns a token, it injects a https://github.com-scoped
// credential helper so GitHub HTTPS operations reuse Treen's signed-in token
// without popping up Windows GCM browser OAuth loops. On interactive calls, if
// Treen's token is rejected (for example a different GitHub account or SAML org),
// it falls back once to the user's configured Git credential helper.
func (c *Client) runNetwork(ctx context.Context, dir string, interactive bool, args ...string) ([]byte, []byte, error) {
	base := os.Environ()
	extra := networkExtraEnv(base, interactive)
	tok := ""
	if c != nil && c.GitHubToken != nil {
		tok = strings.TrimSpace(c.GitHubToken())
	}
	if tok != "" {
		withToken := appendGitHubCredentialEnv(base, extra, tok)
		out, stderr, err := c.runEnv(ctx, dir, "", withToken, args...)
		if err == nil || !interactive || !isGitAuthError(err) || ctx.Err() != nil {
			return out, stderr, err
		}
	}
	return c.runEnv(ctx, dir, "", extra, args...)
}

func networkExtraEnv(base []string, interactive bool) []string {
	var extra []string
	if !interactive {
		extra = append(extra, "GCM_INTERACTIVE=never")
	}
	if hasProxyEnv(base) {
		noProxy := ensureLoopbackNoProxy(lookupEnvFold(base, "NO_PROXY"))
		extra = append(extra, "NO_PROXY="+noProxy, "no_proxy="+noProxy)
	}
	return extra
}

func appendGitHubCredentialEnv(base, extra []string, token string) []string {
	out := make([]string, 0, len(extra)+6)
	out = append(out, extra...)
	n := 0
	if raw := strings.TrimSpace(lookupEnvFold(base, "GIT_CONFIG_COUNT")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			n = parsed
		}
	}
	out = append(out,
		"GIT_CONFIG_COUNT="+strconv.Itoa(n+2),
		fmt.Sprintf("GIT_CONFIG_KEY_%d=credential.https://github.com.helper", n),
		fmt.Sprintf("GIT_CONFIG_VALUE_%d=", n),
		fmt.Sprintf("GIT_CONFIG_KEY_%d=credential.https://github.com.helper", n+1),
		fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", n+1, githubCredentialHelper),
		"TREEN_GH_TOKEN="+token,
	)
	return out
}

func hasProxyEnv(env []string) bool {
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || strings.TrimSpace(v) == "" {
			continue
		}
		if strings.EqualFold(k, "HTTP_PROXY") || strings.EqualFold(k, "HTTPS_PROXY") || strings.EqualFold(k, "ALL_PROXY") {
			return true
		}
	}
	return false
}

func lookupEnvFold(env []string, key string) string {
	val := ""
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if ok && strings.EqualFold(k, key) {
			val = v
		}
	}
	return val
}

func ensureLoopbackNoProxy(existing string) string {
	parts := strings.Split(existing, ",")
	out := make([]string, 0, len(parts)+2)
	hasLocalhost := false
	hasLoopback := false
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, p)
		switch strings.ToLower(p) {
		case "localhost":
			hasLocalhost = true
		case "127.0.0.1":
			hasLoopback = true
		}
	}
	if !hasLocalhost {
		out = append(out, "localhost")
	}
	if !hasLoopback {
		out = append(out, "127.0.0.1")
	}
	return strings.Join(out, ",")
}

func isGitAuthError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, needle := range []string{
		"authentication failed",
		"invalid username or token",
		"invalid username or password",
		"could not read username",
		"could not read password",
		"terminal prompts disabled",
		"returned error: 401",
		"returned error: 403",
		"permission to ",
		"repository not found",
		"access denied",
		"support for password authentication was removed",
	} {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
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
