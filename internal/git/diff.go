package git

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	maxDiffBytes  = 2 << 20  // 2 MiB for text diffs
	maxImageBytes = 10 << 20 // 10 MiB for raster image previews
)

// DiffScope selects which pair of versions WorkingDiff compares.
type DiffScope string

const (
	ScopeAll      DiffScope = "all"      // HEAD -> working tree
	ScopeUnstaged DiffScope = "unstaged" // index -> working tree
	ScopeStaged   DiffScope = "staged"   // HEAD -> index
)

// FileDiff holds old and new file contents for editor.DiffView plus summary metadata.
type FileDiff struct {
	Path      string
	OldPath   string
	Status    FileStatus
	Scope     DiffScope
	OldText   string
	NewText   string
	OldBytes  []byte
	NewBytes  []byte
	OldHash   [32]byte
	NewHash   [32]byte
	OldSize   int64
	NewSize   int64
	Additions int
	Deletions int
	Binary    bool
	Image     bool
	TooLarge  bool
	Size      int64
	Conflicts int
}

// WorkingDiff loads the HEAD-to-working-tree diff for a changed file.
func (c *Client) WorkingDiff(ctx context.Context, dir string, f ChangedFile, unborn bool) (*FileDiff, error) {
	return c.WorkingDiffScoped(ctx, dir, f, unborn, ScopeAll)
}

// WorkingDiffScoped loads a diff for f using the requested scope (all, unstaged, or staged).
func (c *Client) WorkingDiffScoped(ctx context.Context, dir string, f ChangedFile, unborn bool, scope DiffScope) (*FileDiff, error) {
	if scope == "" {
		scope = ScopeAll
	}
	d := &FileDiff{
		Path:    f.Path,
		OldPath: f.OldPath,
		Status:  f.Status,
		Scope:   scope,
	}
	oldPath := f.Path
	if f.OldPath != "" {
		oldPath = f.OldPath
	}

	readHead := func() []byte {
		if unborn || f.Status == StatusUntracked {
			return nil
		}
		out, _, err := c.run(ctx, dir, "", "show", "HEAD:"+oldPath)
		if err != nil {
			return nil
		}
		return out
	}
	readIndex := func() []byte {
		if f.Status == StatusUntracked {
			return nil
		}
		out, _, err := c.run(ctx, dir, "", "show", ":"+f.Path)
		if err != nil {
			return nil
		}
		return out
	}
	readWork := func() ([]byte, bool, int64, error) {
		if f.Status == StatusDeleted && scope == ScopeAll {
			return nil, false, 0, nil
		}
		full := filepath.Join(dir, filepath.FromSlash(f.Path))
		info, statErr := os.Stat(full)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				return nil, false, 0, nil
			}
			return nil, false, 0, statErr
		}
		if info.IsDir() {
			return nil, true, 0, nil
		}
		limit := int64(maxDiffBytes)
		if isImagePath(f.Path) {
			limit = maxImageBytes
		}
		if info.Size() > limit {
			d.TooLarge = true
			d.Size = info.Size()
			return nil, false, info.Size(), nil
		}
		b, err := os.ReadFile(full)
		return b, false, info.Size(), err
	}

	var oldBytes, newBytes []byte
	var isDir bool
	var err error

	switch scope {
	case ScopeStaged:
		oldBytes = readHead()
		newBytes = readIndex()
	case ScopeUnstaged:
		if f.Status == StatusUntracked {
			oldBytes = nil
		} else {
			oldBytes = readIndex()
		}
		newBytes, isDir, _, err = readWork()
		if err != nil {
			return nil, err
		}
	default: // ScopeAll
		if !(f.IndexCode == 'A' && f.WorkTreeCode != 'D') {
			oldBytes = readHead()
		}
		newBytes, isDir, _, err = readWork()
		if err != nil {
			return nil, err
		}
	}

	if d.TooLarge {
		return d, nil
	}
	if isDir {
		d.Binary = true
		return d, nil
	}

	populateDiffContent(d, oldBytes, newBytes)
	if f.Conflicted && !d.Binary && !d.Image {
		d.Conflicts = CountConflictMarkers(d.NewText)
	}
	if d.Binary || d.TooLarge || d.Image {
		return d, nil
	}

	switch scope {
	case ScopeStaged:
		if !unborn {
			if out, _, err := c.run(ctx, dir, "", "diff", "--cached", "--numstat", "--", f.Path); err == nil {
				d.Additions, d.Deletions = parseNumstat(out)
			}
		} else {
			d.Additions = countLines(newBytes)
		}
	case ScopeUnstaged:
		if f.Status == StatusUntracked {
			d.Additions = countLines(newBytes)
		} else if out, _, err := c.run(ctx, dir, "", "diff", "--numstat", "--", f.Path); err == nil {
			d.Additions, d.Deletions = parseNumstat(out)
		}
	default:
		switch f.Status {
		case StatusUntracked, StatusAdded:
			d.Additions = countLines(newBytes)
		case StatusDeleted:
			d.Deletions = countLines(oldBytes)
		default:
			if !unborn {
				if out, _, err := c.run(ctx, dir, "", "diff", "--numstat", "HEAD", "--", f.Path); err == nil {
					d.Additions, d.Deletions = parseNumstat(out)
				}
			} else {
				d.Additions = countLines(newBytes)
			}
		}
	}
	return d, nil
}

