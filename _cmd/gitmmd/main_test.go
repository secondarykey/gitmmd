package main

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/secondarykey/gitmmd"
)

func TestWriteText(t *testing.T) {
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
