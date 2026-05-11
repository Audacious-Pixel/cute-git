package git

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Result struct {
	Args   []string
	Output string
	Err    error
}

func (r Result) Cmd() string  { return JoinCmd(r.Args) }
func (r Result) OK() bool     { return r.Err == nil }

func Run(args ...string) Result {
	return RunIn("", args...)
}

func RunIn(dir string, args ...string) Result {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	return Result{Args: append([]string{"git"}, args...), Output: string(out), Err: err}
}

func RunRaw(name string, args ...string) Result {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return Result{Args: append([]string{name}, args...), Output: string(out), Err: err}
}

func JoinCmd(args []string) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = shellQuote(a)
	}
	return strings.Join(parts, " ")
}

func JoinCmds(cmds [][]string) string {
	out := make([]string, len(cmds))
	for i, c := range cmds {
		out[i] = JoinCmd(c)
	}
	return strings.Join(out, " && ")
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	safe := regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)
	if safe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func IsRepo() bool {
	return Run("rev-parse", "--is-inside-work-tree").OK()
}

func RepoRoot() (string, error) {
	r := Run("rev-parse", "--show-toplevel")
	if r.Err != nil {
		return "", r.Err
	}
	return strings.TrimSpace(r.Output), nil
}

func CurrentBranch() (string, error) {
	r := Run("rev-parse", "--abbrev-ref", "HEAD")
	if r.Err != nil {
		return "", r.Err
	}
	return strings.TrimSpace(r.Output), nil
}

func IsDirty() (bool, error) {
	r := Run("status", "--porcelain")
	if r.Err != nil {
		return false, r.Err
	}
	return strings.TrimSpace(r.Output) != "", nil
}

func HasStagedChanges() (bool, error) {
	r := Run("diff", "--cached", "--quiet")
	if r.Err == nil {
		return false, nil
	}
	var exitErr *exec.ExitError
	if errors.As(r.Err, &exitErr) && exitErr.ExitCode() == 1 {
		return true, nil
	}
	return false, r.Err
}

func HasUpstream() bool {
	return Run("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}").OK()
}

func LocalBranches() ([]string, error) {
	r := Run("for-each-ref", "--format=%(refname:short)", "refs/heads/")
	if r.Err != nil {
		return nil, r.Err
	}
	return splitLines(r.Output), nil
}

func RemoteBranches() ([]string, error) {
	r := Run("for-each-ref", "--format=%(refname:short)", "refs/remotes/")
	if r.Err != nil {
		return nil, r.Err
	}
	return splitLines(r.Output), nil
}

type Stash struct {
	Index   int
	Ref     string
	Message string
}

func StashList() ([]Stash, error) {
	r := Run("stash", "list", "--format=%gd|%s")
	if r.Err != nil {
		return nil, r.Err
	}
	lines := splitLines(r.Output)
	out := make([]Stash, 0, len(lines))
	for i, l := range lines {
		parts := strings.SplitN(l, "|", 2)
		s := Stash{Index: i, Ref: parts[0]}
		if len(parts) > 1 {
			s.Message = parts[1]
		}
		out = append(out, s)
	}
	return out, nil
}

type Remote struct {
	Name string
	URL  string
}

func Remotes() ([]Remote, error) {
	r := Run("remote", "-v")
	if r.Err != nil {
		return nil, r.Err
	}
	seen := map[string]string{}
	for _, l := range splitLines(r.Output) {
		fields := strings.Fields(l)
		if len(fields) >= 2 {
			seen[fields[0]] = fields[1]
		}
	}
	out := make([]Remote, 0, len(seen))
	for n, u := range seen {
		out = append(out, Remote{Name: n, URL: u})
	}
	return out, nil
}

var branchNumRe = regexp.MustCompile(`-(\d{2})$`)

func NextBranchName(current string) string {
	if m := branchNumRe.FindStringSubmatch(current); m != nil {
		n, _ := strconv.Atoi(m[1])
		return branchNumRe.ReplaceAllString(current, fmt.Sprintf("-%02d", n+1))
	}
	return current + "-01"
}

func NextBranchFromBase(base string) string {
	return base + "-01"
}

func FindNestedGits(root string) ([]string, error) {
	r := RunRaw("find", root, "-mindepth", "2", "-maxdepth", "4", "-type", "d", "-name", ".git")
	if r.Err != nil {
		return nil, fmt.Errorf("find failed: %w\n%s", r.Err, r.Output)
	}
	lines := splitLines(r.Output)
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, filepath.Dir(l))
	}
	return out, nil
}

func ConfigGet(scope, key string) string {
	args := []string{"config"}
	if scope != "" {
		args = append(args, "--"+scope)
	}
	args = append(args, "--get", key)
	r := Run(args...)
	return strings.TrimSpace(r.Output)
}

func ConfigList(scope string) (string, error) {
	args := []string{"config", "--list"}
	if scope != "" {
		args = append(args, "--"+scope)
	}
	r := Run(args...)
	return r.Output, r.Err
}

func splitLines(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
