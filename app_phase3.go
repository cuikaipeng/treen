package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

// githubClientID may be injected at build time with:
//
//	-ldflags="-X main.githubClientID=Ov23..."
//
// Users can also configure their own Device-Flow-enabled OAuth Client ID in Settings.
var githubClientID string

type repoSection struct {
	key    string // "pinned", "group:<name>", "ungrouped"
	title  string // empty for flat mode (no groups defined)
	group  string
	pinned bool
	items  []*repoItem
}

// --- Drag-and-drop folder import ---

func (a *app) handleDroppedFiles(paths []string) {
	a.fileDragOn.Set(false)
	if len(paths) == 0 {
		return
	}
	before := len(a.repos.Peek())
	added := 0
	var lastTop string
	for _, raw := range paths {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			p = filepath.Dir(p)
		}
		top, err := a.git.TopLevel(context.Background(), p)
		if err != nil {
			continue
		}
		if !containsRepo(a.repos.Peek(), top) {
			if err := a.addRepoPathQuiet(top); err == nil {
				added++
				lastTop = top
			}
		} else {
			lastTop = top
		}
	}
	switch {
	case added == 1:
		a.selectRepo(lastTop)
		a.toast(locales.RepoAdded(filepath.Base(lastTop)))
		a.saveState()
	case added > 1:
		a.selectRepo(lastTop)
		a.toast(locales.ReposAddedCount(strconv.Itoa(added)))
		a.saveState()
	case lastTop != "" && len(a.repos.Peek()) == before:
		a.selectRepo(lastTop)
	default:
		a.toast(locales.NoGitRepoDropped())
	}
}

func (a *app) addRepoPathQuiet(top string) error {
	items := a.repos.Peek()
	maxOrd := -1
	for _, it := range items {
		if o := it.order.Peek(); o > maxOrd {
			maxOrd = o
		}
	}
	it := &repoItem{
		path:     top,
		name:     ui.NewSignal(filepath.Base(top)),
		group:    ui.NewSignal(""),
		order:    ui.NewSignal(maxOrd + 1),
		pinned:   ui.NewSignal(false),
		addedAt:  time.Now(),
		branch:   ui.NewSignal(""),
		detached: ui.NewSignal(false),
		dirty:    ui.NewSignal(0),
		ahead:    ui.NewSignal(0),
		behind:   ui.NewSignal(0),
		missing:  ui.NewSignal(false),
	}
	a.repos.Set(append(slices.Clone(items), it))
	return nil
}

// --- Sidebar grouping & drag-to-reorder ---

func (a *app) hasAnyRepoGroups() bool {
	for _, it := range a.repos.Get() {
		if strings.TrimSpace(it.group.Get()) != "" {
			return true
		}
	}
	return false
}

func (a *app) repoGroups() []string {
	seen := make(map[string]bool)
	var out []string
	for _, it := range a.repos.Get() {
		if g := strings.TrimSpace(it.group.Get()); g != "" && !seen[g] {
			seen[g] = true
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})
	return out
}

func (a *app) repoSections() []repoSection {
	items := a.sortedRepos()
	if len(items) == 0 {
		return nil
	}
	if !a.hasAnyRepoGroups() {
		return []repoSection{{key: "flat", items: items}}
	}

	var pinned []*repoItem
	grouped := make(map[string][]*repoItem)
	var groupNames []string
	var ungrouped []*repoItem

	for _, it := range items {
		if it.pinned.Get() {
			pinned = append(pinned, it)
			continue
		}
		if g := strings.TrimSpace(it.group.Get()); g != "" {
			if _, ok := grouped[g]; !ok {
				groupNames = append(groupNames, g)
			}
			grouped[g] = append(grouped[g], it)
		} else {
			ungrouped = append(ungrouped, it)
		}
	}
	sort.Slice(groupNames, func(i, j int) bool {
		return strings.ToLower(groupNames[i]) < strings.ToLower(groupNames[j])
	})

	var sections []repoSection
	if len(pinned) > 0 {
		sections = append(sections, repoSection{key: "pinned", title: locales.Pinned(), pinned: true, items: pinned})
	}
	for _, g := range groupNames {
		sections = append(sections, repoSection{key: "group:" + g, title: g, group: g, items: grouped[g]})
	}
	if len(ungrouped) > 0 {
		sections = append(sections, repoSection{key: "ungrouped", title: locales.Ungrouped(), group: "", items: ungrouped})
	}
	return sections
}

