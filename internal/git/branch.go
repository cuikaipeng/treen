package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Branch represents a local or remote-tracking branch.
type Branch struct {
	Name       string // full short refname, e.g. "main" or "origin/feat"
	ShortName  string // stripped of remote prefix for remote branches
	Remote     string
	Upstream   string
	IsRemote   bool
	IsCurrent  bool
	IsDefault  bool
	LastCommit time.Time
	Subject    string
}

// StashEntry describes an entry in the git stash list.
type StashEntry struct {
	Ref     string
	Message string
	Date    time.Time
}

// Branches returns local and remote-tracking branches ordered by most recent commit.
func (c *Client) Branches(ctx context.Context, dir string) ([]Branch, error) {
	const format = "%(refname)%09%(refname:short)%09%(upstream:short)%09%(HEAD)%09%(committerdate:unix)%09%(contents:subject)"
	out, _, err := c.run(ctx, dir, "", "for-each-ref", "--sort=-committerdate", "--format="+format, "refs/heads", "refs/remotes")
	if err != nil {
		return nil, err
	}
	def := c.DefaultBranch(ctx, dir)
	localSet := make(map[string]bool)
	var branches []Branch

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 6)
		if len(parts) < 6 {
			continue
		}
		fullRef := parts[0]
		shortRef := parts[1]
		if strings.HasSuffix(fullRef, "/HEAD") || strings.HasSuffix(shortRef, "/HEAD") {
			continue
		}
		isRemote := strings.HasPrefix(fullRef, "refs/remotes/")
		remote := ""
		shortName := shortRef
		if isRemote {
			if idx := strings.IndexByte(shortRef, '/'); idx > 0 {
				remote = shortRef[:idx]
				shortName = shortRef[idx+1:]
			} else {
				continue
			}
		} else {
			localSet[shortRef] = true
		}
		ts, _ := strconv.ParseInt(parts[4], 10, 64)
		branches = append(branches, Branch{
			Name:       shortRef,
			ShortName:  shortName,
			Remote:     remote,
			Upstream:   parts[2],
			IsRemote:   isRemote,
			IsCurrent:  parts[3] == "*",
			IsDefault:  !isRemote && shortRef == def,
			LastCommit: time.Unix(ts, 0),
			Subject:    parts[5],
		})
	}

	// Hide remote branches that already have a matching local branch, matching GitHub Desktop.
	filtered := branches[:0]
	for _, b := range branches {
		if b.IsRemote && localSet[b.ShortName] {
			continue
		}
		filtered = append(filtered, b)
	}
	return filtered, nil
}

// DefaultBranch returns the repository's default branch name (e.g. "main").
func (c *Client) DefaultBranch(ctx context.Context, dir string) string {
	if out, _, err := c.run(ctx, dir, "", "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		ref := strings.TrimSpace(string(out))
		return strings.TrimPrefix(ref, "origin/")
	}
	for _, cand := range []string{"main", "master"} {
		if _, _, err := c.run(ctx, dir, "", "show-ref", "--verify", "--quiet", "refs/heads/"+cand); err == nil {
			return cand
		}
	}
	return "main"
}

// Checkout switches to a local branch or creates a local tracking branch for a remote branch.
func (c *Client) Checkout(ctx context.Context, dir, name string, isRemote bool) error {
	if isRemote {
		_, _, err := c.run(ctx, dir, "", "checkout", "--track", name)
		return err
	}
	_, _, err := c.run(ctx, dir, "", "checkout", name)
	return err
}

