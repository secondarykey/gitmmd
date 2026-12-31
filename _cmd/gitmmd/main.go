// gitmmd は Git リポジトリの手元のブランチを、指定したブランチを起点にした Mermaid の gitGraph で出す
//
//	gitmmd [オプション] [起点のブランチ]
//
// 起点を省くと origin/HEAD(無ければ origin/main・origin/master)を使う。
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

func main() {
	def := gitmmd.DefaultOptions()
	var skip patterns
	width := flag.Int("w", def.Width, "件名を何文字まで出すか(0 で出さない)")
	tags := flag.Int("tag", def.Tags, "新しい順に何個のタグを付けるか(0 で付けない)")
	fold := flag.Int("fold", 0, "push していないコミットがこの数を超えて続いたらまとめる(0 でまとめない)")
	flag.Var(&skip, "x", "描かないブランチのパターン(例: 'claude/*')。何度でも書ける")
	fetch := flag.Bool("fetch", false, "描く前に git fetch --prune --all する")
	tb := flag.Bool("tb", false, "縦向きに描く")
	dir := flag.String("C", "", "このフォルダのリポジトリを描く")
	theme := flag.String("theme", "", "mermaid のテーマ("+strings.Join(gitmmd.Themes, "・")+")")
	sep := flag.String("sep", "<br>", "同じコミットを指すブランチ名のつなぎ(既定は改行。例: -sep '・')")
	md := flag.Bool("md", false, "```mermaid で囲む")
	text := flag.Bool("ascii", false, "コンソールで読めるテキストの図にする")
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
	if *text && *md {
		fmt.Fprintln(os.Stderr, "gitmmd: -ascii と -md は一緒に使えません")
		os.Exit(2)
	}

	write := gitmmd.Write
	if *text {
		write = writeText
	}
	err := write(os.Stdout, gitmmd.Options{
		Dir:      *dir,
		Base:     flag.Arg(0),
		Width:    *width,
		Tags:     *tags,
		Fold:     *fold,
		TB:       *tb,
		Skip:     skip,
		Sep:      *sep,
		Theme:    *theme,
		Fetch:    *fetch,
		Markdown: *md,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "gitmmd:", err)
		os.Exit(1)
	}
}

// writeText は gitmmd.Write の図をテキストにして書く。
// JS エンジンを抱えるので、ライブラリ(ルートのパッケージ)ではなくここでつなぐ
func writeText(w io.Writer, opt gitmmd.Options) error {
	if opt.Sep == "" || opt.Sep == "<br>" {
		opt.Sep = "・" // テキストの図では <br> が改行にならない
	}
	var src bytes.Buffer
	if err := gitmmd.Write(&src, opt); err != nil {
		return err
	}
	out, err := ascii.Render(src.String())
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, out)
	return err
}