func (a *app) isGroupCollapsed(key string) bool {
	if strings.TrimSpace(a.repoFilter.Get()) != "" {
		return false
	}
	return a.collapsedGroups.Get()[key]
}

func (a *app) toggleGroupCollapsed(key string) {
	cur := a.collapsedGroups.Peek()
	next := make(map[string]bool, len(cur)+1)
	for k, v := range cur {
		if v {
			next[k] = true
		}
	}
	if next[key] {
		delete(next, key)
	} else {
		next[key] = true
	}
	a.collapsedGroups.Set(next)
	a.saveState()
}

func (a *app) reindexRepoOrders(ordered []*repoItem) {
	for i, it := range ordered {
		it.order.Set(i)
	}
	a.repos.Set(ordered)
}

func (a *app) orderedReposPeek() []*repoItem {
	items := slices.Clone(a.repos.Peek())
	sort.SliceStable(items, func(i, j int) bool {
		pi, pj := items[i].pinned.Peek(), items[j].pinned.Peek()
		if pi != pj {
			return pi
		}
		oi, oj := items[i].order.Peek(), items[j].order.Peek()
		if oi != oj {
			return oi < oj
		}
		return strings.ToLower(items[i].name.Peek()) < strings.ToLower(items[j].name.Peek())
	})
	return items
}

func (a *app) moveRepoBefore(srcPath, dstPath string) {
	if srcPath == "" || dstPath == "" || srcPath == dstPath {
		return
	}
	ordered := a.orderedReposPeek()
	srcIdx, dstIdx := -1, -1
	for i, it := range ordered {
		if it.path == srcPath {
			srcIdx = i
		}
		if it.path == dstPath {
			dstIdx = i
		}
	}
	if srcIdx < 0 || dstIdx < 0 {
		return
	}
	src := ordered[srcIdx]
	dst := ordered[dstIdx]
	src.pinned.Set(dst.pinned.Peek())
	src.group.Set(dst.group.Peek())

	without := append(slices.Clone(ordered[:srcIdx]), ordered[srcIdx+1:]...)
	if srcIdx < dstIdx {
		dstIdx--
	}
	next := make([]*repoItem, 0, len(ordered))
	next = append(next, without[:dstIdx]...)
	next = append(next, src)
	next = append(next, without[dstIdx:]...)
	a.reindexRepoOrders(next)
	a.saveState()
}

func (a *app) moveRepoToGroup(srcPath, group string, pinned bool) {
	it := a.findRepo(srcPath)
	if it == nil {
		return
	}
	it.pinned.Set(pinned)
	it.group.Set(strings.TrimSpace(group))
	a.repos.Set(slices.Clone(a.repos.Peek()))
	a.saveState()
}

func (a *app) nudgeRepo(repoPath string, delta int) {
	ordered := a.orderedReposPeek()
	idx := -1
	for i, it := range ordered {
		if it.path == repoPath {
			idx = i
			break
		}
	}
	target := idx + delta
	if idx < 0 || target < 0 || target >= len(ordered) {
		return
	}
	// Keep swap within same pinned/group bucket.
	if ordered[idx].pinned.Peek() != ordered[target].pinned.Peek() ||
		ordered[idx].group.Peek() != ordered[target].group.Peek() {
		return
	}
	ordered[idx], ordered[target] = ordered[target], ordered[idx]
	a.reindexRepoOrders(ordered)
	a.saveState()
}

