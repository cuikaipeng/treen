package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/internal/store"
	"github.com/cuikaipeng/treen/locales"
)

const (
	secretService = "io.github.cuikaipeng.treen"
	secretGHToken = "github_token"
)

// Tab indices for the workspace middle column.
const (
	tabChanges = 0
	tabHistory = 1
)

// Tab indices for the Add Repository dialog.
const (
	addTabClone  = 0
	addTabLocal  = 1
	addTabCreate = 2
)

// repoItem represents one entry in the fixed left sidebar.
// Mutable display fields live in their own signals so updates do not remount rows.
type repoItem struct {
	path     string
	name     *ui.Signal[string]
	group    *ui.Signal[string]
	order    *ui.Signal[int]
	pinned   *ui.Signal[bool]
	addedAt  time.Time
	branch   *ui.Signal[string]
	detached *ui.Signal[bool]
	dirty    *ui.Signal[int]
	ahead    *ui.Signal[int]
	behind   *ui.Signal[int]
	missing  *ui.Signal[bool]
}

type undoCommitInfo struct {
	repoPath    string
	summary     string
	description string
}

type discardTarget struct {
	all   bool
	file  git.ChangedFile
	count int
}

type decodedImage struct {
	src    ui.ImageSource
	width  int
	height int
	size   int64
	valid  bool
}

type workDiffStamp struct {
	dir          string
	headOID      string
	unborn       bool
	path         string
	oldPath      string
	status       git.FileStatus
	indexCode    byte
	workTreeCode byte
	scope        git.DiffScope
	fileExists   bool
	fileSize     int64
	fileModNano  int64
	indexSize    int64
	indexModNano int64
}

type app struct {
	git       *git.Client
	statePath string
	testMode  bool

	mu      sync.Mutex
	win     *mygo.Window
	uiCtx   *ui.Context
	ghToken string

	watchCancel     context.CancelFunc
	watchPath       string
	autoFetchCancel context.CancelFunc
	deviceCancel    context.CancelFunc

	summariesInFlight bool
	lastSummariesAt   time.Time
	ghAutoInFlight    bool
	lastGHAutoAt      time.Time
	lastGCTrimAt      time.Time
	lastWorkDiffStamp workDiffStamp

	windowHidden     atomic.Bool
	dirtyWhileHidden atomic.Bool

	statusGen atomic.Uint64
	diffGen   atomic.Uint64
	commitGen atomic.Uint64
	hdiffGen  atomic.Uint64
	prGen      atomic.Uint64
	branchGen  atomic.Uint64
	stashGen   atomic.Uint64
	compareGen atomic.Uint64

	// Appearance & preferences
	systemDark        *ui.Signal[bool]
	appearance        *ui.Signal[string] // "system", "light", "dark"
	themeName         *ui.Signal[string] // "frost", "ink", "graphite", "grove"
	locale            *ui.Signal[string] // "", "en", "zh-Hans"
	diffLayout        *ui.Signal[string] // "unified", "split"
	diffWrap          *ui.Signal[bool]
	sidebarWidth      *ui.Signal[float32]
	listWidth         *ui.Signal[float32]
	historyFilesWidth *ui.Signal[float32]
	sidebarCollapsed     *ui.Signal[bool]
	sidebarOpen          *ui.Animated
	customWindowControls bool
	windowMaximized      *ui.Signal[bool]
	windowFullScreen     *ui.Signal[bool]
	editorCmd         *ui.Signal[string]
	terminalCmd       *ui.Signal[string]
	cloneDir          *ui.Signal[string]
	useGHCLI          *ui.Signal[bool]
	ghClientID        *ui.Signal[string]
	autoFetchMinutes  *ui.Signal[int]
	collapsedGroups   *ui.Signal[map[string]bool]

	// Repositories
	repos      *ui.Signal[[]*repoItem]
	activePath *ui.Signal[string]
	repoFilter *ui.Signal[string]
	fileDragOn *ui.Signal[bool]

	// Active workspace
	activeTab      *ui.Signal[int] // 0 Changes, 1 History
	status         *ui.Signal[git.Status]
	statusLoaded   *ui.Signal[bool]
	fileFilter     *ui.Signal[string]
	selectedFile   *ui.Signal[string]
	checked           *ui.Signal[map[string]bool]
	partialFiles      *ui.Signal[map[string]bool]
	knownFiles        map[string]bool
	knownFilesRepo    string
	diffScope         *ui.Signal[git.DiffScope]
	selectedLineRange *ui.Signal[editor.DiffLineRange]
	hasLineSelection  *ui.Signal[bool]

	// Working diff
	workDiff        *ui.Signal[*git.FileDiff]
	workDiffLoading *ui.Signal[bool]
	workDiffErr     *ui.Signal[string]
	workDiffState   *editor.DiffState
	workDiffKey     *ui.Signal[string]
	workDiffRev     atomic.Uint64
	workImgOld      *ui.Signal[*decodedImage]
	workImgNew      *ui.Signal[*decodedImage]
	imageMode       *ui.Signal[string] // "2up", "single"

	// Stash inspector
	stashExpanded   *ui.Signal[bool]
	selectedStash   *ui.Signal[string]
	stashFiles      *ui.Signal[[]git.ChangedFile]
	selectedSFile   *ui.Signal[string]
	stashDiff       *ui.Signal[*git.FileDiff]
	stashDiffErr    *ui.Signal[string]
	stashDiffState  *editor.DiffState
	stashDiffKey    *ui.Signal[string]
	stashDiffRev    atomic.Uint64
	stashImgOld     *ui.Signal[*decodedImage]
	stashImgNew     *ui.Signal[*decodedImage]
	stashFilesWidth *ui.Signal[float32]
	dropStashTarget *ui.Signal[string]

	// Commit composer
	commitSummary       *ui.Signal[string]
	commitDesc          *ui.Signal[string]
	commitAmend         *ui.Signal[bool]
	commitHintIdx       *ui.Signal[int]
	commitHintDismissed *ui.Signal[string]
	undoInfo      *ui.Signal[*undoCommitInfo]

	// History
	commits        *ui.Signal[[]git.Commit]
	commitFilter   *ui.Signal[string]
	selectedCommit *ui.Signal[string]
	commitFiles    *ui.Signal[[]git.ChangedFile]
	selectedHFile  *ui.Signal[string]
	histDiff       *ui.Signal[*git.FileDiff]
	histDiffErr    *ui.Signal[string]
	histDiffState   *editor.DiffState
	histDiffKey     *ui.Signal[string]
	histDiffRev     atomic.Uint64
	histImgOld      *ui.Signal[*decodedImage]
	histImgNew      *ui.Signal[*decodedImage]
	selectedCommits *ui.Signal[map[string]bool]
	commitAnchor    string

	// Compare in History
	comparePopOpen *ui.Signal[bool]
	compareFilter  *ui.Signal[string]
	compareBranch  *ui.Signal[string]
	compareTab     *ui.Signal[int] // 0 Behind, 1 Ahead
	compareBehind  *ui.Signal[[]git.Commit]
	compareAhead   *ui.Signal[[]git.Commit]
	compareLoading *ui.Signal[bool]

	// Branches & PRs popover
	branchPopOpen   *ui.Signal[bool]
	branchPopTab    *ui.Signal[int] // 0 Branches, 1 Pull Requests
	morePopOpen     *ui.Signal[bool]
	branches        *ui.Signal[[]git.Branch]
	branchFilter    *ui.Signal[string]
	prs              *ui.Signal[[]github.PullRequest]
	prsLoading       *ui.Signal[bool]
	prsErr           *ui.Signal[string]
	prFilter         *ui.Signal[string]
	prChecks         *ui.Signal[map[int]*github.CheckSummary]
	previewPR        *ui.Signal[*github.PullRequest]
	previewPRChecks  *ui.Signal[*github.CheckSummary]
	previewPRLoading *ui.Signal[bool]
	mdOpts           markdown.Options
	palette          *command.State
	branchesLoading *ui.Signal[bool]
	tags            *ui.Signal[[]git.Tag]
	tagsLoading     *ui.Signal[bool]
	tagFilter       *ui.Signal[string]

	// Busy / errors
	syncBusy  *ui.Signal[string] // "", "fetch", "pull", "push"
	busy      *ui.Signal[bool]
	errBanner *ui.Signal[string]

	// GitHub account
	ghUser         *ui.Signal[*github.User]
	ghSource       *ui.Signal[github.AuthSource]
	ghRepos        *ui.Signal[[]github.Repository]
	ghReposLoading *ui.Signal[bool]
	ghReposErr     *ui.Signal[string]
	ghRepoFilter   *ui.Signal[string]

	// Dialogs
	addDialogOpen     *ui.Signal[bool]
	addDialogTab      *ui.Signal[int]
	cloneSubTab       *ui.Signal[int] // 0 URL, 1 GitHub
	cloneURL          *ui.Signal[string]
	cloneDest         *ui.Signal[string]
	cloneBusy         *ui.Signal[bool]
	lastCloneRepoName string
	localAddPath   *ui.Signal[string]
	createName     *ui.Signal[string]
	createParent   *ui.Signal[string]
	createReadme   *ui.Signal[bool]
	addDialogErr   *ui.Signal[string]

	newBranchOpen  *ui.Signal[bool]
	newBranchName  *ui.Signal[string]
	newBranchStart *ui.Signal[string]

	renameBranchOpen *ui.Signal[bool]
	renameBranchOld  *ui.Signal[string]
	renameBranchNew  *ui.Signal[string]

	deleteBranchTarget *ui.Signal[string]
	discardAlert       *ui.Signal[*discardTarget]

	createPROpen  *ui.Signal[bool]
	createPRTitle *ui.Signal[string]
	createPRBody  *ui.Signal[string]
	createPRBase  *ui.Signal[string]
	createPRDraft *ui.Signal[bool]
	createPRBusy  *ui.Signal[bool]
	createPRErr   *ui.Signal[string]

	settingsOpen       *ui.Signal[bool]
	settingsTab        *ui.Signal[int] // 0 Appearance, 1 Diff & Sync, 2 GitHub, 3 Integrations, 4 Updates
	updateAutoCheck    *ui.Signal[bool]
	updateAutoDownload *ui.Signal[bool]
	updateAvailable    *ui.Signal[string]
	updateLastCheck    *ui.Signal[time.Time]
	patDraft     *ui.Signal[string]
	patBusy      *ui.Signal[bool]
	patErr       *ui.Signal[string]
	ghDetectBusy *ui.Signal[bool]
	ghDetectErr  *ui.Signal[string]

	// Phase 2 dialogs: Squash, Tags, Repository settings
	squashOpen    *ui.Signal[bool]
	squashSummary *ui.Signal[string]
	squashDesc    *ui.Signal[string]
	squashOldest  []string
	squashAbove   []string
	squashCount   *ui.Signal[int]

	newTagOpen      *ui.Signal[bool]
	newTagName      *ui.Signal[string]
	newTagTarget    *ui.Signal[string]
	newTagMessage   *ui.Signal[string]
	deleteTagTarget *ui.Signal[string]

	repoSettingsOpen           *ui.Signal[bool]
	repoSettingsTab            *ui.Signal[int]
	repoSettingsRemoteName     *ui.Signal[string]
	repoSettingsRemoteURL      *ui.Signal[string]
	repoSettingsUserName       *ui.Signal[string]
	repoSettingsUserEmail      *ui.Signal[string]
	repoSettingsGlobalFallback *ui.Signal[string]
	repoSettingsIgnore         *ui.Signal[string]
	repoSettingsErr            *ui.Signal[string]

	// Phase 3: Group dialog & GitHub OAuth Device Flow
	groupDialogPath  *ui.Signal[string]
	groupDialogDraft *ui.Signal[string]
	deviceCode       *ui.Signal[*github.DeviceCode]
	deviceBusy       *ui.Signal[bool]
	deviceErr        *ui.Signal[string]

	// Focus helpers
	filterRepoEl ui.Element
	summaryEl    ui.Element
	summaryInput *ui.TextInputElement
}

