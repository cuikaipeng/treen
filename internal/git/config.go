package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// RepoSettings holds editable per-repository configuration.
type RepoSettings struct {
	RemoteName      string
	RemoteURL       string
	UserName        string
	UserEmail       string
	GlobalUserName  string
	GlobalUserEmail string
	GitIgnore       string
}

// LoadRepoSettings reads the primary remote URL, local/global identity, and .gitignore.
func (c *Client) LoadRepoSettings(ctx context.Context, dir string) (*RepoSettings, error) {
	rs := &RepoSettings{RemoteName: "origin"}
	if remotes, err := c.Remotes(ctx, dir); err == nil {
		if u, ok := remotes["origin"]; ok {
			rs.RemoteName = "origin"
			rs.RemoteURL = u
		} else {
			for name, u := range remotes {
				rs.RemoteName = name
				rs.RemoteURL = u
				break
			}
		}
	}
	rs.UserName = c.configGet(ctx, dir, "--local", "user.name")
	rs.UserEmail = c.configGet(ctx, dir, "--local", "user.email")
	rs.GlobalUserName = c.configGet(ctx, dir, "--global", "user.name")
	rs.GlobalUserEmail = c.configGet(ctx, dir, "--global", "user.email")
	if raw, err := os.ReadFile(filepath.Join(dir, ".gitignore")); err == nil {
		rs.GitIgnore = string(raw)
	}
	return rs, nil
}

// SaveRepoSettings writes changes to the primary remote, local identity, and .gitignore.
func (c *Client) SaveRepoSettings(ctx context.Context, dir string, rs RepoSettings) error {
	remoteName := strings.TrimSpace(rs.RemoteName)
	if remoteName == "" {
		remoteName = "origin"
	}
	newURL := strings.TrimSpace(rs.RemoteURL)
	existingURL := ""
	if out, _, err := c.run(ctx, dir, "", "remote", "get-url", remoteName); err == nil {
		existingURL = strings.TrimSpace(string(out))
	}
	switch {
	case newURL == "" && existingURL != "":
		if _, _, err := c.run(ctx, dir, "", "remote", "remove", remoteName); err != nil {
			return err
		}
	case newURL != "" && existingURL == "":
		if _, _, err := c.run(ctx, dir, "", "remote", "add", remoteName, newURL); err != nil {
			return err
		}
	case newURL != "" && newURL != existingURL:
		if _, _, err := c.run(ctx, dir, "", "remote", "set-url", remoteName, newURL); err != nil {
			return err
		}
	}

	if err := c.setOrUnsetLocalConfig(ctx, dir, "user.name", strings.TrimSpace(rs.UserName)); err != nil {
		return err
	}
	if err := c.setOrUnsetLocalConfig(ctx, dir, "user.email", strings.TrimSpace(rs.UserEmail)); err != nil {
		return err
	}

	ignorePath := filepath.Join(dir, ".gitignore")
	if rs.GitIgnore == "" {
		if _, err := os.Stat(ignorePath); err == nil {
			if err := os.WriteFile(ignorePath, nil, 0o644); err != nil {
				return err
			}
		}
		return nil
	}
	content := rs.GitIgnore
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return os.WriteFile(ignorePath, []byte(content), 0o644)
}

func (c *Client) configGet(ctx context.Context, dir, scope, key string) string {
	out, _, err := c.run(ctx, dir, "", "config", scope, "--get", key)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func (c *Client) setOrUnsetLocalConfig(ctx context.Context, dir, key, val string) error {
	if val == "" {
		_, _, _ = c.run(ctx, dir, "", "config", "--local", "--unset", key)
		return nil
	}
	_, _, err := c.run(ctx, dir, "", "config", "--local", key, val)
	return err
}
