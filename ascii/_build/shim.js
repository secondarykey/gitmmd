// QuickJS に無い Intl.Segmenter の代わり。Mermaid は文字幅を数えるために、見た目の 1 文字ずつに分けるところだけで使う。
// 国旗・結合文字・肌の色・ZWJ でつながった絵文字を 1 文字にまとめる
const cluster = /\p{Regional_Indicator}{2}|\P{M}(?:[\p{M}\p{Emoji_Modifier}]|\u200d\P{M})*|\p{M}+/gsu;

globalThis.Intl ??= {};
globalThis.Intl.Segmenter ??= class {
  segment(text) {
    return Array.from(text.matchAll(cluster), (m) => ({ segment: m[0], index: m.index, input: text }));
  }
};
