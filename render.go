package gitmmd

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// render は点を描く順に並べ、gitGraph の文にする
func (b *builder) render() string {
	b.link()
	order := b.order()

	var sb strings.Builder
	if t := strings.Join(strings.Fields(b.opt.Title), " "); t != "" {
		fmt.Fprintf(&sb, "---\ntitle: \"%s\"\n---\n", strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(t))
	}
	theme := ""
	if b.opt.Theme != "" {
		theme = fmt.Sprintf("'theme': '%s', ", b.opt.Theme)
	}
	fmt.Fprintf(&sb, "%%%%{init: {%s'gitGraph': {'mainBranchName': '%s'}}}%%%%\n", theme, b.baseName)
	if b.opt.TB {
		sb.WriteString("gitGraph TB:\n")
	} else {
		sb.WriteString("gitGraph\n")
	}

	children := map[*node][]int{}
	for li := 1; li < len(b.lines); li++ {
		ln := b.lines[li]
		if ln.forkNode != nil {
			children[ln.forkNode] = append(children[ln.forkNode], li)
		}
	}
	created := make([]bool, len(b.lines))
	created[0] = true
	head := make([]*node, len(b.lines))
	cur := 0
	checkout := func(li int) {
		if cur != li {
			fmt.Fprintf(&sb, "  checkout %s\n", b.quote(li))
			cur = li
		}
	}
	branch := func(li int) {
		checkout(b.lines[li].parent)
		fmt.Fprintf(&sb, "  branch %s\n", b.quote(li))
		created[li] = true
		cur = li
	}

	for _, n := range order {
		li := n.line
		if !created[li] {
			branch(li)
		} else if h := head[li]; h != nil {
			// この線が先へ進む前に、いまの先頭から分かれる線を作っておく
			for _, c := range children[h] {
				if !created[c] {
					checkout(li)
					branch(c)
				}
			}
		}
		checkout(li)
		if n.merge != nil {
			fmt.Fprintf(&sb, "  merge %s id: %s", b.quote(n.merge.line), quoteLabel(n.label))
		} else {
			fmt.Fprintf(&sb, "  commit id: %s", quoteLabel(n.label))
		}
		if n.typ != typeNormal {
			fmt.Fprintf(&sb, " type: %s", n.typ)
		}
		if len(n.tags) > 0 {
			fmt.Fprintf(&sb, " tag: %s", quoteLabel(strings.Join(n.tags, ", ")))
		}
		sb.WriteString("\n")
		head[li] = n
	}
	return sb.String()
}

// link は分かれたところと取り込み元を点につなぐ
func (b *builder) link() {
	for li := 1; li < len(b.lines); li++ {
		ln := b.lines[li]
		if ln.parent != 0 {
			ln.forkNode = b.lineNode[ln.fork]
		}
		for _, c := range ln.commits {
			src, ok := b.mergeSrc[c.Hash]
			if !ok {
				continue
			}
			n := b.lineNode[c.Hash]
			if src.line == 0 {
				n.merge = b.baseMerge[c.Hash]
			} else {
				n.merge = b.lineNode[src.hash]
			}
		}
	}
}

// order は点を描く順に並べる。分かれた線を先に描き切ってから元の線へ戻る
func (b *builder) order() []*node {
	var all []*node
	var edges []*edge
	for li, ln := range b.lines {
		for i, n := range ln.nodes {
			all = append(all, n)
			if i > 0 {
				edges = append(edges, &edge{from: ln.nodes[i-1], to: n})
			} else if li > 0 && ln.forkNode != nil {
				edges = append(edges, &edge{from: ln.forkNode, to: n})
			}
		}
	}
	for _, n := range all {
		if n.merge == nil {
			continue
		}
		// 取り込み元の線がその点にいるあいだに取り込む
		edges = append(edges, &edge{from: n.merge, to: n, mergeOf: n})
		src := b.lines[n.merge.line].nodes
		if s := n.merge.seq + 1; s < len(src) {
			edges = append(edges, &edge{from: n, to: src[s], mergeOf: n})
		}
	}

	less := func(x, y *node) bool {
		dx, dy := b.lines[x.line].depth, b.lines[y.line].depth
		if dx != dy {
			return dx > dy
		}
		if x.time != y.time {
			return x.time < y.time
		}
		if x.line != y.line {
			return x.line < y.line
		}
		return x.seq < y.seq
	}

	var out []*node
	for len(out) < len(all) {
		for _, n := range all {
			n.in = 0
		}
		for _, e := range edges {
			if !e.off && !e.from.done {
				e.to.in++
			}
		}
		var ready []*node
		for _, n := range all {
			if !n.done && n.in == 0 {
				ready = append(ready, n)
			}
		}
		if len(ready) == 0 {
			// 順序が組めないときは、取り込みを 1 つあきらめて普通のコミットにする
			var ms []*node
			for _, n := range all {
				if !n.done && n.merge != nil {
					ms = append(ms, n)
				}
			}
			if len(ms) == 0 {
				break
			}
			sort.Slice(ms, func(i, j int) bool { return ms[i].time < ms[j].time })
			m := ms[0]
			m.merge = nil
			for _, e := range edges {
				if e.mergeOf == m {
					e.off = true
				}
			}
			continue
		}
		sort.Slice(ready, func(i, j int) bool { return less(ready[i], ready[j]) })
		n := ready[0]
		n.done = true
		out = append(out, n)
	}
	return out
}

var plainName = regexp.MustCompile(`^[A-Za-z0-9_/]+$`)

func (b *builder) quote(li int) string {
	name := b.lines[li].name
	if li == 0 && plainName.MatchString(name) {
		return name
	}
	return quoteLabel(name)
}

func quoteLabel(s string) string {
	s = strings.NewReplacer(`"`, `'`, "=", "＝", "`", "", "\n", " ").Replace(s)
	return `"` + s + `"`
}
