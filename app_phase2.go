package main

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/locales"
)

// --- Diff scope, hunk/line staging & discarding ---

func defaultScopeForFile(f git.ChangedFile) git.DiffScope {
	if f.Conflicted {
		return git.ScopeAll
	}
	if f.Staged && !f.Unstaged {
		return git.ScopeStaged
	}
	return git.ScopeUnstaged
}

func normalizeScopeForFile(f git.ChangedFile, scope git.DiffScope) git.DiffScope {
	if f.Conflicted {
		return git.ScopeAll
	}
	if f.PartiallyStaged() {
		if scope == git.ScopeAll || scope == git.ScopeStaged || scope == git.ScopeUnstaged {
			return scope
		}
		return git.ScopeUnstaged
	}
	return defaultScopeForFile(f)
}

func (a *app) currentWorkingFile() (git.ChangedFile, bool) {
	sel := a.selectedFile.Get()
	for _, f := range a.status.Get().Files {
		if f.Path == sel {
			return f, true
		}
	}
	return git.ChangedFile{}, false
}

func (a *app) currentWorkingFilePeek() (git.ChangedFile, bool) {
	sel := a.selectedFile.Peek()
	for _, f := range a.status.Peek().Files {
		if f.Path == sel {
			return f, true
		}
	}
	return git.ChangedFile{}, false
}

func (a *app) setDiffScope(scope git.DiffScope) {
	if a.diffScope.Peek() == scope {
		return
	}
	a.diffScope.Set(scope)
	if f, ok := a.currentWorkingFilePeek(); ok {
		a.loadWorkingDiff(f, a.status.Peek().Unborn)
	}
}

func (a *app) fileCheckState(filePath string) int {
	if a.partialFiles.Get()[filePath] {
		return 2
	}
	if a.checked.Get()[filePath] {
		return 1
	}
	return 0
}

func (a *app) allFilesCheckState() int {
	files := a.status.Get().Files
	if len(files) == 0 {
		return 0
	}
	m := a.checked.Get()
	p := a.partialFiles.Get()
	full := 0
	any := false
	for _, f := range files {
		if p[f.Path] {
			any = true
			continue
		}
		if m[f.Path] {
			full++
			any = true
		}
	}
	switch {
	case !any:
		return 0
	case full == len(files):
		return 1
	default:
		return 2
	}
}

func (a *app) attachWorkingDiffInteractions(ds *editor.DiffState, d *git.FileDiff) {
	f, ok := a.currentWorkingFilePeek()
	if !ok || f.Conflicted {
		return
	}
	scope := d.Scope
	canStage := scope == git.ScopeUnstaged && !f.Conflicted
	canUnstage := scope == git.ScopeStaged && !f.Conflicted
	canDiscard := (scope == git.ScopeUnstaged || scope == git.ScopeAll) && f.Status != git.StatusDeleted

	if canStage || canUnstage || canDiscard {
		ds.LineSelection = true
		ds.OnLineSelection = func(r editor.DiffLineRange) {
			if sel, active := ds.SelectedLines(); active {
				a.selectedLineRange.Set(sel)
				a.hasLineSelection.Set(true)
			} else {
				a.selectedLineRange.Set(editor.DiffLineRange{})
				a.hasLineSelection.Set(false)
			}
		}

		ds.HunkActions = true
		ds.RenderHunkActions = func(bar ui.Element, ha *editor.DiffHunkActions) {
			hunk := ha.Hunk
			bar.Style(
				s.Direction(s.Horizontal),
				s.Gap(4),
				s.Padding(2, 4),
				s.Radius(6),
				s.Align(s.Center),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color { return a.pal().hair }),
				s.Background(func() s.Color { return a.pal().sheet }),
			).Children(func() {
				if canStage {
					ui.Button("").
						Style(
							stGhostBtn,
							s.Height(21),
							s.Padding(0, 7),
							s.Radius(4),
							s.FontSize(11),
							s.FontWeight(s.Medium),
							s.TextColor(s.Palette.Success),
						).
						OnClick(func() { a.applyHunk(hunk, "stage") }).
						Children(func() { ui.Text(locales.StageHunk).Style(s.NoWrap(true)) })
				}
				if canUnstage {
					ui.Button("").
						Style(
							stGhostBtn,
							s.Height(21),
							s.Padding(0, 7),
							s.Radius(4),
							s.FontSize(11),
							s.FontWeight(s.Medium),
							s.TextColor(s.Palette.Warning),
						).
						OnClick(func() { a.applyHunk(hunk, "unstage") }).
						Children(func() { ui.Text(locales.UnstageHunk).Style(s.NoWrap(true)) })
				}
				if canDiscard {
					ui.Button("").
						Style(
							stDangerGhost,
							s.Height(21),
							s.Padding(0, 7),
							s.Radius(4),
							s.FontSize(11),
						).
						OnClick(func() { a.applyHunk(hunk, "discard") }).
						Children(func() { ui.Text(locales.DiscardHunk).Style(s.NoWrap(true)) })
				}
			})
		}
	}
}

