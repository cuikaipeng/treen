package git

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestPartialHunkAndLineStaging(t *testing.T) {
	ctx := context.Background()
	c, dir := initTestRepo(t)
	orig := "a\nb\nc\nd\ne\nf\n"
	p := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(p, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := c.CommitChanges(ctx, dir, "init", "", []ChangedFile{{Path: "file.txt"}}, true, false, true); err != nil {
		t.Fatal(err)
	}

	// Modify both top (line 0) and bottom (line 5).
	edited := "A\nb\nc\nd\ne\nF\nG\n"
	if err := os.WriteFile(p, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	// Stage only the first hunk (line 0: a -> A).
	stagedText := SpliceHunk(orig, edited, LineHunk{OldStart: 0, OldEnd: 1, NewStart: 0, NewEnd: 1})
	if stagedText != "A\nb\nc\nd\ne\nf\n" {
		t.Fatalf("SpliceHunk got %q", stagedText)
	}
	if err := c.StageBlob(ctx, dir, "file.txt", stagedText, false, false); err != nil {
		t.Fatal(err)
	}

	st, err := c.Status(ctx, dir)
	if err != nil || len(st.Files) != 1 || !st.Files[0].PartiallyStaged() {
		t.Fatalf("expected partially staged file, got %+v (%v)", st.Files, err)
	}

	// Verify scoped diffs.
	ds, err := c.WorkingDiffScoped(ctx, dir, st.Files[0], false, ScopeStaged)
	if err != nil || ds.OldText != orig || ds.NewText != stagedText {
		t.Fatalf("staged diff mismatch: %+v (%v)", ds, err)
	}
	du, err := c.WorkingDiffScoped(ctx, dir, st.Files[0], false, ScopeUnstaged)
	if err != nil || du.OldText != stagedText || du.NewText != edited {
		t.Fatalf("unstaged diff mismatch: %+v (%v)", du, err)
	}

	// Commit preserving partial staging leaves bottom hunk unstaged!
	if err := c.CommitWithSelection(ctx, dir, "partial", "", nil, st.Files, nil, false, false, false); err != nil {
		t.Fatal(err)
	}
	st, _ = c.Status(ctx, dir)
	if len(st.Files) != 1 || st.Files[0].Staged || !st.Files[0].Unstaged {
		t.Fatalf("expected remaining unstaged change, got %+v", st.Files)
	}

	// Line-level splice: stage only added line G (new index 6) without F.
	hunks := []LineHunk{{OldStart: 5, OldEnd: 6, NewStart: 5, NewEnd: 7}}
	onlyG, ok := SpliceSelectedLines(stagedText, edited, hunks, true, 6, 6)
	if !ok || onlyG != "A\nb\nc\nd\ne\nf\nG\n" {
		t.Fatalf("SpliceSelectedLines got %q (%v)", onlyG, ok)
	}
	revertedG, ok := RevertSelectedLines(stagedText, edited, hunks, true, 6, 6)
	if !ok || revertedG != "A\nb\nc\nd\ne\nF\n" {
		t.Fatalf("RevertSelectedLines got %q (%v)", revertedG, ok)
	}
}

func TestStashInspectApplyDrop(t *testing.T) {
	ctx := context.Background()
	c, dir := initTestRepo(t)
	_ = os.WriteFile(filepath.Join(dir, "base.txt"), []byte("base\n"), 0o644)
	_ = c.CommitChanges(ctx, dir, "init", "", []ChangedFile{{Path: "base.txt"}}, true, false, true)

	_ = os.WriteFile(filepath.Join(dir, "base.txt"), []byte("base\nchanged\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "extra.txt"), []byte("untracked\n"), 0o644)
	if err := c.StashPush(ctx, dir, "wip changes", true); err != nil {
		t.Fatal(err)
	}

	st, _ := c.Status(ctx, dir)
	if len(st.Stashes) != 1 {
		t.Fatalf("expected 1 stash, got %+v", st.Stashes)
	}
	files, err := c.StashFiles(ctx, dir, "stash@{0}")
	if err != nil || len(files) != 2 {
		t.Fatalf("expected 2 stash files, got %+v (%v)", files, err)
	}
	for _, f := range files {
		d, err := c.StashFileDiff(ctx, dir, "stash@{0}", f)
		if err != nil {
			t.Fatalf("stash diff %s: %v", f.Path, err)
		}
		if f.Path == "extra.txt" && d.NewText != "untracked\n" {
			t.Fatalf("expected untracked content, got %+v", d)
		}
	}
	if err := c.StashApply(ctx, dir, "stash@{0}"); err != nil {
		t.Fatal(err)
	}
	if err := c.StashDrop(ctx, dir, "stash@{0}"); err != nil {
		t.Fatal(err)
	}
	st, _ = c.Status(ctx, dir)
	if st.StashCount != 0 || len(st.Files) != 2 {
		t.Fatalf("after apply+drop: stashes=%d files=%d", st.StashCount, len(st.Files))
	}
}

func TestSquashReorderCompareTagsAndSettings(t *testing.T) {
	ctx := context.Background()
	c, dir := initTestRepo(t)
	writeCommit := func(file, content, msg string) {
		t.Helper()
		_ = os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644)
		if err := c.CommitChanges(ctx, dir, msg, "", []ChangedFile{{Path: file}}, true, false, false); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "0.txt"), []byte("0\n"), 0o644)
	_ = c.CommitChanges(ctx, dir, "c0", "", []ChangedFile{{Path: "0.txt"}}, true, false, true)
	writeCommit("1.txt", "1\n", "c1")
	writeCommit("2.txt", "2\n", "c2")
	writeCommit("3.txt", "3\n", "c3")

	// Reorder c2 and c3 (base = c1).
	commits, _ := c.Log(ctx, dir, 10, "")
	if len(commits) != 4 {
		t.Fatalf("expected 4 commits, got %d", len(commits))
	}
	c3, c2, c1 := commits[0].Hash, commits[1].Hash, commits[2].Hash
	if err := c.ReorderCommits(ctx, dir, c1, []string{c3, c2}); err != nil {
		t.Fatal(err)
	}
	commits, _ = c.Log(ctx, dir, 10, "")
	if commits[0].Subject != "c2" || commits[1].Subject != "c3" {
		t.Fatalf("expected c2, c3 order; got %s, %s", commits[0].Subject, commits[1].Subject)
	}

	// Squash c1 and c3 (leaving c2 above).
	if err := c.SquashCommits(ctx, dir, []string{commits[2].Hash, commits[1].Hash}, []string{commits[0].Hash}, "c1+c3", "combined"); err != nil {
		t.Fatal(err)
	}
	commits, _ = c.Log(ctx, dir, 10, "")
	if len(commits) != 3 || commits[0].Subject != "c2" || commits[1].Subject != "c1+c3" {
		t.Fatalf("unexpected after squash: %+v", commits)
	}

	// Tags.
	if err := c.CreateTag(ctx, dir, "v0.1.0", commits[0].Hash, "Release 0.1"); err != nil {
		t.Fatal(err)
	}
	tags, err := c.Tags(ctx, dir)
	if err != nil || len(tags) != 1 || tags[0].Name != "v0.1.0" {
		t.Fatalf("tags: %+v (%v)", tags, err)
	}
	commits, _ = c.Log(ctx, dir, 5, "")
	if len(commits[0].Tags) != 1 || commits[0].Tags[0] != "v0.1.0" {
		t.Fatalf("expected tag on commit, got %+v", commits[0].Tags)
	}
	if err := c.DeleteTag(ctx, dir, "v0.1.0"); err != nil {
		t.Fatal(err)
	}

	// Compare + Rebase.
	_ = c.CreateBranch(ctx, dir, "feat", "", true)
	writeCommit("f.txt", "f\n", "feat commit")
	_ = c.Checkout(ctx, dir, "main", false)
	writeCommit("m.txt", "m\n", "main commit")
	_ = c.Checkout(ctx, dir, "feat", false)

	behind, ahead, err := c.Compare(ctx, dir, "main", 50)
	if err != nil || len(behind) != 1 || len(ahead) != 1 {
		t.Fatalf("compare: behind=%d ahead=%d err=%v", len(behind), len(ahead), err)
	}
	if err := c.Rebase(ctx, dir, "main"); err != nil {
		t.Fatal(err)
	}
	behind, ahead, _ = c.Compare(ctx, dir, "main", 50)
	if len(behind) != 0 || len(ahead) != 1 {
		t.Fatalf("after rebase: behind=%d ahead=%d", len(behind), len(ahead))
	}

	// RepoSettings.
	if err := c.SaveRepoSettings(ctx, dir, RepoSettings{
		RemoteName: "origin",
		RemoteURL:  "https://github.com/ada/treen.git",
		UserName:   "Grace Hopper",
		UserEmail:  "grace@example.com",
		GitIgnore:  "*.log\n.env",
	}); err != nil {
		t.Fatal(err)
	}
	rs, err := c.LoadRepoSettings(ctx, dir)
	if err != nil || rs.RemoteURL != "https://github.com/ada/treen.git" || rs.UserName != "Grace Hopper" || rs.GitIgnore != "*.log\n.env\n" {
		t.Fatalf("repo settings: %+v (%v)", rs, err)
	}
}

func TestConflictResolutionAndImageDiff(t *testing.T) {
	ctx := context.Background()
	c, dir := initTestRepo(t)
	_ = os.WriteFile(filepath.Join(dir, "doc.txt"), []byte("line\n"), 0o644)
	_ = c.CommitChanges(ctx, dir, "base", "", []ChangedFile{{Path: "doc.txt"}}, true, false, true)

	_ = c.CreateBranch(ctx, dir, "other", "", true)
	_ = os.WriteFile(filepath.Join(dir, "doc.txt"), []byte("theirs\n"), 0o644)
	_ = c.CommitChanges(ctx, dir, "theirs", "", []ChangedFile{{Path: "doc.txt"}}, true, false, false)

	_ = c.Checkout(ctx, dir, "main", false)
	_ = os.WriteFile(filepath.Join(dir, "doc.txt"), []byte("ours\n"), 0o644)
	_ = c.CommitChanges(ctx, dir, "ours", "", []ChangedFile{{Path: "doc.txt"}}, true, false, false)

	if err := c.Merge(ctx, dir, "other"); err == nil {
		t.Fatalf("expected merge conflict")
	}
	st, _ := c.Status(ctx, dir)
	if st.State != StateMerging || st.ConflictCount() != 1 {
		t.Fatalf("expected merging with 1 conflict, got %+v", st)
	}
	d, err := c.WorkingDiff(ctx, dir, st.Files[0], false)
	if err != nil || d.Conflicts != 1 {
		t.Fatalf("expected 1 conflict marker, got %+v (%v)", d, err)
	}
	if err := c.ResolveConflict(ctx, dir, "doc.txt", "theirs"); err != nil {
		t.Fatal(err)
	}
	if err := c.ContinueState(ctx, dir, StateMerging); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "doc.txt"))
	if string(raw) != "theirs\n" {
		t.Fatalf("expected theirs, got %q", string(raw))
	}

	// Image diff detection.
	encodePNG := func(col color.RGBA) []byte {
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		img.Set(0, 0, col)
		var buf bytes.Buffer
		_ = png.Encode(&buf, img)
		return buf.Bytes()
	}
	_ = os.WriteFile(filepath.Join(dir, "icon.png"), encodePNG(color.RGBA{255, 0, 0, 255}), 0o644)
	_ = c.CommitChanges(ctx, dir, "add icon", "", []ChangedFile{{Path: "icon.png"}}, true, false, false)
	_ = os.WriteFile(filepath.Join(dir, "icon.png"), encodePNG(color.RGBA{0, 255, 0, 255}), 0o644)
	imgDiff, err := c.WorkingDiff(ctx, dir, ChangedFile{Path: "icon.png", Status: StatusModified}, false)
	if err != nil || !imgDiff.Image || len(imgDiff.OldBytes) == 0 || len(imgDiff.NewBytes) == 0 {
		t.Fatalf("expected image diff with bytes, got %+v (%v)", imgDiff, err)
	}
}