// CheckoutPR fetches pull/<number>/head from remote into a local branch and checks it out.
func (c *Client) CheckoutPR(ctx context.Context, dir, remote string, number int, headRef string) error {
	if remote == "" {
		remote = "origin"
	}
	local := strings.TrimSpace(headRef)
	if local == "" {
		local = fmt.Sprintf("pr-%d", number)
	}
	refspec := fmt.Sprintf("pull/%d/head:%s", number, local)
	if _, _, err := c.runNetwork(ctx, dir, true, "fetch", remote, refspec); err != nil {
		// Fall back to a unique pr-<number> branch name if headRef collides with an existing local branch.
		local = fmt.Sprintf("pr-%d", number)
		if _, _, err2 := c.runNetwork(ctx, dir, true, "fetch", remote, fmt.Sprintf("+pull/%d/head:%s", number, local)); err2 != nil {
			return err
		}
	}
	_, _, err := c.run(ctx, dir, "", "checkout", local)
	return err
}

// CreateBranch creates a branch, optionally from startPoint, and switches to it if checkout is true.
func (c *Client) CreateBranch(ctx context.Context, dir, name, startPoint string, checkout bool) error {
	var args []string
	if checkout {
		args = []string{"checkout", "-b", name}
	} else {
		args = []string{"branch", name}
	}
	if startPoint != "" {
		args = append(args, startPoint)
	}
	_, _, err := c.run(ctx, dir, "", args...)
	return err
}

// RenameBranch renames oldName to newName.
func (c *Client) RenameBranch(ctx context.Context, dir, oldName, newName string) error {
	_, _, err := c.run(ctx, dir, "", "branch", "-m", oldName, newName)
	return err
}

// DeleteBranch deletes a local branch.
func (c *Client) DeleteBranch(ctx context.Context, dir, name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, _, err := c.run(ctx, dir, "", "branch", flag, name)
	return err
}

// Merge merges branch into the currently checked-out branch.
func (c *Client) Merge(ctx context.Context, dir, branch string) error {
	_, _, err := c.run(ctx, dir, "", "merge", branch)
	return err
}

// AbortMerge aborts an in-progress merge.
func (c *Client) AbortMerge(ctx context.Context, dir string) error {
	_, _, err := c.run(ctx, dir, "", "merge", "--abort")
	return err
}

// CommitChanges stages the selected files and creates (or amends) a commit.
// When preservePartial has entries, those paths keep their existing index contents
// (for hunk/line-level partial staging).
func (c *Client) CommitChanges(ctx context.Context, dir, summary, description string, selected []ChangedFile, allSelected, amend, unborn bool) error {
	return c.CommitWithSelection(ctx, dir, summary, description, selected, nil, nil, allSelected, amend, unborn)
}

// CommitWithSelection supports full-file staging, partial index-preserving staging,
// and explicit unstaging of unchecked files.
func (c *Client) CommitWithSelection(ctx context.Context, dir, summary, description string, stageFull, keepPartial, unstage []ChangedFile, allFull, amend, unborn bool) error {
	summary = strings.TrimSpace(summary)
	description = strings.TrimSpace(description)
	if summary == "" {
		return fmt.Errorf("commit summary is required")
	}
	msg := summary
	if description != "" {
		msg += "\n\n" + description
	}

	if allFull && len(stageFull) > 0 && len(keepPartial) == 0 {
		if _, _, err := c.run(ctx, dir, "", "add", "-A"); err != nil {
			return err
		}
	} else {
		if len(unstage) > 0 {
			for _, f := range unstage {
				if f.Staged {
					if err := c.UnstageFile(ctx, dir, f.Path, f.OldPath, unborn); err != nil {
						return err
					}
				}
			}
		}
		if len(stageFull) > 0 {
			paths := make([]string, 0, len(stageFull))
			for _, f := range stageFull {
				paths = append(paths, f.Path)
				if f.OldPath != "" && f.OldPath != f.Path {
					paths = append(paths, f.OldPath)
				}
			}
			for _, chunk := range chunkPaths(paths, 100) {
				args := append([]string{"add", "-A", "--"}, chunk...)
				if _, _, err := c.run(ctx, dir, "", args...); err != nil {
					return err
				}
			}
		}
	}

	if !amend && len(stageFull) == 0 && len(keepPartial) == 0 {
		return fmt.Errorf("no files selected to commit")
	}

	args := []string{"commit", "-F", "-"}
	if amend {
		args = append(args, "--amend")
	}
	_, _, err := c.run(ctx, dir, msg+"\n", args...)
	return err
}