func (a *app) clearLineSelection() {
	if a.workDiffState != nil {
		a.workDiffState.SetSelectedLines(editor.DiffLineRange{}, false)
	}
	a.hasLineSelection.Set(false)
	a.selectedLineRange.Set(editor.DiffLineRange{})
}

func (a *app) applyHunk(h editor.DiffHunk, kind string) {
	d := a.workDiff.Peek()
	dir := a.activePath.Peek()
	if d == nil || dir == "" || a.busy.Peek() {
		return
	}
	lh := git.LineHunk{OldStart: h.OldStart, OldEnd: h.OldEnd, NewStart: h.NewStart, NewEnd: h.NewEnd}
	var target string
	switch kind {
	case "stage":
		target = git.SpliceHunk(d.OldText, d.NewText, lh)
	case "unstage", "discard":
		target = git.RevertHunk(d.OldText, d.NewText, lh)
	default:
		return
	}
	a.commitPatchTarget(d, kind, target)
}

func (a *app) applySelectedLines(kind string) {
	d := a.workDiff.Peek()
	dir := a.activePath.Peek()
	if d == nil || dir == "" || a.busy.Peek() || !a.hasLineSelection.Peek() || a.workDiffState == nil {
		return
	}
	sel := a.selectedLineRange.Peek()
	rawHunks := a.workDiffState.Hunks()
	hunks := make([]git.LineHunk, len(rawHunks))
	for i, h := range rawHunks {
		hunks[i] = git.LineHunk{OldStart: h.OldStart, OldEnd: h.OldEnd, NewStart: h.NewStart, NewEnd: h.NewEnd}
	}
	isNew := sel.Side == editor.DiffNew
	var target string
	var changed bool
	switch kind {
	case "stage":
		target, changed = git.SpliceSelectedLines(d.OldText, d.NewText, hunks, isNew, sel.Start, sel.End)
	case "unstage", "discard":
		target, changed = git.RevertSelectedLines(d.OldText, d.NewText, hunks, isNew, sel.Start, sel.End)
	}
	if !changed {
		a.clearLineSelection()
		return
	}
	a.commitPatchTarget(d, kind, target)
}

func (a *app) commitPatchTarget(d *git.FileDiff, kind, target string) {
	dir := a.activePath.Peek()
	unborn := a.status.Peek().Unborn
	isNewFile := d.Status == git.StatusAdded || d.Status == git.StatusUntracked || unborn

	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		switch kind {
		case "stage":
			err = a.git.StageBlob(ctx, dir, d.Path, target, false, unborn)
		case "unstage":
			err = a.git.StageBlob(ctx, dir, d.Path, target, isNewFile, unborn)
		case "discard":
			err = git.WriteWorkingFile(dir, d.Path, target)
		}
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.hasLineSelection.Set(false)
			switch kind {
			case "stage":
				a.toast(locales.HunkStaged())
			case "unstage":
				a.toast(locales.HunkUnstaged())
			case "discard":
				a.toast(locales.HunkDiscarded())
			}
			a.refreshStatus(true)
		})
	}()
}

func (a *app) stageWholeFile(f git.ChangedFile) {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.StageFile(ctx, dir, f.Path, f.OldPath)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.refreshStatus(true)
		})
	}()
}

