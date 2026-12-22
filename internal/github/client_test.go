package github

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestClientEndpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok_123" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"Bad credentials"}`))
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/user":
			_ = json.NewEncoder(w).Encode(User{Login: "ada", Name: "Ada"})
		case r.Method == http.MethodGet && r.URL.Path == "/user/repos":
			_ = json.NewEncoder(w).Encode([]Repository{{ID: 1, FullName: "ada/treen", CloneURL: "https://github.com/ada/treen.git"}})
		case r.Method == http.MethodGet && r.URL.Path == "/repos/ada/treen/pulls":
			_, _ = w.Write([]byte(`[{"number":7,"title":"Polish diff","user":{"login":"ada"},"head":{"ref":"feat"},"base":{"ref":"main"}}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/repos/ada/treen/pulls":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"number":8,"title":"New PR","html_url":"https://github.com/ada/treen/pull/8"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := New("tok_123")
	c.BaseURL = srv.URL
	ctx := context.Background()

	u, err := c.CurrentUser(ctx)
	if err != nil || u.Login != "ada" {
		t.Fatalf("CurrentUser: %+v %v", u, err)
	}
	repos, err := c.ListRepos(ctx)
	if err != nil || len(repos) != 1 {
		t.Fatalf("ListRepos: %+v %v", repos, err)
	}
	prs, err := c.ListPullRequests(ctx, "ada", "treen")
	if err != nil || len(prs) != 1 || prs[0].Number != 7 {
		t.Fatalf("ListPullRequests: %+v %v", prs, err)
	}
	pr, err := c.CreatePullRequest(ctx, "ada", "treen", CreatePullRequestRequest{Title: "New PR", Head: "feat", Base: "main"})
	if err != nil || pr.Number != 8 {
		t.Fatalf("CreatePullRequest: %+v %v", pr, err)
	}
}

func TestDeviceFlowAndChecks(t *testing.T) {
	polls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/login/device/code":
			_, _ = w.Write([]byte(`{"device_code":"dev_1","user_code":"ABCD-1234","verification_uri":"https://github.com/login/device","expires_in":900,"interval":5}`))
		case r.Method == http.MethodPost && r.URL.Path == "/login/oauth/access_token":
			polls++
			if polls == 1 {
				_, _ = w.Write([]byte(`{"error":"authorization_pending"}`))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"gho_ok"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/ada/treen/commits/abc/check-runs":
			_, _ = w.Write([]byte(`{"check_runs":[{"name":"test","status":"completed","conclusion":"success"},{"name":"lint","status":"completed","conclusion":"failure","html_url":"https://example.com/lint"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/ada/treen/commits/abc/status":
			_, _ = w.Write([]byte(`{"statuses":[{"context":"legacy","state":"pending"},{"context":"test","state":"success"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := New("tok")
	c.BaseURL = srv.URL
	c.AuthBaseURL = srv.URL
	ctx := context.Background()

	dc, err := c.RequestDeviceCode(ctx, "Ov23test", "repo")
	if err != nil || dc.UserCode != "ABCD-1234" {
		t.Fatalf("RequestDeviceCode: %+v %v", dc, err)
	}
	if _, st, err := c.PollDeviceToken(ctx, "Ov23test", dc.DeviceCode); err != nil || st != PollPending {
		t.Fatalf("poll 1: st=%s err=%v", st, err)
	}
	if tok, st, err := c.PollDeviceToken(ctx, "Ov23test", dc.DeviceCode); err != nil || st != PollOK || tok != "gho_ok" {
		t.Fatalf("poll 2: tok=%q st=%s err=%v", tok, st, err)
	}

	checks, err := c.GetCommitChecks(ctx, "ada", "treen", "abc")
	if err != nil || checks.Total != 3 || checks.Passed != 1 || checks.Failed != 1 || checks.Pending != 1 || checks.State != "failure" {
		t.Fatalf("checks: %+v (%v)", checks, err)
	}
}

func TestDetectGHTokenDetail(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses POSIX shell script shim")
	}
	dir := t.TempDir()
	ghBin := filepath.Join(dir, "gh")

	// 1. Logged-in shim returns a token.
	if err := os.WriteFile(ghBin, []byte("#!/bin/sh\necho gho_fake_test_token\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	tok, err := DetectGHTokenDetail(context.Background())
	if err != nil || tok != "gho_fake_test_token" {
		t.Fatalf("DetectGHTokenDetail(ok) = (%q, %v), want (gho_fake_test_token, nil)", tok, err)
	}

	// 2. Signed-out shim maps to ErrGHNotLoggedIn.
	if err := os.WriteFile(ghBin, []byte("#!/bin/sh\necho 'no oauth token found for github.com' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = DetectGHTokenDetail(context.Background())
	if !errors.Is(err, ErrGHNotLoggedIn) {
		t.Fatalf("DetectGHTokenDetail(logged out) err = %v, want ErrGHNotLoggedIn", err)
	}

	// 3. Fallback to plain `gh auth token` if --hostname flag is rejected.
	if err := os.WriteFile(ghBin, []byte("#!/bin/sh\nif [ \"$3\" = \"--hostname\" ]; then echo 'unknown flag: --hostname' >&2; exit 1; fi\necho gho_legacy_token\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	tok, err = DetectGHTokenDetail(context.Background())
	if err != nil || tok != "gho_legacy_token" {
		t.Fatalf("DetectGHTokenDetail(fallback) = (%q, %v), want (gho_legacy_token, nil)", tok, err)
	}

	// 4. Live GH_TOKEN env var works even when gh CLI reports signed out.
	if err := os.WriteFile(ghBin, []byte("#!/bin/sh\necho 'no oauth token found' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_TOKEN", "ghp_from_env")
	tok, err = DetectGHTokenDetail(context.Background())
	if err != nil || tok != "ghp_from_env" {
		t.Fatalf("DetectGHTokenDetail(env fallback) = (%q, %v), want (ghp_from_env, nil)", tok, err)
	}
}

func TestWindowsProxyParsingAndBypass(t *testing.T) {
	if got := parseWindowsProxyServer("127.0.0.1:7890", "https"); got != "http://127.0.0.1:7890" {
		t.Fatalf("bare host:port = %q", got)
	}
	if got := parseWindowsProxyServer("http=127.0.0.1:7890;https=127.0.0.1:7891", "https"); got != "http://127.0.0.1:7891" {
		t.Fatalf("per-scheme https = %q", got)
	}
	if got := parseWindowsProxyServer("socks=127.0.0.1:1080", "https"); got != "socks5://127.0.0.1:1080" {
		t.Fatalf("socks = %q", got)
	}
	if !matchesProxyBypass("intranet", "<local>;*.corp.example") {
		t.Fatalf("expected <local> to bypass bare hostname")
	}
	if !matchesProxyBypass("git.corp.example", "<local>;*.corp.example") {
		t.Fatalf("expected wildcard suffix bypass")
	}
	if matchesProxyBypass("api.github.com", "<local>;*.corp.example;127.0.0.1;localhost") {
		t.Fatalf("expected api.github.com not bypassed")
	}
}
