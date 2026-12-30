package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/internal/github"
)

func makeDemoRepo(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main")
	run("config", "user.name", "Ada Lovelace")
	run("config", "user.email", "ada@example.com")
	run("config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# "+name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-m", "Initial commit")
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	return dir
}

func waitUntil(t *testing.T, tt *ui.Tester, cond func() bool, desc string) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		tt.Advance(16 * time.Millisecond)
		if cond() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s; texts=%q", desc, tt.Texts())
}

func checkSignalHygiene(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
	if dm := tt.DisposedMemos(); len(dm) > 0 {
		t.Errorf("disposed memos: %v", dm)
	}
}

func TestWelcomeAndSettingsAndLocale(t *testing.T) {
	mygo.App.SetLocale("en")
	statePath := filepath.Join(t.TempDir(), "state.json")
	a := newApp(statePath, true)
	tt := ui.NewTester(a.view, 1280, 800)

	if !tt.HasText("No repositories yet") {
		t.Fatalf("expected welcome screen, got %q", tt.Texts())
	}

	// Default theme must be Frost ("frost").
	if a.themeName.Peek() != themeFrost {
		t.Fatalf("expected default theme %q, got %q", themeFrost, a.themeName.Peek())
	}

	// Open Settings and test switching across all 4 themes + Dark mode + Chinese.
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Appearance") {
		t.Fatalf("expected Settings dialog, got %q", tt.Texts())
	}
	for _, tc := range []struct {
		label string
		want  string
	}{
		{"Ink", themeInk},
		{"Graphite", themeGraphite},
		{"Grove", themeGrove},
		{"Frost", themeFrost},
		{"Ink", themeInk},
	} {
		if err := tt.Click(tc.label); err != nil {
			t.Fatalf("click theme %s: %v", tc.label, err)
		}
		if a.themeName.Peek() != tc.want {
			t.Fatalf("expected theme %s, got %s", tc.want, a.themeName.Peek())
		}
	}
	if err := tt.Click("Dark"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("简体中文"); err != nil {
		t.Fatal(err)
	}
	if a.locale.Peek() != "zh-Hans" {
		t.Fatalf("expected locale signal zh-Hans, got %q", a.locale.Peek())
	}
	// In standalone ui.Tester (without mygo.App.Run), apply locale via tt.SetLocale.
	tt.SetLocale("zh-Hans")
	if !tt.HasText("外观") || a.themeName.Peek() != themeInk || !a.isDarkPeek() {
		t.Fatalf("expected Chinese Ink dark, theme=%s dark=%v texts=%q", a.themeName.Peek(), a.isDarkPeek(), tt.Texts())
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	tt.SetLocale("en")
	tt.Advance(16 * time.Millisecond)

	checkSignalHygiene(t, tt)
}

func TestRepoSwitchCommitHistoryAndBranches(t *testing.T) {
	mygo.App.SetLocale("en")
	repoA := makeDemoRepo(t, "alpha")
	repoB := makeDemoRepo(t, "beta")
	if err := os.WriteFile(filepath.Join(repoA, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	statePath := filepath.Join(t.TempDir(), "state.json")
	a := newApp(statePath, true)
	tt := ui.NewTester(a.view, 1280, 800)

	if err := a.addRepoPath(repoA); err != nil {
		t.Fatal(err)
	}
	if err := a.addRepoPath(repoB); err != nil {
		t.Fatal(err)
	}

	tt.Advance(16 * time.Millisecond)
	// Switch back to alpha via the fixed sidebar.
	if err := tt.Click("alpha"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return a.activePath.Peek() == repoA && len(a.status.Peek().Files) == 1 && tt.HasText("main.go")
	}, "alpha status loaded with main.go")

	// Type a commit summary and commit.
	if err := tt.Click("Summary (required)"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Add main.go")
	if err := tt.Click("Commit to main"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return !a.busy.Peek() && len(a.status.Peek().Files) == 0 && tt.HasText("Undo")
	}, "commit completed and undo bar visible")

	// Switch to History and inspect the new commit.
	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return len(a.commits.Peek()) == 2 && tt.HasText("Add main.go")
	}, "history populated")

	// Switch back to Changes and undo the commit.
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return !a.busy.Peek() && len(a.status.Peek().Files) == 1
	}, "undo restored main.go")

	// Create a new branch via the Branch popover.
	if err := a.git.CreateBranch(context.Background(), repoA, "feat/sidebar", "", false); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Branches"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return tt.HasText("feat/sidebar")
	}, "branch popover lists feat/sidebar")

	// Open Add Repository dialog.
	a.branchPopOpen.Set(false)
	tt.Advance(16 * time.Millisecond)
	if err := tt.Click("Add repository"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Repository URL") {
		t.Fatalf("expected clone dialog, got %q", tt.Texts())
	}

	checkSignalHygiene(t, tt)
}