func (a *app) unstageWholeFile(f git.ChangedFile) {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	unborn := a.status.Peek().Unborn
	a.busy.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.UnstageFile(ctx, dir, f.Path, f.OldPath, unborn)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.refreshStatus(true)
		})
	}()
}

// --- Image decoding ---

func decodeDiffImage(data []byte) *decodedImage {
	if len(data) == 0 {
		return nil
	}
	src, err := ui.DecodeImage(data)
	if err != nil {
		return &decodedImage{size: int64(len(data))}
	}
	w, h := ui.ImageSize(src)
	return &decodedImage{
		src:    src,
		width:  int(w),
		height: int(h),
		size:   int64(len(data)),
		valid:  true,
	}
}

// --- Stash inspector ---

func (a *app) reconcileSelectedStash(stashes []git.StashEntry) {
	cur := a.selectedStash.Peek()
	if cur == "" {
		return
	}
	for _, st := range stashes {
		if st.Ref == cur {
			return
		}
	}
	a.closeStashView()
}

func (a *app) currentStashEntry() *git.StashEntry {
	ref := a.selectedStash.Get()
	for _, st := range a.status.Get().Stashes {
		if st.Ref == ref {
			cp := st
			return &cp
		}
	}
	return nil
}

func (a *app) selectStash(ref string) {
	dir := a.activePath.Peek()
	if dir == "" || ref == "" {
		return
	}
	a.selectedStash.Set(ref)
	a.stashFiles.Set(nil)
	a.selectedSFile.Set("")
	a.stashDiff.Set(nil)
	a.stashDiffKey.Set("")
	a.stashDiffState = nil
	a.stashDiffErr.Set("")
	a.stashImgOld.Set(nil)
	a.stashImgNew.Set(nil)

	gen := a.stashGen.Add(1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		files, err := a.git.StashFiles(ctx, dir, ref)
		a.post(func() {
			if gen != a.stashGen.Load() || a.selectedStash.Peek() != ref {
				return
			}
			if err != nil {
				a.stashDiffErr.Set(err.Error())
				return
			}
			a.stashFiles.Set(files)
			if len(files) > 0 {
				a.selectStashFile(ref, files[0])
			}
		})
	}()
}

func (a *app) selectStashFile(ref string, f git.ChangedFile) {
	dir := a.activePath.Peek()
	if dir == "" || ref == "" {
		return
	}
	a.selectedSFile.Set(f.Path)
	a.stashDiffErr.Set("")
	gen := a.stashGen.Add(1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		d, err := a.git.StashFileDiff(ctx, dir, ref, f)
		a.post(func() {
			if gen != a.stashGen.Load() || a.selectedStash.Peek() != ref {
				return
			}
			if err != nil {
				a.stashDiffErr.Set(err.Error())
				return
			}
			a.stashDiff.Set(d)
			a.rebuildStashDiffKey()
		})
	}()
}

func (a *app) rebuildStashDiffKey() {
	d := a.stashDiff.Peek()
	if d == nil || d.Binary || d.TooLarge {
		a.stashDiffState = nil
		a.stashDiffKey.Set("")
		a.stashImgOld.Set(nil)
		a.stashImgNew.Set(nil)
		return
	}
	if d.Image {
		a.stashDiffState = nil
		a.stashDiffKey.Set("")
		if len(d.OldBytes) > 0 || len(d.NewBytes) > 0 {
			a.stashImgOld.Set(decodeDiffImage(d.OldBytes))
			a.stashImgNew.Set(decodeDiffImage(d.NewBytes))
			d.OldBytes = nil
			d.NewBytes = nil
		}
		return
	}
	a.stashImgOld.Set(nil)
	a.stashImgNew.Set(nil)
	a.stashDiffState = a.newDiffState(d.Path, d.OldText, d.NewText)
	rev := a.stashDiffRev.Add(1)
	a.stashDiffKey.Set(fmt.Sprintf("s:%d:%s:%s", rev, a.diffLayout.Peek(), d.Path))
}

