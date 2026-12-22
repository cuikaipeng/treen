package git

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TopLevel returns the canonical working tree root for dir.
func (c *Client) TopLevel(ctx context.Context, dir string) (string, error) {
	out, _, err := c.run(ctx, dir, "", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return filepath.Clean(strings.TrimSpace(string(out))), nil
}

// IsRepo reports whether dir lies inside a git working tree.
func (c *Client) IsRepo(ctx context.Context, dir string) bool {
	out, _, err := c.run(ctx, dir, "", "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// Clone clones rawURL into destDir.
func (c *Client) Clone(ctx context.Context, rawURL, destDir string) error {
	rawURL = strings.TrimSpace(rawURL)
	destDir = strings.TrimSpace(destDir)
	if rawURL == "" || destDir == "" {
		return fmt.Errorf("repository URL and destination path are required")
	}
	if err := os.MkdirAll(filepath.Dir(destDir), 0o755); err != nil {
		return err
	}
	_, _, err := c.runNetwork(ctx, "", true, "clone", rawURL, destDir)
	return err
}

// Init creates a new git repository at dir, optionally initializing a README and initial commit.
func (c *Client) Init(ctx context.Context, dir, defaultBranch string, readme bool, gitignore string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if defaultBranch == "" {
		defaultBranch = "main"
	}
	if _, _, err := c.run(ctx, dir, "", "init", "-b", defaultBranch); err != nil {
		// Fallback for older git versions lacking -b.
		if _, _, err2 := c.run(ctx, dir, "", "init"); err2 != nil {
			return err
		}
		_, _, _ = c.run(ctx, dir, "", "symbolic-ref", "HEAD", "refs/heads/"+defaultBranch)
	}
	wrote := false
	if readme {
		name := filepath.Base(dir)
		p := filepath.Join(dir, "README.md")
		if _, err := os.Stat(p); os.IsNotExist(err) {
			if err := os.WriteFile(p, []byte("# "+name+"\n"), 0o644); err != nil {
				return err
			}
			wrote = true
		}
	}
	if tmpl := strings.TrimSpace(gitignore); tmpl != "" {
		p := filepath.Join(dir, ".gitignore")
		if err := os.WriteFile(p, []byte(tmpl+"\n"), 0o644); err != nil {
			return err
		}
		wrote = true
	}
	if wrote {
		_, _, _ = c.run(ctx, dir, "", "add", "-A")
		_, _, _ = c.run(ctx, dir, "", "commit", "-m", "Initial commit")
	}
	return nil
}

// Remotes returns a map of remote name to fetch URL.
func (c *Client) Remotes(ctx context.Context, dir string) (map[string]string, error) {
	out, _, err := c.run(ctx, dir, "", "remote", "-v")
	if err != nil {
		return nil, err
	}
	res := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		name, rawURL, kind := fields[0], fields[1], fields[2]
		if kind == "(fetch)" || res[name] == "" {
			res[name] = rawURL
		}
	}
	return res, nil
}

// AddToGitIgnore appends pattern to the repository's root .gitignore if not already present.
func AddToGitIgnore(dir, pattern string) error {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return nil
	}
	p := filepath.Join(dir, ".gitignore")
	existing, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, line := range strings.Split(string(existing), "\n") {
		if strings.TrimSpace(line) == pattern {
			return nil
		}
	}
	var b strings.Builder
	b.Write(existing)
	if len(existing) > 0 && existing[len(existing)-1] != '\n' {
		b.WriteByte('\n')
	}
	b.WriteString(pattern)
	b.WriteByte('\n')
	return os.WriteFile(p, []byte(b.String()), 0o644)
}

// ParseGitHubRemote extracts owner and repository name from a github.com remote URL.
func ParseGitHubRemote(rawURL string) (owner, repo string, ok bool) {
	u := strings.TrimSpace(rawURL)
	var rest string
	switch {
	case strings.HasPrefix(u, "https://github.com/"):
		rest = strings.TrimPrefix(u, "https://github.com/")
	case strings.HasPrefix(u, "http://github.com/"):
		rest = strings.TrimPrefix(u, "http://github.com/")
	case strings.HasPrefix(u, "git@github.com:"):
		rest = strings.TrimPrefix(u, "git@github.com:")
	case strings.HasPrefix(u, "ssh://git@github.com/"):
		rest = strings.TrimPrefix(u, "ssh://git@github.com/")
	default:
		return "", "", false
	}
	rest = strings.TrimSuffix(rest, "/")
	rest = strings.TrimSuffix(rest, ".git")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// RepoNameFromURL derives a sensible default folder name from a clone URL.
func RepoNameFromURL(rawURL string) string {
	u := strings.TrimSpace(rawURL)
	u = strings.TrimSuffix(u, "/")
	u = strings.TrimSuffix(u, ".git")
	if idx := strings.LastIndexAny(u, "/:"); idx >= 0 && idx+1 < len(u) {
		return u[idx+1:]
	}
	return ""
}