func makePNG(col color.RGBA, w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, col)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func TestPhase2Flows(t *testing.T) {
	mygo.App.SetLocale("en")
	ctx := context.Background()
	repo := makeDemoRepo(t, "phase2")

	// Seed multi-line file and a PNG image.
	notesPath := filepath.Join(repo, "notes.txt")
	_ = os.WriteFile(notesPath, []byte("one\ntwo\nthree\nfour\nfive\nsix\n"), 0o644)
	imgPath := filepath.Join(repo, "badge.png")
	_ = os.WriteFile(imgPath, makePNG(color.RGBA{220, 60, 40, 255}, 16, 16), 0o644)

	g := git.New()
	if err := g.CommitChanges(ctx, repo, "Add notes and badge", "", []git.ChangedFile{{Path: "notes.txt"}, {Path: "badge.png"}}, true, false, false); err != nil {
		t.Fatal(err)
	}

	// Create a second commit and a feature branch for compare & squash.
	_ = os.WriteFile(filepath.Join(repo, "extra.txt"), []byte("v1\n"), 0o644)
	_ = g.CommitChanges(ctx, repo, "Add extra", "", []git.ChangedFile{{Path: "extra.txt"}}, true, false, false)
	_ = g.CreateBranch(ctx, repo, "feat/compare", "", false)

	// Modify top & bottom of notes.txt and update PNG.
	_ = os.WriteFile(notesPath, []byte("ONE\ntwo\nthree\nfour\nfive\nSIX\n"), 0o644)
	_ = os.WriteFile(imgPath, makePNG(color.RGBA{40, 160, 90, 255}, 24, 24), 0o644)

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repo); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return len(a.status.Peek().Files) == 2 }, "two changes loaded")

	// Select badge.png and verify 2-up image diff renders.
	if err := tt.Click("badge.png"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return tt.HasText("Before") && tt.HasText("After")
	}, "2-up image diff visible")

	// Select notes.txt and stage only the first hunk.
	if err := tt.Click("notes.txt"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		d := a.workDiff.Peek()
		return d != nil && d.Path == "notes.txt" && !d.Image
	}, "notes.txt diff loaded")
	a.applyHunk(editor.DiffHunk{OldStart: 0, OldEnd: 1, NewStart: 0, NewEnd: 1}, "stage")
	waitUntil(t, tt, func() bool {
		return a.partialFiles.Peek()["notes.txt"] && tt.HasText("Staged") && tt.HasText("Unstaged")
	}, "notes.txt partially staged")

	// Stash everything, inspect in the collapsible Stashed changes panel, then drop.
	a.stashAll()
	waitUntil(t, tt, func() bool {
		return len(a.status.Peek().Files) == 0 && a.status.Peek().StashCount == 1 && tt.HasText("Stashed changes")
	}, "stash created and panel shown")
	a.selectStash("stash@{0}")
	waitUntil(t, tt, func() bool {
		return len(a.stashFiles.Peek()) == 2 && tt.HasText("Restore")
	}, "stash preview loaded")
	a.dropStashRef("stash@{0}")
	waitUntil(t, tt, func() bool {
		return a.status.Peek().StashCount == 0 && a.selectedStash.Peek() == ""
	}, "stash dropped")

	// Open History, create a tag on HEAD, and inspect Tags tab.
	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return len(a.commits.Peek()) == 3 }, "3 commits loaded")
	a.openNewTagDialog("HEAD")
	tt.Advance(16 * time.Millisecond)
	a.newTagName.Set("v0.2.0")
	a.submitCreateTag()
	waitUntil(t, tt, func() bool { return tt.HasText("v0.2.0") }, "tag pill shown in history")

	// Reorder top 2 commits on local-only branch.
	topHash := a.commits.Peek()[0].Hash
	if !a.canMoveCommit(topHash, +1) {
		t.Fatalf("expected top commit movable down on local branch")
	}
	a.moveCommit(topHash, +1)
	waitUntil(t, tt, func() bool {
		return !a.busy.Peek() && len(a.commits.Peek()) == 3 && a.commits.Peek()[0].Subject == "Add notes and badge"
	}, "commits reordered")

	// Multi-select top 2 commits and squash them.
	cs := a.commits.Peek()
	a.selectedCommits.Set(map[string]bool{cs[0].Hash: true, cs[1].Hash: true})
	tt.Advance(16 * time.Millisecond)
	if !tt.HasText("2 commits selected") {
		t.Fatalf("expected squash bar, texts=%q", tt.Texts())
	}
	a.openSquashDialog()
	tt.Advance(16 * time.Millisecond)
	a.squashSummary.Set("Combined work")
	a.submitSquash()
	waitUntil(t, tt, func() bool {
		return !a.busy.Peek() && len(a.commits.Peek()) == 2 && a.commits.Peek()[0].Subject == "Combined work"
	}, "commits squashed")

	// Compare with feat/compare.
	a.startCompare("feat/compare")
	waitUntil(t, tt, func() bool {
		return tt.HasText("Comparing with feat/compare") && len(a.compareBehind.Peek()) == 2
	}, "compare bar shows behind commits")
	a.clearCompare()
	tt.Advance(16 * time.Millisecond)

	// Repository settings dialog round-trip.
	a.openRepoSettings()
	waitUntil(t, tt, func() bool { return a.repoSettingsOpen.Peek() && tt.HasText("Repository settings") }, "repo settings opened")
	a.repoSettingsIgnore.Set("*.tmp")
	a.saveRepoSettings()
	waitUntil(t, tt, func() bool { return !a.repoSettingsOpen.Peek() }, "repo settings closed")

	checkSignalHygiene(t, tt)
}