func newApp(statePath string, testMode bool) *app {
	st, _ := store.Load(statePath)
	items := make([]*repoItem, 0, len(st.Repos))
	for i, r := range st.Repos {
		ord := r.Order
		if ord == 0 && i > 0 {
			ord = i
		}
		items = append(items, &repoItem{
			path:     r.Path,
			name:     ui.NewSignal(r.Name),
			group:    ui.NewSignal(strings.TrimSpace(r.Group)),
			order:    ui.NewSignal(ord),
			pinned:   ui.NewSignal(r.Pinned),
			addedAt:  r.AddedAt,
			branch:   ui.NewSignal(r.LastBranch),
			detached: ui.NewSignal(false),
			dirty:    ui.NewSignal(0),
			ahead:    ui.NewSignal(0),
			behind:   ui.NewSignal(0),
			missing:  ui.NewSignal(false),
		})
	}
	collapsed := make(map[string]bool, len(st.Prefs.CollapsedGroups))
	for _, g := range st.Prefs.CollapsedGroups {
		if g != "" {
			collapsed[g] = true
		}
	}
	clientID := strings.TrimSpace(st.Prefs.GitHubClientID)
	if clientID == "" {
		clientID = strings.TrimSpace(githubClientID)
	}
	active := st.ActiveRepo
	if active != "" && !containsRepo(items, active) {
		active = ""
	}
	if active == "" && len(items) > 0 {
		active = items[0].path
	}

	sysDark := false

	a := &app{
		git:       git.New(),
		statePath: statePath,
		testMode:  testMode,

		systemDark:        ui.NewSignal(sysDark),
		appearance:        ui.NewSignal(st.Prefs.Appearance),
		themeName:         ui.NewSignal(st.Prefs.Theme),
		locale:            ui.NewSignal(st.Prefs.Locale),
		diffLayout:        ui.NewSignal(st.Prefs.DiffLayout),
		diffWrap:          ui.NewSignal(st.Prefs.DiffWrap),
		sidebarWidth:      ui.NewSignal(st.Prefs.SidebarWidth),
		listWidth:         ui.NewSignal(st.Prefs.ListWidth),
		historyFilesWidth: ui.NewSignal(st.Prefs.HistoryFilesWidth),
		sidebarCollapsed:     ui.NewSignal(st.Prefs.SidebarCollapsed),
		customWindowControls: isWindows(),
		windowMaximized:      ui.NewSignal(false),
		windowFullScreen:     ui.NewSignal(false),
		editorCmd:         ui.NewSignal(st.Prefs.Editor),
		terminalCmd:       ui.NewSignal(st.Prefs.Terminal),
		cloneDir:          ui.NewSignal(st.Prefs.CloneDir),
		useGHCLI:          ui.NewSignal(st.Prefs.UseGHCLI),
		ghClientID:        ui.NewSignal(clientID),
		autoFetchMinutes:  ui.NewSignal(st.Prefs.AutoFetchMinutes),
		collapsedGroups:   ui.NewSignalFunc(collapsed, nil),

		repos:      ui.NewSignalFunc(items, nil),
		activePath: ui.NewSignal(active),
		repoFilter: ui.NewSignal(""),
		fileDragOn: ui.NewSignal(false),

		activeTab:    ui.NewSignal(tabChanges),
		status:       ui.NewSignalFunc(git.Status{}, nil),
		statusLoaded: ui.NewSignal(false),
		fileFilter:   ui.NewSignal(""),
		selectedFile: ui.NewSignal(""),
		checked:           ui.NewSignalFunc(map[string]bool{}, nil),
		partialFiles:      ui.NewSignalFunc(map[string]bool{}, nil),
		knownFiles:        map[string]bool{},
		diffScope:         ui.NewSignal(git.ScopeUnstaged),
		selectedLineRange: ui.NewSignal(editor.DiffLineRange{}),
		hasLineSelection:  ui.NewSignal(false),

		workDiff:        ui.NewSignalFunc[*git.FileDiff](nil, nil),
		workDiffLoading: ui.NewSignal(false),
		workDiffErr:     ui.NewSignal(""),
		workDiffKey:     ui.NewSignal(""),
		workImgOld:      ui.NewSignalFunc[*decodedImage](nil, nil),
		workImgNew:      ui.NewSignalFunc[*decodedImage](nil, nil),
		imageMode:       ui.NewSignal("2up"),

		stashExpanded:   ui.NewSignal(false),
		selectedStash:   ui.NewSignal(""),
		stashFiles:      ui.NewSignalFunc([]git.ChangedFile{}, nil),
		selectedSFile:   ui.NewSignal(""),
		stashDiff:       ui.NewSignalFunc[*git.FileDiff](nil, nil),
		stashDiffErr:    ui.NewSignal(""),
		stashDiffKey:    ui.NewSignal(""),
		stashImgOld:     ui.NewSignalFunc[*decodedImage](nil, nil),
		stashImgNew:     ui.NewSignalFunc[*decodedImage](nil, nil),
		stashFilesWidth: ui.NewSignal[float32](220),
		dropStashTarget: ui.NewSignal(""),

		commitSummary:       ui.NewSignal(""),
		commitDesc:          ui.NewSignal(""),
		commitAmend:         ui.NewSignal(false),
		commitHintIdx:       ui.NewSignal(0),
		commitHintDismissed: ui.NewSignal(""),
		undoInfo:      ui.NewSignal[*undoCommitInfo](nil),

		commits:        ui.NewSignalFunc([]git.Commit{}, nil),
		commitFilter:   ui.NewSignal(""),
		selectedCommit: ui.NewSignal(""),
		commitFiles:    ui.NewSignalFunc([]git.ChangedFile{}, nil),
		selectedHFile:  ui.NewSignal(""),
		histDiff:       ui.NewSignalFunc[*git.FileDiff](nil, nil),
		histDiffErr:    ui.NewSignal(""),
		histDiffKey:     ui.NewSignal(""),
		histImgOld:      ui.NewSignalFunc[*decodedImage](nil, nil),
		histImgNew:      ui.NewSignalFunc[*decodedImage](nil, nil),
		selectedCommits: ui.NewSignalFunc(map[string]bool{}, nil),

		comparePopOpen: ui.NewSignal(false),
		compareFilter:  ui.NewSignal(""),
		compareBranch:  ui.NewSignal(""),
		compareTab:     ui.NewSignal(0),
		compareBehind:  ui.NewSignalFunc([]git.Commit{}, nil),
		compareAhead:   ui.NewSignalFunc([]git.Commit{}, nil),
		compareLoading: ui.NewSignal(false),

		branchPopOpen:   ui.NewSignal(false),
		branchPopTab:    ui.NewSignal(0),
		morePopOpen:     ui.NewSignal(false),
		branches:        ui.NewSignalFunc([]git.Branch{}, nil),
		branchFilter:    ui.NewSignal(""),
		prs:              ui.NewSignalFunc([]github.PullRequest{}, nil),
		prsLoading:       ui.NewSignal(false),
		prsErr:           ui.NewSignal(""),
		prFilter:         ui.NewSignal(""),
		prChecks:         ui.NewSignalFunc(map[int]*github.CheckSummary{}, nil),
		previewPR:        ui.NewSignal[*github.PullRequest](nil),
		previewPRChecks:  ui.NewSignal[*github.CheckSummary](nil),
		previewPRLoading: ui.NewSignal(false),
		palette:          command.NewState(),
		branchesLoading: ui.NewSignal(false),
		tags:            ui.NewSignalFunc([]git.Tag{}, nil),
		tagsLoading:     ui.NewSignal(false),
		tagFilter:       ui.NewSignal(""),

		syncBusy:  ui.NewSignal(""),
		busy:      ui.NewSignal(false),
		errBanner: ui.NewSignal(""),

		ghUser:         ui.NewSignal[*github.User](nil),
		ghSource:       ui.NewSignal(github.AuthNone),
		ghRepos:        ui.NewSignalFunc([]github.Repository{}, nil),
		ghReposLoading: ui.NewSignal(false),
		ghReposErr:     ui.NewSignal(""),
		ghRepoFilter:   ui.NewSignal(""),

		addDialogOpen: ui.NewSignal(false),
		addDialogTab:  ui.NewSignal(addTabClone),
		cloneSubTab:   ui.NewSignal(0),
		cloneURL:      ui.NewSignal(""),
		cloneDest:     ui.NewSignal(st.Prefs.CloneDir),
		cloneBusy:     ui.NewSignal(false),
		localAddPath:  ui.NewSignal(""),
		createName:    ui.NewSignal(""),
		createParent:  ui.NewSignal(st.Prefs.CloneDir),
		createReadme:  ui.NewSignal(true),
		addDialogErr:  ui.NewSignal(""),

		newBranchOpen:  ui.NewSignal(false),
		newBranchName:  ui.NewSignal(""),
		newBranchStart: ui.NewSignal(""),

		renameBranchOpen: ui.NewSignal(false),
		renameBranchOld:  ui.NewSignal(""),
		renameBranchNew:  ui.NewSignal(""),

		deleteBranchTarget: ui.NewSignal(""),
		discardAlert:       ui.NewSignal[*discardTarget](nil),

		createPROpen:  ui.NewSignal(false),
		createPRTitle: ui.NewSignal(""),
		createPRBody:  ui.NewSignal(""),
		createPRBase:  ui.NewSignal("main"),
		createPRDraft: ui.NewSignal(false),
		createPRBusy:  ui.NewSignal(false),
		createPRErr:   ui.NewSignal(""),

		settingsOpen:       ui.NewSignal(false),
		settingsTab:        ui.NewSignal(0),
		updateAutoCheck:    ui.NewSignal(true),
		updateAutoDownload: ui.NewSignal(false),
		updateAvailable:    ui.NewSignal(""),
		updateLastCheck:    ui.NewSignal(time.Time{}),
		patDraft:     ui.NewSignal(""),
		patBusy:      ui.NewSignal(false),
		patErr:       ui.NewSignal(""),
		ghDetectBusy: ui.NewSignal(false),
		ghDetectErr:  ui.NewSignal(""),

		squashOpen:    ui.NewSignal(false),
		squashSummary: ui.NewSignal(""),
		squashDesc:    ui.NewSignal(""),
		squashCount:   ui.NewSignal(0),

		newTagOpen:      ui.NewSignal(false),
		newTagName:      ui.NewSignal(""),
		newTagTarget:    ui.NewSignal(""),
		newTagMessage:   ui.NewSignal(""),
		deleteTagTarget: ui.NewSignal(""),

		repoSettingsOpen:           ui.NewSignal(false),
		repoSettingsTab:            ui.NewSignal(0),
		repoSettingsRemoteName:     ui.NewSignal("origin"),
		repoSettingsRemoteURL:      ui.NewSignal(""),
		repoSettingsUserName:       ui.NewSignal(""),
		repoSettingsUserEmail:      ui.NewSignal(""),
		repoSettingsGlobalFallback: ui.NewSignal(""),
		repoSettingsIgnore:         ui.NewSignal(""),
		repoSettingsErr:            ui.NewSignal(""),

		groupDialogPath:  ui.NewSignal(""),
		groupDialogDraft: ui.NewSignal(""),
		deviceCode:       ui.NewSignal[*github.DeviceCode](nil),
		deviceBusy:       ui.NewSignal(false),
		deviceErr:        ui.NewSignal(""),
	}
	a.git.GitHubToken = a.getGHToken
	a.palette.Width = 580
	a.palette.Height = 360
	a.mdOpts = markdown.Options{
		PreserveLineBreaks: true,
		WrapCode:           true,
		OnLink:             a.openURL,
	}
	return a
}

