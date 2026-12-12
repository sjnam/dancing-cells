//line ssxcc.gw:35
package dcells

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
)

//line ssxcc.gw:152
const primExtra = 4 // set entries reserved below each item's base

type twoints struct {
	l, r int32
}

//line ssxcc.gw:165
type XCC struct {

//line ssxcc.gw:83
	Debug         bool          // print input summary and final stats to stderr
	PulseInterval time.Duration // if positive, offer periodic Heartbeat strings

//line ssxcc.gw:720
	Bound func(Frame) int // lower bound on the cost still to come; may be nil

//line ssxcc.gw:725
	Best int // with Minimize, how many of the cheapest covers to hunt for

//line ssxcc.gw:167
	ctx context.Context

//line ssxcc.gw:169

//line ssxcc.gw:179
	nd       []node
	lastNode int
	item     []int32
	second   int
	lastItm  int
	set      []int32
	itemlen  int
	setlen   int
	active   int
	oactive  int
	baditem  int
	osecond  int

//line ssxcc.gw:170

//line ssxcc.gw:90
	names      []string // interned item names, by item number (1-based)
	nameIndex  map[string]int
	colorNames []string // interned colors, by id (1-based; 0 means "no color")
	colorIndex map[string]int

//line ssxcc.gw:171

//line ssxcc.gw:100
	force  []int32
	forced int

//line ssxcc.gw:172

//line ssxcc.gw:193
	choice    []int32
	saved     []int32
	savestack []twoints
	saveptr   int

//line ssxcc.gw:173

//line ssxcc.gw:739
	minimizing bool
	optNo      []int32     // by node: the option that the node belongs to
	optCost    []int64     // by option number: the price the caller put on it
	optTax     []int64     // by option number: the tax included in that price
	itemBase   []int32     // by item number: its base in |set|
	cost       int64       // price of the options committed so far
	taxDue     int64       // total tax on the primary items not yet covered
	podium     []int64     // prices of the |Best| cheapest covers so far, a max-heap
	byNet      []pricedOpt // every option, dearest net cost first
	sweptAt    []int32     // by level: how far along |byNet| that node has swept

//line ssxcc.gw:174

//line ssxcc.gw:104
	updates uint64
	nodes   uint64
	options uint64
	count   uint64

//line ssxcc.gw:175

//line ssxcc.gw:110
	solStream chan []Option
	heartbeat chan string
	pulse     *time.Ticker

//line ssxcc.gw:176
}

//line ssxcc.gw:206
func NewXCC() *XCC {
	return &XCC{
		second:     secondUnset,
		names:      []string{""}, // item numbers are 1-based
		nameIndex:  make(map[string]int),
		colorNames: []string{""}, // color 0 means "no color"
		colorIndex: make(map[string]int),
		ctx:        context.Background(),
	}
}

func (s *XCC) WithContext(ctx context.Context) *XCC {
	if ctx == nil {
		panic("dcells: nil context")
	}
	c := *s
	c.ctx = ctx
	return &c
}

func (s *XCC) Updates() uint64 { return s.updates }

//line ssxcc.gw:227
func (s *XCC) Nodes() uint64 { return s.nodes }

//line ssxcc.gw:235
func (s *XCC) size(x int) int { return int(s.set[x-1]) }

//line ssxcc.gw:236
func (s *XCC) pos(x int) int { return int(s.set[x-2]) }

//line ssxcc.gw:237
func (s *XCC) itemNo(x int) int { return int(s.set[x-3]) }

func (s *XCC) setSize(x, v int) { s.set[x-1] = int32(v) }

//line ssxcc.gw:240
func (s *XCC) setPos(x, v int) { s.set[x-2] = int32(v) }

//line ssxcc.gw:241
func (s *XCC) setItemNo(x, v int) { s.set[x-3] = int32(v) }

//line ssxcc.gw:247
func (s *XCC) internName(name string) (num int, ok bool) {
	if _, dup := s.nameIndex[name]; dup {
		return 0, false
	}
	num = len(s.names)
	s.names = append(s.names, name)
	s.nameIndex[name] = num
	return num, true
}

