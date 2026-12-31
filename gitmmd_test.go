package gitmmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// テスト用のリポジトリを作る。origin は refs/remotes/origin/* を直に置いて真似る
func newRepo(t *testing.T) (*repo, func(args ...string) string) {
	t.Helper()
	t.Parallel() // git を何度も呼ぶので、テストどうしを並べて走らせる
	dir := t.TempDir()
	tick := 0
	git := func(args ...string) string {
		t.Helper()
		tick++
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		date := fmt.Sprintf("2026-01-01T00:%02d:00Z", tick)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_AUTHOR_DATE="+date,
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_COMMITTER_DATE="+date,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	return &repo{Dir: dir}, git
}

func TestBuild(t *testing.T) {
	g, git := newRepo(t)
	commit := func(msg string) string {
		git("commit", "-q", "--allow-empty", "-m", msg)
		return git("rev-parse", "HEAD")
	}
	c1 := commit("c1")
	_ = c1
	c2 := commit("c2")
	c3 := commit("c3")
	git("tag", "v1")
	commit("c4")
	commit("c5")
	c6 := commit("c6")
	git("tag", "v2")
	git("update-ref", "refs/remotes/origin/main", c6)
	git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

	// main は c2 で止まっている(遅れているだけ)
	git("checkout", "-q", "-B", "feat", c3)
	f1 := commit("feat: 一つ目")
	git("update-ref", "refs/remotes/origin/feat", f1)
	commit("fix: 二つ目")
	git("branch", "feat-copy")
	git("checkout", "-q", "-b", "sub")
	commit("sub の作業")
	git("merge", "-q", "--no-ff", "-m", "Merge origin/main", "origin/main")
	git("branch", "-f", "main", c2)
	git("checkout", "-q", "feat")

	got, err := build(g, Options{Width: 16, Tags: 2})
	if err != nil {
		t.Fatal(err)
	}
	s := func(h string) string { return h[:7] }
	f2 := git("rev-parse", "feat")
	sub := git("rev-parse", "sub~1")
	m := git("rev-parse", "sub")
	want := `%%{init: {'gitGraph': {'mainBranchName': 'origin/main'}}}%%
gitGraph
  commit id: "` + s(c2) + ` @main"
  commit id: "` + s(c3) + `" tag: "v1"
  branch "feat<br>feat-copy"
  commit id: "` + s(f1) + ` 一つ目"
  commit id: "` + s(f2) + ` 二つ目" type: HIGHLIGHT
  branch "sub"
  commit id: "` + s(sub) + ` sub の作業" type: HIGHLIGHT
  checkout origin/main
  commit id: "⋯ +2" type: REVERSE
  commit id: "` + s(c6) + `" tag: "v2"
  checkout "sub"
  merge origin/main id: "` + s(m) + ` ⇐ origin/main" type: HIGHLIGHT
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	// -tag 1 なら最新の v2 だけ。v1 のあったところは分かれ目なので点は残る
	got, err = build(g, Options{Width: 16, Tags: 1})
	if err != nil {
		t.Fatal(err)
	}
	want = strings.Replace(want, `" tag: "v1"`, `"`, 1)
	if got != want {
		t.Errorf("-tag 1 got:\n%s\nwant:\n%s", got, want)
	}
}

func TestUniqLabel(t *testing.T) {
	b := &builder{ids: map[string]int{}}
	got := []string{b.uniq("⋯ +2"), b.uniq("⋯ +2"), b.uniq("⋯ +2")}
	want := []string{"⋯ +2", "⋯ +2 (2)", "⋯ +2 (3)"}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestSubject(t *testing.T) {
	b := &builder{opt: Options{Width: 5}}
	if got := b.subject("feat(ui): あいうえ おかきく"); got != "あいうえ…" {
		t.Errorf("got %q", got)
	}
	if got := b.subject("短い"); got != "短い" {
		t.Errorf("got %q", got)
	}
}

func TestOptions(t *testing.T) {
	g, git := newRepo(t)
	commit := func(msg string) string {
		git("commit", "-q", "--allow-empty", "-m", msg)
		return git("rev-parse", "HEAD")
	}
	base := commit("base")
	git("update-ref", "refs/remotes/origin/main", base)
	git("checkout", "-q", "-b", "work")
	for i := 1; i <= 4; i++ {
		commit(fmt.Sprintf("w%d", i))
	}
	tip := commit("w5")
	git("checkout", "-q", "-b", "claude/tmp", base)
	commit("tmp")
	git("checkout", "-q", "work")

	got, err := build(g, Options{Base: "origin/main", Fold: 2, TB: true, Skip: []string{"claude/*"}})
	if err != nil {
		t.Fatal(err)
	}
	want := `%%{init: {'gitGraph': {'mainBranchName': 'origin/main'}}}%%
gitGraph TB:
  commit id: "` + base[:7] + ` @main"
  branch "work"
  commit id: "⋯ ↑4" type: REVERSE
  commit id: "` + tip[:7] + `" type: HIGHLIGHT
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	got, err = build(g, Options{Base: "origin/main", Theme: "dark", Skip: []string{"claude/*"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "%%{init: {'theme': 'dark', 'gitGraph': {'mainBranchName': 'origin/main'}}}%%\n") {
		t.Errorf("テーマが無い:\n%s", got)
	}

	// まとめる数に届かなければ 1 つずつ描く
	got, err = build(g, Options{Base: "origin/main", Fold: 4, Skip: []string{"claude/*"}})
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(got, "type: HIGHLIGHT"); n != 5 {
		t.Errorf("HIGHLIGHT が %d 個:\n%s", n, got)
	}
}

func TestWrite(t *testing.T) {
	g, git := newRepo(t)
	git("commit", "-q", "--allow-empty", "-m", "base")
	git("update-ref", "refs/remotes/origin/main", "HEAD")

	opt := DefaultOptions()
	opt.Dir = g.Dir
	opt.Base = "origin/main"
	opt.Markdown = true
	var sb strings.Builder
	if err := Write(&sb, opt); err != nil {
		t.Fatal(err)
	}
	got := sb.String()
	if !strings.HasPrefix(got, "```mermaid\n%%{init:") || !strings.HasSuffix(got, "\n```\n") {
		t.Errorf("囲みが無い:\n%s", got)
	}

	opt.Theme = "nope"
	if err := Write(&sb, opt); err == nil {
		t.Error("知らないテーマでもエラーにならない")
	}
}

func TestTitle(t *testing.T) {
	g, git := newRepo(t)
	git("commit", "-q", "--allow-empty", "-m", "base")
	got, err := build(g, Options{Base: "main", Title: "C:\\x の \"状況\"\n2 行目"})
	if err != nil {
		t.Fatal(err)
	}
	want := `---
title: "C:\\x の \"状況\" 2 行目"
---
%%{init: `
	if !strings.HasPrefix(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRepoName(t *testing.T) {
	g, git := newRepo(t)
	git("commit", "-q", "--allow-empty", "-m", "base")
	want := filepath.Base(g.Dir)
	sub := filepath.Join(g.Dir, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	tree := filepath.Join(other, "tree")
	git("worktree", "add", "-q", "--detach", tree)
	bare := filepath.Join(other, "blog.git")
	git("clone", "-q", "--bare", g.Dir, bare)
	for _, c := range []struct{ dir, want string }{{g.Dir, want}, {sub, want}, {tree, want}, {bare, "blog"}} {
		got, err := RepoName(c.dir)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.dir, got, c.want)
		}
	}
	if _, err := RepoName(other); err == nil {
		t.Error("リポジトリでないのにエラーにならない")
	}
}

func TestLocal(t *testing.T) {
	g, git := newRepo(t)
	commit := func(msg string) string {
		git("commit", "-q", "--allow-empty", "-m", msg)
		return git("rev-parse", "HEAD")[:7]
	}
	// origin には feat の途中まであるが、-local では見ない
	c1 := commit("c1")
	git("checkout", "-q", "-b", "feat")
	f1 := commit("f1")
	f2 := commit("f2")
	git("update-ref", "refs/remotes/origin/feat", "HEAD")
	f3 := commit("f3")
	git("checkout", "-q", "main")
	c2 := commit("c2")
	git("checkout", "-q", "-b", "fix/now")
	x1 := commit("x1")

	// つながらない origin でも、Fetch は無視されるので失敗しない
	git("remote", "add", "origin", "./no-such-repo")
	write := func(opt Options) string {
		t.Helper()
		opt.Dir, opt.Local, opt.Fetch = g.Dir, true, true
		var sb strings.Builder
		if err := Write(&sb, opt); err != nil {
			t.Fatal(err)
		}
		return sb.String()
	}
	check := func(got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	}
	graph := func(base, feat string) string {
		return `%%{init: {'gitGraph': {'mainBranchName': '` + base + `'}}}%%
gitGraph
  commit id: "` + c1 + `"
  branch "feat"
` + feat + `  checkout ` + base + `
`
	}
	one := `  commit id: "` + f1 + ` f1"
  commit id: "` + f2 + ` f2"
  commit id: "` + f3 + ` f3"
`
	check(write(Options{Width: 16}), graph("fix/now", one)+`  commit id: "`+c2+` @main"
  commit id: "`+x1+` x1"
`)
	check(write(Options{Width: 16, Fold: 1}), graph("fix/now", `  commit id: "⋯ +2" type: REVERSE
  commit id: "`+f3+` f3"
`)+`  commit id: "`+c2+` @main"
  commit id: "`+x1+` x1"
`)
	// 起点を渡せば、そのブランチから描く
	check(write(Options{Width: 16, Base: "main"}), graph("main", one)+`  commit id: "`+c2+` c2"
  branch "fix/now"
  commit id: "`+x1+` x1"
`)
	// ブランチの上にいないときは HEAD
	git("checkout", "-q", "--detach")
	check(write(Options{Width: 16}), graph("HEAD", one)+`  commit id: "`+c2+` @main"
  commit id: "`+x1+` @fix/now x1"
`)
}

// 今いるブランチの線は、最後の分かれ目より先を 1 つずつ件名付きで描く
func TestLocalOwn(t *testing.T) {
	g, git := newRepo(t)
	commit := func(msg string) string {
		git("commit", "-q", "--allow-empty", "-m", msg)
		return git("rev-parse", "HEAD")[:7]
	}
	check := func(opt Options, want string) {
		t.Helper()
		opt.Local, opt.Width = true, 16
		got, err := build(g, opt)
		if err != nil {
			t.Fatal(err)
		}
		_, got, _ = strings.Cut(got, "gitGraph\n")
		if got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	}

	// ブランチが 1 つだけなら、歴史のすべてを並べたりしない
	commit("a1")
	commit("a2")
	a3 := commit("a3")
	check(Options{}, `  commit id: "`+a3+` a3"
`)

	git("checkout", "-q", "-b", "work")
	w1 := commit("w1")
	w2 := commit("w2")
	git("tag", "v1")
	// main を進めて取り込む。取り込んだ側のコミットは描かない
	git("checkout", "-q", "-b", "side", "main")
	commit("s1")
	commit("s2")
	git("checkout", "-q", "work")
	git("merge", "-q", "--no-ff", "-m", "side を取り込む", "side")
	git("branch", "-q", "-D", "side")
	m := git("rev-parse", "HEAD")[:7]
	w3 := commit("w3")
	w4 := commit("w4")
	git("branch", "work-copy") // 先頭にいるだけのブランチは分かれ目にしない

	check(Options{Tags: 1}, `  commit id: "`+a3+` @main"
  commit id: "`+w1+` w1"
  commit id: "`+w2+` w2" tag: "v1"
  commit id: "`+m+` side を取り込む"
  commit id: "`+w3+` w3"
  commit id: "`+w4+` @work-copy w4"
`)
	// 2 つまでは 1 つずつ、超えたらまとめる
	check(Options{Tags: 1, Fold: 2}, `  commit id: "`+a3+` @main"
  commit id: "`+w1+` w1"
  commit id: "`+w2+` w2" tag: "v1"
  commit id: "`+m+` side を取り込む"
  commit id: "`+w3+` w3"
  commit id: "`+w4+` @work-copy w4"
`)
	check(Options{Tags: 1, Fold: 1}, `  commit id: "`+a3+` @main"
  commit id: "⋯ +2" type: REVERSE tag: "v1"
  commit id: "⋯ +4" type: REVERSE
  commit id: "`+w4+` @work-copy w4"
`)
}
