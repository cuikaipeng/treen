// Package github provides a lightweight, dependency-free GitHub REST API v3
// client plus token discovery via the GitHub CLI (gh).
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var (
	// ErrGHNotFound reports that the GitHub CLI (gh) binary could not be located.
	ErrGHNotFound = errors.New("gh CLI not found")
	// ErrGHNotLoggedIn reports that gh is installed but has no active login session.
	ErrGHNotLoggedIn = errors.New("gh CLI is not signed in")
)

const defaultBaseURL = "https://api.github.com"

// AuthSource describes where the active GitHub credential came from.
type AuthSource string

const (
	AuthNone   AuthSource = ""
	AuthGHCLI  AuthSource = "gh"
	AuthToken  AuthSource = "token"
	AuthDevice AuthSource = "device"
)

// User represents the authenticated GitHub account.
type User struct {
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	HTMLURL   string `json:"html_url"`
}

// Repository represents a GitHub repository returned for cloning.
type Repository struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	FullName      string    `json:"full_name"`
	Description   string    `json:"description"`
	Private       bool      `json:"private"`
	CloneURL      string    `json:"clone_url"`
	SSHURL        string    `json:"ssh_url"`
	HTMLURL       string    `json:"html_url"`
	DefaultBranch string    `json:"default_branch"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Label is a GitHub issue or pull request label.
type Label struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// PullRequest represents an open GitHub pull request.
type PullRequest struct {
	Number       int       `json:"number"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	State        string    `json:"state"`
	Draft        bool      `json:"draft"`
	HTMLURL      string    `json:"html_url"`
	Comments     int       `json:"comments"`
	Additions    int       `json:"additions"`
	Deletions    int       `json:"deletions"`
	ChangedFiles int       `json:"changed_files"`
	Labels       []Label   `json:"labels"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	User         struct {
		Login string `json:"login"`
	} `json:"user"`
	Head struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

// CheckItem represents a single CI check run or commit status context.
type CheckItem struct {
	Name       string
	State      string // "success", "failure", "pending", "neutral"
	Conclusion string
	HTMLURL    string
}

// CheckSummary aggregates all check runs and commit statuses for a commit SHA.
type CheckSummary struct {
	State   string // "success", "failure", "pending", ""
	Total   int
	Passed  int
	Failed  int
	Pending int
	Checks  []CheckItem
}

// Client talks to the GitHub REST API with an optional bearer token.
type Client struct {
	BaseURL     string
	AuthBaseURL string
	Token       string
	HTTPClient  *http.Client
}

// New returns a GitHub client authenticated with token (may be empty for public endpoints).
func New(token string) *Client {
	return &Client{
		BaseURL: defaultBaseURL,
		Token:   strings.TrimSpace(token),
		HTTPClient: &http.Client{
			Timeout:   15 * time.Second,
			Transport: liveTransport,
		},
	}
}

func findGHBinary() (string, error) {
	if p, err := exec.LookPath("gh"); err == nil {
		return p, nil
	}
	binName := "gh"
	if runtime.GOOS == "windows" {
		binName = "gh.exe"
	}
	seen := make(map[string]struct{})
	for _, dir := range platformGHSearchDirs() {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		cand := filepath.Join(dir, binName)
		key := cand
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand, nil
		}
	}
	return "", ErrGHNotFound
}

// DetectGHTokenDetail locates the local `gh` CLI (checking live OS PATH and common
// package-manager install locations, even if `gh` was installed after the app started)
// and reads its active github.com token.
func DetectGHTokenDetail(ctx context.Context) (string, error) {
	bin, findErr := findGHBinary()
	if findErr == nil {
		tok, err := runGHAuthToken(ctx, bin, "auth", "token", "--hostname", "github.com")
		if err != nil {
			// Fall back to plain `gh auth token` for older gh releases or non-default host setups.
			if tok2, err2 := runGHAuthToken(ctx, bin, "auth", "token"); err2 == nil {
				return tok2, nil
			} else if errors.Is(err2, ErrGHNotLoggedIn) {
				err = err2
			}
		} else {
			return tok, nil
		}
		if envTok := firstNonEmpty(platformLiveEnv("GH_TOKEN"), platformLiveEnv("GITHUB_TOKEN")); envTok != "" {
			return envTok, nil
		}
		return "", err
	}
	if envTok := firstNonEmpty(platformLiveEnv("GH_TOKEN"), platformLiveEnv("GITHUB_TOKEN")); envTok != "" {
		return envTok, nil
	}
	return "", findErr
}

func runGHAuthToken(ctx context.Context, bin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	hideWindow(cmd)
	if cfgDir := platformLiveEnv("GH_CONFIG_DIR"); cfgDir != "" && os.Getenv("GH_CONFIG_DIR") == "" {
		cmd.Env = append(os.Environ(), "GH_CONFIG_DIR="+cfgDir)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		low := strings.ToLower(msg)
		if strings.Contains(low, "no oauth token") ||
			strings.Contains(low, "not logged") ||
			strings.Contains(low, "gh auth login") ||
			strings.Contains(low, "no accounts") ||
			strings.Contains(low, "failed to get token") ||
			strings.Contains(low, "not found") {
			return "", ErrGHNotLoggedIn
		}
		if msg != "" {
			return "", fmt.Errorf("gh auth token: %s", msg)
		}
		return "", fmt.Errorf("gh auth token: %w", err)
	}
	tok := strings.TrimSpace(string(out))
	if tok == "" {
		return "", ErrGHNotLoggedIn
	}
	return tok, nil
}

// DetectGHToken asks the local `gh` CLI for its active OAuth token, returning "" if unavailable.
func DetectGHToken(ctx context.Context) string {
	tok, _ := DetectGHTokenDetail(ctx)
	return tok
}

func (c *Client) base() string {
	if c != nil && c.BaseURL != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return defaultBaseURL
}

func (c *Client) http() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var r io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base()+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Treen-Git-Client")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.http().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Message string `json:"message"`
			Errors  []struct {
				Message string `json:"message"`
			} `json:"errors"`
		}
		if json.Unmarshal(raw, &apiErr) == nil && apiErr.Message != "" {
			if len(apiErr.Errors) > 0 && apiErr.Errors[0].Message != "" {
				return fmt.Errorf("GitHub: %s (%s)", apiErr.Message, apiErr.Errors[0].Message)
			}
			return fmt.Errorf("GitHub: %s", apiErr.Message)
		}
		return fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// CurrentUser fetches the profile of the authenticated GitHub user.
func (c *Client) CurrentUser(ctx context.Context) (*User, error) {
	if c.Token == "" {
		return nil, fmt.Errorf("not signed in to GitHub")
	}
	var u User
	if err := c.do(ctx, http.MethodGet, "/user", nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// ListRepos returns the authenticated user's most recently updated repositories.
func (c *Client) ListRepos(ctx context.Context) ([]Repository, error) {
	if c.Token == "" {
		return nil, fmt.Errorf("not signed in to GitHub")
	}
	var repos []Repository
	err := c.do(ctx, http.MethodGet, "/user/repos?sort=updated&per_page=100&affiliation=owner,collaborator,organization_member", nil, &repos)
	return repos, err
}

// ListPullRequests lists open pull requests for owner/repo.
func (c *Client) ListPullRequests(ctx context.Context, owner, repo string) ([]PullRequest, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls?state=open&sort=updated&direction=desc&per_page=50",
		url.PathEscape(owner), url.PathEscape(repo))
	var prs []PullRequest
	err := c.do(ctx, http.MethodGet, path, nil, &prs)
	return prs, err
}

// GetPullRequest loads full details (including additions/deletions/changed files) for a PR.
func (c *Client) GetPullRequest(ctx context.Context, owner, repo string, number int) (*PullRequest, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d", url.PathEscape(owner), url.PathEscape(repo), number)
	var pr PullRequest
	if err := c.do(ctx, http.MethodGet, path, nil, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// GetCommitChecks fetches GitHub Actions check runs and legacy commit statuses for sha.
func (c *Client) GetCommitChecks(ctx context.Context, owner, repo, sha string) (*CheckSummary, error) {
	if sha == "" {
		return &CheckSummary{}, nil
	}
	sum := &CheckSummary{}
	seen := make(map[string]bool)

	var runs struct {
		CheckRuns []struct {
			Name       string `json:"name"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			HTMLURL    string `json:"html_url"`
		} `json:"check_runs"`
	}
	runsPath := fmt.Sprintf("/repos/%s/%s/commits/%s/check-runs?per_page=50",
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(sha))
	if err := c.do(ctx, http.MethodGet, runsPath, nil, &runs); err == nil {
		for _, r := range runs.CheckRuns {
			st := classifyCheckRun(r.Status, r.Conclusion)
			seen[r.Name] = true
			sum.Checks = append(sum.Checks, CheckItem{
				Name:       r.Name,
				State:      st,
				Conclusion: r.Conclusion,
				HTMLURL:    r.HTMLURL,
			})
		}
	}

	var combined struct {
		Statuses []struct {
			Context     string `json:"context"`
			State       string `json:"state"`
			Description string `json:"description"`
			TargetURL   string `json:"target_url"`
		} `json:"statuses"`
	}
	statusPath := fmt.Sprintf("/repos/%s/%s/commits/%s/status",
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(sha))
	if err := c.do(ctx, http.MethodGet, statusPath, nil, &combined); err == nil {
		for _, s := range combined.Statuses {
			if seen[s.Context] {
				continue
			}
			st := s.State
			if st == "error" {
				st = "failure"
			}
			sum.Checks = append(sum.Checks, CheckItem{
				Name:       s.Context,
				State:      st,
				Conclusion: s.Description,
				HTMLURL:    s.TargetURL,
			})
		}
	}

	sum.Total = len(sum.Checks)
	for _, ch := range sum.Checks {
		switch ch.State {
		case "success", "neutral":
			sum.Passed++
		case "failure":
			sum.Failed++
		case "pending":
			sum.Pending++
		}
	}
	switch {
	case sum.Failed > 0:
		sum.State = "failure"
	case sum.Pending > 0:
		sum.State = "pending"
	case sum.Total > 0:
		sum.State = "success"
	}
	return sum, nil
}

