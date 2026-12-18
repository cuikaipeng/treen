// Package store persists Treen's repository list and user preferences as JSON.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// RepoEntry is a saved repository shown in the fixed sidebar.
type RepoEntry struct {
	Path       string    `json:"path"`
	Name       string    `json:"name"`
	Group      string    `json:"group,omitempty"`
	Order      int       `json:"order,omitempty"`
	Pinned     bool      `json:"pinned,omitempty"`
	LastBranch string    `json:"lastBranch,omitempty"`
	AddedAt    time.Time `json:"addedAt"`
}

// Prefs holds persistent user preferences.
type Prefs struct {
	Appearance        string   `json:"appearance"` // "system", "light", "dark"
	Theme             string   `json:"theme"`      // "frost", "ink", "graphite", "grove"
	Locale            string   `json:"locale"`     // "", "en", "zh-Hans"
	DiffLayout        string   `json:"diffLayout"` // "unified", "split"
	DiffWrap          bool     `json:"diffWrap"`
	SidebarWidth      float32  `json:"sidebarWidth"`
	ListWidth         float32  `json:"listWidth"`
	HistoryFilesWidth float32  `json:"historyFilesWidth"`
	SidebarCollapsed  bool     `json:"sidebarCollapsed,omitempty"`
	Editor            string   `json:"editor,omitempty"`
	Terminal          string   `json:"terminal,omitempty"`
	CloneDir          string   `json:"cloneDir,omitempty"`
	UseGHCLI          bool     `json:"useGHCLI"`
	GitHubClientID    string   `json:"githubClientID,omitempty"`
	AutoFetchMinutes  int      `json:"autoFetchMinutes"` // 0 = off, 5, 15, 30
	CollapsedGroups   []string `json:"collapsedGroups,omitempty"`
}

// DefaultPrefs returns balanced defaults for a first launch.
func DefaultPrefs() Prefs {
	home, _ := os.UserHomeDir()
	cloneDir := ""
	if home != "" {
		cloneDir = filepath.Join(home, "Documents", "GitHub")
	}
	return Prefs{
		Appearance:        "system",
		Theme:             "frost",
		Locale:            "",
		DiffLayout:        "unified",
		DiffWrap:          true,
		SidebarWidth:      236,
		ListWidth:         292,
		HistoryFilesWidth: 224,
		CloneDir:          cloneDir,
		UseGHCLI:          true,
		AutoFetchMinutes:  0,
	}
}

// State is the root persisted JSON document.
type State struct {
	Version    int         `json:"version"`
	Repos      []RepoEntry `json:"repos"`
	ActiveRepo string      `json:"activeRepo,omitempty"`
	Prefs      Prefs       `json:"prefs"`
}

// DefaultState returns an empty initialized State.
func DefaultState() State {
	return State{
		Version: 1,
		Prefs:   DefaultPrefs(),
	}
}

// Load reads State from path, returning DefaultState when the file does not exist.
func Load(path string) (State, error) {
	st := DefaultState()
	if path == "" {
		return st, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return st, err
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return DefaultState(), err
	}
	normalize(&st)
	return st, nil
}

// Save atomically writes State to path.
func Save(path string, st State) error {
	if path == "" {
		return nil
	}
	normalize(&st)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func normalize(st *State) {
	st.Version = 1
	def := DefaultPrefs()
	if st.Prefs.Appearance != "light" && st.Prefs.Appearance != "dark" {
		st.Prefs.Appearance = "system"
	}
	switch st.Prefs.Theme {
	case "frost", "ink", "graphite", "grove":
		// valid
	case "paper", "obsidian":
		st.Prefs.Theme = "ink"
	default:
		st.Prefs.Theme = "frost"
	}
	if st.Prefs.DiffLayout != "split" {
		st.Prefs.DiffLayout = "unified"
	}
	if st.Prefs.SidebarWidth < 180 || st.Prefs.SidebarWidth > 480 {
		st.Prefs.SidebarWidth = def.SidebarWidth
	}
	if st.Prefs.ListWidth < 200 || st.Prefs.ListWidth > 560 {
		st.Prefs.ListWidth = def.ListWidth
	}
	if st.Prefs.HistoryFilesWidth < 150 || st.Prefs.HistoryFilesWidth > 420 {
		st.Prefs.HistoryFilesWidth = def.HistoryFilesWidth
	}
	if st.Prefs.CloneDir == "" {
		st.Prefs.CloneDir = def.CloneDir
	}
	if st.Prefs.AutoFetchMinutes < 0 || st.Prefs.AutoFetchMinutes > 1440 {
		st.Prefs.AutoFetchMinutes = 0
	}
	for i := range st.Repos {
		st.Repos[i].Path = filepath.Clean(st.Repos[i].Path)
		if st.Repos[i].Name == "" {
			st.Repos[i].Name = filepath.Base(st.Repos[i].Path)
		}
	}
}
