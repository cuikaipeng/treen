package git

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// FileStatus classifies a changed path in the working tree or a commit.
type FileStatus string

const (
	StatusModified    FileStatus = "M"
	StatusAdded       FileStatus = "A"
	StatusDeleted     FileStatus = "D"
	StatusRenamed     FileStatus = "R"
	StatusCopied      FileStatus = "C"
	StatusUntracked   FileStatus = "?"
	StatusConflicted  FileStatus = "U"
	StatusTypeChanged FileStatus = "T"
)

// RepoState describes an in-progress multi-step git operation.
type RepoState string

const (
	StateNormal        RepoState = ""
	StateMerging       RepoState = "merging"
	StateRebasing      RepoState = "rebasing"
	StateCherryPicking RepoState = "cherry-picking"
	StateReverting     RepoState = "reverting"
)

// ChangedFile represents a single path in status output or a commit diff.
type ChangedFile struct {
	Path         string
	OldPath      string
	Status       FileStatus
	IndexCode    byte
	WorkTreeCode byte
	Staged       bool
	Unstaged     bool
	Conflicted   bool
	Submodule    bool
}

// PartiallyStaged reports whether a file has both staged and unstaged changes.
func (f ChangedFile) PartiallyStaged() bool {
	return f.Staged && f.Unstaged && !f.Conflicted
}

// Key uniquely identifies a changed file row.
func (f ChangedFile) Key() string { return f.Path }

// Status captures the full live snapshot of a repository.
type Status struct {
	Branch       string
	HeadOID      string
	Detached     bool
	Unborn       bool
	Upstream     string
	UpstreamGone bool
	Ahead        int
	Behind       int
	Files        []ChangedFile
	State        RepoState
	HasRemote    bool
	RemoteName   string
	RemoteURL    string
	GitHubOwner  string
	GitHubRepo   string
	StashCount   int
	Stashes      []StashEntry
	Missing      bool
}

// NeedsPublish reports whether the current local branch has commits ready to
// push to the remote because it has no upstream configured or its configured
// upstream ref does not exist yet (for example after cloning an empty remote
// repository or when the remote branch was deleted).
func (s Status) NeedsPublish() bool {
	return s.HasRemote && !s.Missing && !s.Detached && !s.Unborn && (s.Upstream == "" || s.UpstreamGone)
}

// ConflictCount returns the number of unmerged files.
func (s Status) ConflictCount() int {
	n := 0
	for _, f := range s.Files {
		if f.Conflicted {
			n++
		}
	}
	return n
}

// HasConflicts reports whether any changed file is unmerged.
func (s Status) HasConflicts() bool {
	for _, f := range s.Files {
		if f.Conflicted {
			return true
		}
	}
	return false
}

// Summary is a compact snapshot used in the sidebar repository list.
type Summary struct {
	Branch   string
	Detached bool
	Unborn   bool
	Dirty    int
	Ahead    int
	Behind   int
	Missing  bool
}

// Status returns the working tree, branch, tracking, remote, and stash state of dir.
func (c *Client) Status(ctx context.Context, dir string) (*Status, error) {
	if _, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return &Status{Missing: true}, nil
		}
		return nil, err
	}
	out, _, err := c.run(ctx, dir, "", "status", "--porcelain=v2", "--branch", "-z", "-uall")
	if err != nil {
		return nil, err
	}
	st := parsePorcelainV2(out)

	if remotes, err := c.Remotes(ctx, dir); err == nil && len(remotes) > 0 {
		st.HasRemote = true
		if u, ok := remotes["origin"]; ok {
			st.RemoteName = "origin"
			st.RemoteURL = u
		} else {
			for name, u := range remotes {
				st.RemoteName = name
				st.RemoteURL = u
				break
			}
		}
		if owner, repo, ok := ParseGitHubRemote(st.RemoteURL); ok {
			st.GitHubOwner = owner
			st.GitHubRepo = repo
		}
	}

	st.State = c.repoState(ctx, dir)
	if stashes, err := c.StashList(ctx, dir); err == nil {
		st.Stashes = stashes
		st.StashCount = len(stashes)
	}
	return st, nil
}

// Summary returns a lightweight snapshot suitable for updating sidebar rows.
func (c *Client) Summary(ctx context.Context, dir string) (Summary, error) {
	if _, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return Summary{Missing: true}, nil
		}
		return Summary{}, err
	}
	out, _, err := c.run(ctx, dir, "", "status", "--porcelain=v2", "--branch", "-z", "-uall")
	if err != nil {
		return Summary{}, err
	}
	st := parsePorcelainV2(out)
	return Summary{
		Branch:   st.Branch,
		Detached: st.Detached,
		Unborn:   st.Unborn,
		Dirty:    len(st.Files),
		Ahead:    st.Ahead,
		Behind:   st.Behind,
	}, nil
}

