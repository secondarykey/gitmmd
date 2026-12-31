// gitmmd は Git リポジトリの手元のブランチを、指定したブランチを起点にした Mermaid の gitGraph で出す
//
//	gitmmd [オプション] [起点のブランチ]
//
// 起点を省くと origin/HEAD(無ければ origin/main・origin/master)を使う。-local なら今いるブランチを使う。
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/secondarykey/gitmmd"
	"github.com/secondarykey/gitmmd/ascii"
)

// version はコマンドのバージョン。_cmd/gitmmd/version(唯一の正)を埋め込む
//
//go:embed version
var version string

type patterns []string

func (p *patterns) String() string     { return strings.Join(*p, ",") }
func (p *patterns) Set(s string) error { *p = append(*p, s); return nil }

// titleFlag は -title。値を省くとリポジトリのフォルダ名、-title=文字 ならその文字にする
type titleFlag struct {
	on   bool
	text string
}

func (f *titleFlag) String() string   { return f.text }
func (f *titleFlag) IsBoolFlag() bool { return true }
func (f *titleFlag) Set(s string) error {
	// 値を省くと flag が "true" を渡してくる
	f.on, f.text = s != "", s
	if s == "true" {
		f.text = ""
	}
	return nil
}

func (f *titleFlag) title(dir string) (string, error) {
	if !f.on || f.text != "" {
		return f.text, nil
	}
	return gitmmd.RepoName(dir)
}

func main() {
	def := gitmmd.DefaultOptions()
	var skip patterns
	width := flag.Int("w", def.Width, "件名を何文字まで出すか(0 で出さない)")
	tags := flag.Int("tag", def.Tags, "新しい順に何個のタグを付けるか(0 で付けない)")
	fold := flag.Int("fold", 0, "push していないコミット(-local ならどのコミットも)がこの数を超えて続いたらまとめる(0 でまとめない)")
	flag.Var(&skip, "x", "描かないブランチのパターン(例: 'claude/*')。何度でも書ける")
	local := flag.Bool("local", false, "origin を見ずに、今いるブランチを起点にして手元のブランチだけで描く(-fetch は無視する)")
	fetch := flag.Bool("fetch", false, "描く前に git fetch --prune --all する")
	tb := flag.Bool("tb", false, "縦向きに描く")
	dir := flag.String("C", "", "このフォルダのリポジトリを描く")
	theme := flag.String("theme", "", "mermaid のテーマ("+strings.Join(gitmmd.Themes, "・")+")")
	sep := flag.String("sep", "<br>", "同じコミットを指すブランチ名のつなぎ(既定は改行。例: -sep '・')")
	var title titleFlag
	flag.Var(&title, "title", "図にタイトルを付ける。-title だけならリポジトリのフォルダ名、-title=文字 ならその文字")
	md := flag.Bool("md", false, "```mermaid で囲む")
	text := flag.Bool("ascii", false, "コンソールで読めるテキストの図にする")
	svg := flag.Bool("svg", false, "SVG にする(例: gitmmd -svg -o branches.svg)")
	output := flag.String("o", "", "標準出力ではなく、このファイルに書く")
	licenses := flag.Bool("licenses", false, "使っているソフトウェアの著作権表示を出す")
	showVersion := flag.Bool("version", false, "バージョンを出す")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "使い方: gitmmd [オプション] [起点のブランチ]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("gitmmd", strings.TrimSpace(version))
		return
	}
	if *licenses {
		fmt.Print(ascii.Notices)
		return
	}
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	if *text && *svg || *text && *md || *svg && *md {
		fmt.Fprintln(os.Stderr, "gitmmd: -ascii・-svg・-md は一緒に使えません")
		os.Exit(2)
	}

	write := gitmmd.Write
	switch {
	case *text:
		write = writeText
	case *svg:
		write = writeSVG
	}
	titleText, err := title.title(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gitmmd:", err)
		os.Exit(1)
	}
	var out bytes.Buffer
	err = write(&out, gitmmd.Options{
		Dir:      *dir,
		Base:     flag.Arg(0),
		Local:    *local,
		Width:    *width,
		Tags:     *tags,
		Fold:     *fold,
		TB:       *tb,
		Skip:     skip,
		Sep:      *sep,
		Theme:    *theme,
		Title:    titleText,
		Fetch:    *fetch,
		Markdown: *md,
	})
	if err == nil {
		if *output != "" {
			err = os.WriteFile(*output, out.Bytes(), 0o644)
		} else {
			_, err = out.WriteTo(os.Stdout)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gitmmd:", err)
		os.Exit(1)
	}
}

// writeText は gitmmd.Write の図をテキストにして書く
func writeText(w io.Writer, opt gitmmd.Options) error {
	return convert(w, opt, ascii.Render)
}

// writeSVG は gitmmd.Write の図を SVG にして書く
func writeSVG(w io.Writer, opt gitmmd.Options) error {
	return convert(w, opt, ascii.RenderSVG)
}

// convert は gitmmd.Write の図を render に通して書く。
// JS エンジンを抱えるので、ライブラリ(ルートのパッケージ)ではなくここでつなぐ
func convert(w io.Writer, opt gitmmd.Options, render func(string) (string, error)) error {
	if opt.Sep == "" || opt.Sep == "<br>" {
		opt.Sep = "・" // Mermaid 13 ではブランチ名の <br> が改行にならず、そのまま出る
	}
	var src bytes.Buffer
	if err := gitmmd.Write(&src, opt); err != nil {
		return err
	}
	out, err := render(src.String())
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, out)
	return err
}
