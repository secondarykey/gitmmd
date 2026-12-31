package ascii

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// 見本(testdata/*.txt・*.svg)は Mermaid の公式 CLI の出力。ascii/_build の npm run build で作り直す
func TestRender(t *testing.T) {
	files, err := filepath.Glob("testdata/*.mmd")
	if err != nil || len(files) == 0 {
		t.Fatalf("見本が無い: %v", err)
	}
	for _, f := range files {
		for ext, render := range map[string]func(string) (string, error){".txt": Render, ".svg": RenderSVG} {
			name := strings.TrimSuffix(f, ".mmd") + ext
			t.Run(filepath.Base(name), func(t *testing.T) {
				got, err := render(readFile(t, f))
				if err != nil {
					t.Fatal(err)
				}
				if want := readFile(t, name); got != want {
					t.Errorf("got:\n%s\nwant:\n%s", got, want)
				}
			})
		}
	}
}

func TestRenderError(t *testing.T) {
	for name, src := range map[string]string{
		"文の誤り": "gitGraph\n  nope\n",
		"ほかの図": "flowchart LR\n  A --> B\n",
	} {
		if out, err := Render(src); err == nil {
			t.Errorf("%s: エラーにならない:\n%s", name, out)
		}
		if out, err := RenderSVG(src); err == nil {
			t.Errorf("%s: SVG でエラーにならない:\n%s", name, out)
		}
	}
}

// 依存が増えたのに著作権表示を作り直していないと落ちる
func TestNotices(t *testing.T) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Skip("ビルドの情報が無い")
	}
	for _, m := range info.Deps {
		if m.Path == "github.com/secondarykey/gitmmd" {
			continue
		}
		if !strings.Contains(Notices, "\n"+m.Path+" "+m.Version+"\n") {
			t.Errorf("THIRD_PARTY_NOTICES に %s %s が無い", m.Path, m.Version)
		}
	}
	for _, s := range []string{"@mermaid-js/diagram-gitgraph", "Knut Sveidqvist", "Alexander Grooff", "Fabrice Bellard"} {
		if !strings.Contains(Notices, s) {
			t.Errorf("THIRD_PARTY_NOTICES に %s が無い", s)
		}
	}
}