func (a *app) openGroupDialog(repoPath string) {
	it := a.findRepo(repoPath)
	if it == nil {
		return
	}
	a.groupDialogDraft.Set(it.group.Peek())
	a.groupDialogPath.Set(repoPath)
}

func (a *app) saveRepoGroup() {
	p := a.groupDialogPath.Peek()
	if p == "" {
		return
	}
	a.moveRepoToGroup(p, a.groupDialogDraft.Peek(), a.findRepo(p) != nil && a.findRepo(p).pinned.Peek())
	a.groupDialogPath.Set("")
}

// --- Background auto-fetch ---

func (a *app) setAutoFetchMinutes(mins int) {
	if mins < 0 {
		mins = 0
	}
	a.autoFetchMinutes.Set(mins)
	a.restartAutoFetch()
	a.saveState()
}

func (a *app) stopAutoFetch() {
	a.mu.Lock()
	cancel := a.autoFetchCancel
	a.autoFetchCancel = nil
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *app) restartAutoFetch() {
	a.stopAutoFetch()
	if a.testMode {
		return
	}
	mins := a.autoFetchMinutes.Peek()
	if mins <= 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.autoFetchCancel = cancel
	a.mu.Unlock()

	interval := time.Duration(mins) * time.Minute
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				a.runQuietAutoFetch(ctx)
			}
		}
	}()
}

func (a *app) runQuietAutoFetch(ctx context.Context) {
	if a.syncBusy.Peek() != "" {
		return
	}
	paths := make([]string, 0)
	for _, it := range a.repos.Peek() {
		if !it.missing.Peek() {
			paths = append(paths, it.path)
		}
	}
	for _, p := range paths {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if a.syncBusy.Peek() != "" {
			return
		}
		fctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		remotes, err := a.git.Remotes(fctx, p)
		if err == nil && len(remotes) > 0 {
			_ = a.git.Fetch(fctx, p, "")
		}
		cancel()
	}
	a.post(func() {
		a.refreshAllSummaries()
		if a.activePath.Peek() != "" {
			a.refreshStatus(false)
		}
	})
}

// --- GitHub OAuth Device Flow ---

func (a *app) cancelDeviceFlow() {
	a.mu.Lock()
	cancel := a.deviceCancel
	a.deviceCancel = nil
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	a.deviceBusy.Set(false)
	a.deviceCode.Set(nil)
}

func (a *app) startDeviceFlow() {
	clientID := strings.TrimSpace(a.ghClientID.Peek())
	if clientID == "" {
		a.deviceErr.Set(locales.OauthClientIDPlaceholder())
		return
	}
	a.saveState()
	a.cancelDeviceFlow()
	a.deviceErr.Set("")
	a.deviceBusy.Set(true)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	a.mu.Lock()
	a.deviceCancel = cancel
	a.mu.Unlock()

	go func() {
		cli := github.New("")
		dc, err := cli.RequestDeviceCode(ctx, clientID, "repo read:user")
		if err != nil {
			a.post(func() {
				a.deviceBusy.Set(false)
				a.deviceErr.Set(err.Error())
			})
			return
		}
		a.post(func() {
			a.deviceCode.Set(dc)
			a.copyText(dc.UserCode)
			if !a.testMode {
				a.openURL(dc.VerificationURI)
			}
		})

		interval := time.Duration(max(dc.Interval, 5)) * time.Second
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}
			tok, st, err := cli.PollDeviceToken(ctx, clientID, dc.DeviceCode)
			switch st {
			case github.PollPending:
				continue
			case github.PollSlow:
				interval += 5 * time.Second
				continue
			case github.PollOK:
				u, uErr := github.New(tok).CurrentUser(ctx)
				if uErr != nil {
					a.post(func() {
						a.deviceBusy.Set(false)
						a.deviceCode.Set(nil)
						a.deviceErr.Set(uErr.Error())
					})
					return
				}
				if !a.testMode {
					_ = mygo.Secrets.Service(secretService).Set(secretGHToken, []byte(tok))
				}
				a.post(func() {
					a.deviceBusy.Set(false)
					a.deviceCode.Set(nil)
					a.setGHToken(tok, github.AuthDevice, u)
					a.ghRepos.Set(nil)
					a.toast(locales.SignedInAs(u.Login))
				})
				return
			default:
				msg := "authorization failed"
				if err != nil {
					msg = err.Error()
				}
				a.post(func() {
					a.deviceBusy.Set(false)
					a.deviceCode.Set(nil)
					a.deviceErr.Set(msg)
				})
				return
			}
		}
	}()
}