func (a *app) closeStashView() {
	a.selectedStash.Set("")
	a.stashFiles.Set(nil)
	a.selectedSFile.Set("")
	a.stashDiff.Set(nil)
	a.stashDiffKey.Set("")
	a.stashDiffState = nil
	a.stashImgOld.Set(nil)
	a.stashImgNew.Set(nil)
}

func (a *app) popStashRef(ref string) {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := a.git.StashPop(ctx, dir, ref)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				a.refreshStatus(true)
				return
			}
			a.closeStashView()
			a.toast(locales.StashPopped())
			a.refreshStatus(true)
		})
	}()
}

func (a *app) applyStashRef(ref string) {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := a.git.StashApply(ctx, dir, ref)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				a.refreshStatus(true)
				return
			}
			a.closeStashView()
			a.toast(locales.StashApplied())
			a.refreshStatus(true)
		})
	}()
}

func (a *app) dropStashRef(ref string) {
	dir := a.activePath.Peek()
	if dir == "" || ref == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.StashDrop(ctx, dir, ref)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			if a.selectedStash.Peek() == ref {
				a.closeStashView()
			}
			a.toast(locales.StashDropped())
			a.refreshStatus(false)
		})
	}()
}

// --- Conflicts & multi-step state (merge/rebase/cherry-pick/revert) ---

func (a *app) continueState() {
	dir := a.activePath.Peek()
	state := a.status.Peek().State
	if dir == "" || state == git.StateNormal || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := a.git.ContinueState(ctx, dir, state)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				a.refreshStatus(true)
				return
			}
			a.toast(locales.OpContinued())
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshBranches()
		})
	}()
}

func (a *app) abortState() {
	dir := a.activePath.Peek()
	state := a.status.Peek().State
	if dir == "" || state == git.StateNormal || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := a.git.AbortState(ctx, dir, state)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.OpAborted())
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshBranches()
		})
	}()
}

func (a *app) resolveConflict(relPath, side string) {
	dir := a.activePath.Peek()
	if dir == "" || relPath == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.ResolveConflict(ctx, dir, relPath, side)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.ConflictResolved(path.Base(relPath)))
			a.refreshStatus(true)
		})
	}()
}

// --- Rebase, multi-select, Squash & Reorder ---

func (a *app) rebaseBranch(onto string) {
	dir := a.activePath.Peek()
	if dir == "" || onto == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	a.branchPopOpen.Set(false)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := a.git.Rebase(ctx, dir, onto)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				a.refreshStatus(true)
				return
			}
			a.toast(locales.RebasedOnto(onto))
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshCompareIfActive()
		})
	}()
}

func (a *app) visibleCommits() []git.Commit {
	if a.compareBranch.Get() != "" {
		if a.compareTab.Get() == 0 {
			return a.compareBehind.Get()
		}
		return a.compareAhead.Get()
	}
	return a.commits.Get()
}

func (a *app) clickCommit(c git.Commit, mods ui.Modifiers) {
	// Multi-select is only active on unfiltered, non-compared normal History.
	if a.compareBranch.Peek() != "" || strings.TrimSpace(a.commitFilter.Peek()) != "" {
		a.selectedCommits.Set(map[string]bool{c.Hash: true})
		a.commitAnchor = c.Hash
		a.selectCommit(c.Hash)
		return
	}
	list := a.commits.Peek()
	mod := primaryMod()

	switch {
	case (mods & ui.Shift) != 0:
		anchor := a.commitAnchor
		if anchor == "" {
			anchor = a.selectedCommit.Peek()
		}
		i0, i1 := -1, -1
		for i, it := range list {
			if it.Hash == anchor {
				i0 = i
			}
			if it.Hash == c.Hash {
				i1 = i
			}
		}
		if i0 >= 0 && i1 >= 0 {
			if i0 > i1 {
				i0, i1 = i1, i0
			}
			next := make(map[string]bool, i1-i0+1)
			for i := i0; i <= i1; i++ {
				next[list[i].Hash] = true
			}
			a.selectedCommits.Set(next)
			a.selectCommit(c.Hash)
			return
		}
	case (mods & mod) != 0:
		cur := a.selectedCommits.Peek()
		next := make(map[string]bool, len(cur)+1)
		for k, v := range cur {
			if v {
				next[k] = true
			}
		}
		if next[c.Hash] && len(next) > 1 {
			delete(next, c.Hash)
		} else {
			next[c.Hash] = true
			a.commitAnchor = c.Hash
			a.selectCommit(c.Hash)
		}
		a.selectedCommits.Set(next)
		return
	}

	a.selectedCommits.Set(map[string]bool{c.Hash: true})
	a.commitAnchor = c.Hash
	a.selectCommit(c.Hash)
}

