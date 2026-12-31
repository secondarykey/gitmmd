// Package ascii は gitGraph の文を、コンソールで読めるテキストの図や SVG にする。
//
// 描くのは Mermaid そのもの。gitGraph の部分だけをまとめた JS(mermaid.js)を埋め込み、
// Go で書かれた QuickJS で動かすので、Node.js もブラウザも要らない。
// JS の作り直し方は _docs/ascii.md にある。
package ascii

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"

	"modernc.org/quickjs"
)

//go:embed mermaid.js
var script string

// Notices は、このパッケージを使った exe に入るソフトウェアの著作権表示
//
//go:embed THIRD_PARTY_NOTICES
var Notices string

// Render は gitGraph の文 src をテキストの図にする。最後は改行で終わる
func Render(src string) (string, error) {
	return render(src, "ascii")
}

// RenderSVG は gitGraph の文 src を SVG にする。最後は改行で終わる
func RenderSVG(src string) (string, error) {
	return render(src, "svg")
}

func render(src, format string) (string, error) {
	vm, err := quickjs.NewVM()
	if err != nil {
		return "", fmt.Errorf("JS エンジンを始められません: %w", err)
	}
	defer vm.Close()

	if _, err := vm.Eval(script+";0", quickjs.EvalGlobal); err != nil {
		return "", fmt.Errorf("Mermaid を読み込めません: %w", err)
	}
	if _, err := vm.Call("gitmmdRender", src, format); err != nil {
		return "", fmt.Errorf("Mermaid: %w", err)
	}
	if _, err := vm.ExecutePendingJobs(); err != nil {
		return "", fmt.Errorf("Mermaid: %w", err)
	}
	v, err := vm.Eval("gitmmdResult", quickjs.EvalGlobal)
	if err != nil {
		return "", fmt.Errorf("Mermaid: %w", err)
	}
	s, ok := v.(string)
	if !ok {
		return "", errors.New("Mermaid から結果が返りません")
	}
	var res struct{ Text, Error string }
	if err := json.Unmarshal([]byte(s), &res); err != nil {
		return "", fmt.Errorf("Mermaid: %w", err)
	}
	if res.Error != "" {
		return "", fmt.Errorf("Mermaid: %s", res.Error)
	}
	return res.Text + "\n", nil
}
