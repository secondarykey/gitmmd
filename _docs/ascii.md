# テキストの図と SVG(-ascii・-svg)

`gitmmd -ascii` と `gitmmd -svg` は、いつもの gitGraph を作ってから Mermaid 自身のテキスト出力・SVG 出力で描く。
描き方は Mermaid のもので、gitmmd では作っていない。

## テキストの図の印

| 印 | gitGraph | 意味 |
|---|---|---|
| `●` | 普通のコミット | push 済みのコミット |
| `◆` | `type: HIGHLIGHT` | origin のどこにも無いコミット |
| `○` | `type: REVERSE` | まとめた点 |
| `◎` | `merge` | 取り込み(push していなければ `◆`) |

番号の列が左から右への順で、件名とタグは下の一覧に出る。線がつながらずに交わるところは `╪`。

## SVG

- 点の印は Mermaid の gitGraph と同じ。`-theme` も効く
- 色は CSS の変数で書かれる。ブラウザでは出るが、CSS の変数を読めない画像ソフトでは色が出ないことがある
- 文字は見る側のフォントで出る

## しくみ

- `ascii/mermaid.js` — Mermaid の gitGraph だけをまとめた JS。ほかの図は入れない。作られるファイルなので手で直さない
- `ascii/ascii.go` — JS を埋め込み、Go で書かれた QuickJS(`modernc.org/quickjs`)で動かす
- `ascii/THIRD_PARTY_NOTICES` — exe に入るものの著作権表示。`gitmmd -licenses` で出す。これも作られるファイル
- `ascii/testdata/*.txt`・`*.svg` — Mermaid の公式 CLI の出力。`*.mmd` を `ascii.Render`・`ascii.RenderSVG` で描いたものがこれと同じになることをテストで見る
- `ascii/_build/` — 上の 3 つを作るところ。`shim.js` は QuickJS に無い `Intl.Segmenter` の代わり

## 決まり

- ルートのパッケージから `ascii` を import しない。ライブラリとして使う側に JS エンジンが入ってしまう
- 同じコミットを指すブランチ名は `・` でつなぐ(Mermaid 13 ではテキストでも SVG でも、ブランチ名の `<br>` がそのまま出る)
- 5 万文字を超える gitGraph は Mermaid が断る(`maxTextSize`)

## Mermaid の版を上げる

Node.js 20 以上が要るのはこのときだけ。

1. `ascii/_build/package.json` の `mermaid` と `@mermaid-js/*` を同じ版に書き換える
2. `ascii/_build` で作り直す

   ```
   npm install
   npm run build
   ```

3. `git diff ascii/testdata` で図の変わり方を見て、`go test ./... ./_cmd/gitmmd` を通す
4. 作り直したファイルを `package-lock.json` と一緒にコミットする

テストが `Intl is not defined` のようなエラーになったら、Mermaid が QuickJS に無い機能を使い始めている。`shim.js` に足す。

`modernc.org/quickjs` など Go の依存を変えたときも `npm run build` で著作権表示を作り直す(忘れると `TestNotices` が落ちる)。