func containsRepo(items []*repoItem, path string) bool {
	for _, it := range items {
		if it.path == path {
			return true
		}
	}
	return false
}

func (a *app) post(fn func()) {
	a.mu.Lock()
	c := a.uiCtx
	w := a.win
	a.mu.Unlock()
	if c != nil {
		c.Post(fn)
		return
	}
	if w != nil {
		w.Update(fn)
		return
	}
	fn()
}

func (a *app) toast(msg string) {
	if msg == "" {
		return
	}
	a.mu.Lock()
	c := a.uiCtx
	a.mu.Unlock()
	if c != nil {
		c.Toast(msg)
	}
}

func (a *app) copyText(text string) {
	a.mu.Lock()
	c := a.uiCtx
	a.mu.Unlock()
	if c != nil {
		c.WriteClipboard(text)
	} else {
		mygo.Clipboard.WriteText(text)
	}
	a.toast(locales.Copied())
}

func (a *app) openURL(u string) {
	if u == "" {
		return
	}
	a.mu.Lock()
	c := a.uiCtx
	a.mu.Unlock()
	if c != nil {
		c.OpenURL(u)
		return
	}
	_ = mygo.Shell.OpenExternal(u)
}

func (a *app) isDark() bool {
	switch a.appearance.Get() {
	case "dark":
		return true
	case "light":
		return false
	default:
		return a.systemDark.Get()
	}
}

func (a *app) isDarkPeek() bool {
	switch a.appearance.Peek() {
	case "dark":
		return true
	case "light":
		return false
	default:
		return a.systemDark.Peek()
	}
}

func (a *app) pal() palette {
	return paletteFor(a.themeName.Get(), a.isDark())
}

func (a *app) activeUITheme() *ui.Theme {
	return uiThemeFor(a.themeName.Get(), a.isDark())
}

func (a *app) activeRepoItem() *repoItem {
	p := a.activePath.Get()
	for _, it := range a.repos.Get() {
		if it.path == p {
			return it
		}
	}
	return nil
}

func (a *app) findRepo(path string) *repoItem {
	for _, it := range a.repos.Peek() {
		if it.path == path {
			return it
		}
	}
	return nil
}

func (a *app) saveState() {
	if a.statePath == "" {
		return
	}
	items := a.repos.Peek()
	repos := make([]store.RepoEntry, 0, len(items))
	for _, it := range items {
		repos = append(repos, store.RepoEntry{
			Path:       it.path,
			Name:       it.name.Peek(),
			Group:      it.group.Peek(),
			Order:      it.order.Peek(),
			Pinned:     it.pinned.Peek(),
			LastBranch: it.branch.Peek(),
			AddedAt:    it.addedAt,
		})
	}
	var collapsed []string
	for k, v := range a.collapsedGroups.Peek() {
		if v {
			collapsed = append(collapsed, k)
		}
	}
	sort.Strings(collapsed)
	st := store.State{
		Version:    1,
		Repos:      repos,
		ActiveRepo: a.activePath.Peek(),
		Prefs: store.Prefs{
			Appearance:        a.appearance.Peek(),
			Theme:             a.themeName.Peek(),
			Locale:            a.locale.Peek(),
			DiffLayout:        a.diffLayout.Peek(),
			DiffWrap:          a.diffWrap.Peek(),
			SidebarWidth:      a.sidebarWidth.Peek(),
			ListWidth:         a.listWidth.Peek(),
			HistoryFilesWidth: a.historyFilesWidth.Peek(),
			SidebarCollapsed:  a.sidebarCollapsed.Peek(),
			Editor:            a.editorCmd.Peek(),
			Terminal:          a.terminalCmd.Peek(),
			CloneDir:          a.cloneDir.Peek(),
			UseGHCLI:          a.useGHCLI.Peek(),
			GitHubClientID:    strings.TrimSpace(a.ghClientID.Peek()),
			AutoFetchMinutes:  a.autoFetchMinutes.Peek(),
			CollapsedGroups:   collapsed,
		},
	}
	_ = store.Save(a.statePath, st)
}

func (a *app) setAppearance(v string) {
	a.appearance.Set(v)
	if !a.testMode {
		switch v {
		case "light":
			mygo.Theme.SetSource(mygo.ThemeLight)
		case "dark":
			mygo.Theme.SetSource(mygo.ThemeDark)
		default:
			mygo.Theme.SetSource(mygo.ThemeSystem)
		}
	}
	a.refreshDiffThemes()
	a.saveState()
}

func (a *app) syncWindowMaterial() {
	if a.testMode {
		return
	}
	a.mu.Lock()
	w := a.win
	a.mu.Unlock()
	if w == nil {
		return
	}
	if normalizeThemeName(a.themeName.Peek()) == themeFrost {
		w.SetVibrancy(mygo.VibrancySidebar)
	} else {
		w.SetVibrancy(mygo.VibrancyNone)
	}
}

func (a *app) setThemeName(v string) {
	v = normalizeThemeName(v)
	a.themeName.Set(v)
	a.syncWindowMaterial()
	a.refreshDiffThemes()
	a.saveState()
}

func (a *app) setLocale(v string) {
	a.locale.Set(v)
	mygo.App.SetLocale(v)
	if !a.testMode {
		a.installMenu()
	}
	a.saveState()
}

func (a *app) setDiffLayout(v string) {
	if v != "split" {
		v = "unified"
	}
	if a.diffLayout.Peek() == v {
		return
	}
	a.diffLayout.Set(v)
	a.rebuildWorkDiffKey()
	a.rebuildHistDiffKey()
	a.rebuildStashDiffKey()
	a.saveState()
}

func (a *app) toggleDiffWrap() {
	w := !a.diffWrap.Peek()
	a.diffWrap.Set(w)
	if a.workDiffState != nil {
		a.workDiffState.Wrap = w
		a.workDiffState.Refresh()
	}
	if a.histDiffState != nil {
		a.histDiffState.Wrap = w
		a.histDiffState.Refresh()
	}
	if a.stashDiffState != nil {
		a.stashDiffState.Wrap = w
		a.stashDiffState.Refresh()
	}
	a.saveState()
}

func (a *app) refreshDiffThemes() {
	et := editorThemeFor(a.themeName.Peek(), a.isDarkPeek())
	if a.workDiffState != nil {
		a.workDiffState.Theme = et
		a.workDiffState.Refresh()
	}
	if a.histDiffState != nil {
		a.histDiffState.Theme = et
		a.histDiffState.Refresh()
	}
	if a.stashDiffState != nil {
		a.stashDiffState.Theme = et
		a.stashDiffState.Refresh()
	}
}

func (a *app) diffLayoutEnum() editor.DiffLayout {
	if a.diffLayout.Peek() == "split" {
		return editor.DiffSplit
	}
	return editor.DiffUnified
}

func (a *app) rebuildWorkDiffKey() {
	d := a.workDiff.Peek()
	a.hasLineSelection.Set(false)
	a.selectedLineRange.Set(editor.DiffLineRange{})
	if d == nil || d.Binary || d.TooLarge {
		a.workDiffState = nil
		a.workDiffKey.Set("")
		a.workImgOld.Set(nil)
		a.workImgNew.Set(nil)
		return
	}
	if d.Image {
		a.workDiffState = nil
		a.workDiffKey.Set("")
		if len(d.OldBytes) > 0 || len(d.NewBytes) > 0 {
			a.workImgOld.Set(decodeDiffImage(d.OldBytes))
			a.workImgNew.Set(decodeDiffImage(d.NewBytes))
			// Release raw image bytes after GPU decode; SHA-256 hashes remain for equality checks.
			d.OldBytes = nil
			d.NewBytes = nil
		}
		return
	}
	a.workImgOld.Set(nil)
	a.workImgNew.Set(nil)
	a.workDiffState = a.newDiffState(d.Path, d.OldText, d.NewText)
	a.attachWorkingDiffInteractions(a.workDiffState, d)
	rev := a.workDiffRev.Add(1)
	a.workDiffKey.Set(fmt.Sprintf("w:%d:%s:%s:%s", rev, a.diffLayout.Peek(), d.Scope, d.Path))
}

func (a *app) rebuildHistDiffKey() {
	d := a.histDiff.Peek()
	if d == nil || d.Binary || d.TooLarge {
		a.histDiffState = nil
		a.histDiffKey.Set("")
		a.histImgOld.Set(nil)
		a.histImgNew.Set(nil)
		return
	}
	if d.Image {
		a.histDiffState = nil
		a.histDiffKey.Set("")
		if len(d.OldBytes) > 0 || len(d.NewBytes) > 0 {
			a.histImgOld.Set(decodeDiffImage(d.OldBytes))
			a.histImgNew.Set(decodeDiffImage(d.NewBytes))
			d.OldBytes = nil
			d.NewBytes = nil
		}
		return
	}
	a.histImgOld.Set(nil)
	a.histImgNew.Set(nil)
	a.histDiffState = a.newDiffState(d.Path, d.OldText, d.NewText)
	rev := a.histDiffRev.Add(1)
	a.histDiffKey.Set(fmt.Sprintf("h:%d:%s:%s", rev, a.diffLayout.Peek(), d.Path))
}

