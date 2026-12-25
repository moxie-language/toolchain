package http

import (
	"moxieout/bytes"
	"moxieout/moxierun"
)

func newNode() (n *routingNode) { return &routingNode{} }

type childMap struct {
	s []childEntry
	m map[string]*routingNode
}

type childEntry struct {
	key   []byte
	value *routingNode
}

var maxChildSlice int32 = 8

func (h *childMap) add(k []byte, v *routingNode) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*childMap).add called on nil"))
	}
	if h.m == nil && int32(len(h.s)) < maxChildSlice {
		h.s = moxierun.Push(h.s, childEntry{[]byte(k), v})
		return
	}
	if h.m == nil {
		h.m = map[string]*routingNode{}
		for _, e := range h.s {
			_ = e
			h.m[string(e.key)] = e.value
		}
		h.s = nil
	}
	h.m[string(k)] = v
}

func (h *childMap) find(k []byte) (v *routingNode, found bool) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*childMap).find called on nil"))
	}
	if h == nil {
		return nil, false
	}
	if h.m != nil {
		v, found = h.m[string(k)]
		return v, found
	}
	for _, e := range h.s {
		_ = e
		if moxierun.BytesEqual([]byte(e.key), []byte(k)) {
			return e.value, true
		}
	}
	return nil, false
}

type routingNode struct {
	pattern    *pattern
	handler    Handler
	children   childMap
	multiChild *routingNode
	emptyChild *routingNode
}

func (root *routingNode) addPattern(p *pattern, h Handler) {
	if root == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).addPattern called on nil"))
	}

	n := root.addChild(p.host)
	_ = n

	n = n.addChild(p.method)

	n.addSegments(p.segments, p, h)
}

func (n *routingNode) addSegments(segs []segment, p *pattern, h Handler) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).addSegments called on nil"))
	}
	if int32(len(segs)) == 0 {
		n.set(p, h)
		return
	}
	seg := segs[0]
	_ = seg
	if seg.multi {
		if int32(len(segs)) != 1 {
			moxierun.Fatal(moxierun.Lit("multi wildcard not last"))
		}
		c := newNode()
		_ = c
		n.multiChild = c
		c.set(p, h)
	} else if seg.wild {
		func() {
			__moxie_recv := n.addChild(moxierun.Lit(""))
			_ = __moxie_recv
			__moxie_recv.addSegments(moxierun.Reslice(segs, int32(1), int32(len(segs))), p, h)
		}()
	} else {
		func() {
			__moxie_recv := n.addChild(seg.s)
			_ = __moxie_recv
			__moxie_recv.addSegments(moxierun.Reslice(segs, int32(1), int32(len(segs))), p, h)
		}()
	}
}

func (n *routingNode) set(p *pattern, h Handler) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).set called on nil"))
	}
	if n.pattern != nil || n.handler != nil {
		moxierun.Fatal(moxierun.Lit("non-nil leaf fields"))
	}
	n.pattern = p
	n.handler = h
}

func (n *routingNode) addChild(key []byte) (rroutingNode *routingNode) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).addChild called on nil"))
	}
	if int32(len(key)) == 0 {
		if n.emptyChild == nil {
			n.emptyChild = newNode()
		}
		return n.emptyChild
	}
	if a := n.findChild(key); a != nil {
		return a
	}
	c := newNode()
	_ = c
	n.children.add(key, c)
	return c
}

func (n *routingNode) findChild(key []byte) (rroutingNode *routingNode) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).findChild called on nil"))
	}
	if int32(len(key)) == 0 {
		return n.emptyChild
	}
	r, _ := n.children.find(key)
	_ = r
	return r
}

func (root *routingNode) match(host []byte, method []byte, pat2 []byte) (rroutingNode *routingNode, rbyte [][]byte) {
	if root == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).match called on nil"))
	}
	if int32(len(host)) != 0 {

		hc := root.findChild(host)
		_ = hc
		if hc != nil {
			l, m := hc.matchMethodAndPath(method, pat2)
			_ = l
			_ = m
			if l != nil {
				return l, moxierun.Clone(m)
			}
		}
	}

	if root.emptyChild == nil {
		return nil, nil
	}
	return root.emptyChild.matchMethodAndPath(method, pat2)
}