func (a *app) clearCommitSelection() {
	if cur := a.selectedCommit.Peek(); cur != "" {
		a.selectedCommits.Set(map[string]bool{cur: true})
		a.commitAnchor = cur
	} else {
		a.selectedCommits.Set(map[string]bool{})
	}
}

func (a *app) selectedCommitCount() int {
	n := 0
	for _, v := range a.selectedCommits.Get() {
		if v {
			n++
		}
	}
	return n
}

// squashRange validates whether the currently selected commits form a contiguous
// span of >= 2 non-merge commits in a.commits (newest-first). Returns slices in
// oldest-to-newest order for git.SquashCommits.
func (a *app) squashRange() (oldestToNewest []string, aboveOldestToNewest []string, chosen []git.Commit, ok bool) {
	if a.compareBranch.Get() != "" || strings.TrimSpace(a.commitFilter.Get()) != "" {
		return nil, nil, nil, false
	}
	sel := a.selectedCommits.Get()
	list := a.commits.Get()
	first, last, count := -1, -1, 0
	for i, c := range list {
		if !sel[c.Hash] {
			continue
		}
		if len(c.Parents) > 1 {
			return nil, nil, nil, false
		}
		if first == -1 {
			first = i
		}
		last = i
		count++
	}
	if count < 2 || last-first+1 != count {
		return nil, nil, nil, false
	}
	oldestToNewest = make([]string, 0, count)
	chosen = make([]git.Commit, 0, count)
	for i := last; i >= first; i-- {
		oldestToNewest = append(oldestToNewest, list[i].Hash)
		chosen = append(chosen, list[i])
	}
	if first > 0 {
		aboveOldestToNewest = make([]string, 0, first)
		for i := first - 1; i >= 0; i-- {
			if len(list[i].Parents) > 1 {
				return nil, nil, nil, false
			}
			aboveOldestToNewest = append(aboveOldestToNewest, list[i].Hash)
		}
	}
	return oldestToNewest, aboveOldestToNewest, chosen, true
}

func (a *app) openSquashDialog() {
	oldest, above, chosen, ok := a.squashRange()
	if !ok {
		return
	}
	a.squashOldest = oldest
	a.squashAbove = above
	a.squashCount.Set(len(chosen))
	// Pre-fill summary with oldest selected subject, and list the rest in body.
	a.squashSummary.Set(chosen[0].Subject)
	var body strings.Builder
	for i, c := range chosen {
		if i > 0 {
			fmt.Fprintf(&body, "* %s\n", c.Subject)
		}
		if strings.TrimSpace(c.Body) != "" {
			body.WriteString(strings.TrimSpace(c.Body))
			body.WriteString("\n\n")
		}
	}
	a.squashDesc.Set(strings.TrimSpace(body.String()))
	a.squashOpen.Set(true)
}

func (a *app) submitSquash() {
	dir := a.activePath.Peek()
	summary := strings.TrimSpace(a.squashSummary.Peek())
	desc := strings.TrimSpace(a.squashDesc.Peek())
	oldest := slices.Clone(a.squashOldest)
	above := slices.Clone(a.squashAbove)
	if dir == "" || summary == "" || len(oldest) < 2 || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := a.git.SquashCommits(ctx, dir, oldest, above, summary, desc)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.squashOpen.Set(false)
			a.undoInfo.Set(nil)
			a.selectedCommits.Set(map[string]bool{})
			a.toast(locales.SquashedCommits(strconv.Itoa(len(oldest))))
			a.refreshStatus(true)
			a.refreshHistory()
		})
	}()
}