func (c *Client) repoState(ctx context.Context, dir string) RepoState {
	out, _, err := c.run(ctx, dir, "", "rev-parse", "--git-dir")
	if err != nil {
		return StateNormal
	}
	gitDir := strings.TrimSpace(string(out))
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(dir, gitDir)
	}
	exists := func(name string) bool {
		_, err := os.Stat(filepath.Join(gitDir, name))
		return err == nil
	}
	switch {
	case exists("rebase-merge") || exists("rebase-apply"):
		return StateRebasing
	case exists("MERGE_HEAD"):
		return StateMerging
	case exists("CHERRY_PICK_HEAD"):
		return StateCherryPicking
	case exists("REVERT_HEAD"):
		return StateReverting
	default:
		return StateNormal
	}
}

func parsePorcelainV2(data []byte) *Status {
	st := &Status{}
	hasAB := false
	records := bytes.Split(data, []byte{0})
	for i := 0; i < len(records); i++ {
		rec := string(records[i])
		if rec == "" {
			continue
		}
		switch rec[0] {
		case '#':
			if parseHeader(st, rec) {
				hasAB = true
			}
		case '1':
			// 1 <XY> <sub> <mH> <mI> <mW> <hH> <hI> <path>
			parts := strings.SplitN(rec, " ", 9)
			if len(parts) < 9 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			st.Files = append(st.Files, ChangedFile{
				Path:         parts[8],
				IndexCode:    xy[0],
				WorkTreeCode: xy[1],
				Status:       classifyXY(xy[0], xy[1]),
				Staged:       xy[0] != '.',
				Unstaged:     xy[1] != '.',
				Submodule:    strings.HasPrefix(parts[2], "S"),
			})
		case '2':
			// 2 <XY> <sub> <mH> <mI> <mW> <hH> <hI> <X><score> <path>\0<origPath>
			parts := strings.SplitN(rec, " ", 10)
			if len(parts) < 10 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			orig := ""
			if i+1 < len(records) {
				i++
				orig = string(records[i])
			}
			st.Files = append(st.Files, ChangedFile{
				Path:         parts[9],
				OldPath:      orig,
				IndexCode:    xy[0],
				WorkTreeCode: xy[1],
				Status:       classifyXY(xy[0], xy[1]),
				Staged:       xy[0] != '.',
				Unstaged:     xy[1] != '.',
				Submodule:    strings.HasPrefix(parts[2], "S"),
			})
		case 'u':
			// u <XY> <sub> <m1> <m2> <m3> <mW> <h1> <h2> <h3> <path>
			parts := strings.SplitN(rec, " ", 11)
			if len(parts) < 11 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			st.Files = append(st.Files, ChangedFile{
				Path:         parts[10],
				IndexCode:    xy[0],
				WorkTreeCode: xy[1],
				Status:       StatusConflicted,
				Conflicted:   true,
				Unstaged:     true,
				Submodule:    strings.HasPrefix(parts[2], "S"),
			})
		case '?':
			if len(rec) > 2 {
				st.Files = append(st.Files, ChangedFile{
					Path:         rec[2:],
					IndexCode:    '?',
					WorkTreeCode: '?',
					Status:       StatusUntracked,
					Unstaged:     true,
				})
			}
		}
	}
	if st.Upstream != "" && !hasAB && !st.Unborn && !st.Detached {
		st.UpstreamGone = true
	}
	return st
}

func parseHeader(st *Status, line string) bool {
	switch {
	case strings.HasPrefix(line, "# branch.oid "):
		oid := strings.TrimPrefix(line, "# branch.oid ")
		if oid == "(initial)" {
			st.Unborn = true
		} else {
			st.HeadOID = oid
		}
	case strings.HasPrefix(line, "# branch.head "):
		head := strings.TrimPrefix(line, "# branch.head ")
		if head == "(detached)" {
			st.Detached = true
		} else {
			st.Branch = head
		}
	case strings.HasPrefix(line, "# branch.upstream "):
		st.Upstream = strings.TrimPrefix(line, "# branch.upstream ")
	case strings.HasPrefix(line, "# branch.ab "):
		fields := strings.Fields(strings.TrimPrefix(line, "# branch.ab "))
		for _, f := range fields {
			if strings.HasPrefix(f, "+") {
				st.Ahead, _ = strconv.Atoi(f[1:])
			} else if strings.HasPrefix(f, "-") {
				st.Behind, _ = strconv.Atoi(f[1:])
			}
		}
		return true
	}
	return false
}

func classifyXY(x, y byte) FileStatus {
	if x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D') {
		return StatusConflicted
	}
	for _, b := range []byte{x, y} {
		switch b {
		case 'R':
			return StatusRenamed
		case 'C':
			return StatusCopied
		case 'A':
			return StatusAdded
		case 'D':
			return StatusDeleted
		case 'T':
			return StatusTypeChanged
		case 'M':
			return StatusModified
		}
	}
	return StatusModified
}

// DisplayBranch returns a user-facing label for the current HEAD.
func (s Status) DisplayBranch() string {
	if s.Branch != "" {
		return s.Branch
	}
	if s.Detached {
		if len(s.HeadOID) >= 7 {
			return s.HeadOID[:7]
		}
		return "HEAD"
	}
	return "HEAD"
}