func (n *routingNode) matchMethodAndPath(method []byte, pat3 []byte) (rroutingNode *routingNode, rbyte [][]byte) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).matchMethodAndPath called on nil"))
	}
	mc := n.findChild(method)
	_ = mc
	if mc != nil {
		l, m := mc.matchPath(pat3, nil)
		_ = l
		_ = m
		if l != nil {

			return l, moxierun.Clone(m)
		}
	}
	if moxierun.BytesEqual(method, moxierun.Lit("HEAD")) {

		gc := n.findChild(moxierun.Lit("GET"))
		_ = gc
		if gc != nil {
			l2, m2 := gc.matchPath(pat3, nil)
			_ = l2
			_ = m2
			if l2 != nil {
				return l2, moxierun.Clone(m2)
			}
		}
	}

	if n.emptyChild == nil {
		return nil, nil
	}
	return n.emptyChild.matchPath(pat3, nil)
}

func (n *routingNode) matchPath(pat4 []byte, matches [][]byte) (rroutingNode *routingNode, rbyte [][]byte) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).matchPath called on nil"))
	}

	if int32(len(pat4)) == 0 {
		if n.pattern == nil {
			return nil, nil
		}
		return n, moxierun.Clone(matches)
	}

	seg, rest := firstSegment(pat4)
	_ = seg
	_ = rest

	lc := n.findChild(seg)
	_ = lc
	if lc != nil {
		b, m := lc.matchPath(rest, matches)
		_ = b
		_ = m
		if b != nil {
			return b, moxierun.Clone(m)
		}
	}

	if !moxierun.BytesEqual(seg, moxierun.Lit("/")) {
		ec := n.emptyChild
		_ = ec
		if ec != nil {
			d, m := ec.matchPath(rest, moxierun.Push(matches, seg))
			_ = d
			_ = m
			if d != nil {
				return d, moxierun.Clone(m)
			}
		}
	}

	if c := n.multiChild; c != nil {

		if int32(len(c.pattern.lastSegment().s)) != 0 {
			matches = moxierun.Push(matches, pathUnescape(moxierun.Reslice(pat4, int32(1), int32(len(pat4)))))
		}
		return c, moxierun.Clone(matches)
	}
	return nil, nil
}

func firstSegment(pat5 []byte) (seg []byte, rest []byte) {
	if moxierun.BytesEqual(pat5, moxierun.Lit("/")) {
		return moxierun.Lit("/"), moxierun.Lit("")
	}
	pat5 = moxierun.Reslice(pat5, int32(1), int32(len(pat5)))
	i := bytes.IndexByte(pat5, '/')
	_ = i
	if i < 0 {
		i = int32(len(pat5))
	}
	return []byte(pathUnescape(moxierun.Reslice(pat5, int32(0), int32(i)))), []byte(moxierun.Reslice(pat5, int32(i), int32(len(pat5))))
}

func (root *routingNode) matchingMethods(host []byte, pat6 []byte, methodSet map[string]bool) {
	if root == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).matchingMethods called on nil"))
	}
	if int32(len(host)) != 0 {
		hc := root.findChild(host)
		_ = hc
		if hc != nil {
			hc.matchingMethodsPath(pat6, methodSet)
		}
	}
	if root.emptyChild != nil {
		root.emptyChild.matchingMethodsPath(pat6, methodSet)
	}
	if methodSet[string("GET")] {
		methodSet[string("HEAD")] = true
	}
}

func (n *routingNode) matchingMethodsPath(pat7 []byte, set map[string]bool) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingNode).matchingMethodsPath called on nil"))
	}
	if n.children.m != nil {
		for _, method := range moxierun.SortedKeys(n.children.m) {
			_ = method
			c := n.children.m[method]
			_ = c
			mp, _ := c.matchPath(pat7, nil)
			_ = mp
			if mp != nil {
				set[string(method)] = true
			}
		}

	} else {
		for _, e := range n.children.s {
			_ = e
			mp, _ := e.value.matchPath(pat7, nil)
			_ = mp
			if mp != nil {
				set[string(e.key)] = true
			}
		}
	}

}

//mxtogo:generated stringer
func (v childMap) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v childEntry) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v routingNode) String() string {
	return string(moxierun.Render(v))
}
