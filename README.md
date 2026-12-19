# gitmmd

Git リポジトリの手元のブランチを、指定したブランチを起点にした Mermaid の gitGraph で出す。

```
go install github.com/secondarykey/gitmmd@latest
```

手元から入れるときは、このフォルダで `go install .`。

```
gitmmd origin/main      # origin/main を起点にする
gitmmd                  # origin/HEAD(無ければ origin/main・origin/master)を起点にする
gitmmd -md origin/main  # ```mermaid で囲む
gitmmd -w 0             # 件名を出さない(既定は 16 文字まで)
gitmmd -tag 3           # タグを新しい順に 3 個付ける(既定は 2 個。0 で付けない)
```

先に `git fetch --prune` しておくと、origin の状態が今のものになる。

## 描き方

1. 起点のブランチを `mainBranchName` にした 1 本の線から始める
2. 新しい順に `-tag` 個のタグ(既定は最新と 1 つ前。`git tag --sort=-creatordate` の上から)を付ける。間のコミットは足さず、まとめた点をタグのところで分ける
3. 手元のブランチは分かれた線で描く。同じコミットを指すブランチは「・」でつないで 1 本にする。起点より遅れているだけのブランチは線にせず、そのコミットのラベルに「手元の 名前」と書く
4. origin のどこにも無いコミット(`git rev-list <branch> --not --remotes=origin`)は `type: HIGHLIGHT`
5. マージ済みで消えたブランチは描かない
6. 複数のコミットをまとめた点は `type: REVERSE` で、ラベルは「⋯ N件」(N は `git rev-list --count`)。同じ件数が重なったら「(2)」を足す

起点の線に残すのは、手元のブランチの分かれ目・取り込み元・タグ・遅れているブランチの位置・先頭だけで、間はまとめる。
分かれた線では、push していないコミット・取り込み・先頭を 1 つずつ描き、push 済みのものはまとめる。
分かれた線を先に描き切ってから、元の線へ戻る。