// --- PR CI checks & detail preview ---

func (a *app) fetchPRChecks(owner, repo string, prs []github.PullRequest, gen uint64) {
	if a.testMode || owner == "" || repo == "" || len(prs) == 0 {
		return
	}
	tok := a.getGHToken()
	limit := min(len(prs), 15)
	subset := slices.Clone(prs[:limit])
	go func() {
		cli := github.New(tok)
		sem := make(chan struct{}, 4)
		var wg sync.WaitGroup
		for _, pr := range subset {
			if pr.Head.SHA == "" {
				continue
			}
			p := pr
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				sum, err := cli.GetCommitChecks(ctx, owner, repo, p.Head.SHA)
				if err != nil || sum == nil {
					return
				}
				a.post(func() {
					if gen != a.prGen.Load() {
						return
					}
					cur := a.prChecks.Peek()
					next := make(map[int]*github.CheckSummary, len(cur)+1)
					for k, v := range cur {
						next[k] = v
					}
					next[p.Number] = sum
					a.prChecks.Set(next)
					if prev := a.previewPR.Peek(); prev != nil && prev.Number == p.Number {
						a.previewPRChecks.Set(sum)
					}
				})
			}()
		}
		wg.Wait()
	}()
}

func (a *app) openPRPreview(pr github.PullRequest) {
	cp := pr
	a.branchPopOpen.Set(false)
	a.previewPR.Set(&cp)
	a.previewPRChecks.Set(a.prChecks.Peek()[pr.Number])
	if a.testMode {
		return
	}
	st := a.status.Peek()
	if st.GitHubOwner == "" || st.GitHubRepo == "" {
		return
	}
	owner, repo, num, sha := st.GitHubOwner, st.GitHubRepo, pr.Number, pr.Head.SHA
	tok := a.getGHToken()
	a.previewPRLoading.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		cli := github.New(tok)
		full, _ := cli.GetPullRequest(ctx, owner, repo, num)
		if full != nil && full.Head.SHA != "" {
			sha = full.Head.SHA
		}
		checks, _ := cli.GetCommitChecks(ctx, owner, repo, sha)
		a.post(func() {
			a.previewPRLoading.Set(false)
			if cur := a.previewPR.Peek(); cur == nil || cur.Number != num {
				return
			}
			if full != nil {
				a.previewPR.Set(full)
			}
			if checks != nil {
				a.previewPRChecks.Set(checks)
			}
		})
	}()
}

func (a *app) closePRPreview() {
	a.previewPR.Set(nil)
	a.previewPRChecks.Set(nil)
	a.previewPRLoading.Set(false)
}

// --- Command palette ---

func (a *app) openCommandPalette() {
	a.palette.Label = locales.CommandPalette()
	a.palette.Placeholder = locales.CommandPalettePlaceholder()
	a.palette.EmptyText = locales.CommandPaletteEmpty()
	a.palette.Open.Set(true)
	if a.activePath.Peek() != "" && len(a.branches.Peek()) == 0 && !a.testMode {
		a.refreshBranches()
	}
}

