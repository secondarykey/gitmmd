# AGENTS.md

## これは何か

`gitmmd [起点のブランチ]` を Git リポジトリの中で打つと、手元のブランチを Mermaid の gitGraph にして標準出力へ出す Go の CLI。
描く処理はパッケージ `gitmmd`(ルート)で、ほかの Go プログラムからも `gitmmd.Write(w, opt)` で呼べる。コマンドの `main` は `_cmd/gitmmd/`。
描き方の決まりは `_docs/drawing.md`。決まりを変えるときは、そこと README.md の図も合わせて直す。

## コマンド

```powershell
go vet ./... ./_cmd/gitmmd   # _ で始まるフォルダは ./... に入らないので並べて書く
go test ./... ./_cmd/gitmmd   # テストは一時フォルダに Git リポジトリを作る(git が要る)
go install ./_cmd/gitmmd   # 入れるのは本人がする
```

## リリース

1. `_cmd/gitmmd/version` を書き換え、`chore: バージョンを X.Y.Z にする` でそのファイルだけをコミットする
2. `go vet` と `go test`(上のコマンド)を通し、main に取り込む
3. 版を上げたコミットに `vX.Y.Z` のタグを付け(注釈なし)、main とタグを push する。`go install …@latest` はタグを見るので、push するまで新しい版は入らない

   ```powershell
   git tag vX.Y.Z <版を上げたコミット>
   git push origin main vX.Y.Z
   ```

push とタグ付けは、頼まれたときだけする。

## 作り

- `gitmmd.go` — 公開する API。`Options`・`DefaultOptions`・`Themes`・`Write`。テーマの確認、`Fetch`、`Markdown` の囲みもここ
- `_cmd/gitmmd/main.go` — 引数を `Options` に移して `Write` を呼び、標準出力かファイルに書くだけ。引数を足すときは `Options` に項目を足してからここに足す。`-ascii`・`-svg`・`-o` は `Options` に無い。`-ascii` と `-svg` は `convert` が `ascii` パッケージにつなぐ
- `_cmd/gitmmd/version` — バージョンの唯一の正(`0.0.0` の形で 1 行)。`main.go` が `go:embed` で埋め込み、`gitmmd --version` で出す。上げるときはこのファイルだけを書き換える
- `ascii/` — gitGraph をテキストの図や SVG にする。Mermaid の gitGraph の JS を埋め込んで QuickJS で動かす。`mermaid.js`・`THIRD_PARTY_NOTICES`・`testdata/*.txt`・`*.svg` は `ascii/_build` で作るので手で直さない。しくみと Mermaid の版の上げ方は `_docs/ascii.md`
- `git.go` — git コマンドの呼び出し(`repo.Dir` のリポジトリで動く)
- `graph.go` — 線と点を作る。手元のブランチを同じ先頭ごとにまとめ、祖先の側から順に first-parent をたどって線にコミットを割り当てる。起点の線は「描くところ」(分かれ目・取り込み元・タグ・遅れているブランチ・先頭)だけを残して間をまとめる
- `render.go` — 点を描く順に並べて gitGraph の文にする。gitGraph は `branch` がいまの先頭から分かれ、`merge` が相手の線の先頭を取り込むので、その条件を満たす順に並べる。深い線(分かれた先)を先に描く。順序が組めないときは取り込みを 1 つ普通のコミットにする
- origin は `refs/remotes/origin/*` で見る。起点が `upstream/main` のようにほかのリモートなら、そのリモートで見る。`Options.Local` のときは origin を見ない(`readUnpushed` を飛ばし、線のコミットは 1 つずつ描く。起点の線も `readOwn` が最後の分かれ目より先を 1 つずつにする)

## 気をつけること

- ルートのパッケージから `ascii` を import しない(ライブラリとして使う側に JS エンジンが入る)
- ラベルは gitGraph の id になるので重ならないようにする(`uniq`)。`=` と「`」はラベルに入れない
- 出力を確かめるときは mermaid-cli(`mmdc`)で PNG にして見る