func classifyCheckRun(status, conclusion string) string {
	if status != "completed" {
		return "pending"
	}
	switch conclusion {
	case "success":
		return "success"
	case "neutral", "skipped":
		return "neutral"
	case "":
		return "pending"
	default:
		return "failure"
	}
}

// CreatePullRequestRequest holds the payload for opening a pull request.
type CreatePullRequestRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Head  string `json:"head"`
	Base  string `json:"base"`
	Draft bool   `json:"draft"`
}

// CreatePullRequest creates a new pull request on owner/repo.
func (c *Client) CreatePullRequest(ctx context.Context, owner, repo string, req CreatePullRequestRequest) (*PullRequest, error) {
	if c.Token == "" {
		return nil, fmt.Errorf("sign in to GitHub in Settings to create pull requests")
	}
	path := fmt.Sprintf("/repos/%s/%s/pulls", url.PathEscape(owner), url.PathEscape(repo))
	var pr PullRequest
	if err := c.do(ctx, http.MethodPost, path, req, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// CompareURL builds the github.com web URL to open a pull request comparison page.
func CompareURL(owner, repo, branch string) string {
	return fmt.Sprintf("https://github.com/%s/%s/compare/%s?expand=1",
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(branch))
}

// CommitURL builds the github.com web URL for a single commit.
func CommitURL(owner, repo, hash string) string {
	return fmt.Sprintf("https://github.com/%s/%s/commit/%s",
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(hash))
}

// RepoURL builds the github.com web URL for a repository.
func RepoURL(owner, repo string) string {
	return fmt.Sprintf("https://github.com/%s/%s", url.PathEscape(owner), url.PathEscape(repo))
}