func (a *app) newDiffState(path, oldText, newText string) *editor.DiffState {
	oldBuf := editor.NewBuffer(oldText)
	newBuf := editor.NewBuffer(newText)
	lang := editor.LanguageFor(path)
	oldBuf.SetLanguage(lang)
	newBuf.SetLanguage(lang)
	return &editor.DiffState{
		Old:          oldBuf,
		New:          newBuf,
		Layout:       a.diffLayoutEnum(),
		Wrap:         a.diffWrap.Peek(),
		Inline:       editor.DiffInlineWordAlt,
		Indicators:   editor.DiffBars,
		ContextLines: 4,
		Font:         editor.Font{Family: monoFont, Size: 12.5},
		LineHeight:   1.55,
		TabSize:      4,
		Theme:        editorThemeFor(a.themeName.Peek(), a.isDarkPeek()),
	}
}

// --- Startup & Watcher ---

func (a *app) start() {
	if a.testMode {
		return
	}
	a.refreshAllSummaries()
	if p := a.activePath.Peek(); p != "" {
		a.loadActiveRepo(true)
	}
	a.initGitHubAuth()
	a.restartAutoFetch()
}

func (a *app) stopWatcher() {
	a.mu.Lock()
	cancel := a.watchCancel
	a.watchCancel = nil
	a.watchPath = ""
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *app) startWatcher(dir string) {
	if a.testMode || dir == "" {
		return
	}
	a.mu.Lock()
	if a.watchPath == dir {
		a.mu.Unlock()
		return
	}
	if a.watchCancel != nil {
		a.watchCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.watchCancel = cancel
	a.watchPath = dir
	a.mu.Unlock()

	go func() {
		w, err := mygo.WatchFiles(ctx, dir, mygo.FileWatchOptions{
			Recursive: true,
			HintsOnly: true,
			Debounce:  350 * time.Millisecond,
			MaxDelay:  1200 * time.Millisecond,
			Ignore: func(rel string, isDir bool) bool {
				slash := filepath.ToSlash(rel)
				if isDir {
					switch filepath.Base(rel) {
					case "node_modules", ".mygo", "dist", "target", ".next", ".nuxt", ".turbo",
						".cache", ".parcel-cache", ".vite", ".venv", "venv", "__pycache__",
						".pytest_cache", ".mypy_cache", ".gradle", "Pods", "DerivedData", "coverage":
						return true
					}
					if slash == ".git/objects" || slash == ".git/logs" || slash == ".git/hooks" || slash == ".git/fsmonitor--daemon" {
						return true
					}
				}
				return strings.HasPrefix(slash, ".git/index.lock")
			},
		})
		if err != nil {
			return
		}
		defer w.Close()
		for {
			_, err := w.Next(ctx)
			if err != nil {
				return
			}
			// Defer background git refreshes while minimized/hidden so idle background
			// operation uses zero CPU, disk I/O, and subprocess spawns; onWindowActivated
			// flushes the dirty state once when the user brings Treen back.
			if a.windowHidden.Load() {
				a.dirtyWhileHidden.Store(true)
				continue
			}
			a.post(func() {
				if a.activePath.Peek() == dir && !a.busy.Peek() && !a.windowHidden.Load() {
					a.refreshStatus(false)
				}
			})
		}
	}()
}

// --- Repository management ---

func (a *app) sortedRepos() []*repoItem {
	items := slices.Clone(a.repos.Get())
	q := strings.ToLower(strings.TrimSpace(a.repoFilter.Get()))
	if q != "" {
		out := items[:0]
		for _, it := range items {
			if strings.Contains(strings.ToLower(it.name.Get()), q) ||
				strings.Contains(strings.ToLower(it.path), q) ||
				strings.Contains(strings.ToLower(it.branch.Get()), q) {
				out = append(out, it)
			}
		}
		items = out
	}
	sort.SliceStable(items, func(i, j int) bool {
		pi, pj := items[i].pinned.Get(), items[j].pinned.Get()
		if pi != pj {
			return pi
		}
		oi, oj := items[i].order.Get(), items[j].order.Get()
		if oi != oj {
			return oi < oj
		}
		return strings.ToLower(items[i].name.Get()) < strings.ToLower(items[j].name.Get())
	})
	return items
}

func (a *app) selectRepo(path string) {
	path = filepath.Clean(path)
	if a.activePath.Peek() == path && a.statusLoaded.Peek() {
		return
	}
	a.activePath.Set(path)
	a.errBanner.Set("")
	a.fileFilter.Set("")
	a.commitFilter.Set("")
	a.selectedFile.Set("")
	a.selectedCommit.Set("")
	a.releaseWorkingDiff()
	a.diffScope.Set(git.ScopeUnstaged)
	a.selectedStash.Set("")
	a.stashExpanded.Set(false)
	a.stashFiles.Set(nil)
	a.selectedSFile.Set("")
	a.stashDiff.Set(nil)
	a.stashDiffKey.Set("")
	a.stashDiffState = nil
	a.stashImgOld.Set(nil)
	a.stashImgNew.Set(nil)
	a.releaseHistoryDiff()
	a.selectedCommits.Set(map[string]bool{})
	a.commitAnchor = ""
	a.compareBranch.Set("")
	a.comparePopOpen.Set(false)
	a.compareBehind.Set(nil)
	a.compareAhead.Set(nil)
	a.tags.Set(nil)
	a.commitFiles.Set(nil)
	a.commits.Set(nil)
	a.branches.Set(nil)
	a.prs.Set(nil)
	a.prsErr.Set("")
	a.prChecks.Set(map[int]*github.CheckSummary{})
	a.closePRPreview()
	a.branchPopOpen.Set(false)
	a.morePopOpen.Set(false)
	a.commitAmend.Set(false)
	a.undoInfo.Set(nil)
	a.statusLoaded.Set(false)
	a.knownFiles = map[string]bool{}
	a.knownFilesRepo = ""
	a.checked.Set(map[string]bool{})
	a.partialFiles.Set(map[string]bool{})
	a.saveState()
	a.loadActiveRepo(true)
}

func (a *app) addRepoPath(raw string) error {
	dir := filepath.Clean(strings.TrimSpace(raw))
	if dir == "" || dir == "." {
		return fmt.Errorf("%s", locales.NotAGitRepo())
	}
	top, err := a.git.TopLevel(context.Background(), dir)
	if err != nil {
		return fmt.Errorf("%s", locales.NotAGitRepo())
	}
	if !containsRepo(a.repos.Peek(), top) {
		_ = a.addRepoPathQuiet(top)
		a.toast(locales.RepoAdded(filepath.Base(top)))
	}
	a.selectRepo(top)
	return nil
}

func (a *app) removeRepo(path string) {
	items := a.repos.Peek()
	next := make([]*repoItem, 0, len(items))
	for _, it := range items {
		if it.path != path {
			next = append(next, it)
		}
	}
	a.repos.Set(next)
	if a.activePath.Peek() == path {
		a.stopWatcher()
		if len(next) > 0 {
			a.selectRepo(next[0].path)
		} else {
			a.activePath.Set("")
			a.status.Set(git.Status{})
			a.statusLoaded.Set(false)
			a.commits.Set(nil)
			a.workDiff.Set(nil)
			a.workDiffKey.Set("")
		}
	}
	a.saveState()
}

func (a *app) togglePinRepo(path string) {
	if it := a.findRepo(path); it != nil {
		it.pinned.Set(!it.pinned.Peek())
		// Bump repos slice signal so sorted view re-evaluates cleanly if needed.
		a.repos.Set(slices.Clone(a.repos.Peek()))
		a.saveState()
	}
}

func (a *app) refreshAllSummaries() {
	a.refreshAllSummariesForce(true)
}

func (a *app) refreshAllSummariesForce(force bool) {
	items := slices.Clone(a.repos.Peek())
	active := a.activePath.Peek()

	var targets []*repoItem
	for _, it := range items {
		if it.path == active {
			continue
		}
		targets = append(targets, it)
	}
	if len(targets) == 0 {
		return
	}

	now := time.Now()
	a.mu.Lock()
	if a.summariesInFlight || (!force && now.Sub(a.lastSummariesAt) < 1500*time.Millisecond) {
		a.mu.Unlock()
		return
	}
	a.summariesInFlight = true
	a.lastSummariesAt = now
	a.mu.Unlock()

	go func() {
		defer func() {
			a.mu.Lock()
			a.summariesInFlight = false
			a.mu.Unlock()
		}()
		const maxWorkers = 4
		sem := make(chan struct{}, maxWorkers)
		var wg sync.WaitGroup
		for _, it := range targets {
			item := it
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				sum, err := a.git.Summary(ctx, item.path)
				if err != nil {
					return
				}
				a.post(func() {
					item.branch.Set(sum.Branch)
					item.detached.Set(sum.Detached)
					item.dirty.Set(sum.Dirty)
					item.ahead.Set(sum.Ahead)
					item.behind.Set(sum.Behind)
					item.missing.Set(sum.Missing)
				})
			}()
		}
		wg.Wait()
	}()
}

// onWindowActivated refreshes the active repository and (throttled) updates
// sidebar dirty/ahead/behind badges for all inactive repositories when the
// user restores or focuses the window.
func (a *app) onWindowActivated() {
	a.windowHidden.Store(false)
	a.dirtyWhileHidden.Store(false)
	if a.activePath.Peek() != "" {
		a.refreshStatus(false)
		if a.activeTab.Peek() == tabHistory {
			if cur := a.selectedCommit.Peek(); cur != "" && a.histDiff.Peek() == nil && a.histImgOld.Peek() == nil && a.histImgNew.Peek() == nil {
				a.selectCommit(cur)
			}
		}
	}
	a.refreshAllSummariesForce(false)
	a.autoDetectGitHubCLI()
}

func (a *app) onWindowShown() {
	wasHidden := a.windowHidden.Swap(false)
	dirty := a.dirtyWhileHidden.Swap(false)
	if wasHidden || dirty {
		a.onWindowActivated()
	}
}

func (a *app) onWindowHidden() {
	a.windowHidden.Store(true)
	a.post(func() { a.trimIdleMemory(false) })
}

func (a *app) releaseWorkingDiff() {
	a.diffGen.Add(1)
	a.workDiff.Set(nil)
	a.workDiffKey.Set("")
	a.workDiffState = nil
	a.workDiffErr.Set("")
	a.workImgOld.Set(nil)
	a.workImgNew.Set(nil)
	a.hasLineSelection.Set(false)
	a.selectedLineRange.Set(editor.DiffLineRange{})
	a.lastWorkDiffStamp = workDiffStamp{}
}

func (a *app) releaseHistoryDiff() {
	a.hdiffGen.Add(1)
	a.commitFiles.Set(nil)
	a.selectedHFile.Set("")
	a.histDiff.Set(nil)
	a.histDiffKey.Set("")
	a.histDiffState = nil
	a.histDiffErr.Set("")
	a.histImgOld.Set(nil)
	a.histImgNew.Set(nil)
}

