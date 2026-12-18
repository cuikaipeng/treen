package git

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LineHunk is a 0-based change hunk between two texts (OldStart..OldEnd
// exclusive replaced by NewStart..NewEnd exclusive).
type LineHunk struct {
	OldStart, OldEnd int
	NewStart, NewEnd int
}

// splitLines splits text into lines preserving each line's trailing newline
// ("\n" or "\r\n") so reconstructing text keeps exact line endings and EOF state.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.SplitAfter(s, "\n")
}

// SpliceHunk replaces oldText[h.OldStart:h.OldEnd] with newText[h.NewStart:h.NewEnd].
func SpliceHunk(oldText, newText string, h LineHunk) string {
	oldL := splitLines(oldText)
	newL := splitLines(newText)
	os0 := clamp(h.OldStart, 0, len(oldL))
	oe0 := clamp(h.OldEnd, os0, len(oldL))
	ns0 := clamp(h.NewStart, 0, len(newL))
	ne0 := clamp(h.NewEnd, ns0, len(newL))

	var b strings.Builder
	b.Grow(len(oldText) + 64)
	for _, l := range oldL[:os0] {
		b.WriteString(l)
	}
	for _, l := range newL[ns0:ne0] {
		b.WriteString(l)
	}
	for _, l := range oldL[oe0:] {
		b.WriteString(l)
	}
	return b.String()
}

// SpliceSelectedLines applies only the selected line range [start..end] (0-based,
// inclusive) on either the new side (inserting added lines) or old side (removing
// deleted lines) onto oldText. Lines outside hunks (unchanged context) are ignored.
func SpliceSelectedLines(oldText, newText string, hunks []LineHunk, isNewSide bool, start, end int) (string, bool) {
	if start > end {
		start, end = end, start
	}
	oldL := splitLines(oldText)
	newL := splitLines(newText)

	var b strings.Builder
	b.Grow(len(oldText) + 64)
	curOld := 0
	changed := false

	for _, h := range hunks {
		os0 := clamp(h.OldStart, curOld, len(oldL))
		oe0 := clamp(h.OldEnd, os0, len(oldL))
		ns0 := clamp(h.NewStart, 0, len(newL))
		ne0 := clamp(h.NewEnd, ns0, len(newL))

		// Copy unchanged lines preceding the hunk.
		for _, l := range oldL[curOld:os0] {
			b.WriteString(l)
		}

		// Handle deletions in this hunk (keep unless selected on old side).
		for i := os0; i < oe0; i++ {
			if !isNewSide && i >= start && i <= end {
				changed = true
				continue
			}
			b.WriteString(oldL[i])
		}

		// Handle additions in this hunk (insert only if selected on new side).
		if isNewSide {
			for j := ns0; j < ne0; j++ {
				if j >= start && j <= end {
					b.WriteString(newL[j])
					changed = true
				}
			}
		}

		curOld = oe0
	}

	for _, l := range oldL[curOld:] {
		b.WriteString(l)
	}
	return b.String(), changed
}

// RevertHunk restores newText[h.NewStart:h.NewEnd] back to oldText[h.OldStart:h.OldEnd].
func RevertHunk(oldText, newText string, h LineHunk) string {
	return SpliceHunk(newText, oldText, LineHunk{
		OldStart: h.NewStart,
		OldEnd:   h.NewEnd,
		NewStart: h.OldStart,
		NewEnd:   h.OldEnd,
	})
}

// RevertSelectedLines reverts only the selected line range [start..end] (0-based,
// inclusive) inside newText back toward oldText (dropping selected added lines on
// the new side, or restoring selected deleted lines on the old side).
func RevertSelectedLines(oldText, newText string, hunks []LineHunk, isNewSide bool, start, end int) (string, bool) {
	inv := make([]LineHunk, len(hunks))
	for i, h := range hunks {
		inv[i] = LineHunk{
			OldStart: h.NewStart,
			OldEnd:   h.NewEnd,
			NewStart: h.OldStart,
			NewEnd:   h.OldEnd,
		}
	}
	return SpliceSelectedLines(newText, oldText, inv, !isNewSide, start, end)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// StageBlob sets the git index entry for path directly to content (preserving
// executable file mode), avoiding fragile patch offset/CRLF failures.
func (c *Client) StageBlob(ctx context.Context, dir, path, content string, removeIfEmpty bool, unborn bool) error {
	if removeIfEmpty && content == "" {
		if unborn {
			_, _, err := c.run(ctx, dir, "", "rm", "--cached", "-f", "--ignore-unmatch", "--", path)
			return err
		}
		_, _, err := c.run(ctx, dir, "", "rm", "--cached", "-f", "--ignore-unmatch", "--", path)
		return err
	}

	mode := c.indexMode(ctx, dir, path)
	out, _, err := c.run(ctx, dir, content, "hash-object", "-w", "--stdin")
	if err != nil {
		return err
	}
	oid := strings.TrimSpace(string(out))
	if oid == "" {
		return fmt.Errorf("git hash-object returned empty object id")
	}
	_, _, err = c.run(ctx, dir, "", "update-index", "--add", "--cacheinfo", mode+","+oid+","+path)
	return err
}

// StageFile stages all working-tree changes for path into the index.
func (c *Client) StageFile(ctx context.Context, dir, path, oldPath string) error {
	args := []string{"add", "-A", "--", path}
	if oldPath != "" && oldPath != path {
		args = append(args, oldPath)
	}
	_, _, err := c.run(ctx, dir, "", args...)
	return err
}

// UnstageFile resets path in the index back to HEAD (or removes it from the index if unborn).
func (c *Client) UnstageFile(ctx context.Context, dir, path, oldPath string, unborn bool) error {
	paths := []string{path}
	if oldPath != "" && oldPath != path {
		paths = append(paths, oldPath)
	}
	if unborn {
		args := append([]string{"rm", "--cached", "-f", "--ignore-unmatch", "--"}, paths...)
		_, _, err := c.run(ctx, dir, "", args...)
		return err
	}
	args := append([]string{"reset", "-q", "HEAD", "--"}, paths...)
	_, _, err := c.run(ctx, dir, "", args...)
	return err
}

// WriteWorkingFile overwrites relPath inside dir atomically while preserving its mode.
func WriteWorkingFile(dir, relPath, content string) error {
	clean := filepath.FromSlash(relPath)
	if err := ensureInside(dir, clean); err != nil {
		return err
	}
	full := filepath.Join(dir, clean)
	perm := os.FileMode(0o644)
	if info, err := os.Stat(full); err == nil {
		perm = info.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	tmp := full + ".treen.tmp"
	if err := os.WriteFile(tmp, []byte(content), perm); err != nil {
		return err
	}
	return os.Rename(tmp, full)
}

func (c *Client) indexMode(ctx context.Context, dir, path string) string {
	if out, _, err := c.run(ctx, dir, "", "ls-files", "--stage", "--", path); err == nil {
		fields := strings.Fields(string(out))
		if len(fields) > 0 && (fields[0] == "100644" || fields[0] == "100755" || fields[0] == "120000") {
			return fields[0]
		}
	}
	if info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path))); err == nil {
		if info.Mode()&0o111 != 0 {
			return "100755"
		}
	}
	return "100644"
}
