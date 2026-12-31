package gitmmd

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

const (
	typeNormal    = ""
	typeHighlight = "HIGHLIGHT"
	typeReverse   = "REVERSE"
)

// line は gitGraph の 1 本の線。0 番が起点のブランチ
type line struct {
	name     string // gitGraph のブランチ名(同じコミットのブランチは Sep でつなぐ)
	label    string // ラベルに書く名前(「・」でつなぐ)
	tip      string
	commits  []*gitCommit // 古い順。起点に無く、ほかの線にも属さないもの
	fork     string       // 分かれたところのコミット
	parent   int          // 分かれた元の線
	depth    int
	nodes    []*node
	forkNode *node
}

// node は図の 1 つの点。まとめたときは最後のコミットを指す
type node struct {
	line  int
	seq   int
	hash  string
	label string
	typ   string
	tags  []string
	time  int64
	merge *node // 取り込み元

	in   int
	done bool
}

type edge struct {
	from, to *node
	mergeOf  *node // 取り込みのための順序なら、その取り込みの点
	off      bool
}

type mergeSource struct {
	line int
	hash string
}

type builder struct {
	g   *repo
	opt Options

	baseName string
	baseHash string
	remote   string
	current  string

	lines    []*line
	owner    map[string]int // コミット → 線
	unpushed map[string]bool
	tagAt    map[string][]string
	mergeSrc map[string]mergeSource // 取り込みのコミット → 取り込み元

	chain   []string // 起点の first-parent の並び(古い順)
	chainIx map[string]int
	own     map[string]*gitCommit // 起点の線のうち件名付きで 1 つずつ描くもの(Local のときだけ)

	ids       map[string]int
	baseMerge map[string]*node // 取り込みのコミット → 起点の側の取り込み元の点
	lineNode  map[string]*node // 線の上のコミット → それで終わる点
}

// build はリポジトリの手元のブランチを gitGraph にする
func build(g *repo, opt Options) (string, error) {
	b := &builder{
		g:        g,
		opt:      opt,
		owner:    map[string]int{},
		unpushed: map[string]bool{},
		tagAt:    map[string][]string{},
		mergeSrc: map[string]mergeSource{},
		chainIx:  map[string]int{},
		ids:      map[string]int{},
		lineNode: map[string]*node{},
	}
	return b.build()
}

func (b *builder) build() (string, error) {
	if err := b.resolveBase(); err != nil {
		return "", err
	}
	behind, err := b.readBranches()
	if err != nil {
		return "", err
	}
	if err := b.readUnpushed(); err != nil {
		return "", err
	}
	b.findMerges()
	if err := b.readTags(); err != nil {
		return "", err
	}
	if err := b.readChain(); err != nil {
		return "", err
	}
	if err := b.baseNodes(behind); err != nil {
		return "", err
	}
	for i := 1; i < len(b.lines); i++ {
		if err := b.lineNodes(i); err != nil {
			return "", err
		}
	}
	return b.render(), nil
}

func (b *builder) resolveBase() error {
	name := b.opt.Base
	if name == "" && b.opt.Local {
		name = "HEAD" // ブランチの上にいないとき
		if s, err := b.g.run("symbolic-ref", "--short", "-q", "HEAD"); err == nil && s != "" {
			name = s
		}
	}
	if name == "" {
		// origin/HEAD は clone したときにしか作られないので、無ければ main・master を見る
		if s, err := b.g.run("symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
			name = s
		} else {
			for _, c := range []string{"origin/main", "origin/master"} {
				if h, err := b.g.revParse(c); err == nil && h != "" {
					name = c
					break
				}
			}
		}
		if name == "" {
			return fmt.Errorf("origin/HEAD・origin/main・origin/master が無いので、起点のブランチを渡すか(例: gitmmd origin/develop)、-local を付けてください")
		}
	}
	h, err := b.g.revParse(name)
	if err != nil || h == "" {
		return fmt.Errorf("%s が見つかりません", name)
	}
	b.baseName = name
	b.baseHash = h
	b.remote = "origin"
	if i := strings.Index(name, "/"); i > 0 {
		rs, _ := b.g.lines("remote")
		for _, r := range rs {
			if r == name[:i] {
				b.remote = r
			}
		}
	}
	b.current, _ = b.g.run("symbolic-ref", "--short", "-q", "HEAD")
	b.lines = []*line{{name: name, label: name, tip: h, parent: -1}}
	return nil
}