// trimIdleMemory drops transient/off-screen caches when Treen is minimized,
// hidden, or receives an OS memory warning, and returns freed pages to the OS.
func (a *app) trimIdleMemory(forceGC bool) {
	if !a.addDialogOpen.Peek() && len(a.ghRepos.Peek()) > 0 {
		a.ghRepos.Set(nil)
	}
	if !a.branchPopOpen.Peek() {
		if len(a.prs.Peek()) > 0 {
			a.prs.Set(nil)
		}
		if len(a.prChecks.Peek()) > 0 {
			a.prChecks.Set(map[int]*github.CheckSummary{})
		}
		if a.previewPR.Peek() != nil {
			a.closePRPreview()
		}
	}
	if !a.stashExpanded.Peek() && a.selectedStash.Peek() == "" && (a.stashDiff.Peek() != nil || len(a.stashFiles.Peek()) > 0) {
		a.closeStashView()
	}
	if a.activeTab.Peek() == tabChanges {
		a.releaseHistoryDiff()
	} else {
		a.releaseWorkingDiff()
	}
	if a.testMode {
		return
	}
	now := time.Now()
	a.mu.Lock()
	shouldGC := forceGC || now.Sub(a.lastGCTrimAt) >= 30*time.Second
	if shouldGC {
		a.lastGCTrimAt = now
	}
	a.mu.Unlock()
	if shouldGC {
		go func() {
			runtime.GC()
			debug.FreeOSMemory()
		}()
	}
}

// refreshAll performs an explicit user-triggered refresh of the active
// repository, its history, and every inactive repository's sidebar badge.
func (a *app) refreshAll() {
	a.refreshStatus(true)
	a.refreshHistory()
	a.refreshCompareIfActive()
	a.refreshAllSummaries()
}

func (a *app) setActiveTab(idx int) {
	prev := a.activeTab.Peek()
	a.activeTab.Set(idx)
	if a.activePath.Peek() == "" {
		return
	}
	if idx == tabHistory {
		if prev != tabHistory {
			a.releaseWorkingDiff()
		}
		a.refreshHistory()
		a.refreshCompareIfActive()
		if cur := a.selectedCommit.Peek(); cur != "" && a.histDiff.Peek() == nil && a.histImgOld.Peek() == nil && a.histImgNew.Peek() == nil {
			a.selectCommit(cur)
		}
	} else if idx == tabChanges {
		if prev != tabChanges {
			a.releaseHistoryDiff()
		}
		a.refreshStatus(false)
	}
}

func historyRelevantChanged(prev, next git.Status) bool {
	return prev.HeadOID != next.HeadOID ||
		prev.Branch != next.Branch ||
		prev.Unborn != next.Unborn ||
		prev.Detached != next.Detached ||
		prev.Upstream != next.Upstream ||
		prev.UpstreamGone != next.UpstreamGone ||
		prev.Ahead != next.Ahead ||
		prev.Behind != next.Behind
}

func (a *app) loadActiveRepo(includeHistory bool) {
	dir := a.activePath.Peek()
	if dir == "" {
		a.stopWatcher()
		return
	}
	a.refreshStatus(true)
	if includeHistory {
		a.refreshHistory()
	}
	a.startWatcher(dir)
}

func (a *app) refreshStatus(reloadSelectedDiff bool) {
	dir := a.activePath.Peek()
	if dir == "" {
		return
	}
	gen := a.statusGen.Add(1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		st, err := a.git.Status(ctx, dir)
		a.post(func() {
			if gen != a.statusGen.Load() || a.activePath.Peek() != dir {
				return
			}
			if err != nil {
				a.errBanner.Set(err.Error())
				a.statusLoaded.Set(true)
				return
			}
			prev := a.status.Peek()
			wasLoaded := a.statusLoaded.Peek()
			a.status.Set(*st)
			a.statusLoaded.Set(true)
			if it := a.findRepo(dir); it != nil {
				it.branch.Set(st.DisplayBranch())
				it.detached.Set(st.Detached)
				it.dirty.Set(len(st.Files))
				it.ahead.Set(st.Ahead)
				it.behind.Set(st.Behind)
				it.missing.Set(st.Missing)
			}
			if a.win != nil {
				a.win.SetTitle(filepath.Base(dir) + " — Treen")
			}
			a.reconcileChecked(dir, st.Files)
			a.reconcileSelectedStash(st.Stashes)
			a.reconcileSelectedFile(st.Files, st.Unborn, reloadSelectedDiff)

			commits := a.commits.Peek()
			historyOutOfSync := !st.Unborn && st.HeadOID != "" && strings.TrimSpace(a.commitFilter.Peek()) == "" &&
				(len(commits) == 0 || commits[0].Hash != st.HeadOID)
			if wasLoaded && (historyRelevantChanged(prev, *st) || historyOutOfSync) {
				a.refreshHistory()
				a.refreshCompareIfActive()
			}
		})
	}()
}

func (a *app) reconcileChecked(dir string, files []git.ChangedFile) {
	prev := a.checked.Peek()
	freshRepo := a.knownFilesRepo != dir
	hasStaged, hasUnstaged := false, false
	if freshRepo {
		for _, f := range files {
			if f.Staged {
				hasStaged = true
			}
			if f.Unstaged {
				hasUnstaged = true
			}
		}
	}
	next := make(map[string]bool, len(files))
	partial := make(map[string]bool)
	known := make(map[string]bool, len(files))
	for _, f := range files {
		known[f.Path] = true
		if f.PartiallyStaged() {
			partial[f.Path] = true
			next[f.Path] = true
			continue
		}
		if !freshRepo && a.knownFiles[f.Path] {
			next[f.Path] = prev[f.Path]
		} else if freshRepo && hasStaged && hasUnstaged {
			next[f.Path] = f.Staged
		} else {
			next[f.Path] = true
		}
	}
	a.knownFiles = known
	a.knownFilesRepo = dir
	a.checked.Set(next)
	a.partialFiles.Set(partial)
}

func (a *app) reconcileSelectedFile(files []git.ChangedFile, unborn, forceReload bool) {
	cur := a.selectedFile.Peek()
	var chosen *git.ChangedFile
	for i := range files {
		if files[i].Path == cur {
			chosen = &files[i]
			break
		}
	}
	if chosen == nil {
		if len(files) > 0 {
			chosen = &files[0]
			a.selectedFile.Set(chosen.Path)
			a.diffScope.Set(defaultScopeForFile(*chosen))
			forceReload = true
		} else {
			a.selectedFile.Set("")
			a.releaseWorkingDiff()
			return
		}
	}
	if a.activeTab.Peek() != tabChanges {
		return
	}
	a.loadWorkingDiffMode(*chosen, unborn, forceReload || a.workDiff.Peek() == nil)
}

func (a *app) selectWorkingFile(f git.ChangedFile) {
	a.selectedStash.Set("")
	if a.selectedFile.Peek() == f.Path && a.workDiff.Peek() != nil {
		a.loadWorkingDiffMode(f, a.status.Peek().Unborn, false)
		return
	}
	a.selectedFile.Set(f.Path)
	a.diffScope.Set(defaultScopeForFile(f))
	a.loadWorkingDiff(f, a.status.Peek().Unborn)
}

func fileDiffsEqual(a, b *git.FileDiff) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Path == b.Path &&
		a.OldPath == b.OldPath &&
		a.Status == b.Status &&
		a.Scope == b.Scope &&
		a.OldText == b.OldText &&
		a.NewText == b.NewText &&
		a.Additions == b.Additions &&
		a.Deletions == b.Deletions &&
		a.Binary == b.Binary &&
		a.Image == b.Image &&
		a.TooLarge == b.TooLarge &&
		a.Size == b.Size &&
		a.OldSize == b.OldSize &&
		a.NewSize == b.NewSize &&
		a.Conflicts == b.Conflicts &&
		a.OldHash == b.OldHash &&
		a.NewHash == b.NewHash
}

// computeWorkDiffStamp returns a lightweight stat-only fingerprint for f and
// reports whether skipping WorkingDiffScoped is safe (outside the 2-second
// racily-clean mtime window, with a readable .git/index).
func computeWorkDiffStamp(dir, headOID string, unborn bool, f git.ChangedFile, scope git.DiffScope) (workDiffStamp, bool) {
	st := workDiffStamp{
		dir:          dir,
		headOID:      headOID,
		unborn:       unborn,
		path:         f.Path,
		oldPath:      f.OldPath,
		status:       f.Status,
		indexCode:    f.IndexCode,
		workTreeCode: f.WorkTreeCode,
		scope:        scope,
	}
	idxInfo, err := os.Stat(filepath.Join(dir, ".git", "index"))
	if err != nil {
		return st, false
	}
	st.indexSize = idxInfo.Size()
	st.indexModNano = idxInfo.ModTime().UnixNano()
	now := time.Now()
	if now.Sub(idxInfo.ModTime()) < 2*time.Second {
		return st, false
	}
	full := filepath.Join(dir, filepath.FromSlash(f.Path))
	if info, err := os.Stat(full); err == nil {
		st.fileExists = true
		st.fileSize = info.Size()
		st.fileModNano = info.ModTime().UnixNano()
		if now.Sub(info.ModTime()) < 2*time.Second {
			return st, false
		}
	} else if !os.IsNotExist(err) {
		return st, false
	}
	return st, true
}

func (a *app) loadWorkingDiff(f git.ChangedFile, unborn bool) {
	a.loadWorkingDiffMode(f, unborn, true)
}

func (a *app) loadWorkingDiffMode(f git.ChangedFile, unborn, forceRebuild bool) {
	dir := a.activePath.Peek()
	if dir == "" {
		return
	}
	scope := normalizeScopeForFile(f, a.diffScope.Peek())
	if scope != a.diffScope.Peek() {
		a.diffScope.Set(scope)
	}
	headOID := a.status.Peek().HeadOID
	stamp, skipSafe := computeWorkDiffStamp(dir, headOID, unborn, f, scope)
	if !forceRebuild && skipSafe && a.workDiff.Peek() != nil && a.workDiffErr.Peek() == "" && stamp == a.lastWorkDiffStamp {
		return
	}
	gen := a.diffGen.Add(1)
	if forceRebuild {
		a.workDiffLoading.Set(true)
		a.workDiffErr.Set("")
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		d, err := a.git.WorkingDiffScoped(ctx, dir, f, unborn, scope)
		a.post(func() {
			if gen != a.diffGen.Load() || a.activePath.Peek() != dir || a.selectedFile.Peek() != f.Path || a.activeTab.Peek() != tabChanges {
				return
			}
			a.workDiffLoading.Set(false)
			if err != nil {
				a.workDiffErr.Set(err.Error())
				a.workDiff.Set(nil)
				a.workDiffKey.Set("")
				a.workImgOld.Set(nil)
				a.workImgNew.Set(nil)
				a.lastWorkDiffStamp = workDiffStamp{}
				return
			}
			a.workDiffErr.Set("")
			a.lastWorkDiffStamp = stamp
			if !forceRebuild && fileDiffsEqual(a.workDiff.Peek(), d) {
				return
			}
			a.workDiff.Set(d)
			a.rebuildWorkDiffKey()
		})
	}()
}