func (s *XCC) internColor(name string) int {
	if id, ok := s.colorIndex[name]; ok {
		return id
	}
	id := len(s.colorNames)
	s.colorNames = append(s.colorNames, name)
	s.colorIndex[name] = id
	return id
}

//line ssxcc.gw:273
func (s *XCC) Dance(rd io.Reader) *Result {
	s.inputMatrix(rd)

//line ssxcc.gw:284
	s.solStream = make(chan []Option)
	s.heartbeat = make(chan string)

	go func() {
		defer close(s.solStream)
		defer close(s.heartbeat)

//line ssxcc.gw:291

//line ssxcc.gw:309
		if s.Debug {
			fmt.Fprintf(os.Stderr,
				"(%d options, %d+%d items, %d entries successfully read)\n",
				s.options, s.osecond, s.itemlen-s.osecond, s.lastNode)
		}

//line ssxcc.gw:292
		if s.PulseInterval > 0 {
			s.pulse = time.NewTicker(s.PulseInterval)
			defer s.pulse.Stop()
		}

		if s.baditem == 0 {
			s.search(0)
		}

//line ssxcc.gw:301

//line ssxcc.gw:316
		if s.Debug {
			plural := "s"
			if s.count == 1 {
				plural = ""
			}
			fmt.Fprintf(os.Stderr, "Altogether %d solution%s, %d updates, %d nodes.\n",
				s.count, plural, s.updates, s.nodes)
		}

//line ssxcc.gw:302
	}()

	return &Result{Solutions: s.solStream, Heartbeat: s.heartbeat}

//line ssxcc.gw:276
}

//line ssxcc.gw:333
func (s *XCC) search(level int) bool {
	s.nodes++
	select {
	case <-s.ctx.Done():
		return false
	default:
	}
	s.tick()

//line ssxcc.gw:891
	if s.minimizing {
		rest := s.taxDue
		if s.Bound != nil {
			rest = max(rest, int64(s.Bound(Frame{s})))
		}
		if s.cost+rest >= s.podium[0] {
			s.forced = 0 // the forced moves meant for this node are now stale
			return true
		}
	}

//line ssxcc.gw:342

//line ssxcc.gw:972
	if s.minimizing {
		budget := s.podium[0] - s.cost - s.taxDue
		p := 0
		if level > 0 {
			p = int(s.sweptAt[level-1])
		}
		for ; p < len(s.byNet) && s.byNet[p].net >= budget; p++ {

//line ssxcc.gw:993
			for nn := int(s.byNet[p].node); s.nd[nn].itm > 0; nn++ {
				u, v := int(s.nd[nn].itm), int(s.nd[nn].loc)
				if s.pos(u) >= s.active || v >= u+s.size(u) {
					continue // an inactive item, or one this option has already left
				}
				ss := s.size(u) - 1
				if ss == 0 && u < s.second {
					s.forced = 0
					return true // a primary item has nothing left that it can afford
				}
				nnp := int(s.set[u+ss])
				s.setSize(u, ss)
				s.set[u+ss], s.set[v] = int32(nn), int32(nnp)
				s.nd[nn].loc, s.nd[nnp].loc = int32(u+ss), int32(v)
				s.updates++
			}

//line ssxcc.gw:980
		}
		s.sweptAt = ensure(s.sweptAt, level+1)
		s.sweptAt[level] = int32(p)
	}

//line ssxcc.gw:344
	best, solution := s.chooseItem()
	if solution {
		return s.visit(level)
	}

//line ssxcc.gw:365
	s.swapOut(best)
	s.oactive = s.active
	s.hide(best, 0, 0)
	s.saveSizes(level)
	s.choice = ensure(s.choice, level+1)
	for c := best; c < best+s.size(best); c++ {
		opt := int(s.set[c])
		s.choice[level] = int32(opt)

//line ssxcc.gw:907
		price, tax := int64(0), int64(0)
		if s.minimizing {
			o := s.optNo[opt]
			price, tax = s.optCost[o], s.optTax[o]
		}

//line ssxcc.gw:374

//line ssxcc.gw:1032
		if s.minimizing && s.cost+price+s.taxDue-tax >= s.podium[0] {
			continue
		}

//line ssxcc.gw:375
		s.cost += price
		s.taxDue -= tax
		if s.commitOption(opt) {
			if !s.search(level + 1) {
				return false
			}
		}
		s.restoreSizes(level)
		s.cost -= price
		s.taxDue += tax
	}

//line ssxcc.gw:349
	return true
}

