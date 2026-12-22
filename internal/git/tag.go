package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Tag represents a lightweight or annotated git tag.
type Tag struct {
	Name      string
	Hash      string
	ShortHash string
	Date      time.Time
	Message   string
}

// Tags returns all tags in the repository sorted newest-first.
func (c *Client) Tags(ctx context.Context, dir string) ([]Tag, error) {
	const format = "%(refname:short)%09%(objectname)%09%(objectname:short)%09%(creatordate:unix)%09%(contents:subject)"
	out, _, err := c.run(ctx, dir, "", "for-each-ref", "--sort=-creatordate", "--format="+format, "refs/tags")
	if err != nil {
		return nil, err
	}
	var res []Tag
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 5)
		if len(parts) < 5 {
			continue
		}
		ts, _ := strconv.ParseInt(parts[3], 10, 64)
		res = append(res, Tag{
			Name:      parts[0],
			Hash:      parts[1],
			ShortHash: parts[2],
			Date:      time.Unix(ts, 0),
			Message:   parts[4],
		})
	}
	return res, nil
}

// CreateTag creates a lightweight tag (or annotated tag when message is non-empty).
func (c *Client) CreateTag(ctx context.Context, dir, name, target, message string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("tag name is required")
	}
	var args []string
	if msg := strings.TrimSpace(message); msg != "" {
		args = []string{"tag", "-a", name, "-m", msg}
	} else {
		args = []string{"tag", name}
	}
	if strings.TrimSpace(target) != "" {
		args = append(args, strings.TrimSpace(target))
	}
	_, _, err := c.run(ctx, dir, "", args...)
	return err
}

// DeleteTag removes a local tag.
func (c *Client) DeleteTag(ctx context.Context, dir, name string) error {
	_, _, err := c.run(ctx, dir, "", "tag", "-d", name)
	return err
}

// PushTag pushes a single tag to remote (defaulting to origin).
func (c *Client) PushTag(ctx context.Context, dir, remote, name string) error {
	if remote == "" {
		remote = "origin"
	}
	_, _, err := c.runNetwork(ctx, dir, true, "push", remote, "refs/tags/"+name)
	return err
}