// --- Selection & Commit ---

func (a *app) filteredFiles() []git.ChangedFile {
	files := a.status.Get().Files
	q := strings.ToLower(strings.TrimSpace(a.fileFilter.Get()))
	if q == "" {
		return files
	}
	out := make([]git.ChangedFile, 0, len(files))
	for _, f := range files {
		if strings.Contains(strings.ToLower(f.Path), q) {
			out = append(out, f)
		}
	}
	return out
}

func (a *app) isFileChecked(path string) bool {
	return a.checked.Get()[path]
}

func (a *app) toggleFileChecked(path string) {
	if a.partialFiles.Peek()[path] {
		// Clicking a partially staged file promotes it to fully staged.
		for _, f := range a.status.Peek().Files {
			if f.Path == path {
				a.stageWholeFile(f)
				return
			}
		}
	}
	cur := a.checked.Peek()
	next := make(map[string]bool, len(cur)+1)
	for k, v := range cur {
		next[k] = v
	}
	next[path] = !next[path]
	a.checked.Set(next)
}

func (a *app) checkedCount() (checked, total int) {
	files := a.status.Get().Files
	m := a.checked.Get()
	p := a.partialFiles.Get()
	total = len(files)
	for _, f := range files {
		if m[f.Path] || p[f.Path] {
			checked++
		}
	}
	return checked, total
}

func (a *app) toggleAllChecked() {
	files := a.status.Peek().Files
	if len(files) == 0 {
		return
	}
	m := a.checked.Peek()
	p := a.partialFiles.Peek()
	all := true
	for _, f := range files {
		if !m[f.Path] || p[f.Path] {
			all = false
			break
		}
	}
	next := make(map[string]bool, len(files))
	for _, f := range files {
		next[f.Path] = !all
	}
	a.partialFiles.Set(map[string]bool{})
	a.checked.Set(next)
}

func (a *app) toggleAmend() {
	next := !a.commitAmend.Peek()
	a.commitAmend.Set(next)
	if !next {
		return
	}
	if strings.TrimSpace(a.commitSummary.Peek()) != "" {
		return
	}
	dir := a.activePath.Peek()
	if dir == "" || a.status.Peek().Unborn {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		last, err := a.git.LastCommit(ctx, dir)
		if err != nil || last == nil {
			return
		}
		a.post(func() {
			if a.commitAmend.Peek() && strings.TrimSpace(a.commitSummary.Peek()) == "" {
				a.commitSummary.Set(last.Subject)
				a.commitDesc.Set(last.Body)
			}
		})
	}()
}

func (a *app) canCommit() bool {
	if a.busy.Get() {
		return false
	}
	st := a.status.Get()
	if st.Missing || st.HasConflicts() {
		return false
	}
	if strings.TrimSpace(a.commitSummary.Get()) == "" {
		return false
	}
	if a.commitAmend.Get() {
		return !st.Unborn
	}
	c, _ := a.checkedCount()
	return c > 0
}

func (a *app) commit() {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	summary := strings.TrimSpace(a.commitSummary.Peek())
	desc := strings.TrimSpace(a.commitDesc.Peek())
	amend := a.commitAmend.Peek()
	st := a.status.Peek()
	m := a.checked.Peek()
	p := a.partialFiles.Peek()
	var stageFull, keepPartial, unstage []git.ChangedFile
	for _, f := range st.Files {
		switch {
		case p[f.Path]:
			keepPartial = append(keepPartial, f)
		case m[f.Path]:
			stageFull = append(stageFull, f)
		default:
			unstage = append(unstage, f)
		}
	}
	allFull := len(stageFull) == len(st.Files) && len(keepPartial) == 0
	if summary == "" || (!amend && len(stageFull) == 0 && len(keepPartial) == 0) {
		return
	}

	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := a.git.CommitWithSelection(ctx, dir, summary, desc, stageFull, keepPartial, unstage, allFull, amend, st.Unborn)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.commitSummary.Set("")
			a.commitDesc.Set("")
			a.commitAmend.Set(false)
			a.undoInfo.Set(&undoCommitInfo{repoPath: dir, summary: summary, description: desc})
			if a.compareBranch.Peek() == "" {
				a.selectedCommit.Set("")
				a.selectedCommits.Set(map[string]bool{})
				a.commitAnchor = ""
			}
			a.toast(locales.Committed())
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshCompareIfActive()
		})
	}()
}

func (a *app) undoLastCommit() {
	dir := a.activePath.Peek()
	info := a.undoInfo.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.UndoLastCommit(ctx, dir)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			if info != nil && info.repoPath == dir {
				a.commitSummary.Set(info.summary)
				a.commitDesc.Set(info.description)
			}
			a.undoInfo.Set(nil)
			a.toast(locales.UndoneCommit())
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshCompareIfActive()
		})
	}()
}

// --- Discard & Ignore & Stash ---

func (a *app) confirmDiscard(target *discardTarget) {
	dir := a.activePath.Peek()
	if dir == "" || target == nil || a.busy.Peek() {
		return
	}
	unborn := a.status.Peek().Unborn
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if target.all {
			err = a.git.DiscardAll(ctx, dir, unborn)
		} else {
			err = a.git.DiscardFile(ctx, dir, target.file, unborn)
		}
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.Discarded())
			a.refreshStatus(true)
		})
	}()
}

func (a *app) ignorePattern(pattern string) {
	dir := a.activePath.Peek()
	if dir == "" || pattern == "" {
		return
	}
	if err := git.AddToGitIgnore(dir, pattern); err != nil {
		a.errBanner.Set(err.Error())
		return
	}
	a.toast(locales.Ignored(pattern))
	a.refreshStatus(true)
}

func (a *app) stashAll() {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.StashPush(ctx, dir, "Saved by Treen", true)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.stashExpanded.Set(true)
			a.toast(locales.Stashed())
			a.refreshStatus(true)
		})
	}()
}

func (a *app) popStash() {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.StashPop(ctx, dir, "")
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.StashPopped())
			a.refreshStatus(true)
		})
	}()
}

func (a *app) abortMerge() {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.AbortMerge(ctx, dir)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.MergeAborted())
			a.refreshStatus(true)
		})
	}()
}

// --- Sync (Fetch / Pull / Push / Publish) ---

func (a *app) runSync() {
	st := a.status.Peek()
	if !st.HasRemote || st.Missing {
		return
	}
	switch {
	case st.NeedsPublish():
		a.push(true)
	case st.Behind > 0:
		a.pull()
	case st.Ahead > 0:
		a.push(false)
	default:
		a.fetch(a.activePath.Peek())
	}
}

func (a *app) fetch(dir string) {
	if dir == "" || a.syncBusy.Peek() != "" {
		return
	}
	remote := "origin"
	if dir == a.activePath.Peek() && a.status.Peek().RemoteName != "" {
		remote = a.status.Peek().RemoteName
	}
	a.syncBusy.Set("fetch")
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		err := a.git.Fetch(ctx, dir, remote)
		a.post(func() {
			a.syncBusy.Set("")
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.Fetched(remote))
			if dir == a.activePath.Peek() {
				a.refreshStatus(false)
				a.refreshHistory()
			} else {
				a.refreshAllSummaries()
			}
		})
	}()
}

func (a *app) pull() {
	dir := a.activePath.Peek()
	if dir == "" || a.syncBusy.Peek() != "" {
		return
	}
	a.syncBusy.Set("pull")
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		err := a.git.Pull(ctx, dir)
		a.post(func() {
			a.syncBusy.Set("")
			if err != nil {
				a.errBanner.Set(err.Error())
				a.refreshStatus(true)
				return
			}
			a.toast(locales.Pulled())
			a.refreshStatus(true)
			a.refreshHistory()
		})
	}()
}

func (a *app) push(publish bool) {
	dir := a.activePath.Peek()
	if dir == "" || a.syncBusy.Peek() != "" {
		return
	}
	st := a.status.Peek()
	if !st.HasRemote || st.Missing || st.Detached || st.Unborn {
		return
	}
	remote := st.RemoteName
	if remote == "" {
		remote = "origin"
	}
	branch := st.Branch
	setUpstream := publish || st.Upstream == "" || st.UpstreamGone
	a.syncBusy.Set("push")
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		err := a.git.Push(ctx, dir, remote, branch, setUpstream)
		a.post(func() {
			a.syncBusy.Set("")
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.undoInfo.Set(nil)
			if setUpstream {
				a.toast(locales.Published(branch))
			} else {
				a.toast(locales.Pushed(remote))
			}
			a.refreshStatus(false)
			a.refreshHistory()
		})
	}()
}

// --- History ---

func (a *app) refreshHistory() {
	dir := a.activePath.Peek()
	if dir == "" {
		return
	}
	query := a.commitFilter.Peek()
	gen := a.commitGen.Add(1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		list, err := a.git.Log(ctx, dir, 250, query)
		a.post(func() {
			if gen != a.commitGen.Load() || a.activePath.Peek() != dir {
				return
			}
			if err != nil {
				if ctx.Err() == nil && !a.status.Peek().Missing {
					a.errBanner.Set(err.Error())
				}
				return
			}
			prev := a.commits.Peek()
			prevTop := ""
			if len(prev) > 0 {
				prevTop = prev[0].Hash
			}
			a.commits.Set(list)

			if sel := a.selectedCommits.Peek(); len(sel) > 0 {
				inList := make(map[string]bool, len(list))
				for _, c := range list {
					inList[c.Hash] = true
				}
				pruned := make(map[string]bool, len(sel))
				changed := false
				for h, v := range sel {
					if v && inList[h] {
						pruned[h] = true
					} else {
						changed = true
					}
				}
				if changed {
					a.selectedCommits.Set(pruned)
				}
			}

			if a.compareBranch.Peek() != "" {
				return
			}

			cur := a.selectedCommit.Peek()
			found := false
			for _, c := range list {
				if c.Hash == cur {
					found = true
					break
				}
			}
			newTopArrived := prevTop != "" && cur == prevTop && len(list) > 0 && list[0].Hash != prevTop
			if !found || newTopArrived {
				if len(list) > 0 {
					if newTopArrived {
						if sel := a.selectedCommits.Peek(); len(sel) == 1 && sel[prevTop] {
							a.selectedCommits.Set(map[string]bool{list[0].Hash: true})
							a.commitAnchor = list[0].Hash
						}
					}
					if a.activeTab.Peek() == tabHistory {
						a.selectCommit(list[0].Hash)
					} else {
						// Keep selection synced without allocating off-screen commit diffs on Changes tab.
						a.selectedCommit.Set(list[0].Hash)
						a.releaseHistoryDiff()
					}
				} else {
					a.selectedCommit.Set("")
					a.releaseHistoryDiff()
				}
			} else if cur != "" && a.activeTab.Peek() == tabHistory && a.histDiff.Peek() == nil && a.histImgOld.Peek() == nil && a.histImgNew.Peek() == nil && len(a.commitFiles.Peek()) == 0 {
				a.selectCommit(cur)
			}
		})
	}()
}