//line ssxcc.gw:399
func (s *XCC) chooseItem() (best int, solution bool) {
	for s.forced != 0 {
		s.forced--
		if f := int(s.force[s.forced]); s.pos(f) < s.active {
			return f, false
		}
	}

//line ssxcc.gw:422
	score := infSize
	for k := 0; k < s.active; k++ {
		x := int(s.item[k])
		if x >= s.second {
			continue // secondary items are not branched on
		}
		switch sz := s.size(x); {
		case sz == 0:
			// unreachable: hide never starves an active primary item
		case sz == 1:
			s.force = ensure(s.force, s.forced+1)
			s.force[s.forced] = int32(x)
			s.forced++
		case sz < score || (sz == score && x < best):
			best, score = x, sz
		}
	}

//line ssxcc.gw:407
	if s.forced != 0 {
		s.forced--
		return int(s.force[s.forced]), false
	}
	return best, score == infSize
}

//line ssxcc.gw:450
func (s *XCC) commitOption(opt int) bool {

//line ssxcc.gw:457
	p := s.active
	s.oactive = s.active
	for q := opt + 1; q != opt; {
		c := int(s.nd[q].itm)
		if c < 0 {
			q += c
			continue
		}
		if pp := s.pos(c); pp < p {
			p--
			cc := int(s.item[p])
			s.item[p], s.item[pp] = int32(c), int32(cc)
			s.setPos(cc, pp)
			s.setPos(c, p)
			s.updates++
		}
		q++
	}
	s.active = p

//line ssxcc.gw:452

//line ssxcc.gw:485
	for q := opt + 1; q != opt; {
		c := int(s.nd[q].itm)
		if c < 0 {
			q += c
			continue
		}
		switch {
		case c < s.second:
			if !s.hide(c, 0, 1) {
				s.forced = 0
				return false
			}
		case s.pos(c) < s.oactive:
			if !s.hide(c, int(s.nd[q].clr), 1) {
				s.forced = 0
				return false
			}
		}
		q++
	}

//line ssxcc.gw:453
	return true
}

//line ssxcc.gw:514
func (s *XCC) hide(c, color, check int) bool {
	for rr, end := c, c+s.size(c); rr < end; rr++ {
		tt := int(s.set[rr])
		if color != 0 && int(s.nd[tt].clr) == color {
			continue
		}

//line ssxcc.gw:531
		for nn := tt + 1; nn != tt; {
			u, v := int(s.nd[nn].itm), int(s.nd[nn].loc)
			if u < 0 {
				nn += u
				continue
			}
			if s.pos(u) < s.oactive {
				ss := s.size(u) - 1

//line ssxcc.gw:550
				if ss <= 1 && check != 0 && u < s.second && s.pos(u) < s.active {
					if ss == 0 {
						return false
					}
					s.force = ensure(s.force, s.forced+1)
					s.force[s.forced] = int32(u)
					s.forced++
				}

//line ssxcc.gw:540
				nnp := int(s.set[u+ss])
				s.setSize(u, ss)
				s.set[u+ss], s.set[v] = int32(nn), int32(nnp)
				s.nd[nn].loc, s.nd[nnp].loc = int32(u+ss), int32(v)
				s.updates++
			}
			nn++
		}

//line ssxcc.gw:521
	}
	return true
}

//line ssxcc.gw:562
func (s *XCC) swapOut(x int) {
	p := s.active - 1
	s.active = p
	pp := s.pos(x)
	cc := int(s.item[p])
	s.item[p], s.item[pp] = int32(x), int32(cc)
	s.setPos(cc, pp)
	s.setPos(x, p)
	s.updates++
}