func (a *app) runCommand(id string) {
	switch {
	case strings.HasPrefix(id, "repo:"):
		a.selectRepo(strings.TrimPrefix(id, "repo:"))
	case strings.HasPrefix(id, "branch:"):
		name := strings.TrimPrefix(id, "branch:")
		for _, b := range a.branches.Peek() {
			if b.Name == name {
				a.checkoutBranch(b)
				return
			}
		}
	case id == "cmd:fetch":
		a.fetch(a.activePath.Peek())
	case id == "cmd:pull":
		a.pull()
	case id == "cmd:push":
		a.push(a.status.Peek().Upstream == "")
	case id == "cmd:refresh":
		a.refreshStatus(true)
		a.refreshHistory()
	case id == "cmd:changes":
		a.activeTab.Set(tabChanges)
	case id == "cmd:history":
		a.activeTab.Set(tabHistory)
	case id == "cmd:diff-layout":
		a.toggleDiffLayout()
	case id == "cmd:diff-wrap":
		a.toggleDiffWrap()
	case id == "cmd:sidebar":
		a.toggleSidebar()
	case id == "cmd:new-branch":
		a.openNewBranchDialog("")
	case id == "cmd:compare":
		a.activeTab.Set(tabHistory)
		a.comparePopOpen.Set(true)
		a.refreshBranches()
	case id == "cmd:new-tag":
		a.openNewTagDialog("HEAD")
	case id == "cmd:create-pr":
		a.openCreatePR()
	case id == "cmd:stash":
		a.stashAll()
	case id == "cmd:pop-stash":
		a.popStash()
	case id == "cmd:editor":
		a.openEditorFor(a.activePath.Peek())
	case id == "cmd:terminal":
		a.openTerminalFor(a.activePath.Peek())
	case id == "cmd:reveal":
		a.revealPath(a.activePath.Peek())
	case id == "cmd:github":
		st := a.status.Peek()
		if st.GitHubOwner != "" {
			a.openURL(github.RepoURL(st.GitHubOwner, st.GitHubRepo))
		}
	case id == "cmd:add-local":
		a.openAddDialog(addTabLocal)
	case id == "cmd:clone":
		a.openAddDialog(addTabClone)
	case id == "cmd:create-repo":
		a.openAddDialog(addTabCreate)
	case id == "cmd:repo-settings":
		a.openRepoSettings()
	case id == "cmd:settings":
		a.settingsOpen.Set(true)
	case id == "cmd:check-updates":
		a.checkForUpdates()
	case id == "cmd:theme-frost":
		a.setThemeName(themeFrost)
	case id == "cmd:theme-ink":
		a.setThemeName(themeInk)
	case id == "cmd:theme-graphite":
		a.setThemeName(themeGraphite)
	case id == "cmd:theme-grove":
		a.setThemeName(themeGrove)
	case id == "cmd:mode-system":
		a.setAppearance("system")
	case id == "cmd:mode-light":
		a.setAppearance("light")
	case id == "cmd:mode-dark":
		a.setAppearance("dark")
	case id == "cmd:abort":
		a.abortState()
	case id == "cmd:continue":
		a.continueState()
	}
}

// --- Auto & manual application updates ---

func (a *app) initUpdater() {
	if a.testMode {
		return
	}
	a.syncUpdaterState()
	updater.OnChange(func() {
		a.post(a.syncUpdaterState)
	})
}

func (a *app) syncUpdaterState() {
	if a.testMode {
		return
	}
	a.updateAutoCheck.Set(updater.AutomaticChecks())
	a.updateAutoDownload.Set(updater.AutomaticDownloads())
	a.updateAvailable.Set(updater.AvailableVersion())
	a.updateLastCheck.Set(updater.LastCheck())
}

func (a *app) checkForUpdates() {
	if a.testMode {
		a.updateLastCheck.Set(time.Now())
		return
	}
	updater.CheckForUpdates()
}

func (a *app) setUpdateAutoCheck(on bool) {
	a.updateAutoCheck.Set(on)
	if !a.testMode {
		updater.SetAutomaticChecks(on)
	}
}

func (a *app) setUpdateAutoDownload(on bool) {
	a.updateAutoDownload.Set(on)
	if !a.testMode {
		updater.SetAutomaticDownloads(on)
	}
}