// CommitDiff loads the before/after contents of a single file in a commit.
func (c *Client) CommitDiff(ctx context.Context, dir, hash string, f ChangedFile) (*FileDiff, error) {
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
	if f.Status != StatusAdded {
		if out, _, err := c.run(ctx, dir, "", "show", hash+"^:"+oldPath); err == nil {
			oldBytes = out
		}
	}
	if f.Status != StatusDeleted {
		if out, _, err := c.run(ctx, dir, "", "show", hash+":"+f.Path); err == nil {
			newBytes = out
		}
	}

	populateDiffContent(d, oldBytes, newBytes)
	if d.Binary || d.TooLarge || d.Image {
		return d, nil
	}

	out, _, err := c.run(ctx, dir, "", "diff-tree", "--no-commit-id", "--numstat", "--root", "-r", "-M", hash, "--", f.Path)
	if err == nil {
		d.Additions, d.Deletions = parseNumstat(out)
	}
	return d, nil
}

func populateDiffContent(d *FileDiff, oldBytes, newBytes []byte) {
	d.OldSize = int64(len(oldBytes))
	d.NewSize = int64(len(newBytes))
	d.Size = max(d.OldSize, d.NewSize)

	if isImagePath(d.Path) || (d.OldPath != "" && isImagePath(d.OldPath)) {
		if len(oldBytes) > maxImageBytes || len(newBytes) > maxImageBytes {
			d.TooLarge = true
			return
		}
		if len(oldBytes) > 0 || len(newBytes) > 0 {
			d.Image = true
			d.OldBytes = oldBytes
			d.NewBytes = newBytes
			d.OldHash = sha256.Sum256(oldBytes)
			d.NewHash = sha256.Sum256(newBytes)
			return
		}
	}

	if len(oldBytes) > maxDiffBytes || len(newBytes) > maxDiffBytes {
		d.TooLarge = true
		return
	}
	if isBinary(oldBytes) || isBinary(newBytes) {
		d.Binary = true
		return
	}
	d.OldText = string(oldBytes)
	d.NewText = string(newBytes)
}

func isImagePath(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp":
		return true
	default:
		return false
	}
}

// DiscardFile discards working tree and index changes for a single path.
func (c *Client) DiscardFile(ctx context.Context, dir string, f ChangedFile, unborn bool) error {
	cleanPath := filepath.FromSlash(f.Path)
	if err := ensureInside(dir, cleanPath); err != nil {
		return err
	}
	full := filepath.Join(dir, cleanPath)

	if f.Status == StatusUntracked {
		return os.RemoveAll(full)
	}
	if unborn || f.IndexCode == 'A' {
		_, _, _ = c.run(ctx, dir, "", "rm", "--cached", "-f", "--", f.Path)
		if err := os.RemoveAll(full); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if f.Status == StatusRenamed && f.OldPath != "" {
		_, _, _ = c.run(ctx, dir, "", "reset", "-q", "HEAD", "--", f.Path, f.OldPath)
		_, _, err := c.run(ctx, dir, "", "checkout", "HEAD", "--", f.OldPath)
		if err != nil {
			return err
		}
		_ = os.RemoveAll(full)
		return nil
	}
	_, _, err := c.run(ctx, dir, "", "checkout", "HEAD", "--", f.Path)
	return err
}

// DiscardAll resets all tracked changes to HEAD and removes untracked files.
func (c *Client) DiscardAll(ctx context.Context, dir string, unborn bool) error {
	if !unborn {
		if _, _, err := c.run(ctx, dir, "", "reset", "--hard", "HEAD"); err != nil {
			return err
		}
	} else {
		_, _, _ = c.run(ctx, dir, "", "rm", "-rf", "--cached", ".")
	}
	_, _, err := c.run(ctx, dir, "", "clean", "-fd")
	return err
}

func ensureInside(root, rel string) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	absTarget, err := filepath.Abs(filepath.Join(absRoot, rel))
	if err != nil {
		return err
	}
	r, err := filepath.Rel(absRoot, absTarget)
	if err != nil || r == "." || r == ".." || strings.HasPrefix(r, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("path %q escapes repository root", rel)
	}
	return nil
}

func isBinary(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	return bytes.IndexByte(sample, 0) >= 0
}

func countLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	n := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		n++
	}
	return n
}

func parseNumstat(data []byte) (add, del int) {
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 2 {
			continue
		}
		if a, err := strconv.Atoi(parts[0]); err == nil {
			add += a
		}
		if d, err := strconv.Atoi(parts[1]); err == nil {
			del += d
		}
	}
	return add, del
}