//line ssxcc.gw:583
func (s *XCC) saveSizes(level int) {
	s.savestack = ensure(s.savestack, s.saveptr+s.active)
	for p := 0; p < s.active; p++ {
		s.savestack[s.saveptr+p] = twoints{s.item[p], int32(s.size(int(s.item[p])))}
	}
	s.saveptr += s.active
	s.saved = ensure(s.saved, level+2)
	s.saved[level+1] = int32(s.saveptr)
}

func (s *XCC) restoreSizes(level int) {
	s.saveptr = int(s.saved[level+1])
	s.active = s.saveptr - int(s.saved[level])
	for p := -s.active; p < 0; p++ {
		e := s.savestack[s.saveptr+p]
		s.setSize(int(e.l), int(e.r))
	}
}

//line ssxcc.gw:612
func (s *XCC) visit(level int) bool {
	s.count++
	if s.minimizing {

//line ssxcc.gw:918
		h, i := s.podium, 0
		for j := 1; j < len(h); j = 2*i + 1 {
			if j+1 < len(h) && h[j+1] > h[j] {
				j++ // the dearer child
			}
			if h[j] <= s.cost {
				break
			}
			h[i] = h[j]
			i = j
		}
		h[i] = s.cost

//line ssxcc.gw:616
	}
	sol := make([]Option, level)
	for k := 0; k < level; k++ {
		sol[k] = s.option(int(s.choice[k]))
	}
	select {
	case <-s.ctx.Done():
		return false
	case s.solStream <- sol:
		return true
	}
}

//line ssxcc.gw:633
func (s *XCC) tick() {
	if s.pulse == nil {
		return
	}
	select {
	case <-s.pulse.C:
		select {
		case s.heartbeat <- fmt.Sprintf("%d nodes, %d solutions so far", s.nodes, s.count):
		default:
		}
	default:
	}
}

//line ssxcc.gw:653
func (s *XCC) option(p int) Option {
	for s.nd[p-1].itm > 0 {
		p-- // move to the option's first node
	}
	var opt Option
	for q := p; s.nd[q].itm > 0; q++ {
		name := s.names[s.itemNo(int(s.nd[q].itm))]
		if c := s.nd[q].clr; c != 0 {
			name += ":" + s.colorNames[c]
		}
		opt = append(opt, name)
	}
	return opt
}

