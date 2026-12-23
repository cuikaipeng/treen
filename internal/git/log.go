package git

import (
	"bytes"
	"context"
	"os"
	"strconv"
	"strings"
	"time"
)

// Commit describes a single git commit entry.
type Commit struct {
	Hash      string
	ShortHash string
	Parents   []string
	Author    string
	Email     string
	Date      time.Time
	Subject   string
	Body      string
	Refs      []string
	Tags      []string
	Unpushed  bool
}

const logFormat = "%H%x1f%h%x1f%P%x1f%an%x1f%ae%x1f%at%x1f%D%x1f%s%x1f%b%x1e"

// Log returns up to limit commits from HEAD, optionally filtered by query.
func (c *Client) Log(ctx context.Context, dir string, limit int, query string) ([]Commit, error) {
	if _, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if limit <= 0 {
		limit = 200
	}
	args := []string{
		"log",
		"-n", strconv.Itoa(limit),
		"--no-show-signature",
		"--decorate=short",
		"--encoding=UTF-8",
		"--format=" + logFormat,
	}
	if q := strings.TrimSpace(query); q != "" {
		args = append(args, "--regexp-ignore-case", "--fixed-strings", "--grep="+q)
	}
	out, _, err := c.run(ctx, dir, "", args...)
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "does not have any commits yet") || strings.Contains(msg, "bad default revision") {
			return nil, nil
		}
		return nil, err
	}

	uCtx, uCancel := context.WithTimeout(ctx, 3*time.Second)
	defer uCancel()
	unpushed := c.UnpushedHashes(uCtx, dir)
	return parseLog(out, unpushed), nil
}

// LastCommit returns the HEAD commit, or nil if the repository has no commits yet.
func (c *Client) LastCommit(ctx context.Context, dir string) (*Commit, error) {
	commits, err := c.Log(ctx, dir, 1, "")
	if err != nil || len(commits) == 0 {
		return nil, err
	}
	return &commits[0], nil
}

// UnpushedHashes returns commits reachable from HEAD that are not yet on @{u}
// (or not on any remote ref when the branch has no upstream yet).
func (c *Client) UnpushedHashes(ctx context.Context, dir string) map[string]bool {
	out, _, err := c.run(ctx, dir, "", "rev-list", "@{u}..HEAD")
	if err != nil {
		// Unpublished branch on a repo with remotes: compare against all remote refs.
		if rem, rErr := c.Remotes(ctx, dir); rErr != nil || len(rem) == 0 {
			return nil
		}
		out, _, err = c.run(ctx, dir, "", "rev-list", "HEAD", "--not", "--remotes")
		if err != nil {
			return nil
		}
	}
	res := make(map[string]bool)
	for _, line := range strings.Fields(string(out)) {
		res[line] = true
	}
	return res
}

// Compare returns commits behind baseRef (on baseRef but not HEAD) and ahead of
// baseRef (on HEAD but not baseRef).
func (c *Client) Compare(ctx context.Context, dir, baseRef string, limit int) (behind, ahead []Commit, err error) {
	if limit <= 0 {
		limit = 200
	}
	fetchRange := func(rng string) ([]Commit, error) {
		out, _, err := c.run(ctx, dir, "", "log", "-n", strconv.Itoa(limit), "--no-show-signature", "--decorate=short", "--encoding=UTF-8", "--format="+logFormat, rng)
		if err != nil {
			return nil, err
		}
		return parseLog(out, nil), nil
	}
	behind, err = fetchRange("HEAD.." + baseRef)
	if err != nil {
		return nil, nil, err
	}
	ahead, err = fetchRange(baseRef + "..HEAD")
	if err != nil {
		return nil, nil, err
	}
	return behind, ahead, nil
}

// CommitFiles returns the files modified in a given commit.
func (c *Client) CommitFiles(ctx context.Context, dir, hash string) ([]ChangedFile, error) {
	out, _, err := c.run(ctx, dir, "", "diff-tree", "--no-commit-id", "-r", "-M", "--name-status", "--root", "-z", hash)
	if err != nil {
		return nil, err
	}
	return parseNameStatusZ(out), nil
}

func parseLog(data []byte, unpushed map[string]bool) []Commit {
	entries := bytes.Split(data, []byte{0x1e})
	commits := make([]Commit, 0, len(entries))
	for _, raw := range entries {
		raw = bytes.TrimLeft(raw, "\r\n")
		if len(raw) == 0 {
			continue
		}
		fields := bytes.Split(raw, []byte{0x1f})
		if len(fields) < 9 {
			continue
		}
		ts, _ := strconv.ParseInt(string(fields[5]), 10, 64)
		var parents []string
		if p := strings.TrimSpace(string(fields[2])); p != "" {
			parents = strings.Fields(p)
		}
		var refs []string
		var tags []string
		if r := strings.TrimSpace(string(fields[6])); r != "" {
			for _, part := range strings.Split(r, ",") {
				part = strings.TrimSpace(part)
				if part == "" || part == "HEAD" || part == "origin/HEAD" {
					continue
				}
				if strings.HasPrefix(part, "HEAD -> ") {
					part = strings.TrimPrefix(part, "HEAD -> ")
				}
				if strings.HasPrefix(part, "tag: ") {
					tags = append(tags, strings.TrimPrefix(part, "tag: "))
					continue
				}
				refs = append(refs, part)
			}
		}
		hash := string(fields[0])
		commits = append(commits, Commit{
			Hash:      hash,
			ShortHash: string(fields[1]),
			Parents:   parents,
			Author:    string(fields[3]),
			Email:     string(fields[4]),
			Date:      time.Unix(ts, 0),
			Refs:      refs,
			Tags:      tags,
			Subject:   string(fields[7]),
			Body:      strings.TrimRight(string(fields[8]), "\r\n"),
			Unpushed:  unpushed[hash],
		})
	}
	return commits
}
