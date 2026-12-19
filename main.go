// gitmmd は Git リポジトリの手元のブランチを、指定したブランチを起点にした Mermaid の gitGraph で出す
//
//	gitmmd [オプション] [起点のブランチ]
//
// 起点を省くと origin/HEAD(無ければ origin/main・origin/master)を使う。
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

type patterns []string

func (p *patterns) String() string     { return strings.Join(*p, ",") }
func (p *patterns) Set(s string) error { *p = append(*p, s); return nil }

func main() {
	var skip patterns
	width := flag.Int("w", 16, "件名を何文字まで出すか(0 で出さない)")
	tags := flag.Int("tag", 2, "新しい順に何個のタグを付けるか(0 で付けない)")
	fold := flag.Int("fold", 0, "push していないコミットがこの数を超えて続いたらまとめる(0 でまとめない)")
	flag.Var(&skip, "x", "描かないブランチのパターン(例: 'claude/*')。何度でも書ける")
	fetch := flag.Bool("fetch", false, "描く前に git fetch --prune --all する")
	tb := flag.Bool("tb", false, "縦向きに描く")
	dir := flag.String("C", "", "このフォルダのリポジトリを描く")
	theme := flag.String("theme", "", "mermaid のテーマ(default・dark・forest・neutral・base)")
	md := flag.Bool("md", false, "```mermaid で囲む")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "使い方: gitmmd [オプション] [起点のブランチ]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}

	switch *theme {
	case "", "default", "dark", "forest", "neutral", "base":
	default:
		fmt.Fprintf(os.Stderr, "gitmmd: テーマ %q はありません(default・dark・forest・neutral・base)\n", *theme)
		os.Exit(2)
	}

	g := &Git{Dir: *dir}
	if *fetch {
		if _, err := g.run("fetch", "--prune", "--all", "--quiet"); err != nil {
			fmt.Fprintln(os.Stderr, "gitmmd:", err)
			os.Exit(1)
		}
	}
	out, err := Build(g, Options{
		Base:  flag.Arg(0),
		Width: *width,
		Tags:  *tags,
		Fold:  *fold,
		TB:    *tb,
		Skip:  skip,
		Theme: *theme,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "gitmmd:", err)
		os.Exit(1)
	}
	if *md {
		out = "```mermaid\n" + out + "```\n"
	}
	fmt.Print(out)
}
