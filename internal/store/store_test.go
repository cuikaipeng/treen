package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.json")
	st, err := Load(p)
	if err != nil {
		t.Fatalf("load missing: %v", err)
	}
	if st.Prefs.Theme != "frost" || st.Prefs.Appearance != "system" || st.Prefs.DiffLayout != "unified" || !st.Prefs.DiffWrap || st.Prefs.AutoFetchMinutes != 0 {
		t.Fatalf("unexpected defaults: %+v", st.Prefs)
	}
	st.Repos = []RepoEntry{{Path: "/tmp/demo/../demo", Pinned: true, AddedAt: time.Now().UTC().Truncate(time.Second)}}
	st.ActiveRepo = "/tmp/demo"
	st.Prefs.Theme = "graphite"
	st.Prefs.SidebarWidth = 280
	if err := Save(p, st); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := Load(p)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if len(got.Repos) != 1 || got.Repos[0].Name != "demo" || !got.Repos[0].Pinned || got.Prefs.Theme != "graphite" || got.Prefs.SidebarWidth != 280 {
		t.Fatalf("unexpected round-trip state: %+v", got)
	}

	// Verify all 4 themes persist and legacy ids migrate cleanly.
	for _, th := range []string{"frost", "ink", "graphite", "grove"} {
		st.Prefs.Theme = th
		if err := Save(p, st); err != nil {
			t.Fatalf("save %s: %v", th, err)
		}
		re, err := Load(p)
		if err != nil || re.Prefs.Theme != th {
			t.Fatalf("expected theme %s, got %q (err=%v)", th, re.Prefs.Theme, err)
		}
	}
	st.Prefs.Theme = "obsidian"
	if err := Save(p, st); err != nil {
		t.Fatalf("save legacy: %v", err)
	}
	re, err := Load(p)
	if err != nil || re.Prefs.Theme != "ink" {
		t.Fatalf("expected legacy obsidian to migrate to ink, got %q (err=%v)", re.Prefs.Theme, err)
	}
}
