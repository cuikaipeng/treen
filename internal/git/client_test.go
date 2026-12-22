package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func initTestRepo(t *testing.T) (*Client, string) {
	t.Helper()
	ctx := context.Background()
	c := New()
	dir := t.TempDir()
	if err := c.Init(ctx, dir, "main", false, ""); err != nil {
		t.Fatalf("init: %v", err)
	}
	if _, _, err := c.run(ctx, dir, "", "config", "user.name", "Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.run(ctx, dir, "", "config", "user.email", "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.run(ctx, dir, "", "config", "commit.gpgsign", "false"); err != nil {
		t.Fatal(err)
	}
	return c, dir
}

func TestWorkflowStatusCommitDiffUndo(t *testing.T) {
	ctx := context.Background()
	c, dir := initTestRepo(t)

	// Unborn repo returns clean empty log.
	st, err := c.Status(ctx, dir)
	if err != nil {
		t.Fatalf("status unborn: %v", err)
	}
	if !st.Unborn || st.Branch != "main" {
		t.Fatalf("expected unborn main, got %+v", st)
	}
	if commits, err := c.Log(ctx, dir, 10, ""); err != nil || len(commits) != 0 {
		t.Fatalf("expected empty log, got %v %v", commits, err)
	}

	// Create two files including a non-ASCII filename.
	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "笔记.md"), []byte("# Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err = c.Status(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Files) != 2 {
		t.Fatalf("expected 2 untracked files, got %+v", st.Files)
	}

	// Commit only hello.txt on an unborn branch.
	var hello ChangedFile
	for _, f := range st.Files {
		if f.Path == "hello.txt" {
			hello = f
		}
	}
	if err := c.CommitChanges(ctx, dir, "Add hello", "First line", []ChangedFile{hello}, false, false, true); err != nil {
		t.Fatalf("partial commit: %v", err)
	}

	st, err = c.Status(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Unborn || len(st.Files) != 1 || st.Files[0].Path != "笔记.md" {
		t.Fatalf("expected only 笔记.md remaining, got %+v", st.Files)
	}

	// Modify hello.txt and check WorkingDiff.
	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("one\nTWO\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := c.WorkingDiff(ctx, dir, ChangedFile{Path: "hello.txt", Status: StatusModified}, false)
	if err != nil {
		t.Fatal(err)
	}
	if d.OldText != "one\ntwo\n" || d.NewText != "one\nTWO\nthree\n" || d.Additions != 2 || d.Deletions != 1 {
		t.Fatalf("unexpected diff: %+v", d)
	}

	// Commit all, amend, inspect log & commit files, then undo.
	st, _ = c.Status(ctx, dir)
	if err := c.CommitChanges(ctx, dir, "Update hello and note", "", st.Files, true, false, false); err != nil {
		t.Fatal(err)
	}
	if err := c.CommitChanges(ctx, dir, "Update hello & note", "Amended body", nil, false, true, false); err != nil {
		t.Fatal(err)
	}

	commits, err := c.Log(ctx, dir, 10, "")
	if err != nil || len(commits) != 2 {
		t.Fatalf("expected 2 commits, got %d (%v)", len(commits), err)
	}
	if commits[0].Subject != "Update hello & note" || commits[0].Body != "Amended body" {
		t.Fatalf("unexpected head commit: %+v", commits[0])
	}
	cfiles, err := c.CommitFiles(ctx, dir, commits[0].Hash)
	if err != nil || len(cfiles) != 2 {
		t.Fatalf("expected 2 commit files, got %+v (%v)", cfiles, err)
	}

	if err := c.UndoLastCommit(ctx, dir); err != nil {
		t.Fatal(err)
	}
	commits, _ = c.Log(ctx, dir, 10, "")
	if len(commits) != 1 {
		t.Fatalf("expected 1 commit after undo, got %d", len(commits))
	}

	// Discard changes restores clean tree.
	if err := c.DiscardAll(ctx, dir, false); err != nil {
		t.Fatal(err)
	}
	st, _ = c.Status(ctx, dir)
	if len(st.Files) != 0 {
		t.Fatalf("expected clean tree, got %+v", st.Files)
	}
}

func TestBranchesAndStash(t *testing.T) {
	ctx := context.Background()
	c, dir := initTestRepo(t)
	_ = os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644)
	if err := c.CommitChanges(ctx, dir, "init", "", []ChangedFile{{Path: "a.txt"}}, true, false, true); err != nil {
		t.Fatal(err)
	}

	if err := c.CreateBranch(ctx, dir, "feat/ui", "", true); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b\n"), 0o644)
	if err := c.StashPush(ctx, dir, "wip", true); err != nil {
		t.Fatal(err)
	}
	st, _ := c.Status(ctx, dir)
	if len(st.Files) != 0 || st.StashCount != 1 {
		t.Fatalf("expected clean tree with 1 stash, got files=%d stash=%d", len(st.Files), st.StashCount)
	}
	if err := c.StashPop(ctx, dir, ""); err != nil {
		t.Fatal(err)
	}
	if err := c.CommitChanges(ctx, dir, "add b", "", []ChangedFile{{Path: "b.txt"}}, true, false, false); err != nil {
		t.Fatal(err)
	}

	if err := c.Checkout(ctx, dir, "main", false); err != nil {
		t.Fatal(err)
	}
	if err := c.Merge(ctx, dir, "feat/ui"); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteBranch(ctx, dir, "feat/ui", false); err != nil {
		t.Fatal(err)
	}
	branches, err := c.Branches(ctx, dir)
	if err != nil || len(branches) != 1 || branches[0].Name != "main" {
		t.Fatalf("unexpected branches: %+v (%v)", branches, err)
	}
}

func TestParseGitHubRemoteAndIgnore(t *testing.T) {
	cases := []struct {
		in    string
		owner string
		repo  string
		ok    bool
	}{
		{"https://github.com/egoist/mygo.git", "egoist", "mygo", true},
		{"https://github.com/octocat/hello-world", "octocat", "hello-world", true},
		{"git@github.com:example/treen.git", "example", "treen", true},
		{"ssh://git@github.com/foo/bar.git", "foo", "bar", true},
		{"https://gitlab.com/foo/bar.git", "", "", false},
	}
	for _, tc := range cases {
		o, r, ok := ParseGitHubRemote(tc.in)
		if o != tc.owner || r != tc.repo || ok != tc.ok {
			t.Errorf("ParseGitHubRemote(%q) = (%q,%q,%v), want (%q,%q,%v)", tc.in, o, r, ok, tc.owner, tc.repo, tc.ok)
		}
	}
	if got := RepoNameFromURL("git@github.com:egoist/mygo.git"); got != "mygo" {
		t.Fatalf("RepoNameFromURL = %q", got)
	}
	dir := t.TempDir()
	if err := AddToGitIgnore(dir, ".env"); err != nil {
		t.Fatal(err)
	}
	if err := AddToGitIgnore(dir, ".env"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(data) != ".env\n" {
		t.Fatalf("unexpected .gitignore: %q", string(data))
	}
}

func TestEmptyRemoteCloneNeedsPublishAndPush(t *testing.T) {
	ctx := context.Background()
	c := New()

	bareDir := filepath.Join(t.TempDir(), "remote.git")
	if _, _, err := c.run(ctx, "", "", "init", "--bare", bareDir); err != nil {
		t.Fatalf("init bare remote: %v", err)
	}

	workDir := filepath.Join(t.TempDir(), "local")
	if err := c.Clone(ctx, bareDir, workDir); err != nil {
		t.Fatalf("clone empty remote: %v", err)
	}
	if _, _, err := c.run(ctx, workDir, "", "config", "user.name", "Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.run(ctx, workDir, "", "config", "user.email", "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.run(ctx, workDir, "", "config", "commit.gpgsign", "false"); err != nil {
		t.Fatal(err)
	}

	// Before any commits, the branch is unborn and cannot be published yet.
	st, err := c.Status(ctx, workDir)
	if err != nil {
		t.Fatalf("status unborn clone: %v", err)
	}
	if !st.Unborn || !st.HasRemote || st.NeedsPublish() {
		t.Fatalf("unexpected unborn clone status: %+v", st)
	}

	// After the first local commit, git configures branch.<name>.remote/merge
	// even though origin/<branch> does not exist yet (upstream gone).
	if err := os.WriteFile(filepath.Join(workDir, "README.md"), []byte("# Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := c.CommitChanges(ctx, workDir, "feat: initial commit", "", []ChangedFile{{Path: "README.md"}}, true, false, true); err != nil {
		t.Fatalf("initial commit: %v", err)
	}

	st, err = c.Status(ctx, workDir)
	if err != nil {
		t.Fatalf("status after commit: %v", err)
	}
	if !st.UpstreamGone || !st.NeedsPublish() {
		t.Fatalf("expected UpstreamGone and NeedsPublish after committing to empty-remote clone, got %+v", st)
	}

	// Publishing sets up the remote ref and clears UpstreamGone.
	if err := c.Push(ctx, workDir, st.RemoteName, st.Branch, true); err != nil {
		t.Fatalf("publish push: %v", err)
	}
	st, err = c.Status(ctx, workDir)
	if err != nil {
		t.Fatalf("status after push: %v", err)
	}
	if st.UpstreamGone || st.NeedsPublish() || st.Ahead != 0 || st.Behind != 0 {
		t.Fatalf("expected synced status after publish, got %+v", st)
	}

	// A subsequent commit reports Ahead == 1 without UpstreamGone.
	if err := os.WriteFile(filepath.Join(workDir, "README.md"), []byte("# Hello v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := c.CommitChanges(ctx, workDir, "docs: update readme", "", []ChangedFile{{Path: "README.md"}}, true, false, false); err != nil {
		t.Fatalf("second commit: %v", err)
	}
	st, err = c.Status(ctx, workDir)
	if err != nil {
		t.Fatalf("status ahead: %v", err)
	}
	if st.UpstreamGone || st.NeedsPublish() || st.Ahead != 1 {
		t.Fatalf("expected Ahead=1 without UpstreamGone, got %+v", st)
	}
}

func TestNetworkEnvAndGitHubCredentialHelper(t *testing.T) {
	if got := ensureLoopbackNoProxy(""); got != "localhost,127.0.0.1" {
		t.Fatalf("ensureLoopbackNoProxy('') = %q", got)
	}
	if got := ensureLoopbackNoProxy("corp.local, 127.0.0.1"); got != "corp.local,127.0.0.1,localhost" {
		t.Fatalf("ensureLoopbackNoProxy existing = %q", got)
	}

	quietEnv := networkExtraEnv([]string{"HTTPS_PROXY=http://127.0.0.1:7890"}, false)
	if lookupEnvFold(quietEnv, "GCM_INTERACTIVE") != "never" {
		t.Fatalf("expected GCM_INTERACTIVE=never for quiet fetch, got %v", quietEnv)
	}
	if got := lookupEnvFold(quietEnv, "NO_PROXY"); got != "localhost,127.0.0.1" {
		t.Fatalf("expected loopback NO_PROXY, got %q", got)
	}
	interactiveEnv := networkExtraEnv([]string{"PATH=/usr/bin"}, true)
	if len(interactiveEnv) != 0 {
		t.Fatalf("expected no extra env for interactive call without proxy, got %v", interactiveEnv)
	}

	// Preserves existing GIT_CONFIG_COUNT entries.
	base := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=user.name", "GIT_CONFIG_VALUE_0=Ada"}
	ghEnv := appendGitHubCredentialEnv(base, nil, "ghp_test_token_42")
	if lookupEnvFold(ghEnv, "GIT_CONFIG_COUNT") != "3" {
		t.Fatalf("expected GIT_CONFIG_COUNT=3, got %v", ghEnv)
	}
	if lookupEnvFold(ghEnv, "GIT_CONFIG_KEY_1") != "credential.https://github.com.helper" ||
		lookupEnvFold(ghEnv, "GIT_CONFIG_VALUE_1") != "" ||
		lookupEnvFold(ghEnv, "GIT_CONFIG_KEY_2") != "credential.https://github.com.helper" {
		t.Fatalf("unexpected credential helper env: %v", ghEnv)
	}

	// End-to-end verification with real `git credential fill` & `approve`.
	ctx := context.Background()
	c := New()
	globalCfg := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(globalCfg, []byte("[credential]\n\thelper = !echo GLOBAL_SHOULD_NOT_RUN >&2; exit 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	credEnv := append(appendGitHubCredentialEnv(nil, nil, "ghp_test_token_42"),
		"GIT_CONFIG_GLOBAL="+globalCfg,
		"GIT_CONFIG_SYSTEM="+os.DevNull,
	)
	out, stderr, err := c.runEnv(ctx, "", "protocol=https\nhost=github.com\n\n", credEnv, "credential", "fill")
	if err != nil {
		t.Fatalf("git credential fill for github.com failed: %v (stderr=%s)", err, stderr)
	}
	if got := string(out); got == "" || !containsAll(got, "username=x-access-token", "password=ghp_test_token_42") {
		t.Fatalf("unexpected github.com credential fill output: %q", got)
	}
	if _, stderr, err := c.runEnv(ctx, "", "protocol=https\nhost=github.com\nusername=x-access-token\npassword=ghp_test_token_42\n\n", credEnv, "credential", "approve"); err != nil {
		t.Fatalf("git credential approve failed: %v (stderr=%s)", err, stderr)
	}
	// Non-GitHub hosts must NOT receive the GitHub token.
	out, _, err = c.runEnv(ctx, "", "protocol=https\nhost=gitlab.com\n\n", credEnv, "credential", "fill")
	if err == nil || containsAll(string(out), "ghp_test_token_42") {
		t.Fatalf("expected gitlab.com not to use GitHub token, err=%v out=%q", err, out)
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}