func TestPhase3Flows(t *testing.T) {
	mygo.App.SetLocale("en")
	repo1 := makeDemoRepo(t, "one")
	repo2 := makeDemoRepo(t, "two")
	repo3 := makeDemoRepo(t, "three")
	nonRepo := t.TempDir()

	statePath := filepath.Join(t.TempDir(), "state.json")
	a := newApp(statePath, true)
	tt := ui.NewTester(a.view, 1280, 800)

	// Drop folders (mix of valid repos and a non-repo).
	a.handleDroppedFiles([]string{nonRepo, repo1, repo2, repo3})
	tt.Advance(16 * time.Millisecond)
	if len(a.repos.Peek()) != 3 {
		t.Fatalf("expected 3 repos after drop, got %d", len(a.repos.Peek()))
	}

	// Reorder three before one and assign groups.
	a.moveRepoBefore(repo3, repo1)
	a.openGroupDialog(repo2)
	tt.Advance(16 * time.Millisecond)
	a.groupDialogDraft.Set("Work")
	a.saveRepoGroup()
	tt.Advance(16 * time.Millisecond)
	if !tt.HasText("Work") || !tt.HasText("Other") {
		t.Fatalf("expected grouped sidebar sections, texts=%q", tt.Texts())
	}

	// Toggle auto-fetch interval and verify persistence round-trip.
	a.setAutoFetchMinutes(15)
	reloaded := newApp(statePath, true)
	if reloaded.autoFetchMinutes.Peek() != 15 {
		t.Fatalf("expected autoFetchMinutes=15, got %d", reloaded.autoFetchMinutes.Peek())
	}
	if r2 := reloaded.findRepo(repo2); r2 == nil || r2.group.Peek() != "Work" {
		t.Fatalf("expected repo2 group Work persisted, got %+v", r2)
	}

	// Command palette open & execute command.
	a.openCommandPalette()
	tt.Advance(16 * time.Millisecond)
	if !a.palette.Open.Peek() {
		t.Fatalf("expected command palette open")
	}
	a.runCommand("cmd:theme-graphite")
	a.palette.Open.Set(false)
	tt.Advance(16 * time.Millisecond)
	if a.themeName.Peek() != themeGraphite {
		t.Fatalf("expected graphite theme after command, got %q", a.themeName.Peek())
	}

	// PR preview dialog with Markdown body and CI checks.
	pr := github.PullRequest{
		Number:       42,
		Title:        "Add command palette",
		Body:         "## Summary\n\n- Added `Cmd+K` palette\n- Added CI checks",
		Draft:        true,
		Additions:    120,
		Deletions:    14,
		ChangedFiles: 4,
		UpdatedAt:    time.Now(),
	}
	pr.User.Login = "ada"
	pr.Head.Ref = "feat/palette"
	pr.Base.Ref = "main"
	a.prChecks.Set(map[int]*github.CheckSummary{
		42: {
			State: "success", Total: 2, Passed: 2,
			Checks: []github.CheckItem{
				{Name: "unit-tests", State: "success", Conclusion: "success"},
				{Name: "vet", State: "success", Conclusion: "success"},
			},
		},
	})
	a.openPRPreview(pr)
	tt.Advance(16 * time.Millisecond)
	if !tt.HasText("2/2 checks passed") || !tt.HasText("unit-tests") {
		t.Fatalf("expected PR preview checks, texts=%q", tt.Texts())
	}
	a.closePRPreview()

	// Device flow code card in Settings.
	a.settingsOpen.Set(true)
	a.deviceCode.Set(&github.DeviceCode{UserCode: "WXYZ-9876", VerificationURI: "https://github.com/login/device"})
	a.deviceBusy.Set(true)
	tt.Advance(16 * time.Millisecond)
	if !tt.HasText("WXYZ-9876") {
		t.Fatalf("expected device flow user code, texts=%q", tt.Texts())
	}
	a.cancelDeviceFlow()
	// Updates tab in Settings: manual check + auto-check / auto-download toggles.
	if err := tt.Click("Updates"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Check for updates") {
		t.Fatalf("expected Updates settings pane, texts=%q", tt.Texts())
	}
	if err := tt.Click("Automatically check for updates"); err != nil {
		t.Fatal(err)
	}
	if a.updateAutoCheck.Peek() {
		t.Fatalf("expected updateAutoCheck toggled off")
	}
	if err := tt.Click("Automatically download and install"); err != nil {
		t.Fatal(err)
	}
	if !a.updateAutoDownload.Peek() {
		t.Fatalf("expected updateAutoDownload toggled on")
	}
	if err := tt.Click("Check for updates"); err != nil {
		t.Fatal(err)
	}
	if a.updateLastCheck.Peek().IsZero() {
		t.Fatalf("expected manual check to update last check timestamp")
	}
	a.settingsOpen.Set(false)
	tt.Advance(16 * time.Millisecond)

	checkSignalHygiene(t, tt)
}

func TestAllFourThemesLightAndDark(t *testing.T) {
	mygo.App.SetLocale("en")
	repo := makeDemoRepo(t, "studio")
	_ = os.WriteFile(filepath.Join(repo, "app.go"), []byte("package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n"), 0o644)

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repo); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return len(a.status.Peek().Files) == 1 }, "app.go loaded")

	for _, th := range themeCatalog {
		for _, mode := range []string{"light", "dark"} {
			a.setThemeName(th)
			a.setAppearance(mode)
			tt.Advance(16 * time.Millisecond)
			if a.themeName.Peek() != th || a.isDarkPeek() != (mode == "dark") {
				t.Fatalf("theme/mode mismatch: got %s/%v, want %s/%s", a.themeName.Peek(), a.isDarkPeek(), th, mode)
			}
			// Verify Changes <-> History switching works cleanly under every theme layout.
			if err := tt.Click("History"); err != nil {
				t.Fatalf("%s/%s click History: %v", th, mode, err)
			}
			tt.Advance(16 * time.Millisecond)
			if err := tt.Click("Changes"); err != nil {
				t.Fatalf("%s/%s click Changes: %v", th, mode, err)
			}
			tt.Advance(16 * time.Millisecond)
		}
	}

	checkSignalHygiene(t, tt)
}

func TestEnsureDesktopPATH(t *testing.T) {
	if !isMac() {
		return
	}
	t.Setenv("PATH", "/usr/bin:/bin:/usr/sbin:/sbin")
	ensureDesktopPATH()
	got := os.Getenv("PATH")
	if _, err := os.Stat("/opt/homebrew/bin"); err == nil && !strings.Contains(got, "/opt/homebrew/bin") {
		t.Fatalf("expected /opt/homebrew/bin in PATH, got %q", got)
	}
	if _, err := os.Stat("/usr/local/bin"); err == nil && !strings.Contains(got, "/usr/local/bin") {
		t.Fatalf("expected /usr/local/bin in PATH, got %q", got)
	}
}

