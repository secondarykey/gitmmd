package main

import (
	"encoding/xml"
	"flag"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/secondarykey/gitmmd"
)

// newRepo は origin/main から分かれた線に、同じコミットのブランチが 2 つあるリポジトリを作る
func newRepo(t *testing.T) gitmmd.Options {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"commit", "-q", "--allow-empty", "-m", "base"},
		{"update-ref", "refs/remotes/origin/main", "HEAD"},
		{"checkout", "-q", "-b", "feat"},
		{"commit", "-q", "--allow-empty", "-m", "作業"},
		{"branch", "feat-copy"},
	} {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	opt := gitmmd.DefaultOptions()
	opt.Dir = dir
	opt.Base = "origin/main"
	return opt
}

func TestTitleFlag(t *testing.T) {
	dir := newRepo(t).Dir
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, ""},
		{[]string{"-title"}, filepath.Base(dir)},
		{[]string{"-title=週の報告"}, "週の報告"},
		{[]string{"-title="}, ""},
	} {
		var f titleFlag
		fs := flag.NewFlagSet("", flag.ContinueOnError)
		fs.Var(&f, "title", "")
		if err := fs.Parse(c.args); err != nil {
			t.Fatal(err)
		}
		got, err := f.title(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%v: got %q want %q", c.args, got, c.want)
		}
	}
}

func TestWriteText(t *testing.T) {
	opt := newRepo(t)
	var sb strings.Builder
	if err := writeText(&sb, opt); err != nil {
		t.Fatal(err)
	}
	got := sb.String()
	for _, want := range []string{"\norigin/main ", "\nfeat・feat-copy ", "◆", " 作業\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q が無い:\n%s", want, got)
		}
	}
}

func TestWriteSVG(t *testing.T) {
	var sb strings.Builder
	if err := writeSVG(&sb, newRepo(t)); err != nil {
		t.Fatal(err)
	}
	got := sb.String()
	if err := xml.Unmarshal([]byte(got), new(struct{})); err != nil {
		t.Fatalf("XML として読めない: %v\n%s", err, got)
	}
	for _, want := range []string{"<svg ", ">feat・feat-copy<", "作業"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q が無い:\n%s", want, got)
		}
	}
}