func (a *app) selectCommit(hash string) {
	dir := a.activePath.Peek()
	if dir == "" || hash == "" {
		return
	}
	a.selectedCommit.Set(hash)
	a.selectedHFile.Set("")
	a.histDiff.Set(nil)
	a.histDiffKey.Set("")
	a.histDiffErr.Set("")
	gen := a.hdiffGen.Add(1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		files, err := a.git.CommitFiles(ctx, dir, hash)
		a.post(func() {
			if gen != a.hdiffGen.Load() || a.selectedCommit.Peek() != hash || a.activeTab.Peek() != tabHistory {
				return
			}
			if err != nil {
				a.histDiffErr.Set(err.Error())
				return
			}
			a.commitFiles.Set(files)
			if len(files) > 0 {
				a.selectHistoryFile(hash, files[0])
			}
		})
	}()
}

func (a *app) selectHistoryFile(hash string, f git.ChangedFile) {
	dir := a.activePath.Peek()
	if dir == "" || hash == "" {
		return
	}
	a.selectedHFile.Set(f.Path)
	a.histDiffErr.Set("")
	gen := a.hdiffGen.Add(1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		d, err := a.git.CommitDiff(ctx, dir, hash, f)
		a.post(func() {
			if gen != a.hdiffGen.Load() || a.selectedCommit.Peek() != hash || a.activeTab.Peek() != tabHistory {
				return
			}
			if err != nil {
				a.histDiffErr.Set(err.Error())
				return
			}
			a.histDiff.Set(d)
			a.rebuildHistDiffKey()
		})
	}()
}

func (a *app) currentCommit() *git.Commit {
	h := a.selectedCommit.Get()
	for _, list := range [][]git.Commit{a.commits.Get(), a.compareBehind.Get(), a.compareAhead.Get()} {
		for _, c := range list {
			if c.Hash == h {
				cp := c
				return &cp
			}
		}
	}
	return nil
}

func (a *app) revertCommit(c git.Commit) {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := a.git.Revert(ctx, dir, c.Hash)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				a.refreshStatus(true)
				return
			}
			a.toast(locales.RevertedCommit(c.ShortHash))
			a.refreshStatus(true)
			a.refreshHistory()
		})
	}()
}

func (a *app) cherryPickCommit(c git.Commit) {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := a.git.CherryPick(ctx, dir, c.Hash)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				a.refreshStatus(true)
				return
			}
			a.toast(locales.CherryPicked(c.ShortHash))
			a.refreshStatus(true)
			a.refreshHistory()
		})
	}()
}

// --- Branches ---

func (a *app) openBranchPopover() {
	if a.activePath.Peek() == "" || a.status.Peek().Missing {
		return
	}
	open := !a.branchPopOpen.Peek()
	a.branchPopOpen.Set(open)
	if open {
		a.branchFilter.Set("")
		a.tagFilter.Set("")
		a.prFilter.Set("")
		a.refreshBranches()
		switch a.branchPopTab.Peek() {
		case 1:
			a.refreshTags()
		case 2:
			a.refreshPullRequests()
		}
	}
}

func (a *app) refreshBranches() {
	dir := a.activePath.Peek()
	if dir == "" {
		return
	}
	gen := a.branchGen.Add(1)
	a.branchesLoading.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		list, err := a.git.Branches(ctx, dir)
		a.post(func() {
			if gen != a.branchGen.Load() || a.activePath.Peek() != dir {
				return
			}
			a.branchesLoading.Set(false)
			if err != nil {
				return
			}
			a.branches.Set(list)
		})
	}()
}

func (a *app) checkoutBranch(b git.Branch) {
	dir := a.activePath.Peek()
	if dir == "" || a.busy.Peek() || b.IsCurrent {
		a.branchPopOpen.Set(false)
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	a.branchPopOpen.Set(false)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := a.git.Checkout(ctx, dir, b.Name, b.IsRemote)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.undoInfo.Set(nil)
			a.toast(locales.BranchSwitched(b.ShortName))
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshBranches()
		})
	}()
}

func (a *app) createBranch(name, startPoint string) {
	dir := a.activePath.Peek()
	name = strings.TrimSpace(name)
	if dir == "" || name == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.CreateBranch(ctx, dir, name, startPoint, true)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.newBranchOpen.Set(false)
			a.newBranchName.Set("")
			a.newBranchStart.Set("")
			a.branchPopOpen.Set(false)
			a.toast(locales.BranchCreated(name))
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshBranches()
		})
	}()
}

func (a *app) renameBranch(oldName, newName string) {
	dir := a.activePath.Peek()
	newName = strings.TrimSpace(newName)
	if dir == "" || oldName == "" || newName == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.RenameBranch(ctx, dir, oldName, newName)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.renameBranchOpen.Set(false)
			a.toast(locales.BranchRenamed(newName))
			a.refreshStatus(false)
			a.refreshBranches()
		})
	}()
}

func (a *app) deleteBranch(name string) {
	dir := a.activePath.Peek()
	if dir == "" || name == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.git.DeleteBranch(ctx, dir, name, false)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.BranchDeleted(name))
			a.refreshBranches()
		})
	}()
}

func (a *app) mergeBranch(name string) {
	dir := a.activePath.Peek()
	target := a.status.Peek().Branch
	if dir == "" || name == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	a.branchPopOpen.Set(false)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := a.git.Merge(ctx, dir, name)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				a.refreshStatus(true)
				return
			}
			a.toast(locales.BranchMerged(name, target))
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshCompareIfActive()
		})
	}()
}

// --- Add / Clone / Create dialogs ---

func (a *app) setCloneDir(dir string) {
	dir = filepath.Clean(strings.TrimSpace(dir))
	if dir == "" || dir == "." {
		return
	}
	if a.cloneDir.Peek() == dir {
		return
	}
	a.cloneDir.Set(dir)
	a.saveState()
}

func (a *app) cloneBaseDir() string {
	cur := strings.TrimSpace(a.cloneDest.Peek())
	if cur == "" {
		return a.cloneDir.Peek()
	}
	clean := filepath.Clean(cur)
	if a.lastCloneRepoName != "" && filepath.Base(clean) == a.lastCloneRepoName {
		parent := filepath.Dir(clean)
		if parent != "" && parent != "." {
			return parent
		}
	}
	return clean
}

func (a *app) applyCloneRepoName(name string) {
	name = strings.TrimSpace(name)
	base := a.cloneBaseDir()
	a.lastCloneRepoName = name
	if base == "" {
		return
	}
	if name == "" || filepath.Base(base) == name {
		a.cloneDest.Set(base)
		return
	}
	a.cloneDest.Set(filepath.Join(base, name))
}

func (a *app) selectGitHubCloneRepo(r github.Repository) {
	a.cloneURL.Set(r.CloneURL)
	name := strings.TrimSpace(r.Name)
	if name == "" {
		name = git.RepoNameFromURL(r.CloneURL)
	}
	a.applyCloneRepoName(name)
}

func (a *app) pickCloneBaseDir(p string) {
	p = filepath.Clean(strings.TrimSpace(p))
	if p == "" || p == "." {
		return
	}
	name := git.RepoNameFromURL(a.cloneURL.Peek())
	base := p
	if name != "" && filepath.Base(p) == name {
		if parent := filepath.Dir(p); parent != "" && parent != "." && parent != p {
			base = parent
		}
		a.cloneDest.Set(p)
	} else if name != "" {
		a.cloneDest.Set(filepath.Join(p, name))
	} else {
		a.cloneDest.Set(p)
	}
	a.lastCloneRepoName = name
	a.setCloneDir(base)
}

func (a *app) resolveBrowseStartDir(raw string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		p = strings.TrimSpace(a.cloneDir.Peek())
	}
	for p != "" && p != "." {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	return ""
}

func (a *app) openAddDialog(tab int) {
	a.addDialogTab.Set(tab)
	a.addDialogErr.Set("")
	a.cloneURL.Set("")
	a.lastCloneRepoName = ""
	a.cloneDest.Set(a.cloneDir.Peek())
	a.localAddPath.Set("")
	a.createName.Set("")
	a.createParent.Set(a.cloneDir.Peek())
	a.addDialogOpen.Set(true)
	if tab == addTabClone && a.cloneSubTab.Peek() == 1 && a.ghUser.Peek() != nil && len(a.ghRepos.Peek()) == 0 {
		a.refreshGitHubRepos()
	}
}

func (a *app) browseFolder(defaultPath string, onPick func(string)) {
	if a.testMode {
		return
	}
	startDir := a.resolveBrowseStartDir(defaultPath)
	a.mu.Lock()
	win := a.win
	a.mu.Unlock()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:            win,
			DefaultPath:       startDir,
			Directory:         true,
			CreateDirectories: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() { onPick(paths[0]) })
	}()
}

func (a *app) submitAddLocal() {
	if err := a.addRepoPath(a.localAddPath.Peek()); err != nil {
		a.addDialogErr.Set(err.Error())
		return
	}
	a.addDialogOpen.Set(false)
}

func (a *app) submitClone() {
	rawURL := strings.TrimSpace(a.cloneURL.Peek())
	dest := strings.TrimSpace(a.cloneDest.Peek())
	if rawURL == "" || dest == "" || a.cloneBusy.Peek() {
		return
	}
	dest = filepath.Clean(dest)
	// If dest equals the base clone directory and exists, append the repo folder name.
	if info, err := os.Stat(dest); err == nil && info.IsDir() {
		if name := git.RepoNameFromURL(rawURL); name != "" {
			if entries, _ := os.ReadDir(dest); len(entries) > 0 || dest == filepath.Clean(a.cloneDir.Peek()) {
				dest = filepath.Join(dest, name)
			}
		}
	}
	a.cloneBusy.Set(true)
	a.addDialogErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		err := a.git.Clone(ctx, rawURL, dest)
		a.post(func() {
			a.cloneBusy.Set(false)
			if err != nil {
				a.addDialogErr.Set(err.Error())
				return
			}
			if parent := filepath.Dir(dest); parent != "" && parent != "." && parent != dest {
				a.setCloneDir(parent)
			}
			a.addDialogOpen.Set(false)
			_ = a.addRepoPath(dest)
			a.toast(locales.Cloned(filepath.Base(dest)))
		})
	}()
}

func (a *app) submitCreateRepo() {
	name := strings.TrimSpace(a.createName.Peek())
	parent := strings.TrimSpace(a.createParent.Peek())
	readme := a.createReadme.Peek()
	if name == "" || parent == "" || a.cloneBusy.Peek() {
		return
	}
	parent = filepath.Clean(parent)
	target := filepath.Join(parent, name)
	a.cloneBusy.Set(true)
	a.addDialogErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := a.git.Init(ctx, target, "main", readme, "")
		a.post(func() {
			a.cloneBusy.Set(false)
			if err != nil {
				a.addDialogErr.Set(err.Error())
				return
			}
			a.setCloneDir(parent)
			a.addDialogOpen.Set(false)
			_ = a.addRepoPath(target)
			a.toast(locales.RepoCreated(name))
		})
	}()
}

