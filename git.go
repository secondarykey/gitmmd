package gitmmd

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// repo は Dir のリポジトリに git コマンドを投げる
type repo struct {
	Dir string
}

func (g *repo) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.Dir
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimRight(out.String(), "\r\n"), nil
}

func (g *repo) lines(args ...string) ([]string, error) {
	s, err := g.run(args...)
	if err != nil || s == "" {
		return nil, err
	}
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), nil
}

// isAncestor は a が b の祖先(または同じ)かどうか
func (g *repo) isAncestor(a, b string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", a, b)
	cmd.Dir = g.Dir
	return cmd.Run() == nil
}

func (g *repo) count(from, to string) (int, error) {
	s, err := g.run("rev-list", "--count", from+".."+to)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(s)
}

func (g *repo) revParse(ref string) (string, error) {
	return g.run("rev-parse", "--verify", "--quiet", ref+"^{commit}")
}

// gitCommit は 1 コミットの情報
type gitCommit struct {
	Hash    string
	Parents []string
	Time    int64
	Subject string
}

// firstParentLog は tip から first-parent をたどり、base に含まれないコミットを新しい順に返す
func (g *repo) firstParentLog(tip, base string) ([]*gitCommit, error) {
	ls, err := g.lines("log", "--first-parent", "--format=%H%x00%P%x00%ct%x00%s", tip, "--not", base)
	if err != nil {
		return nil, err
	}
	var cs []*gitCommit
	for _, l := range ls {
		cs = append(cs, parseCommit(l))
	}
	return cs, nil
}

func (g *repo) commit(hash string) (*gitCommit, error) {
	s, err := g.run("log", "-1", "--format=%H%x00%P%x00%ct%x00%s", hash)
	if err != nil {
		return nil, err
	}
	return parseCommit(s), nil
}

func parseCommit(l string) *gitCommit {
	f := strings.SplitN(l, "\x00", 4)
	for len(f) < 4 {
		f = append(f, "")
	}
	t, _ := strconv.ParseInt(f[2], 10, 64)
	return &gitCommit{Hash: f[0], Parents: strings.Fields(f[1]), Time: t, Subject: f[3]}
}