func TestWindowActivatedRefreshesInactiveRepoDirtyCount(t *testing.T) {
	mygo.App.SetLocale("en")
	repoA := makeDemoRepo(t, "alpha")
	repoB := makeDemoRepo(t, "beta")

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repoB); err != nil {
		t.Fatal(err)
	}
	if err := a.addRepoPath(repoA); err != nil {
		t.Fatal(err)
	}
	// repoA is active; repoB is inactive in the sidebar.
	itemB := a.findRepo(repoB)
	if itemB == nil {
		t.Fatal("expected repoB in sidebar")
	}
	if got := itemB.dirty.Peek(); got != 0 {
		t.Fatalf("initial repoB dirty = %d, want 0", got)
	}

	// Simulate an external edit in inactive repoB while app was minimized, then restore/focus.
	if err := os.WriteFile(filepath.Join(repoB, "new_file.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.onWindowActivated()
	waitUntil(t, tt, func() bool { return itemB.dirty.Peek() == 1 }, "inactive repoB dirty count updated to 1")

	// Wait for the background summary sweep to release its in-flight flag, then verify explicit refreshAll forces an immediate update.
	waitUntil(t, tt, func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return !a.summariesInFlight
	}, "summary sweep finished")

	if err := os.WriteFile(filepath.Join(repoB, "second_file.txt"), []byte("world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.refreshAll()
	waitUntil(t, tt, func() bool { return itemB.dirty.Peek() == 2 }, "explicit refreshAll updated repoB dirty count to 2")

	checkSignalHygiene(t, tt)
}

func TestCommitPrefixSuggestions(t *testing.T) {
	// 1. Verify matching rules.
	if got := commitPrefixMatches(""); len(got) != 0 {
		t.Fatalf("empty input matched %v", got)
	}
	if got := commitPrefixMatches("Fix"); len(got) != 0 {
		t.Fatalf("capitalized input matched %v", got)
	}
	if got := commitPrefixMatches("fix: "); len(got) != 0 {
		t.Fatalf("completed prefix matched %v", got)
	}
	if got := commitPrefixMatches("修复"); len(got) != 0 {
		t.Fatalf("Chinese input matched %v", got)
	}
	if got := commitPrefixMatches("f"); len(got) != 2 || got[0].key != "fix" || got[1].key != "feat" {
		t.Fatalf("matches for 'f' = %v, want [fix feat]", got)
	}
	if got := commitPrefixMatches("fi"); len(got) != 1 || got[0].key != "fix" {
		t.Fatalf("matches for 'fi' = %v, want [fix]", got)
	}

	// 2. Verify interactive keyboard (Down + Tab + continued typing + Esc) and click completion.
	mygo.App.SetLocale("en")
	repo := makeDemoRepo(t, "conv")
	_ = os.WriteFile(filepath.Join(repo, "app.go"), []byte("package main\n"), 0o644)

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repo); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return len(a.status.Peek().Files) == 1 }, "file loaded")

	if err := tt.Click("Summary (required)"); err != nil {
		t.Fatalf("focus commit-summary: %v", err)
	}
	tt.Type("f")
	tt.Advance(16 * time.Millisecond)

	if len(a.activeCommitHints()) != 2 {
		t.Fatalf("expected 2 hints for 'f', got %d", len(a.activeCommitHints()))
	}
	// Down moves to "feat", Tab accepts "feat: ", and continued typing appends after the space.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyTab)
	tt.Advance(16 * time.Millisecond)
	if got := a.commitSummary.Peek(); got != "feat: " {
		t.Fatalf("after Down+Tab, summary = %q, want %q", got, "feat: ")
	}
	if len(a.activeCommitHints()) != 0 {
		t.Fatalf("expected hints hidden after completion, got %d", len(a.activeCommitHints()))
	}
	tt.Type("login")
	tt.Advance(16 * time.Millisecond)
	if got := a.commitSummary.Peek(); got != "feat: login" {
		t.Fatalf("after continued typing, summary = %q, want %q", got, "feat: login")
	}

	// Esc dismisses hints for current prefix.
	a.commitSummary.Set("c")
	tt.Advance(16 * time.Millisecond)
	if len(a.activeCommitHints()) != 2 {
		t.Fatalf("expected 2 hints for 'c', got %d", len(a.activeCommitHints()))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(16 * time.Millisecond)
	if len(a.activeCommitHints()) != 0 {
		t.Fatalf("expected hints dismissed after Esc, got %d", len(a.activeCommitHints()))
	}

	// Mouse click accepts candidate and refocuses summary.
	a.commitSummary.Set("f")
	tt.Advance(16 * time.Millisecond)
	if err := tt.Click("fix:"); err != nil {
		t.Fatalf("click commit-hint:fix: %v", err)
	}
	tt.Advance(16 * time.Millisecond)
	if got := a.commitSummary.Peek(); got != "fix: " {
		t.Fatalf("after click hint, summary = %q, want %q", got, "fix: ")
	}

	// Plain Enter in summary must NOT commit (prevents accidental commits with IME Enter);
	// Cmd/Ctrl+Enter commits as indicated on the commit button.
	tt.Type("ime test")
	tt.Advance(16 * time.Millisecond)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(50 * time.Millisecond)
	if a.commitSummary.Peek() != "fix: ime test" || len(a.status.Peek().Files) != 1 {
		t.Fatalf("plain Enter unexpectedly committed: summary=%q files=%d", a.commitSummary.Peek(), len(a.status.Peek().Files))
	}
	tt.Key(primaryMod(), ui.KeyEnter)
	waitUntil(t, tt, func() bool { return !a.busy.Peek() && len(a.status.Peek().Files) == 0 }, "Cmd/Ctrl+Enter committed")

	checkSignalHygiene(t, tt)
}

