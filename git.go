package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Git は作業ディレクトリのリポジトリに git コマンドを投げる
type Git struct {
	Dir string
}

func (g *Git) run(args ...string) (string, error) {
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

func (g *Git) lines(args ...string) ([]string, error) {
	s, err := g.run(args...)
	if err != nil || s == "" {
		return nil, err
	}
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), nil
}

// isAncestor は a が b の祖先(または同じ)かどうか
func (g *Git) isAncestor(a, b string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", a, b)
	cmd.Dir = g.Dir
	return cmd.Run() == nil
}

func (g *Git) count(from, to string) (int, error) {
	s, err := g.run("rev-list", "--count", from+".."+to)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(s)
}

func (g *Git) revParse(ref string) (string, error) {
	return g.run("rev-parse", "--verify", "--quiet", ref+"^{commit}")
}

// Commit は 1 コミットの情報
type Commit struct {
	Hash    string
	Parents []string
	Time    int64
	Subject string
}

// firstParentLog は tip から first-parent をたどり、base に含まれないコミットを新しい順に返す
func (g *Git) firstParentLog(tip, base string) ([]*Commit, error) {
	ls, err := g.lines("log", "--first-parent", "--format=%H%x00%P%x00%ct%x00%s", tip, "--not", base)
	if err != nil {
		return nil, err
	}
	var cs []*Commit
	for _, l := range ls {
		cs = append(cs, parseCommit(l))
	}
	return cs, nil
}

func (g *Git) commit(hash string) (*Commit, error) {
	s, err := g.run("log", "-1", "--format=%H%x00%P%x00%ct%x00%s", hash)
	if err != nil {
		return nil, err
	}
	return parseCommit(s), nil
}

func parseCommit(l string) *Commit {
	f := strings.SplitN(l, "\x00", 4)
	for len(f) < 4 {
		f = append(f, "")
	}
	t, _ := strconv.ParseInt(f[2], 10, 64)
	return &Commit{Hash: f[0], Parents: strings.Fields(f[1]), Time: t, Subject: f[3]}
}