// --- GitHub integration ---

func (a *app) getGHToken() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.ghToken
}

func (a *app) setGHToken(tok string, src github.AuthSource, user *github.User) {
	a.mu.Lock()
	a.ghToken = tok
	a.mu.Unlock()
	a.ghSource.Set(src)
	a.ghUser.Set(user)
}

func (a *app) initGitHubAuth() {
	if a.testMode {
		return
	}
	useGH := a.useGHCLI.Peek()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if raw, err := mygo.Secrets.Service(secretService).Get(secretGHToken); err == nil {
			if tok := strings.TrimSpace(string(raw)); tok != "" {
				if u, err := github.New(tok).CurrentUser(ctx); err == nil {
					a.post(func() { a.setGHToken(tok, github.AuthToken, u) })
					return
				}
			}
		}
		if useGH {
			if tok := github.DetectGHToken(ctx); tok != "" {
				if u, err := github.New(tok).CurrentUser(ctx); err == nil {
					a.post(func() { a.setGHToken(tok, github.AuthGHCLI, u) })
					return
				}
			}
		}
		a.post(func() { a.setGHToken("", github.AuthNone, nil) })
	}()
}

func (a *app) autoDetectGitHubCLI() {
	if a.testMode || a.ghUser.Peek() != nil || !a.useGHCLI.Peek() || a.ghDetectBusy.Peek() {
		return
	}
	a.mu.Lock()
	if a.ghAutoInFlight || time.Since(a.lastGHAutoAt) < 5*time.Second {
		a.mu.Unlock()
		return
	}
	a.ghAutoInFlight = true
	a.lastGHAutoAt = time.Now()
	a.mu.Unlock()
	go func() {
		defer func() {
			a.mu.Lock()
			a.ghAutoInFlight = false
			a.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		tok, err := github.DetectGHTokenDetail(ctx)
		if err != nil || tok == "" {
			return
		}
		u, err := github.New(tok).CurrentUser(ctx)
		if err != nil {
			return
		}
		a.post(func() {
			if a.ghUser.Peek() != nil {
				return
			}
			a.ghDetectErr.Set("")
			a.setGHToken(tok, github.AuthGHCLI, u)
			a.ghRepos.Set(nil)
		})
	}()
}

func (a *app) detectGitHubCLI() {
	if a.ghDetectBusy.Peek() {
		return
	}
	a.useGHCLI.Set(true)
	a.saveState()
	if a.testMode {
		return
	}
	ensureDesktopPATH()
	a.ghDetectBusy.Set(true)
	a.ghDetectErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		tok, err := github.DetectGHTokenDetail(ctx)
		if err != nil {
			a.post(func() {
				a.ghDetectBusy.Set(false)
				switch {
				case errors.Is(err, github.ErrGHNotFound):
					a.ghDetectErr.Set(locales.GhNotFound())
				case errors.Is(err, github.ErrGHNotLoggedIn):
					a.ghDetectErr.Set(locales.GhNotLoggedIn())
				default:
					a.ghDetectErr.Set(err.Error())
				}
			})
			return
		}
		u, err := github.New(tok).CurrentUser(ctx)
		if err != nil {
			a.post(func() {
				a.ghDetectBusy.Set(false)
				a.ghDetectErr.Set(err.Error())
			})
			return
		}
		a.post(func() {
			a.ghDetectBusy.Set(false)
			a.ghDetectErr.Set("")
			a.setGHToken(tok, github.AuthGHCLI, u)
			a.ghRepos.Set(nil)
			a.toast(locales.GhSignedInToast(u.Login))
		})
	}()
}

func (a *app) saveGitHubToken() {
	tok := strings.TrimSpace(a.patDraft.Peek())
	if tok == "" || a.patBusy.Peek() {
		return
	}
	a.patBusy.Set(true)
	a.patErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		u, err := github.New(tok).CurrentUser(ctx)
		if err != nil {
			a.post(func() {
				a.patBusy.Set(false)
				a.patErr.Set(err.Error())
			})
			return
		}
		if !a.testMode {
			_ = mygo.Secrets.Service(secretService).Set(secretGHToken, []byte(tok))
		}
		a.post(func() {
			a.patBusy.Set(false)
			a.patDraft.Set("")
			a.ghDetectErr.Set("")
			a.setGHToken(tok, github.AuthToken, u)
			a.ghRepos.Set(nil)
			a.toast(locales.TokenSaved())
		})
	}()
}

func (a *app) signOutGitHub() {
	if !a.testMode {
		_ = mygo.Secrets.Service(secretService).Delete(secretGHToken)
	}
	a.setGHToken("", github.AuthNone, nil)
	a.ghRepos.Set(nil)
	a.ghDetectErr.Set("")
	a.useGHCLI.Set(false)
	a.saveState()
	a.toast(locales.SignedOut())
}

func (a *app) refreshGitHubRepos() {
	tok := a.getGHToken()
	if tok == "" {
		return
	}
	a.ghReposLoading.Set(true)
	a.ghReposErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		list, err := github.New(tok).ListRepos(ctx)
		a.post(func() {
			a.ghReposLoading.Set(false)
			if err != nil {
				a.ghReposErr.Set(err.Error())
				return
			}
			a.ghRepos.Set(list)
		})
	}()
}

func (a *app) refreshPullRequests() {
	st := a.status.Peek()
	if st.GitHubOwner == "" || st.GitHubRepo == "" {
		a.prs.Set(nil)
		a.prsErr.Set("")
		return
	}
	tok := a.getGHToken()
	gen := a.prGen.Add(1)
	a.prsLoading.Set(true)
	a.prsErr.Set("")
	owner, repo := st.GitHubOwner, st.GitHubRepo
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		list, err := github.New(tok).ListPullRequests(ctx, owner, repo)
		a.post(func() {
			if gen != a.prGen.Load() {
				return
			}
			a.prsLoading.Set(false)
			if err != nil {
				a.prsErr.Set(err.Error())
				return
			}
			a.prs.Set(list)
			a.fetchPRChecks(owner, repo, list, gen)
		})
	}()
}

func (a *app) checkoutPR(pr github.PullRequest) {
	dir := a.activePath.Peek()
	st := a.status.Peek()
	if dir == "" || a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.errBanner.Set("")
	a.branchPopOpen.Set(false)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		err := a.git.CheckoutPR(ctx, dir, st.RemoteName, pr.Number, pr.Head.Ref)
		a.post(func() {
			a.busy.Set(false)
			if err != nil {
				a.errBanner.Set(err.Error())
				return
			}
			a.toast(locales.CheckedOutPR(strconv.Itoa(pr.Number)))
			a.refreshStatus(true)
			a.refreshHistory()
			a.refreshBranches()
		})
	}()
}

func (a *app) openCreatePR() {
	st := a.status.Peek()
	if st.GitHubOwner == "" || st.GitHubRepo == "" || st.Branch == "" {
		return
	}
	a.branchPopOpen.Set(false)
	a.createPRErr.Set("")
	a.createPRDraft.Set(false)
	if a.getGHToken() == "" {
		// Fall back smoothly to GitHub's web compare page when not signed in.
		a.openURL(github.CompareURL(st.GitHubOwner, st.GitHubRepo, st.Branch))
		return
	}
	title := strings.ReplaceAll(strings.ReplaceAll(st.Branch, "-", " "), "_", " ")
	if idx := strings.LastIndexByte(title, '/'); idx >= 0 {
		title = title[idx+1:]
	}
	if len(title) > 0 {
		title = strings.ToUpper(title[:1]) + title[1:]
	}
	a.createPRTitle.Set(title)
	a.createPRBody.Set("")
	dir := a.activePath.Peek()
	a.createPRBase.Set(a.git.DefaultBranch(context.Background(), dir))
	a.createPROpen.Set(true)
}

func (a *app) submitCreatePR() {
	st := a.status.Peek()
	title := strings.TrimSpace(a.createPRTitle.Peek())
	base := strings.TrimSpace(a.createPRBase.Peek())
	if title == "" || base == "" || a.createPRBusy.Peek() || st.GitHubOwner == "" || st.Branch == "" {
		return
	}
	body := strings.TrimSpace(a.createPRBody.Peek())
	draft := a.createPRDraft.Peek()
	tok := a.getGHToken()
	owner, repo, head := st.GitHubOwner, st.GitHubRepo, st.Branch
	a.createPRBusy.Set(true)
	a.createPRErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		pr, err := github.New(tok).CreatePullRequest(ctx, owner, repo, github.CreatePullRequestRequest{
			Title: title,
			Body:  body,
			Head:  head,
			Base:  base,
			Draft: draft,
		})
		a.post(func() {
			a.createPRBusy.Set(false)
			if err != nil {
				a.createPRErr.Set(err.Error())
				return
			}
			a.createPROpen.Set(false)
			a.toast(locales.PrCreated(strconv.Itoa(pr.Number)))
			if pr.HTMLURL != "" {
				a.openURL(pr.HTMLURL)
			}
			a.refreshPullRequests()
		})
	}()
}

// --- External launchers ---

func (a *app) openEditorFor(path string) {
	if path == "" {
		return
	}
	if err := openInEditor(path, a.editorCmd.Peek()); err != nil {
		a.errBanner.Set(err.Error())
	}
}

func (a *app) openTerminalFor(dir string) {
	if dir == "" {
		return
	}
	if err := openInTerminal(dir, a.terminalCmd.Peek()); err != nil {
		a.errBanner.Set(err.Error())
	}
}

func (a *app) revealPath(path string) {
	if path == "" || a.testMode {
		return
	}
	mygo.Shell.ShowItemInFolder(path)
}

func (a *app) openNewBranchDialog(startPoint string) {
	a.branchPopOpen.Set(false)
	a.newBranchName.Set("")
	a.newBranchStart.Set(startPoint)
	a.newBranchOpen.Set(true)
}

func (a *app) openRenameBranchDialog(name string) {
	a.branchPopOpen.Set(false)
	a.renameBranchOld.Set(name)
	a.renameBranchNew.Set(name)
	a.renameBranchOpen.Set(true)
}

func (a *app) toggleSidebar() {
	a.sidebarCollapsed.Set(!a.sidebarCollapsed.Peek())
	a.saveState()
}

func (a *app) minimizeWindow() {
	a.mu.Lock()
	w := a.win
	a.mu.Unlock()
	if w != nil {
		w.Minimize()
	}
}

func (a *app) toggleMaximizeWindow() {
	a.mu.Lock()
	w := a.win
	a.mu.Unlock()
	if w != nil {
		w.ToggleMaximize()
	}
}

func (a *app) closeWindow() {
	a.mu.Lock()
	w := a.win
	a.mu.Unlock()
	if w != nil {
		w.Close()
	}
}

func (a *app) toggleDiffLayout() {
	if a.diffLayout.Peek() == "split" {
		a.setDiffLayout("unified")
	} else {
		a.setDiffLayout("split")
	}
}