func TestEmptyRemoteClonePublishAndPushUI(t *testing.T) {
	mygo.App.SetLocale("en")
	ctx := context.Background()
	gc := git.New()

	bareDir := filepath.Join(t.TempDir(), "origin.git")
	if out, err := exec.Command("git", "init", "--bare", bareDir).CombinedOutput(); err != nil {
		t.Fatalf("init bare: %v (%s)", err, out)
	}
	repoDir := filepath.Join(t.TempDir(), "website")
	if err := gc.Clone(ctx, bareDir, repoDir); err != nil {
		t.Fatalf("clone empty remote: %v", err)
	}
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	runGit("config", "user.name", "Ada Lovelace")
	runGit("config", "user.email", "ada@example.com")
	runGit("config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(repoDir, "index.html"), []byte("<h1>Hi</h1>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "index.html")
	runGit("commit", "-m", "feat: initial site")

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repoDir); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return a.status.Peek().NeedsPublish() }, "empty-remote clone detected as NeedsPublish")

	if !a.status.Peek().UpstreamGone {
		t.Fatalf("expected UpstreamGone=true, got %+v", a.status.Peek())
	}
	if got := a.syncLabel(); got != "Publish branch" {
		t.Fatalf("syncLabel() = %q, want %q", got, "Publish branch")
	}
	if !tt.HasText("Publish branch") {
		t.Fatalf("expected Publish branch button visible, texts=%q", tt.Texts())
	}

	// Overflow menu exposes explicit Fetch, Pull, and Push/Publish actions.
	a.morePopOpen.Set(true)
	tt.Advance(16 * time.Millisecond)
	if !tt.HasText("Fetch origin") || !tt.HasText("Pull origin") {
		t.Fatalf("expected Fetch origin and Pull origin in more menu, texts=%q", tt.Texts())
	}
	a.morePopOpen.Set(false)
	tt.Advance(16 * time.Millisecond)

	// Publishing via sync button pushes the branch and transitions to Fetch origin.
	a.runSync()
	waitUntil(t, tt, func() bool {
		st := a.status.Peek()
		return a.syncBusy.Peek() == "" && !st.NeedsPublish() && !st.UpstreamGone
	}, "branch published")
	if got := a.syncLabel(); got != "Fetch origin" {
		t.Fatalf("after publish, syncLabel() = %q, want %q", got, "Fetch origin")
	}

	// Making a second commit transitions both toolbar and clean pane to Push origin ↑1.
	if err := os.WriteFile(filepath.Join(repoDir, "index.html"), []byte("<h1>Hi v2</h1>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "index.html")
	runGit("commit", "-m", "feat: update site")
	a.refreshStatus(false)
	waitUntil(t, tt, func() bool { return a.status.Peek().Ahead == 1 }, "ahead == 1")
	if got := a.syncLabel(); got != "Push origin ↑1" {
		t.Fatalf("ahead syncLabel() = %q, want %q", got, "Push origin ↑1")
	}
	if !tt.HasText("Push origin ↑1") {
		t.Fatalf("expected Push origin ↑1 visible, texts=%q", tt.Texts())
	}

	checkSignalHygiene(t, tt)
}

func TestSidebarToggleAnimation(t *testing.T) {
	mygo.App.SetLocale("en")
	repo := makeDemoRepo(t, "anim-repo")
	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repo); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return a.status.Peek().Branch != "" }, "repo loaded")

	if a.sidebarOpen == nil {
		t.Fatalf("expected sidebarOpen animated value initialized")
	}
	if p := a.sidebarOpen.Peek(); p != 1 {
		t.Fatalf("initial sidebarOpen = %v, want 1", p)
	}
	openFilterBounds := a.filterRepoEl.Bounds()
	if openFilterBounds.W < 150 {
		t.Fatalf("expected open sidebar filter width >= 150, got %+v", openFilterBounds)
	}

	// Collapse sidebar and verify smooth intermediate progress before settling at 0,
	// without squishing inner sidebar content width.
	a.toggleSidebar()
	tt.Advance(80 * time.Millisecond)
	mid := a.sidebarOpen.Peek()
	if mid <= 0.05 || mid >= 0.95 {
		t.Fatalf("expected intermediate collapse progress at 80ms, got %v", mid)
	}
	midFilterBounds := a.filterRepoEl.Bounds()
	if midFilterBounds.W != openFilterBounds.W {
		t.Fatalf("sidebar inner content squished during animation: open=%+v mid=%+v", openFilterBounds, midFilterBounds)
	}
	if midFilterBounds.X >= openFilterBounds.X {
		t.Fatalf("expected sidebar inner content to slide left during collapse: open=%+v mid=%+v", openFilterBounds, midFilterBounds)
	}
	for i := 0; i < 40 && !a.sidebarOpen.Settled(); i++ {
		tt.Advance(16 * time.Millisecond)
	}
	if !a.sidebarOpen.Settled() || a.sidebarOpen.Peek() != 0 {
		t.Fatalf("expected sidebar settled closed, settled=%v val=%v", a.sidebarOpen.Settled(), a.sidebarOpen.Peek())
	}

	// Re-open, interrupt mid-flight back to closed, then open fully.
	a.toggleSidebar()
	tt.Advance(80 * time.Millisecond)
	reopenMid := a.sidebarOpen.Peek()
	if reopenMid <= 0.05 || reopenMid >= 0.95 {
		t.Fatalf("expected intermediate reopen progress at 80ms, got %v", reopenMid)
	}
	a.toggleSidebar() // reverse mid-flight
	tt.Advance(40 * time.Millisecond)
	a.toggleSidebar() // open again
	for i := 0; i < 50 && !a.sidebarOpen.Settled(); i++ {
		tt.Advance(16 * time.Millisecond)
	}
	if !a.sidebarOpen.Settled() || a.sidebarOpen.Peek() != 1 {
		t.Fatalf("expected sidebar settled open, settled=%v val=%v", a.sidebarOpen.Settled(), a.sidebarOpen.Peek())
	}

	checkSignalHygiene(t, tt)
}

func TestWindowsCustomCaptionControls(t *testing.T) {
	mygo.App.SetLocale("en")
	repo := makeDemoRepo(t, "win-ctrl")
	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	a.customWindowControls = true
	tt := ui.NewTester(a.view, 1280, 800)

	// Welcome screen (no repo yet) still exposes compact controls and Windows 11 snap target.
	for _, th := range []string{themeFrost, themeInk, themeGraphite, themeGrove} {
		a.setThemeName(th)
		tt.Advance(16 * time.Millisecond)
		r := tt.MaximizeButton()
		if r.W != 28 || r.H != 26 {
			t.Fatalf("welcome theme %s: MaximizeButton bounds = %+v, want 28x26", th, r)
		}
	}

	// Active repo across all four themes exposes compact 28x26 controls and live Restore state.
	if err := a.addRepoPath(repo); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return a.status.Peek().Branch != "" }, "repo loaded")
	for _, th := range []string{themeFrost, themeInk, themeGraphite, themeGrove} {
		a.setThemeName(th)
		tt.Advance(16 * time.Millisecond)
		r := tt.MaximizeButton()
		if r.W != 28 || r.H != 26 {
			t.Fatalf("workspace theme %s: MaximizeButton bounds = %+v, want 28x26", th, r)
		}
	}

	// Maximized state switches label to Restore; full-screen hides controls cleanly.
	a.windowMaximized.Set(true)
	tt.Advance(16 * time.Millisecond)
	if _, ok := tt.Find("Restore"); !ok {
		t.Fatalf("expected Restore button label when maximized")
	}
	a.windowFullScreen.Set(true)
	tt.Advance(16 * time.Millisecond)
	if r := tt.MaximizeButton(); r.W != 0 || r.H != 0 {
		t.Fatalf("expected MaximizeButton hidden in fullscreen, got %+v", r)
	}

	checkSignalHygiene(t, tt)
}