//line ssxcc.gw:773
func (s *XCC) Minimize(rd io.Reader, cost func(o int, opt Option) int) *Result {
	s.inputMatrix(rd)

//line ssxcc.gw:788
	s.optNo = make([]int32, s.lastNode+1)
	s.optCost = make([]int64, int(s.options)+1)
	o := int32(0)
	for k := 1; k < s.lastNode; k++ {
		if s.nd[k].itm <= 0 {
			continue // a spacer between two options
		}
		if s.nd[k-1].itm <= 0 {
			o++
			s.optCost[o] = int64(cost(int(o), s.option(k)))
		}
		s.optNo[k] = o
	}

//line ssxcc.gw:808
	s.itemBase = make([]int32, s.itemlen+1)
	for k := 0; k < s.itemlen; k++ {
		base := int(s.item[k])
		s.itemBase[s.itemNo(base)] = int32(base)
	}

//line ssxcc.gw:776

//line ssxcc.gw:841
	s.optTax = make([]int64, len(s.optCost))
	s.taxDue = 0
	for k := 0; k < s.active; k++ {
		x := int(s.item[k])
		if x >= s.second || s.size(x) == 0 {
			continue // a secondary item pays no tax; nor does one without options
		}

//line ssxcc.gw:857
		t := infCost
		for c := x; c < x+s.size(x); c++ {
			o := s.optNo[int(s.set[c])]
			t = min(t, s.optCost[o]-s.optTax[o])
		}

//line ssxcc.gw:849
		for c := x; c < x+s.size(x); c++ {
			s.optTax[s.optNo[int(s.set[c])]] += t
		}
		s.taxDue += t
	}

//line ssxcc.gw:777

//line ssxcc.gw:1015
	s.byNet = s.byNet[:0]
	for k := 1; k < s.lastNode; k++ {
		if s.nd[k].itm > 0 && s.nd[k-1].itm <= 0 {
			o := s.optNo[k]
			s.byNet = append(s.byNet,
				pricedOpt{int32(k), s.optCost[o] - s.optTax[o]})
		}
	}
	slices.SortStableFunc(s.byNet, func(a, b pricedOpt) int {
		return cmp.Compare(b.net, a.net)
	})

//line ssxcc.gw:778

//line ssxcc.gw:866
	s.podium = make([]int64, max(s.Best, 1))
	for i := range s.podium {
		s.podium[i] = infCost
	}

//line ssxcc.gw:779
	s.minimizing = true

//line ssxcc.gw:284
	s.solStream = make(chan []Option)
	s.heartbeat = make(chan string)

	go func() {
		defer close(s.solStream)
		defer close(s.heartbeat)

//line ssxcc.gw:291

//line ssxcc.gw:309
		if s.Debug {
			fmt.Fprintf(os.Stderr,
				"(%d options, %d+%d items, %d entries successfully read)\n",
				s.options, s.osecond, s.itemlen-s.osecond, s.lastNode)
		}

//line ssxcc.gw:292
		if s.PulseInterval > 0 {
			s.pulse = time.NewTicker(s.PulseInterval)
			defer s.pulse.Stop()
		}

		if s.baditem == 0 {
			s.search(0)
		}

//line ssxcc.gw:301

//line ssxcc.gw:316
		if s.Debug {
			plural := "s"
			if s.count == 1 {
				plural = ""
			}
			fmt.Fprintf(os.Stderr, "Altogether %d solution%s, %d updates, %d nodes.\n",
				s.count, plural, s.updates, s.nodes)
		}

//line ssxcc.gw:302
	}()

	return &Result{Solutions: s.solStream, Heartbeat: s.heartbeat}

//line ssxcc.gw:781
}

//line ssxcc.gw:1062
func (s *XCC) eachLive(yield func(item, opt int) bool) {
	for k := 0; k < s.active; k++ {
		x := int(s.item[k])
		if x >= s.second {
			continue
		}
		i := s.itemNo(x)
		for c := x; c < x+s.size(x); c++ {
			if !yield(i, int(s.optNo[int(s.set[c])])) {
				return
			}
		}
	}
}

//line ssxcc.gw:1081
func (s *XCC) optionCost(opt int) int { return int(s.optCost[opt]) }

//line ssxcc.gw:1082
func (s *XCC) itemName(item int) string { return s.names[item] }

func (s *XCC) itemNeed(item int) int {
	if int(s.itemBase[item]) < s.second {
		return 1
	}
	return 0
}

//line ssxcc.gw:1101
func (s *XCC) inputMatrix(rd io.Reader) {
	br := bufio.NewReader(rd)
	s.readItemNames(br)
	s.readOptions(br)
}

//line ssxcc.gw:1117
func (s *XCC) readItemNames(br *bufio.Reader) {

//line ssxcc.gw:1140
	var buf []byte
	var p int
	found := false
	for {
		var ok bool
		if buf, ok = nextLine(br); !ok {
			break
		}
		if p = skipSpace(buf, 0); buf[p] != '|' && buf[p] != 0 {
			found = true
			break
		}
	}
	if !found {
		failf("no items")
	}

//line ssxcc.gw:1119
	for buf[p] != 0 {
		name, next := token(buf, p, false)
		if name == "|" {
			if s.second != secondUnset {
				failf("item name line contains | twice")
			}
			s.second = len(s.names) // the next item's number
		} else {
			if strings.ContainsAny(name, ":|") {
				failf("illegal character in item name: %q", name)
			}
			if _, ok := s.internName(name); !ok {
				failf("duplicate item name: %s", name)
			}
		}
		p = skipSpace(buf, next)
	}
	s.lastItm = len(s.names) // items + 1 (names[0] is unused)
}

