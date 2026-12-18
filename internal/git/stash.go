package git

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

// StashFiles lists all files captured in stash ref (including untracked files).
func (c *Client) StashFiles(ctx context.Context, dir, ref string) ([]ChangedFile, error) {
	if ref == "" {
		ref = "stash@{0}"
	}
	out, _, err := c.run(ctx, dir, "", "stash", "show", "--include-untracked", "--name-status", "-z", ref)
	if err != nil {
		// Retry without --include-untracked for stashes created without -u on older git.
		out, _, err = c.run(ctx, dir, "", "stash", "show", "--name-status", "-z", ref)
		if err != nil {
			return nil, err
		}
	}
	return parseNameStatusZ(out), nil
}

// StashFileDiff loads the before/after diff of a single file inside stash ref.
func (c *Client) StashFileDiff(ctx context.Context, dir, ref string, f ChangedFile) (*FileDiff, error) {
	if ref == "" {
		ref = "stash@{0}"
	}
	d := &FileDiff{
		Path:    f.Path,
		OldPath: f.OldPath,
		Status:  f.Status,
	}
	oldPath := f.Path
	if f.OldPath != "" {
		oldPath = f.OldPath
	}

	var oldBytes, newBytes []byte
	if f.Status != StatusAdded && f.Status != StatusUntracked {
		if out, _, err := c.run(ctx, dir, "", "show", ref+"^1:"+oldPath); err == nil {
			oldBytes = out
		}
	}
	if f.Status != StatusDeleted {
		if out, _, err := c.run(ctx, dir, "", "show", ref+":"+f.Path); err == nil {
			newBytes = out
		} else if out3, _, err3 := c.run(ctx, dir, "", "show", ref+"^3:"+f.Path); err3 == nil {
			// Untracked files saved with `git stash push -u` live in the 3rd parent tree.
			newBytes = out3
			oldBytes = nil
		}
	}

	populateDiffContent(d, oldBytes, newBytes)
	if !d.Binary && !d.TooLarge && !d.Image {
		if out, _, err := c.run(ctx, dir, "", "stash", "show", "--include-untracked", "--numstat", ref, "--", f.Path); err == nil {
			d.Additions, d.Deletions = parseNumstat(out)
		}
		if d.Additions == 0 && d.Deletions == 0 && len(oldBytes) == 0 && len(newBytes) > 0 {
			d.Additions = countLines(newBytes)
		}
	}
	return d, nil
}

// StashApply applies a stash entry without dropping it.
func (c *Client) StashApply(ctx context.Context, dir, ref string) error {
	args := []string{"stash", "apply"}
	if ref != "" {
		args = append(args, ref)
	}
	_, _, err := c.run(ctx, dir, "", args...)
	return err
}

// StashDrop permanently deletes a stash entry.
func (c *Client) StashDrop(ctx context.Context, dir, ref string) error {
	if strings.TrimSpace(ref) == "" {
		return fmt.Errorf("stash reference is required")
	}
	_, _, err := c.run(ctx, dir, "", "stash", "drop", ref)
	return err
}

func parseNameStatusZ(out []byte) []ChangedFile {
	records := bytes.Split(out, []byte{0})
	var files []ChangedFile
	for i := 0; i < len(records); i++ {
		code := string(records[i])
		if code == "" || i+1 >= len(records) {
			continue
		}
		status := FileStatus(code[:1])
		if (status == StatusRenamed || status == StatusCopied) && i+2 < len(records) {
			oldPath := string(records[i+1])
			newPath := string(records[i+2])
			i += 2
			files = append(files, ChangedFile{
				Path:    newPath,
				OldPath: oldPath,
				Status:  status,
			})
			continue
		}
		path := string(records[i+1])
		i++
		files = append(files, ChangedFile{
			Path:   path,
			Status: status,
		})
	}
	return files
}