// readBranches は手元のブランチを読み、線を作る。起点より遅れているだけのものは返す(コミット → 名前)
func (b *builder) readBranches() (map[string][]string, error) {
	ls, err := b.g.lines("for-each-ref", "--format=%(refname:short)%00%(objectname)", "refs/heads")
	if err != nil {
		return nil, err
	}
	behind := map[string][]string{}
	groups := map[string][]string{}
	for _, l := range ls {
		f := strings.SplitN(l, "\x00", 2)
		if len(f) != 2 || f[0] == b.baseName {
			continue
		}
		name, tip := f[0], f[1]
		if b.skip(name) {
			continue
		}
		if b.g.isAncestor(tip, b.baseHash) {
			behind[tip] = append(behind[tip], name)
		} else {
			groups[tip] = append(groups[tip], name)
		}
	}
	for _, ns := range behind {
		b.sortNames(ns)
	}

	type group struct {
		tip   string
		names []string
		n     int
	}
	var gs []*group
	for tip, ns := range groups {
		b.sortNames(ns)
		n, err := b.g.count(b.baseHash, tip)
		if err != nil {
			return nil, err
		}
		gs = append(gs, &group{tip: tip, names: ns, n: n})
	}
	// 祖先の側から先に線を取る(祖先はコミットが少ない)
	sort.Slice(gs, func(i, j int) bool {
		if gs[i].n != gs[j].n {
			return gs[i].n < gs[j].n
		}
		return gs[i].names[0] < gs[j].names[0]
	})

	for _, gr := range gs {
		cs, err := b.g.firstParentLog(gr.tip, b.baseHash)
		if err != nil {
			return nil, err
		}
		var own []*gitCommit
		fork, parent := "", 0
		for _, c := range cs {
			if o, ok := b.owner[c.Hash]; ok {
				fork, parent = c.Hash, o
				break
			}
			own = append(own, c)
		}
		if len(own) == 0 {
			continue
		}
		if fork == "" {
			last := own[len(own)-1]
			if len(last.Parents) == 0 {
				// 起点と歴史がつながっていない
				continue
			}
			fork = last.Parents[0]
		}
		ln := &line{
			name:   strings.Join(gr.names, b.sep()),
			label:  strings.Join(gr.names, "・"),
			tip:    gr.tip,
			fork:   fork,
			parent: parent,
			depth:  b.lines[parent].depth + 1,
		}
		for i := len(own) - 1; i >= 0; i-- {
			ln.commits = append(ln.commits, own[i])
			b.owner[own[i].Hash] = len(b.lines)
		}
		b.lines = append(b.lines, ln)
	}
	return behind, nil
}

// sep は同じコミットを指すブランチ名のつなぎ
func (b *builder) sep() string {
	if b.opt.Sep == "" {
		return "<br>"
	}
	return b.opt.Sep
}

// skip は描かないブランチかどうか
func (b *builder) skip(name string) bool {
	for _, p := range b.opt.Skip {
		if ok, _ := path.Match(p, name); ok {
			return true
		}
	}
	return false
}

// sortNames はいまのブランチを先頭に、あとは名前順に並べる
func (b *builder) sortNames(ns []string) {
	sort.Slice(ns, func(i, j int) bool {
		if (ns[i] == b.current) != (ns[j] == b.current) {
			return ns[i] == b.current
		}
		return ns[i] < ns[j]
	})
}