// canMoveCommit reports whether hash (an unpushed linear commit) can swap with
// its neighbor at idx+delta (-1 = up/newer, +1 = down/older).
func (a *app) canMoveCommit(hash string, delta int) bool {
	if a.compareBranch.Get() != "" || strings.TrimSpace(a.commitFilter.Get()) != "" {
		return false
	}
	list := a.commits.Get()
	idx := -1
	for i, c := range list {
		if c.Hash == hash {
			idx = i
			break
		}
	}
	target := idx + delta
	if idx < 0 || target < 0 || target >= len(list) {
		return false
	}
	st := a.status.Get()
	localOnly := !st.HasRemote && st.Upstream == ""
	mov := func(c git.Commit) bool { return (c.Unpushed || localOnly) && len(c.Parents) <= 1 }
	return mov(list[idx]) && mov(list[target])
}

func (a *app) moveCommit(hash string, delta int) {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	list := a.commits.Peek()
	idx := -1
	for i, c := range list {
		if c.Hash == hash {
			idx = i
			break
		}
	}
	target := idx + delta
	if idx < 0 || target < 0 || target >= len(list) {
		return
	}
	st := a.status.Peek()
	localOnly := !st.HasRemote && st.Upstream == ""
	if (!list[idx].Unpushed && !localOnly) || (!list[target].Unpushed && !localOnly) {
		return
	}

	// Find deepest index to rewrite (the older of idx and target).
	deepest := max(idx, target)
	for i := 0; i <= deepest; i++ {
		if len(list[i].Parents) > 1 {
			return
		}
	}
	baseHash := ""
	if deepest+1 < len(list) {
		baseHash = list[deepest+1].Hash
	}
	// Build oldest-to-newest order of list[0..deepest], swapping idx and target.
	reordered := make([]string, 0, deepest+1)
	for i := deepest; i >= 0; i-- {
		pick := i
		if i == idx {
			pick = target
		} else if i == target {
			pick = idx
		}
		reordered = append(reordered, list[pick].Hash)
	}

	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := a.git.ReorderCommits(ctx, dir, baseHash, reordered)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.undoInfo.Set(nil)
			a.selectedCommits.Set(map[string]bool{})
			a.toast(locales.ReorderedCommits())
			a.refreshStatus(false)
			a.refreshHistory()
		})
	}()
}

// --- Branch comparison ---

func (a *app) startCompare(branch string) {
	dir := a.activePath.Peek()
	if dir == "" || branch == "" {
		return
	}
	a.comparePopOpen.Set(false)
	a.branchPopOpen.Set(false)
	a.activeTab.Set(tabHistory)
	a.compareBranch.Set(branch)
	a.selectedCommits.Set(map[string]bool{})
	a.refreshCompareIfActive()
}

func (a *app) clearCompare() {
	a.compareBranch.Set("")
	a.compareBehind.Set(nil)
	a.compareAhead.Set(nil)
	a.compareLoading.Set(false)
	if list := a.commits.Peek(); len(list) > 0 {
		a.selectCommit(list[0].Hash)
	} else {
		a.selectedCommit.Set("")
		a.refreshHistory()
	}
}

func (a *app) refreshCompareIfActive() {
	dir := a.activePath.Peek()
	base := a.compareBranch.Peek()
	if dir == "" || base == "" {
		return
	}
	gen := a.compareGen.Add(1)
	a.compareLoading.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		behind, ahead, err := a.git.Compare(ctx, dir, base, 200)
		a.post(func() {
			if gen != a.compareGen.Load() || a.compareBranch.Peek() != base {
				return
			}
			a.compareLoading.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.compareBehind.Set(behind)
			a.compareAhead.Set(ahead)
			// Switch to whichever side has commits if the current one is empty.
			if a.compareTab.Peek() == 0 && len(behind) == 0 && len(ahead) > 0 {
				a.compareTab.Set(1)
			}
			vis := behind
			if a.compareTab.Peek() == 1 {
				vis = ahead
			}
			if len(vis) > 0 {
				a.selectCommit(vis[0].Hash)
			} else {
				a.selectedCommit.Set("")
				a.commitFiles.Set(nil)
				a.histDiff.Set(nil)
				a.histDiffKey.Set("")
			}
		})
	}()
}