//line ssxcc.gw:1160
func (s *XCC) readOptions(br *bufio.Reader) {
	for {
		buf, ok := nextLine(br)
		if !ok {
			break
		}
		if p := skipSpace(buf, 0); buf[p] == '|' || buf[p] == 0 {
			continue
		}
		s.readOption(buf)
	}
	s.finalize()
}

//line ssxcc.gw:1180
func (s *XCC) readOption(buf []byte) {
	spacer := s.lastNode
	hasPrimary := false
	for p := skipSpace(buf, 0); buf[p] != 0; {

//line ssxcc.gw:1200
		name, next := token(buf, p, true)
		if name == "" {
			failf("empty item name")
		}
		m, known := s.nameIndex[name]
		if !known {
			failf("unknown item name: %s", name)
		}
		s.createNode(m, spacer, &hasPrimary)
		if buf[next] == ':' {
			if m < s.second {
				failf("primary item must be uncolored: %s", name)
			}
			color, ce := token(buf, next+1, false)
			if color == "" {
				failf("missing color after %s:", name)
			}
			s.nd[s.lastNode].clr = int32(s.internColor(color))
			next = ce
		} else {
			s.nd[s.lastNode].clr = 0
		}
		p = skipSpace(buf, next)

//line ssxcc.gw:1185
	}

	if !hasPrimary {

//line ssxcc.gw:1227
		for s.lastNode > spacer {
			slot := int(s.nd[s.lastNode].itm) << 2
			s.setSize(slot, s.size(slot)-1)
			s.setPos(slot, spacer-1)
			s.lastNode--
		}

//line ssxcc.gw:1189
		return
	}
	s.nd[spacer].loc = int32(s.lastNode - spacer)
	s.lastNode++
	s.nd = ensure(s.nd, s.lastNode+1)
	s.options++
	s.nd[s.lastNode].itm = int32(spacer + 1 - s.lastNode)
}

//line ssxcc.gw:1239
func (s *XCC) createNode(m, spacer int, hasPrimary *bool) {
	slot := m << 2
	s.set = ensure(s.set, slot)
	if s.pos(slot) > spacer {
		failf("duplicate item name in this option: %s", s.names[m])
	}
	s.lastNode++
	s.nd = ensure(s.nd, s.lastNode+1)
	t := s.size(slot)
	s.nd[s.lastNode].itm = int32(m)
	s.nd[s.lastNode].loc = int32(t)
	if m < s.second {
		*hasPrimary = true
	}
	s.setSize(slot, t+1)
	s.setPos(slot, s.lastNode)
}

//line ssxcc.gw:1260
func (s *XCC) finalize() {

//line ssxcc.gw:1271
	s.active, s.itemlen = s.lastItm-1, s.lastItm-1
	s.item = ensure(s.item, s.itemlen)
	s.set = ensure(s.set, (s.itemlen<<2)+1) // all input slots readable

	j := primExtra
	k := 0
	for ; k < s.itemlen; k++ {
		s.item[k] = int32(j)
		j += primExtra + s.size((k+1)<<2)
	}
	s.setlen = j - primExtra
	s.set = ensure(s.set, j+1)
	if s.second == secondUnset {
		s.osecond, s.second = s.active, j
	} else {
		s.osecond = s.second - 1
	}

//line ssxcc.gw:1262

//line ssxcc.gw:1293
	for ; k != 0; k-- {
		base := int(s.item[k-1])
		if k == s.second {
			s.second = base
		}
		s.setSize(base, s.size(k<<2))
		if s.size(base) == 0 && k <= s.osecond {
			s.baditem = k
		}
		s.setPos(base, k-1)
		s.setItemNo(base, k)
	}

//line ssxcc.gw:1263

//line ssxcc.gw:1310
	for k = 1; k < s.lastNode; k++ {
		if s.nd[k].itm < 0 {
			continue
		}
		base := int(s.item[int(s.nd[k].itm)-1])
		loc := base + int(s.nd[k].loc)
		s.nd[k].itm = int32(base)
		s.nd[k].loc = int32(loc)
		s.set[loc] = int32(k)
	}

//line ssxcc.gw:1264
}
