package http

import (
	"moxieout/math"
	"moxieout/moxierun"
)

type routingIndex struct {
	segments *moxierun.Map[routingIndexKey, []*pattern]
	multis   []*pattern
}

type routingIndexKey struct {
	pos int32
	s   []byte
}

func (idx *routingIndex) addPattern(pat *pattern) {
	if idx == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingIndex).addPattern called on nil"))
	}
	if pat.lastSegment().multi {
		idx.multis = moxierun.Push(idx.multis, pat)
	} else {
		if idx.segments == nil {
			idx.segments = moxierun.MapLit[routingIndexKey, []*pattern]()
		}
		key := routingIndexKey{}
		_ = key
		for __moxie_i, seg := range pat.segments {
			_ = __moxie_i
			_ = seg
			var pos int32 = int32(__moxie_i)
			_ = pos
			key = routingIndexKey{pos: pos, s: moxierun.Lit("")}
			if !seg.wild {
				key.s = seg.s
			}
			idx.segments.Set(key, moxierun.Push(idx.segments.Get(key), pat))
		}
	}
}

func (idx *routingIndex) possiblyConflictingPatterns(pat *pattern, f conflictSink) (err error) {
	if idx == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*routingIndex).possiblyConflictingPatterns called on nil"))
	}

	if er2 := applyConflicts(idx.multis, f); er2 != nil {
		return er2
	}
	if moxierun.BytesEqual(pat.lastSegment().s, moxierun.Lit("/")) {

		return applyConflicts(idx.segments.Get(routingIndexKey{s: moxierun.Lit("/"), pos: int32(len(pat.segments)) - 1}), f)
	}

	var lmin, wmin []*pattern
	_ = lmin
	_ = wmin
	var minLen int32 = math.MaxInt
	_ = minLen
	hasLit := false
	_ = hasLit
	for __moxie_i, seg := range pat.segments {
		_ = __moxie_i
		_ = seg
		var i int32 = int32(__moxie_i)
		_ = i
		if seg.multi {
			break
		}
		if !seg.wild {
			hasLit = true
			lpats := idx.segments.Get(routingIndexKey{s: seg.s, pos: i})
			_ = lpats
			wpats := idx.segments.Get(routingIndexKey{s: moxierun.Lit(""), pos: i})
			_ = wpats
			if sum := int32(int32(len(lpats)) + int32(len(wpats))); sum < minLen {
				lmin = lpats
				wmin = wpats
				minLen = sum
			}
		}
	}
	if hasLit {
		if er3 := applyConflicts(lmin, f); er3 != nil {
			return er3
		}
		return applyConflicts(wmin, f)
	}
	for _, __moxie_entry := range idx.segments.Entries() {
		_ = __moxie_entry
		pats := __moxie_entry.V
		_ = pats
		if er4 := applyConflicts(pats, f); er4 != nil {
			return er4
		}
	}

	return nil
}

func applyConflicts(pats []*pattern, f conflictSink) (rerr error) {
	for _, p := range pats {
		_ = p
		if rerr = f.checkConflict(p); rerr != nil {
			return rerr
		}
	}
	return nil
}

//mxtogo:generated stringer
func (v routingIndex) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v routingIndexKey) String() string {
	return string(moxierun.Render(v))
}