func (b *builder) readUnpushed() error {
	if b.opt.Local {
		return nil
	}
	args := []string{"rev-list", "--branches", b.baseHash, "--not", "--remotes=" + b.remote}
	ls, err := b.g.lines(args...)
	if err != nil {
		return err
	}
	for _, h := range ls {
		b.unpushed[h] = true
	}
	return nil
}

func (b *builder) findMerges() {
	for li := 1; li < len(b.lines); li++ {
		for _, c := range b.lines[li].commits {
			for _, p := range c.Parents[min(1, len(c.Parents)):] {
				if o, ok := b.owner[p]; ok && o != li {
					b.mergeSrc[c.Hash] = mergeSource{line: o, hash: p}
					break
				}
				if b.g.isAncestor(p, b.baseHash) {
					b.mergeSrc[c.Hash] = mergeSource{line: 0, hash: p}
					break
				}
			}
		}
	}
}

// readTags は新しい順に Tags 個のタグを読む
func (b *builder) readTags() error {
	ts, err := b.g.lines("tag", "--sort=-creatordate")
	if err != nil {
		return err
	}
	for i, t := range ts {
		if i >= b.opt.Tags {
			break
		}
		h, err := b.g.revParse(t)
		if err != nil || h == "" {
			continue
		}
		b.tagAt[h] = append(b.tagAt[h], t)
	}
	return nil
}

func (b *builder) readChain() error {
	ls, err := b.g.lines("rev-list", "--first-parent", b.baseHash)
	if err != nil {
		return err
	}
	for i := len(ls) - 1; i >= 0; i-- {
		b.chainIx[ls[i]] = len(b.chain)
		b.chain = append(b.chain, ls[i])
	}
	return nil
}

// onChain は起点に含まれるコミットを、それを最初に含む first-parent の位置にする
func (b *builder) onChain(h string) int {
	if i, ok := b.chainIx[h]; ok {
		return i
	}
	lo, hi := 0, len(b.chain)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if b.g.isAncestor(h, b.chain[mid]) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

type baseKey struct {
	hash       string
	at         int // first-parent の並びでの位置
	labels     []string
	tags       []string
	individual bool
	fork       bool // ほかのブランチがここから分かれている(または、ここで止まっている)
	node       *node
}

// baseNodes は起点の線の点を作る。描くところ(分かれ目・タグ・手元のブランチ・先頭)だけを残し、間はまとめる
func (b *builder) baseNodes(behind map[string][]string) error {
	keys := map[string]*baseKey{}
	key := func(h string) *baseKey {
		k, ok := keys[h]
		if !ok {
			k = &baseKey{hash: h, at: b.onChain(h)}
			keys[h] = k
		}
		return k
	}
	key(b.baseHash).individual = true

	var tips []string
	for tip := range behind {
		tips = append(tips, tip)
	}
	sort.Strings(tips)
	for _, tip := range tips {
		k := key(tip)
		k.individual = true
		k.fork = true
		k.labels = append(k.labels, behind[tip]...)
	}
	for li := 1; li < len(b.lines); li++ {
		if b.lines[li].parent == 0 {
			key(b.lines[li].fork).fork = true
		}
	}
	for _, src := range b.mergeSrc {
		if src.line == 0 {
			key(src.hash)
		}
	}
	for h, ts := range b.tagAt {
		if _, ok := b.owner[h]; ok {
			continue
		}
		if b.g.isAncestor(h, b.baseHash) {
			k := key(h)
			k.tags = append(k.tags, ts...)
		}
	}

	if b.opt.Local {
		if err := b.readOwn(keys, key); err != nil {
			return err
		}
	}

	var ks []*baseKey
	for _, k := range keys {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		x, y := ks[i], ks[j]
		if x.at != y.at {
			return x.at < y.at
		}
		return b.g.isAncestor(x.hash, y.hash)
	})

	prev := ""
	for _, k := range ks {
		var err error
		switch {
		case prev == "":
			k.node, err = b.single(0, k.hash, k.labels)
		case k.individual:
			// 1 つ前のコミットがすぐ前にあるなら、取り込んだ側のコミットは描かない(分かれた線と同じ)
			if b.own[k.hash] == nil || k.at == 0 || b.chain[k.at-1] != prev {
				err = b.runBefore(prev, k.hash)
			}
			if err == nil {
				k.node, err = b.single(0, k.hash, k.labels)
			}
		default:
			k.node, err = b.run(0, prev, k.hash)
		}
		if err != nil {
			return err
		}
		k.node.tags = append(k.node.tags, k.tags...)
		prev = k.hash
	}

	for li := 1; li < len(b.lines); li++ {
		if b.lines[li].parent == 0 {
			b.lines[li].forkNode = keys[b.lines[li].fork].node
		}
	}
	b.baseMerge = map[string]*node{}
	for h, src := range b.mergeSrc {
		if src.line == 0 {
			b.baseMerge[h] = keys[src.hash].node
		}
	}
	return nil
}

