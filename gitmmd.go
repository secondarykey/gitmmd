// Package gitmmd は Git リポジトリの手元のブランチを、指定したブランチを起点にした Mermaid の gitGraph にする。
//
//	opt := gitmmd.DefaultOptions()
//	opt.Base = "origin/main"
//	err := gitmmd.Write(os.Stdout, opt)
//
// 描き方の決まりは _docs/drawing.md にある。
package gitmmd

import (
	"fmt"
	"io"
)

// Options は図の作り方。DefaultOptions から始めて、要るところだけ変える
type Options struct {
	Dir      string   // 描くリポジトリのフォルダ。空ならカレント
	Base     string   // 起点のブランチ。空なら origin/HEAD(無ければ origin/main・origin/master)
	Width    int      // 件名を何文字まで出すか。0 なら件名を出さない
	Tags     int      // 新しい順に何個のタグを付けるか。0 なら付けない
	Fold     int      // push していないコミットがこの数を超えて続いたらまとめる。0 ならまとめない
	TB       bool     // 縦向きに描く
	Skip     []string // 描かないブランチ(path.Match のパターン)
	Sep      string   // 同じコミットを指すブランチ名のつなぎ。空なら改行(<br>)
	Theme    string   // mermaid のテーマ(Themes のどれか)。空なら指定しない
	Fetch    bool     // 描く前に git fetch --prune --all する
	Markdown bool     // ```mermaid で囲む
}

// DefaultOptions はコマンドの既定と同じ Options を返す
func DefaultOptions() Options {
	return Options{Width: 16, Tags: 2}
}

// Themes は Options.Theme に渡せる mermaid のテーマ
var Themes = []string{"default", "dark", "forest", "neutral", "base"}

// Write は opt.Dir のリポジトリの手元のブランチを gitGraph にして w へ書く
func Write(w io.Writer, opt Options) error {
	if opt.Theme != "" && !validTheme(opt.Theme) {
		return fmt.Errorf("テーマ %q はありません(%v)", opt.Theme, Themes)
	}
	g := &repo{Dir: opt.Dir}
	if opt.Fetch {
		if _, err := g.run("fetch", "--prune", "--all", "--quiet"); err != nil {
			return err
		}
	}
	out, err := build(g, opt)
	if err != nil {
		return err
	}
	if opt.Markdown {
		out = "```mermaid\n" + out + "```\n"
	}
	_, err = io.WriteString(w, out)
	return err
}

func validTheme(t string) bool {
	for _, v := range Themes {
		if v == t {
			return true
		}
	}
	return false
}
