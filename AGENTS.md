# AGENTS.md

## これは何か

`gitmmd [起点のブランチ]` を Git リポジトリの中で打つと、手元のブランチを Mermaid の gitGraph にして標準出力へ出す Go の CLI。
描き方の決まりは README.md の「描き方」。決まりを変えるときは README.md も合わせて直す。

## コマンド

```powershell
go vet ./...
go test ./...      # テストは一時フォルダに Git リポジトリを作る(git が要る)
go install .       # 手元の PATH へ入れる
```

## 作り

- `git.go` — git コマンドの呼び出し(`Git.Dir` のリポジトリで動く)
- `graph.go` — 線と点を作る。手元のブランチを同じ先頭ごとにまとめ、祖先の側から順に first-parent をたどって線にコミットを割り当てる。起点の線は「描くところ」(分かれ目・取り込み元・タグ・遅れているブランチ・先頭)だけを残して間をまとめる
- `render.go` — 点を描く順に並べて gitGraph の文にする。gitGraph は `branch` がいまの先頭から分かれ、`merge` が相手の線の先頭を取り込むので、その条件を満たす順に並べる。深い線(分かれた先)を先に描く。順序が組めないときは取り込みを 1 つ普通のコミットにする
- origin は `refs/remotes/origin/*` で見る。起点が `upstream/main` のようにほかのリモートなら、そのリモートで見る

## 気をつけること

- ラベルは gitGraph の id になるので重ならないようにする(`uniq`)。`=` と「`」はラベルに入れない
- 出力を確かめるときは mermaid-cli(`mmdc`)で PNG にして見る