// readOwn は起点の線のうち、最後にほかのブランチと分かれたところより先を 1 つずつ描くようにする。
// 分かれ目が無ければ、どこからが自分の作業か分からないので、先頭に件名を付けるだけにする
func (b *builder) readOwn(keys map[string]*baseKey, key func(string) *baseKey) error {
	tip := len(b.chain) - 1
	last := -1
	for _, k := range keys {
		// 先頭にいるブランチは、まだ分かれていない
		if k.fork && k.at < tip {
			last = max(last, k.at)
		}
	}
	if last < 0 {
		c, err := b.g.commit(b.baseHash)
		b.own = map[string]*gitCommit{b.baseHash: c}
		return err
	}
	cs, err := b.g.firstParentLog(b.baseHash, b.chain[last])
	if err != nil {
		return err
	}
	log := map[string]*gitCommit{}
	for _, c := range cs {
		log[c.Hash] = c
	}
	b.own = map[string]*gitCommit{b.baseHash: log[b.baseHash]}
	var seg []string // 描くところ(タグ・取り込み元)で区切ったひと続き
	flush := func() {
		if b.opt.Fold <= 0 || len(seg) <= b.opt.Fold {
			for _, h := range seg {
				key(h).individual = true
				b.own[h] = log[h]
			}
		}
		seg = nil
	}
	for _, h := range b.chain[last+1 : tip] {
		seg = append(seg, h)
		if _, ok := keys[h]; ok {
			flush()
		}
	}
	flush()
	return nil
}

// runBefore は from の次から to の手前までをまとめた点を足す
func (b *builder) runBefore(from, to string) error {
	n, err := b.g.count(from, to)
	if err != nil {
		return err
	}
	switch n -= 1; {
	case n <= 0:
		return nil
	case n == 1:
		hs, err := b.g.lines("rev-list", from+".."+to)
		if err != nil {
			return err
		}
		for _, h := range hs {
			if h != to {
				_, err = b.single(0, h, nil)
				return err
			}
		}
		return nil
	default:
		c, err := b.g.commit(to)
		if err != nil {
			return err
		}
		b.add(0, to+"^", fmt.Sprintf("⋯ +%d", n), typeReverse, c.Time)
		return nil
	}
}

// single は 1 つのコミットの点を足す
func (b *builder) single(li int, h string, labels []string) (*node, error) {
	c := b.own[h]
	if c == nil {
		var err error
		if c, err = b.g.commit(h); err != nil {
			return nil, err
		}
	}
	label := short(h)
	if li == 0 {
		if len(labels) > 0 {
			label += " @" + strings.Join(labels, " @")
		}
	}
	if li != 0 || b.own[h] != nil {
		if s := b.subject(c.Subject); s != "" {
			label += " " + s
		}
	}
	typ := typeNormal
	if b.unpushed[h] {
		typ = typeHighlight
	}
	return b.add(li, h, label, typ, c.Time), nil
}