func TestHistoryUpdatesAfterExternalAndInternalCommits(t *testing.T) {
	mygo.App.SetLocale("en")
	ctx := context.Background()
	repo := makeDemoRepo(t, "hist-sync")
	g := git.New()

	// Seed 20 commits so the History list overflows the viewport height (58px * 20 > 800px).
	for i := 2; i <= 20; i++ {
		p := filepath.Join(repo, "log.txt")
		if err := os.WriteFile(p, []byte(fmt.Sprintf("step %d\n", i)), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := g.CommitChanges(ctx, repo, fmt.Sprintf("Commit %02d", i), "", []git.ChangedFile{{Path: "log.txt"}}, true, false, false); err != nil {
			t.Fatal(err)
		}
	}

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repo); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return a.statusLoaded.Peek() && len(a.commits.Peek()) == 20
	}, "initial 20 commits loaded")

	// Open History so the virtualized list mounts anchored at Commit 20 (top of viewport).
	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return tt.HasText("Commit 20") }, "Commit 20 visible in History")
	histList, ok := tt.Find("History")
	if !ok {
		t.Fatalf("expected History list element")
	}

	// 1) External commit while already on History: watcher/focus calls refreshStatus(false),
	// which must detect the HEAD change, refresh History, advance selection to the new HEAD,
	// AND keep the list at the top so the new commit is visible inside the viewport (not scrolled above).
	if err := os.WriteFile(filepath.Join(repo, "log.txt"), []byte("step 21\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := g.CommitChanges(ctx, repo, "External commit 21", "", []git.ChangedFile{{Path: "log.txt"}}, true, false, false); err != nil {
		t.Fatal(err)
	}
	a.refreshStatus(false)
	waitUntil(t, tt, func() bool {
		cs := a.commits.Peek()
		return len(cs) == 21 && cs[0].Subject == "External commit 21" && a.selectedCommit.Peek() == cs[0].Hash
	}, "external commit 21 synced into History and selected")
	tt.Advance(16 * time.Millisecond)
	row21, ok := tt.Find("External commit 21")
	if !ok {
		t.Fatalf("expected External commit 21 rendered in History, texts=%q", tt.Texts())
	}
	if row21.Y < histList.Y-1 {
		t.Fatalf("expected External commit 21 visible at top of History (listY=%.1f), got Y=%.1f", histList.Y, row21.Y)
	}

	// 2) Switch back to Changes, make another external commit, then click History directly
	// without waiting for refreshStatus: clicking History must always refresh even when commits is non-empty.
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(16 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(repo, "log.txt"), []byte("step 22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := g.CommitChanges(ctx, repo, "External commit 22", "", []git.ChangedFile{{Path: "log.txt"}}, true, false, false); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		cs := a.commits.Peek()
		return len(cs) == 22 && cs[0].Subject == "External commit 22" && a.selectedCommit.Peek() == cs[0].Hash && tt.HasText("External commit 22")
	}, "clicking History refreshed External commit 22")

	// 3) Commit inside Treen while Compare mode is active on History: both Compare Ahead
	// and normal History must reflect the newly created commit.
	if err := g.CreateBranch(ctx, repo, "base-snapshot", "", false); err != nil {
		t.Fatal(err)
	}
	a.startCompare("base-snapshot")
	waitUntil(t, tt, func() bool { return a.compareBranch.Peek() == "base-snapshot" && !a.compareLoading.Peek() }, "compare started")
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "log.txt"), []byte("step 23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.refreshStatus(false)
	waitUntil(t, tt, func() bool { return len(a.status.Peek().Files) == 1 }, "log.txt change detected")
	a.commitSummary.Set("Treen commit 23")
	a.commit()
	waitUntil(t, tt, func() bool {
		return !a.busy.Peek() && len(a.status.Peek().Files) == 0 && len(a.compareAhead.Peek()) == 1 && a.compareAhead.Peek()[0].Subject == "Treen commit 23"
	}, "compare ahead refreshed with Treen commit 23")
	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return tt.HasText("Treen commit 23") }, "Treen commit 23 visible in Compare History")
	a.clearCompare()
	waitUntil(t, tt, func() bool {
		cs := a.commits.Peek()
		return len(cs) == 23 && cs[0].Subject == "Treen commit 23" && tt.HasText("Treen commit 23")
	}, "Treen commit 23 visible in normal History")

	checkSignalHygiene(t, tt)
}

func TestUnbornRepoFirstCommitShowsInHistory(t *testing.T) {
	mygo.App.SetLocale("en")
	dir := filepath.Join(t.TempDir(), "unborn")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main")
	run("config", "user.name", "Ada Lovelace")
	run("config", "user.email", "ada@example.com")
	run("config", "commit.gpgsign", "false")
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(dir); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return a.statusLoaded.Peek() && a.status.Peek().Unborn }, "unborn repo loaded")

	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return tt.HasText("No commits yet") }, "empty history shown")

	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.refreshStatus(false)
	waitUntil(t, tt, func() bool { return len(a.status.Peek().Files) == 1 }, "hello.txt detected")
	a.commitSummary.Set("First commit")
	a.commit()
	waitUntil(t, tt, func() bool {
		return !a.busy.Peek() && !a.status.Peek().Unborn && len(a.commits.Peek()) == 1
	}, "first commit completed")

	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		cs := a.commits.Peek()
		return len(cs) == 1 && cs[0].Subject == "First commit" && a.selectedCommit.Peek() == cs[0].Hash && tt.HasText("First commit")
	}, "first commit shown and selected in History")

	checkSignalHygiene(t, tt)
}

