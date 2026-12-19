# gitmmd

Git リポジトリの手元のブランチを、指定したブランチを起点にした Mermaid の gitGraph で出す。

```
go install github.com/secondarykey/gitmmd/_cmd/gitmmd@latest
```

手元から入れるときは、このフォルダで `go install ./_cmd/gitmmd`。

```
gitmmd origin/main          # origin/main を起点にする
gitmmd                      # origin/HEAD(無ければ origin/main・origin/master)を起点にする
gitmmd -fetch               # 先に git fetch --prune --all する
gitmmd -C D:/Go/Apps/blog   # そのフォルダのリポジトリを描く
gitmmd -x 'claude/*'        # 描かないブランチ(path.Match のパターン。何度でも書ける)
gitmmd -fold 3              # push していないコミットが 3 個を超えて続いたらまとめる(既定はまとめない)
gitmmd -tag 3               # タグを新しい順に 3 個付ける(既定は 2 個。0 で付けない)
gitmmd -w 0                 # 件名を出さない(既定は 16 文字まで)
gitmmd -tb                  # 縦向きに描く
gitmmd -theme dark          # mermaid のテーマ(default・dark・forest・neutral・base)
gitmmd -sep '・'            # 同じコミットを指すブランチ名を「・」でつなぐ(既定は改行の <br>)
gitmmd -md                  # ```mermaid で囲む
gitmmd --version            # バージョンを出す
```

`-fetch` を付けるか、先に `git fetch --prune` しておくと、origin の状態が今のものになる。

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

`Options` の項目はコマンドの引数と 1 対 1 で対応する(`Dir` が `-C`、`Skip` が `-x`、`Markdown` が `-md`)。

## 描き方

1. 起点のブランチを `mainBranchName` にした 1 本の線から始める
2. 新しい順に `-tag` 個のタグ(既定は最新と 1 つ前。`git tag --sort=-creatordate` の上から)を付ける。間のコミットは足さず、まとめた点をタグのところで分ける
3. 手元のブランチは分かれた線で描く。同じコミットを指すブランチは 1 本にまとめ、名前は改行(`<br>`)で並べる(`-sep '・'` で 1 行にもできる)。起点より遅れているだけのブランチは線にせず、そのコミットのラベルに `@名前` と書く(複数なら `@main @dev`)
4. origin のどこにも無いコミット(`git rev-list <branch> --not --remotes=origin`)は `type: HIGHLIGHT`
5. マージ済みで消えたブランチは描かない
6. 複数のコミットをまとめた点は `type: REVERSE` で、ラベルは `⋯ +N`(N は `git rev-list --count`)。同じ件数が重なったら「(2)」を足す
7. 取り込み(マージ)のコミットは `<hash> ⇐ 取り込み元` と書く

起点の線に残すのは、手元のブランチの分かれ目・取り込み元・タグ・遅れているブランチの位置・先頭だけで、間はまとめる。
分かれた線では、push していないコミット・取り込み・先頭を 1 つずつ描き、push 済みのものはまとめる。
`-fold N` を付けると、push していないコミットも N 個を超えて続くところは `⋯ ↑N`(origin より N 件先。`type: REVERSE`)にまとめる。
分かれた線を先に描き切ってから、元の線へ戻る。