// run は from の次から to までをまとめた点を足す。1 件なら 1 つのコミットの点にする
func (b *builder) run(li int, from, to string) (*node, error) {
	n, err := b.g.count(from, to)
	if err != nil {
		return nil, err
	}
	if n <= 1 {
		return b.single(li, to, nil)
	}
	c, err := b.g.commit(to)
	if err != nil {
		return nil, err
	}
	return b.add(li, to, fmt.Sprintf("⋯ +%d", n), typeReverse, c.Time), nil
}

func (b *builder) add(li int, h, label, typ string, t int64) *node {
	ln := b.lines[li]
	n := &node{line: li, seq: len(ln.nodes), hash: h, label: b.uniq(label), typ: typ, time: t}
	ln.nodes = append(ln.nodes, n)
	return n
}

func (b *builder) uniq(label string) string {
	b.ids[label]++
	if c := b.ids[label]; c > 1 {
		return b.uniq(fmt.Sprintf("%s (%d)", label, c))
	}
	return label
}

func (b *builder) lineNodes(li int) error {
	ln := b.lines[li]
	stop := map[string]bool{ln.tip: true}
	for h := range b.tagAt {
		stop[h] = true
	}
	for _, o := range b.lines[1:] {
		if o.parent == li {
			stop[o.fork] = true
		}
	}
	for _, src := range b.mergeSrc {
		if src.line == li {
			stop[src.hash] = true
		}
	}

	prev := ln.fork
	var pending []*gitCommit // まとめてよいコミット(push 済み)
	var local []*gitCommit   // 1 つずつ描くコミット(push していないもの。Local ならすべて)
	put := func(n *node, last string) {
		n.tags = append(n.tags, b.tagAt[last]...)
		b.lineNode[last] = n
		prev = last
	}
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		last := pending[len(pending)-1].Hash
		n, err := b.run(li, prev, last)
		if err != nil {
			return err
		}
		put(n, last)
		pending = nil
		return nil
	}
	flushLocal := func() error {
		if len(local) == 0 {
			return nil
		}
		defer func() { local = nil }()
		if b.opt.Fold > 0 && len(local) > b.opt.Fold {
			last := local[len(local)-1].Hash
			n, err := b.g.count(prev, last)
			if err != nil {
				return err
			}
			c := local[len(local)-1]
			mark := "↑" // origin より先
			if b.opt.Local {
				mark = "+"
			}
			put(b.add(li, last, fmt.Sprintf("⋯ %s%d", mark, n), typeReverse, c.Time), last)
			return nil
		}
		for _, c := range local {
			n, err := b.single(li, c.Hash, nil)
			if err != nil {
				return err
			}
			put(n, c.Hash)
		}
		return nil
	}

	for i, c := range ln.commits {
		src, merged := b.mergeSrc[c.Hash]
		if merged || i == len(ln.commits)-1 {
			if err := flush(); err != nil {
				return err
			}
			if err := flushLocal(); err != nil {
				return err
			}
			n, err := b.single(li, c.Hash, nil)
			if err != nil {
				return err
			}
			if merged {
				n.label = b.uniq(short(c.Hash) + " ⇐ " + b.lines[src.line].label)
			}
			put(n, c.Hash)
			continue
		}
		var err error
		if b.unpushed[c.Hash] || b.opt.Local {
			if err = flush(); err == nil {
				local = append(local, c)
				if stop[c.Hash] {
					err = flushLocal()
				}
			}
		} else {
			if err = flushLocal(); err == nil {
				pending = append(pending, c)
				if stop[c.Hash] {
					err = flush()
				}
			}
		}
		if err != nil {
			return err
		}
	}
	if err := flush(); err != nil {
		return err
	}
	return flushLocal()
}

var convRe = regexp.MustCompile(`^[a-zA-Z]+(\([^)]*\))?!?:\s*`)

func (b *builder) subject(s string) string {
	if b.opt.Width <= 0 {
		return ""
	}
	s = convRe.ReplaceAllString(s, "")
	r := []rune(s)
	if len(r) > b.opt.Width {
		s = strings.TrimSpace(string(r[:b.opt.Width])) + "…"
	}
	return s
}

func short(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}