func TestSelectedWorkingDiffRefreshesOnExternalEdit(t *testing.T) {
	mygo.App.SetLocale("en")
	repo := makeDemoRepo(t, "live-diff")
	readme := filepath.Join(repo, "README.md")
	if err := os.WriteFile(readme, []byte("# live-diff\nv1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repo); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		d := a.workDiff.Peek()
		return d != nil && d.Path == "README.md" && strings.Contains(d.NewText, "v1")
	}, "initial README.md diff loaded")

	keyV1 := a.workDiffKey.Peek()
	if keyV1 == "" {
		t.Fatalf("expected non-empty workDiffKey")
	}

	// 1) Touch a different file and return to Treen: status updates, but README.md's
	// diff key stays stable (no spurious diff rebuild / scroll reset when unchanged).
	if err := os.WriteFile(filepath.Join(repo, "other.txt"), []byte("unrelated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.onWindowActivated()
	waitUntil(t, tt, func() bool { return len(a.status.Peek().Files) == 2 }, "other.txt detected")
	// Pump a few frames so any background diff check completes.
	for i := 0; i < 10; i++ {
		tt.Advance(16 * time.Millisecond)
	}
	if got := a.workDiffKey.Peek(); got != keyV1 {
		t.Fatalf("expected workDiffKey unchanged when selected file did not change: got %q, want %q", got, keyV1)
	}

	// 2) Edit the currently selected file externally and refocus Treen (onWindowActivated / watcher).
	if err := os.WriteFile(readme, []byte("# live-diff\nv2\nextra line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.onWindowActivated()
	waitUntil(t, tt, func() bool {
		d := a.workDiff.Peek()
		return d != nil && strings.Contains(d.NewText, "extra line") && d.Additions == 2 && a.workDiffKey.Peek() != keyV1
	}, "README.md diff refreshed after external edit and focus")

	// 3) Edit again and click the already-selected file row.
	if err := os.WriteFile(readme, []byte("# live-diff\nv3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("README.md"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		d := a.workDiff.Peek()
		return d != nil && strings.Contains(d.NewText, "v3")
	}, "clicking selected file refreshed diff to v3")

	// 4) Switch to History, edit file externally, then switch back to Changes.
	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(16 * time.Millisecond)
	if err := os.WriteFile(readme, []byte("# live-diff\nv4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		d := a.workDiff.Peek()
		return d != nil && strings.Contains(d.NewText, "v4")
	}, "switching back to Changes refreshed diff to v4")

	checkSignalHygiene(t, tt)
}

func TestCloneDialogPreservesAndRemembersLocalPath(t *testing.T) {
	mygo.App.SetLocale("en")
	statePath := filepath.Join(t.TempDir(), "state.json")
	customDir := filepath.Join(t.TempDir(), "work-projects")
	customDir2 := filepath.Join(t.TempDir(), "oss-projects")
	manualDir := filepath.Join(t.TempDir(), "manual-dir")
	for _, d := range []string{customDir, customDir2, manualDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	a := newApp(statePath, true)
	a.ghUser.Set(&github.User{Login: "octocat"})
	a.ghRepos.Set([]github.Repository{
		{ID: 1, Name: "alpha", FullName: "octocat/alpha", CloneURL: "https://github.com/octocat/alpha.git"},
		{ID: 2, Name: "beta", FullName: "octocat/beta", CloneURL: "https://github.com/octocat/beta.git"},
	})
	a.cloneSubTab.Set(1) // GitHub tab
	tt := ui.NewTester(a.view, 1280, 800)

	a.openAddDialog(addTabClone)
	tt.Advance(16 * time.Millisecond)

	// 1) Pick a custom local folder BEFORE selecting a GitHub repo.
	a.pickCloneBaseDir(customDir)
	tt.Advance(16 * time.Millisecond)
	if got := a.cloneDest.Peek(); got != customDir {
		t.Fatalf("after picking base dir before repo: cloneDest = %q, want %q", got, customDir)
	}
	if got := a.cloneDir.Peek(); got != customDir {
		t.Fatalf("cloneDir not updated: got %q, want %q", got, customDir)
	}

	// 2) Click GitHub repo "alpha": must append to customDir instead of reverting to default clone dir.
	if err := tt.Click("octocat/alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(16 * time.Millisecond)
	wantAlpha := filepath.Join(customDir, "alpha")
	if got := a.cloneDest.Peek(); got != wantAlpha {
		t.Fatalf("after picking octocat/alpha: cloneDest = %q, want %q", got, wantAlpha)
	}

	// 3) Switch to another GitHub repo "beta": replaces repo suffix cleanly under customDir.
	if err := tt.Click("octocat/beta"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(16 * time.Millisecond)
	wantBeta := filepath.Join(customDir, "beta")
	if got := a.cloneDest.Peek(); got != wantBeta {
		t.Fatalf("after switching to octocat/beta: cloneDest = %q, want %q", got, wantBeta)
	}

	// 4) Pick a new base dir AFTER a repo is selected: updates both cloneDest and remembered cloneDir.
	a.pickCloneBaseDir(customDir2)
	tt.Advance(16 * time.Millisecond)
	wantBeta2 := filepath.Join(customDir2, "beta")
	if got := a.cloneDest.Peek(); got != wantBeta2 {
		t.Fatalf("after picking customDir2 with beta selected: cloneDest = %q, want %q", got, wantBeta2)
	}
	if got := a.cloneDir.Peek(); got != customDir2 {
		t.Fatalf("after picking customDir2: cloneDir = %q, want %q", got, customDir2)
	}
	// Browse start dir for non-existent customDir2/beta walks up to existing customDir2.
	if got := a.resolveBrowseStartDir(wantBeta2); got != customDir2 {
		t.Fatalf("resolveBrowseStartDir(%q) = %q, want %q", wantBeta2, got, customDir2)
	}

	// 5) Picking a folder already named "beta" does not double-nest beta/beta.
	a.pickCloneBaseDir(wantBeta2)
	if got := a.cloneDest.Peek(); got != wantBeta2 {
		t.Fatalf("double-nested path: got %q, want %q", got, wantBeta2)
	}
	if got := a.cloneDir.Peek(); got != customDir2 {
		t.Fatalf("expected parent dir remembered as cloneDir: got %q, want %q", got, customDir2)
	}

	// 6) Manually typing a path in cloneDest is also respected when clicking a GitHub repo.
	a.cloneDest.Set(manualDir)
	if err := tt.Click("octocat/alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(16 * time.Millisecond)
	if got, want := a.cloneDest.Peek(), filepath.Join(manualDir, "alpha"); got != want {
		t.Fatalf("after manual path + clicking alpha: cloneDest = %q, want %q", got, want)
	}

	// 7) Persisted remembered path survives app restart and is used on next openAddDialog.
	a2 := newApp(statePath, true)
	a2.openAddDialog(addTabClone)
	if got := a2.cloneDest.Peek(); got != customDir2 {
		t.Fatalf("after restart: cloneDest = %q, want remembered %q", got, customDir2)
	}
	if got := a2.createParent.Peek(); got != customDir2 {
		t.Fatalf("after restart: createParent = %q, want remembered %q", got, customDir2)
	}

	checkSignalHygiene(t, tt)
}

func TestResourceOptimizationAndIdleTrim(t *testing.T) {
	mygo.App.SetLocale("en")
	ctx := context.Background()
	repo := makeDemoRepo(t, "res-opt")
	imgPath := filepath.Join(repo, "pic.png")
	if err := os.WriteFile(imgPath, makePNG(color.RGBA{200, 50, 40, 255}, 24, 24), 0o644); err != nil {
		t.Fatal(err)
	}
	g := git.New()
	if err := g.CommitChanges(ctx, repo, "Add pic", "", []git.ChangedFile{{Path: "pic.png"}}, true, false, false); err != nil {
		t.Fatal(err)
	}
	// Modify pic.png and README.md so we have both an image diff and a text diff.
	if err := os.WriteFile(imgPath, makePNG(color.RGBA{40, 180, 90, 255}, 24, 24), 0o644); err != nil {
		t.Fatal(err)
	}
	readme := filepath.Join(repo, "README.md")
	if err := os.WriteFile(readme, []byte("# res-opt\nchanged\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := newApp(filepath.Join(t.TempDir(), "state.json"), true)
	tt := ui.NewTester(a.view, 1280, 800)
	if err := a.addRepoPath(repo); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool { return len(a.status.Peek().Files) == 2 && a.workDiff.Peek() != nil }, "changes loaded")

	// 1) Selecting an image decodes it into workImgOld/workImgNew and frees raw OldBytes/NewBytes.
	if err := tt.Click("pic.png"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		d := a.workDiff.Peek()
		return d != nil && d.Path == "pic.png" && d.Image && a.workImgOld.Peek() != nil && a.workImgNew.Peek() != nil
	}, "image diff decoded")
	imgDiff := a.workDiff.Peek()
	if len(imgDiff.OldBytes) != 0 || len(imgDiff.NewBytes) != 0 {
		t.Fatalf("expected raw image bytes released after decode, got old=%d new=%d", len(imgDiff.OldBytes), len(imgDiff.NewBytes))
	}
	if imgDiff.OldHash == ([32]byte{}) || imgDiff.NewHash == ([32]byte{}) || imgDiff.OldHash == imgDiff.NewHash {
		t.Fatalf("expected distinct non-zero SHA-256 hashes retained for image diff")
	}
	// Toggling diff layout must preserve already-decoded image previews.
	a.setDiffLayout("split")
	tt.Advance(16 * time.Millisecond)
	if a.workImgOld.Peek() == nil || a.workImgNew.Peek() == nil {
		t.Fatalf("expected decoded image previews preserved across diff layout change")
	}

	// 2) Switching to History releases working diff caches and loads commit diff on demand;
	// switching back to Changes releases history diff caches and reloads working diff.
	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return a.workDiff.Peek() == nil && a.workImgNew.Peek() == nil && len(a.commitFiles.Peek()) > 0
	}, "history tab released working diff and loaded commit files")

	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		return a.histDiff.Peek() == nil && len(a.commitFiles.Peek()) == 0 && a.workDiff.Peek() != nil
	}, "changes tab released history diff and reloaded working diff")

	// 3) Fast-path stat skip avoids re-running WorkingDiffScoped when file + index are >2s old and unchanged.
	if err := tt.Click("README.md"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, tt, func() bool {
		d := a.workDiff.Peek()
		return d != nil && d.Path == "README.md"
	}, "README.md diff loaded")
	past := time.Now().Add(-5 * time.Second)
	_ = os.Chtimes(readme, past, past)
	_ = os.Chtimes(filepath.Join(repo, ".git", "index"), past, past)
	// First refresh records the >2s stamp; second refresh hits the fast-path without incrementing diffGen.
	a.refreshStatus(false)
	waitUntil(t, tt, func() bool { return a.lastWorkDiffStamp.path == "README.md" && a.lastWorkDiffStamp.fileModNano == past.UnixNano() }, "stamp recorded")
	genBefore := a.diffGen.Load()
	f, ok := a.currentWorkingFilePeek()
	if !ok {
		t.Fatalf("expected README.md selected")
	}
	a.loadWorkingDiffMode(f, false, false)
	if got := a.diffGen.Load(); got != genBefore {
		t.Fatalf("expected stat fast-path to skip WorkingDiffScoped: diffGen %d -> %d", genBefore, got)
	}

	// 4) Window hidden trims transient caches (ghRepos, prs) and sets windowHidden; showing restores cleanly.
	a.ghRepos.Set([]github.Repository{{ID: 1, Name: "demo", FullName: "u/demo"}})
	a.prs.Set([]github.PullRequest{{Number: 1, Title: "Test PR"}})
	a.onWindowHidden()
	tt.Advance(16 * time.Millisecond)
	if !a.windowHidden.Load() {
		t.Fatalf("expected windowHidden true after onWindowHidden")
	}
	if len(a.ghRepos.Peek()) != 0 || len(a.prs.Peek()) != 0 {
		t.Fatalf("expected transient GitHub caches trimmed when hidden: ghRepos=%d prs=%d", len(a.ghRepos.Peek()), len(a.prs.Peek()))
	}
	a.dirtyWhileHidden.Store(true)
	a.onWindowShown()
	tt.Advance(16 * time.Millisecond)
	if a.windowHidden.Load() || a.dirtyWhileHidden.Load() {
		t.Fatalf("expected windowHidden and dirtyWhileHidden cleared after onWindowShown")
	}

	checkSignalHygiene(t, tt)
}
