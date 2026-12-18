package git

import (
	"context"
	"fmt"
	"strings"
)

// Rebase replays the current branch onto onto.
func (c *Client) Rebase(ctx context.Context, dir, onto string) error {
	_, _, err := c.run(ctx, dir, "", "rebase", onto)
	return err
}

// ContinueState continues an in-progress merge, rebase, cherry-pick, or revert.
func (c *Client) ContinueState(ctx context.Context, dir string, state RepoState) error {
	env := []string{"GIT_EDITOR=true", "VISUAL=true", "EDITOR=true"}
	switch state {
	case StateMerging:
		_, _, err := c.runEnv(ctx, dir, "", env, "merge", "--continue")
		return err
	case StateRebasing:
		_, _, err := c.runEnv(ctx, dir, "", env, "rebase", "--continue")
		return err
	case StateCherryPicking:
		_, _, err := c.runEnv(ctx, dir, "", env, "cherry-pick", "--continue")
		return err
	case StateReverting:
		_, _, err := c.runEnv(ctx, dir, "", env, "revert", "--continue")
		return err
	default:
		return nil
	}
}

// AbortState aborts an in-progress merge, rebase, cherry-pick, or revert.
func (c *Client) AbortState(ctx context.Context, dir string, state RepoState) error {
	switch state {
	case StateMerging:
		_, _, err := c.run(ctx, dir, "", "merge", "--abort")
		return err
	case StateRebasing:
		_, _, err := c.run(ctx, dir, "", "rebase", "--abort")
		return err
	case StateCherryPicking:
		_, _, err := c.run(ctx, dir, "", "cherry-pick", "--abort")
		return err
	case StateReverting:
		_, _, err := c.run(ctx, dir, "", "revert", "--abort")
		return err
	default:
		return nil
	}
}

// ResolveConflict chooses "ours" (current) or "theirs" (incoming) for an unmerged
// path and stages it as resolved.
func (c *Client) ResolveConflict(ctx context.Context, dir, path, side string) error {
	flag := "--ours"
	if side == "theirs" {
		flag = "--theirs"
	}
	if _, _, err := c.run(ctx, dir, "", "checkout", flag, "--", path); err != nil {
		return err
	}
	_, _, err := c.run(ctx, dir, "", "add", "--", path)
	return err
}

// CountConflictMarkers counts the number of standard <<<<<<< conflict blocks in text.
func CountConflictMarkers(text string) int {
	n := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "<<<<<<<") {
			n++
		}
	}
	return n
}

func (c *Client) requireCleanTree(ctx context.Context, dir string) error {
	out, _, err := c.run(ctx, dir, "", "status", "--porcelain")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(out)) != "" {
		return fmt.Errorf("working tree has uncommitted changes; commit or stash them first")
	}
	return nil
}

// SquashCommits squashes a contiguous slice of non-merge commits (given oldest-first)
// into a single commit with summary/description, replaying any newer commits above
// them cleanly. On any failure, HEAD is restored to its original commit.
func (c *Client) SquashCommits(ctx context.Context, dir string, oldestToNewest []string, aboveOldestToNewest []string, summary, description string) error {
	if len(oldestToNewest) < 2 {
		return fmt.Errorf("select at least two contiguous commits to squash")
	}
	summary = strings.TrimSpace(summary)
	if summary == "" {
		return fmt.Errorf("commit summary is required")
	}
	if err := c.requireCleanTree(ctx, dir); err != nil {
		return err
	}

	origOut, _, err := c.run(ctx, dir, "", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	origHEAD := strings.TrimSpace(string(origOut))

	oldest := oldestToNewest[0]
	newest := oldestToNewest[len(oldestToNewest)-1]

	parent := ""
	if pOut, _, err := c.run(ctx, dir, "", "rev-parse", "--verify", "--quiet", oldest+"^"); err == nil {
		parent = strings.TrimSpace(string(pOut))
	}

	treeOut, _, err := c.run(ctx, dir, "", "rev-parse", newest+"^{tree}")
	if err != nil {
		return err
	}
	tree := strings.TrimSpace(string(treeOut))

	msg := summary
	if d := strings.TrimSpace(description); d != "" {
		msg += "\n\n" + d
	}

	args := []string{"commit-tree", tree}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	args = append(args, "-F", "-")
	oidOut, _, err := c.run(ctx, dir, msg+"\n", args...)
	if err != nil {
		return err
	}
	newOID := strings.TrimSpace(string(oidOut))

	if _, _, err := c.run(ctx, dir, "", "reset", "--hard", newOID); err != nil {
		_, _, _ = c.run(ctx, dir, "", "reset", "--hard", origHEAD)
		return err
	}

	if len(aboveOldestToNewest) > 0 {
		cpArgs := append([]string{"cherry-pick"}, aboveOldestToNewest...)
		if _, _, err := c.run(ctx, dir, "", cpArgs...); err != nil {
			_, _, _ = c.run(ctx, dir, "", "cherry-pick", "--abort")
			_, _, _ = c.run(ctx, dir, "", "reset", "--hard", origHEAD)
			return fmt.Errorf("squash aborted because replaying newer commits conflicted: %w", err)
		}
	}
	return nil
}

// ReorderCommits rewrites the suffix of commits above baseHash into newOrderOldestFirst.
// If baseHash is empty, the suffix starts at the root commit. Any conflict aborts and
// restores HEAD cleanly.
func (c *Client) ReorderCommits(ctx context.Context, dir, baseHash string, newOrderOldestFirst []string) error {
	if len(newOrderOldestFirst) < 2 {
		return nil
	}
	if err := c.requireCleanTree(ctx, dir); err != nil {
		return err
	}

	origOut, _, err := c.run(ctx, dir, "", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	origHEAD := strings.TrimSpace(string(origOut))

	rollback := func(cause error) error {
		_, _, _ = c.run(ctx, dir, "", "cherry-pick", "--abort")
		_, _, _ = c.run(ctx, dir, "", "update-ref", "HEAD", origHEAD)
		_, _, _ = c.run(ctx, dir, "", "reset", "--hard", origHEAD)
		return fmt.Errorf("reordering commits conflicted and was canceled: %w", cause)
	}

	if baseHash != "" {
		if _, _, err := c.run(ctx, dir, "", "reset", "--hard", baseHash); err != nil {
			return rollback(err)
		}
	} else {
		// Unborn reset while preserving current branch name.
		if _, _, err := c.run(ctx, dir, "", "update-ref", "-d", "HEAD"); err != nil {
			return rollback(err)
		}
		_, _, _ = c.run(ctx, dir, "", "read-tree", "--empty")
		_, _, _ = c.run(ctx, dir, "", "clean", "-fd")
	}

	for _, h := range newOrderOldestFirst {
		if _, _, err := c.run(ctx, dir, "", "cherry-pick", h); err != nil {
			return rollback(err)
		}
	}
	return nil
}