// UndoLastCommit performs a soft reset to HEAD~1 (or removes the unborn ref for the root commit).
func (c *Client) UndoLastCommit(ctx context.Context, dir string) error {
	if _, _, err := c.run(ctx, dir, "", "rev-parse", "--verify", "--quiet", "HEAD~1"); err == nil {
		_, _, err = c.run(ctx, dir, "", "reset", "--soft", "HEAD~1")
		return err
	}
	_, _, err := c.run(ctx, dir, "", "update-ref", "-d", "HEAD")
	return err
}

// Fetch fetches updates from remote (or --all when remote is empty) and prunes deleted refs.
func (c *Client) Fetch(ctx context.Context, dir, remote string) error {
	return c.fetch(ctx, dir, remote, true)
}

// FetchQuiet fetches updates non-interactively for background auto-fetch so
// external credential managers never interrupt the user with browser popups.
func (c *Client) FetchQuiet(ctx context.Context, dir, remote string) error {
	return c.fetch(ctx, dir, remote, false)
}

func (c *Client) fetch(ctx context.Context, dir, remote string, interactive bool) error {
	if remote == "" {
		_, _, err := c.runNetwork(ctx, dir, interactive, "fetch", "--all", "--prune", "--tags")
		return err
	}
	_, _, err := c.runNetwork(ctx, dir, interactive, "fetch", "--prune", "--tags", remote)
	return err
}

// Pull integrates changes from the upstream branch.
func (c *Client) Pull(ctx context.Context, dir string) error {
	_, _, err := c.runNetwork(ctx, dir, true, "pull")
	return err
}

// Push pushes the current branch to its remote, setting upstream when requested.
func (c *Client) Push(ctx context.Context, dir, remote, branch string, setUpstream bool) error {
	if remote == "" {
		remote = "origin"
	}
	if setUpstream && branch != "" {
		_, _, err := c.runNetwork(ctx, dir, true, "push", "-u", remote, branch)
		return err
	}
	_, _, err := c.runNetwork(ctx, dir, true, "push")
	return err
}

// StashPush saves local modifications to a new stash entry.
func (c *Client) StashPush(ctx context.Context, dir, message string, includeUntracked bool) error {
	args := []string{"stash", "push"}
	if includeUntracked {
		args = append(args, "-u")
	}
	if strings.TrimSpace(message) != "" {
		args = append(args, "-m", strings.TrimSpace(message))
	}
	_, _, err := c.run(ctx, dir, "", args...)
	return err
}

// StashPop applies and drops the given stash (or stash@{0} when ref is empty).
func (c *Client) StashPop(ctx context.Context, dir, ref string) error {
	args := []string{"stash", "pop"}
	if ref != "" {
		args = append(args, ref)
	}
	_, _, err := c.run(ctx, dir, "", args...)
	return err
}

// StashList returns all stash entries in the repository.
func (c *Client) StashList(ctx context.Context, dir string) ([]StashEntry, error) {
	out, _, err := c.run(ctx, dir, "", "stash", "list", "--format=%gd%x09%ct%x09%gs")
	if err != nil {
		return nil, err
	}
	var res []StashEntry
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 3 {
			continue
		}
		ts, _ := strconv.ParseInt(parts[1], 10, 64)
		res = append(res, StashEntry{
			Ref:     parts[0],
			Date:    time.Unix(ts, 0),
			Message: parts[2],
		})
	}
	return res, nil
}

// Revert creates a new commit reverting hash.
func (c *Client) Revert(ctx context.Context, dir, hash string) error {
	_, _, err := c.run(ctx, dir, "", "revert", "--no-edit", hash)
	return err
}

// CherryPick applies the changes introduced by hash onto the current branch.
func (c *Client) CherryPick(ctx context.Context, dir, hash string) error {
	_, _, err := c.run(ctx, dir, "", "cherry-pick", hash)
	return err
}
