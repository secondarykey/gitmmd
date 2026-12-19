// gitmmd は Git リポジトリの手元のブランチを、指定したブランチを起点にした Mermaid の gitGraph で出す
//
//	gitmmd [-w 16] [-tag 2] [-md] [起点のブランチ]
//
// 起点を省くと origin/HEAD(例: origin/main)を使う。
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	width := flag.Int("w", 16, "件名を何文字まで出すか(0 で出さない)")
	tags := flag.Int("tag", 2, "新しい順に何個のタグを付けるか(0 で付けない)")
	md := flag.Bool("md", false, "```mermaid で囲む")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "使い方: gitmmd [-w 16] [-tag 2] [-md] [起点のブランチ]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}

	out, err := Build(&Git{}, Options{Base: flag.Arg(0), Width: *width, Tags: *tags})
	if err != nil {
		fmt.Fprintln(os.Stderr, "gitmmd:", err)
		os.Exit(1)
	}
	if *md {
		out = "```mermaid\n" + out + "```\n"
	}
	fmt.Print(out)
}