// --- Tags ---

func (a *app) refreshTags() {
	dir := a.activePath.Peek()
	if dir == "" {
		return
	}
	a.tagsLoading.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		list, err := a.git.Tags(ctx, dir)
		a.post(func() {
			if a.activePath.Peek() != dir {
				return
			}
			a.tagsLoading.Set(false)
			if err == nil {
				a.tags.Set(list)
			}
		})
	}()
}

func (a *app) openNewTagDialog(target string) {
	a.branchPopOpen.Set(false)
	a.newTagName.Set("")
	a.newTagMessage.Set("")
	a.newTagTarget.Set(target)
	a.newTagOpen.Set(true)
}

func (a *app) submitCreateTag() {
	dir := a.activePath.Peek()
	name := strings.TrimSpace(a.newTagName.Peek())
	target := strings.TrimSpace(a.newTagTarget.Peek())
	msg := strings.TrimSpace(a.newTagMessage.Peek())
	if dir == "" || name == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.CreateTag(ctx, dir, name, target, msg)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.newTagOpen.Set(false)
			a.toast(locales.TagCreated(name))
			a.refreshTags()
			a.refreshHistory()
		})
	}()
}

func (a *app) deleteTag(name string) {
	dir := a.activePath.Peek()
	if dir == "" || name == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.DeleteTag(ctx, dir, name)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.TagDeleted(name))
			a.refreshTags()
			a.refreshHistory()
		})
	}()
}

func (a *app) pushTag(name string) {
	dir := a.activePath.Peek()
	remote := a.status.Peek().RemoteName
	if dir == "" || name == "" || a.syncBusy.Peek() != "" {
		return
	}
	a.syncBusy.Set("push")
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		err := a.git.PushTag(ctx, dir, remote, name)
		a.post(func() {
			a.syncBusy.Set("")
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.TagPushed(name))
		})
	}()
}

func (a *app) checkoutRef(ref string) {
	dir := a.activePath.Peek()
	if dir == "" || ref == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.branchPopOpen.Set(false)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := a.git.Checkout(ctx, dir, ref, false)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.BranchSwitched(ref))
			a.refreshStatus(true)
			a.refreshHistory()
		})
	}()
}

// --- Repository settings ---

func (a *app) openRepoSettings() {
	dir := a.activePath.Peek()
	if dir == "" {
		return
	}
	a.repoSettingsErr.Set("")
	a.repoSettingsTab.Set(0)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		rs, err := a.git.LoadRepoSettings(ctx, dir)
		a.post(func() {
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.repoSettingsRemoteName.Set(rs.RemoteName)
			a.repoSettingsRemoteURL.Set(rs.RemoteURL)
			a.repoSettingsUserName.Set(rs.UserName)
			a.repoSettingsUserEmail.Set(rs.UserEmail)
			fb := strings.TrimSpace(rs.GlobalUserName)
			if rs.GlobalUserEmail != "" {
				if fb != "" {
					fb += " <" + rs.GlobalUserEmail + ">"
				} else {
					fb = rs.GlobalUserEmail
				}
			}
			if fb == "" {
				fb = "—"
			}
			a.repoSettingsGlobalFallback.Set(fb)
			a.repoSettingsIgnore.Set(rs.GitIgnore)
			a.repoSettingsOpen.Set(true)
		})
	}()
}

func (a *app) saveRepoSettings() {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	rs := git.RepoSettings{
		RemoteName: a.repoSettingsRemoteName.Peek(),
		RemoteURL:  a.repoSettingsRemoteURL.Peek(),
		UserName:   a.repoSettingsUserName.Peek(),
		UserEmail:  a.repoSettingsUserEmail.Peek(),
		GitIgnore:  a.repoSettingsIgnore.Peek(),
	}
	a.busy.Set(true)
	a.repoSettingsErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := a.git.SaveRepoSettings(ctx, dir, rs)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.repoSettingsErr.Set(err.Error())
				return
			}
			a.repoSettingsOpen.Set(false)
			a.toast(locales.RepoSettingsSaved())
			a.refreshStatus(false)
		})
	}()
}
