# gitmmd

手元のブランチがどこから分かれて、どこまで進んでいるかを、1 枚の図で見られます。Git のリポジトリから Mermaid の gitGraph を作るコマンドで、GitHub や Markdown のエディタに貼れば、そのまま図になります。

```mermaid
%%{init: {'gitGraph': {'mainBranchName': 'origin/main'}}}%%
gitGraph
  commit id: "a1b2c3d 最初の版" tag: "v1.0.0"
  commit id: "⋯ +12" type: REVERSE
  commit id: "b2c3d4e 一覧を直す"
  branch "feature/login"
  commit id: "c3d4e5f ログイン画面"
  commit id: "d4e5f6a 入力の確認" type: HIGHLIGHT
  checkout origin/main
  commit id: "e5f6a7b 説明を足す"
```

`-ascii` を付けると、同じ図をコンソールでそのまま読めます。

```
                1   2   3   4   5   6

origin/main     ●───○───●┐         ┌●
                         │         │
feature/login            │ ┌●───◆  │
                         │ │       │
                         ├─┘       │
                         └─────────┘

1  a1b2c3d 最初の版 [v1.0.0]
2  ⋯ +12
3  b2c3d4e 一覧を直す
4  c3d4e5f ログイン画面
5  d4e5f6a 入力の確認
6  e5f6a7b 説明を足す
```

## こんなことができます

- **ブランチの全体を眺める** — 分かれ目・取り込み・先頭だけを残し、途中のコミットは「⋯ +12」のようにまとめます
- **コンソールで見る** — テキストの図にできます。Node.js もブラウザも要りません
- **画像にする** — SVG にできます。これも gitmmd だけでできます
- **push していないものを見つける** — まだ origin に無いコミットは、目立つ点で描きます
- **ネットワークなしで使う** — 通信するのは `-fetch` だけです。`-local` なら、origin の無いリポジトリでも今いるブランチから描けます
- **見たいものだけにする** — 描かないブランチを選んだり、縦向きやテーマを変えたりできます
- **エージェントに見せてもらう** — Claude Code などのスキルとして入れると、`/gitmmd` で図が出ます
- **Go から使う** — ライブラリとしても呼べます

## 使いはじめる

Go 1.26 以上が要る。

```
go install github.com/secondarykey/gitmmd/_cmd/gitmmd@latest
```

手元から入れるときは、このフォルダで `go install ./_cmd/gitmmd`。

```
gitmmd origin/main          # origin/main を起点にする
gitmmd                      # origin/HEAD(無ければ origin/main・origin/master)を起点にする
gitmmd -local               # origin を見ずに、今いるブランチを起点にして手元のブランチだけで描く
gitmmd -local -fold 3       # 3 個を超えて続くコミットはまとめる
gitmmd -local main          # main を起点にする
gitmmd -fetch               # 先に git fetch --prune --all する
gitmmd -C D:/Go/Apps/blog   # そのフォルダのリポジトリを描く
gitmmd -x 'claude/*'        # 描かないブランチ(path.Match のパターン。何度でも書ける)
gitmmd -fold 3              # push していないコミットが 3 個を超えて続いたらまとめる(既定はまとめない)
gitmmd -tag 3               # タグを新しい順に 3 個付ける(既定は 2 個。0 で付けない)
gitmmd -w 0                 # 件名を出さない(既定は 16 文字まで)
gitmmd -tb                  # 縦向きに描く
gitmmd -theme dark          # mermaid のテーマ(default・dark・forest・neutral・base)
gitmmd -sep '・'            # 同じコミットを指すブランチ名を「・」でつなぐ(既定は改行の <br>)
gitmmd -ascii               # コンソールで読めるテキストの図にする
gitmmd -svg -o branches.svg # SVG にしてファイルに書く
gitmmd -title               # リポジトリのフォルダ名を図のタイトルにする
gitmmd -title=週の報告      # タイトルを自分で付ける(= でつなぐ)
gitmmd -md                  # ```mermaid で囲む
gitmmd -licenses            # 使っているソフトウェアの著作権表示を出す
gitmmd --version            # バージョンを出す
```

`-ascii`・`-svg`・`-md` は 1 つだけ選ぶ。

`-o` はどの形でも使える。Windows PowerShell の `>` は日本語が化けることがあるので、ファイルにするときは `-o` を使う。

`-fetch` を付けるか、先に `git fetch --prune` しておくと、origin の状態が今のものになる。`-local` のときは `-fetch` を付けても通信しない。

## Agent skill

`_docs/skills/gitmmd/SKILL.md` is a skill for coding agents: it runs gitmmd in the current repository (always with `-fetch`), and shows the gitGraph. With no request beyond the arguments it shows only the graph; when you ask something (for example which branches are unpushed, unmerged or safe to delete), it answers below the graph.

To use it with Claude Code, copy the folder into your skills folder:

```
# macOS / Linux
mkdir -p ~/.claude/skills && cp -r _docs/skills/gitmmd ~/.claude/skills/

# Windows (PowerShell)
Copy-Item -Recurse _docs/skills/gitmmd "$HOME/.claude/skills/"
```

Then run `/gitmmd` or ask for a GitGraph of the repository. gitmmd itself must be installed first (see above). Other agents can read the same file as plain instructions.

## Go から使う

```go
import "github.com/secondarykey/gitmmd"

opt := gitmmd.DefaultOptions() // コマンドの既定と同じ(件名 16 文字・タグ 2 個)
opt.Dir = "D:/Go/Projects/binder"
opt.Base = "origin/main"
err := gitmmd.Write(os.Stdout, opt) // io.Writer ならどこへでも書ける
```

`Options` の項目はコマンドの引数と 1 対 1 で対応する(`Dir` が `-C`、`Skip` が `-x`、`Markdown` が `-md`)。`Title` は文字で渡し、フォルダ名にするなら `gitmmd.RepoName(dir)` で取る。

テキストの図にするときは、できた gitGraph を `ascii.Render` に、SVG にするときは `ascii.RenderSVG` に渡す。JS エンジンが入るので別のパッケージに分けてあり、使わなければ exe は大きくならない。

```go
import "github.com/secondarykey/gitmmd/ascii"

opt.Sep = "・" // どちらの図でも <br> は改行にならない
var src strings.Builder
err := gitmmd.Write(&src, opt)
text, err := ascii.Render(src.String())
```

## くわしい説明

- [描き方](_docs/drawing.md) — 何を残して何をまとめるか、点の印と名前の意味
- [テキストの図と SVG](_docs/ascii.md) — `-ascii`・`-svg` のしくみと、Mermaid の版の上げ方

## 使っているソフトウェア

`-ascii` と `-svg` は [Mermaid](https://github.com/mermaid-js/mermaid)(MIT License)の gitGraph を [QuickJS](https://pkg.go.dev/modernc.org/quickjs) で動かしている。著作権表示は [ascii/THIRD_PARTY_NOTICES](ascii/THIRD_PARTY_NOTICES)。
