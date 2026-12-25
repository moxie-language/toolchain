package http

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net/url"
	"moxieout/unicode"
)

type pattern struct {
	str      []byte
	method   []byte
	host     []byte
	segments []segment
	loc      []byte
}

func (p pattern) String() (rs string) { return string(p.str) }

func (p *pattern) lastSegment() (rsegment segment) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*pattern).lastSegment called on nil"))
	}
	return p.segments[int32(len(p.segments))-1]
}

type segment struct {
	s     []byte
	wild  bool
	multi bool
}

func annotateParseError(err *error, off int32) {
	if *err != nil {
		*err = fmt.Errorf(moxierun.Lit("at offset %d: %w"), off, *err)
	}
}

func parsePattern(s []byte) (_ *pattern, err error) {
	if int32(len(s)) == 0 {
		return nil, errors.New(moxierun.Lit("empty pattern"))
	}
	var off int32 = 0
	_ = off
	defer annotateParseError(&err, off)
	method, rest, found := s, moxierun.Lit(""), false
	_ = method
	_ = rest
	_ = found
	if a := bytes.IndexAny(s, moxierun.Lit(" \t")); a >= 0 {
		method, rest, found = moxierun.Reslice(s, int32(0), int32(a)), bytes.TrimLeft(moxierun.Reslice(s, int32(a+1), int32(len(s))), moxierun.Lit(" \t")), true
	}
	if !found {
		rest = method
		method = moxierun.Lit("")
	}
	if int32(len(method)) != 0 && !validMethod(method) {
		return nil, fmt.Errorf(moxierun.Lit("invalid method %q"), method)
	}
	p := &pattern{str: s, method: method}
	_ = p
	if found {
		off = int32(len(method)) + 1
	}
	i := bytes.IndexByte(rest, '/')
	_ = i
	if i < 0 {
		return nil, errors.New(moxierun.Lit("host/path missing /"))
	}
	p.host = moxierun.Reslice(rest, int32(0), int32(i))
	rest = moxierun.Reslice(rest, int32(i), int32(len(rest)))
	if j := bytes.IndexByte(p.host, '{'); j >= 0 {
		off += j
		return nil, errors.New(moxierun.Lit("host contains '{' (missing initial '/'?)"))
	}

	off += i

	if int32(len(method)) != 0 && !moxierun.BytesEqual(method, moxierun.Lit("CONNECT")) && !moxierun.BytesEqual(rest, []byte(cleanPath(rest))) {
		return nil, errors.New(moxierun.Lit("non-CONNECT pattern with unclean path can never match"))
	}
	seenNames := map[string]bool{}
	_ = seenNames
	for int32(len(rest)) > 0 {

		rest = moxierun.Reslice(rest, int32(1), int32(len(rest)))
		off = int32(len(s)) - int32(len(rest))
		if int32(len(rest)) == 0 {

			p.segments = moxierun.Push(p.segments, segment{wild: true, multi: true})
			break
		}
		d := bytes.IndexByte(rest, '/')
		_ = d
		if d < 0 {
			d = int32(len(rest))
		}
		var seg []byte
		_ = seg
		seg, rest = moxierun.Reslice(rest, int32(0), int32(d)), moxierun.Reslice(rest, int32(d), int32(len(rest)))
		if e := bytes.IndexByte(seg, '{'); e < 0 {

			seg = pathUnescape(seg)
			p.segments = moxierun.Push(p.segments, segment{s: seg})
		} else {

			if e != 0 {
				return nil, errors.New(moxierun.Lit("bad wildcard segment (must start with '{')"))
			}
			if seg[int32(len(seg))-1] != '}' {
				return nil, errors.New(moxierun.Lit("bad wildcard segment (must end with '}')"))
			}
			name := moxierun.Reslice(seg, int32(1), int32(int32(len(seg))-1))
			_ = name
			if moxierun.BytesEqual(name, moxierun.Lit("$")) {
				if int32(len(rest)) != 0 {
					return nil, errors.New(moxierun.Lit("{$} not at end"))
				}
				p.segments = moxierun.Push(p.segments, segment{s: moxierun.Lit("/")})
				break
			}
			name, multi := bytes.CutSuffix(name, moxierun.Lit("..."))
			_ = name
			_ = multi
			if multi && int32(len(rest)) != 0 {
				return nil, errors.New(moxierun.Lit("{...} wildcard not at end"))
			}
			if int32(len(name)) == 0 {
				return nil, errors.New(moxierun.Lit("empty wildcard"))
			}
			if !isValidWildcardName(name) {
				return nil, fmt.Errorf(moxierun.Lit("bad wildcard name %q"), name)
			}
			if seenNames[string(name)] {
				return nil, fmt.Errorf(moxierun.Lit("duplicate wildcard name %q"), name)
			}
			seenNames[string(name)] = true
			p.segments = moxierun.Push(p.segments, segment{s: name, wild: true, multi: multi})
		}
	}
	return p, nil
}

func isValidWildcardName(s []byte) (rok bool) {
	if int32(len(s)) == 0 {
		return false
	}
	t := unicode.NewTables()
	_ = t

	for __moxie_i, c := range s {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if !t.IsLetter(rune(c)) && c != '_' && (i == 0 || !t.IsDigit(rune(c))) {
			return false
		}
	}
	return true
}

func pathUnescape(pat2 []byte) (rb []byte) {
	u, err := url.PathUnescape(pat2)
	_ = u
	_ = err
	if err != nil {

		return []byte(pat2)
	}
	return []byte(u)
}

type relationship []byte

var equivalent relationship = moxierun.Lit("equivalent")

var moreGeneral relationship = moxierun.Lit("moreGeneral")

var moreSpecific relationship = moxierun.Lit("moreSpecific")

var disjoint relationship = moxierun.Lit("disjoint")

var overlaps relationship = moxierun.Lit("overlaps")

func (p1 *pattern) conflictsWith(p2 *pattern) (rok bool) {
	if p1 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*pattern).conflictsWith called on nil"))
	}
	if !moxierun.BytesEqual(p1.host, p2.host) {

		return false
	}
	rel := p1.comparePathsAndMethods(p2)
	_ = rel
	return moxierun.BytesEqual([]byte(rel), []byte(equivalent)) || moxierun.BytesEqual([]byte(rel), []byte(overlaps))
}

func (p1 *pattern) comparePathsAndMethods(p2 *pattern) (rrelationship relationship) {
	if p1 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*pattern).comparePathsAndMethods called on nil"))
	}
	mrel := p1.compareMethods(p2)
	_ = mrel

	if moxierun.BytesEqual([]byte(mrel), []byte(disjoint)) {
		return disjoint
	}
	prel := p1.comparePaths(p2)
	_ = prel
	return combineRelationships(mrel, prel)
}

func (p1 *pattern) compareMethods(p2 *pattern) (rrelationship relationship) {
	if p1 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*pattern).compareMethods called on nil"))
	}
	if moxierun.BytesEqual(p1.method, p2.method) {
		return equivalent
	}
	if int32(len(p1.method)) == 0 {

		return moreGeneral
	}
	if int32(len(p2.method)) == 0 {
		return moreSpecific
	}
	if moxierun.BytesEqual(p1.method, moxierun.Lit("GET")) && moxierun.BytesEqual(p2.method, moxierun.Lit("HEAD")) {

		return moreGeneral
	}
	if moxierun.BytesEqual(p2.method, moxierun.Lit("GET")) && moxierun.BytesEqual(p1.method, moxierun.Lit("HEAD")) {
		return moreSpecific
	}
	return disjoint
}

func (p1 *pattern) comparePaths(p2 *pattern) (rrelationship relationship) {
	if p1 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*pattern).comparePaths called on nil"))
	}

	if int32(len(p1.segments)) != int32(len(p2.segments)) && !p1.lastSegment().multi && !p2.lastSegment().multi {
		return disjoint
	}

	var segs1, segs2 []segment
	_ = segs1
	_ = segs2
	rel := equivalent
	_ = rel
	for segs1, segs2 = p1.segments, p2.segments; int32(len(segs1)) > 0 && int32(len(segs2)) > 0; segs1, segs2 = moxierun.Reslice(segs1, int32(1), int32(len(segs1))), moxierun.Reslice(segs2, int32(1), int32(len(segs2))) {
		rel = combineRelationships(rel, compareSegments(segs1[0], segs2[0]))
		if moxierun.BytesEqual([]byte(rel), []byte(disjoint)) {
			return rel
		}
	}

	if int32(len(segs1)) == 0 && int32(len(segs2)) == 0 {
		return rel
	}

	if int32(len(segs1)) < int32(len(segs2)) && p1.lastSegment().multi {
		return combineRelationships(rel, moreGeneral)
	}
	if int32(len(segs2)) < int32(len(segs1)) && p2.lastSegment().multi {
		return combineRelationships(rel, moreSpecific)
	}
	return disjoint
}

func compareSegments(s1 segment, s2 segment) (rrelationship relationship) {
	if s1.multi && s2.multi {
		return equivalent
	}
	if s1.multi {
		return moreGeneral
	}
	if s2.multi {
		return moreSpecific
	}
	if s1.wild && s2.wild {
		return equivalent
	}
	if s1.wild {
		if moxierun.BytesEqual(s2.s, moxierun.Lit("/")) {

			return disjoint
		}
		return moreGeneral
	}
	if s2.wild {
		if moxierun.BytesEqual(s1.s, moxierun.Lit("/")) {
			return disjoint
		}
		return moreSpecific
	}

	if moxierun.BytesEqual(s1.s, s2.s) {
		return equivalent
	}
	return disjoint
}

func combineRelationships(r1 relationship, r2 relationship) (rrelationship relationship) {
	switch {
	case moxierun.BytesEqual([]byte(r1), []byte(equivalent)):
		return r2
	case moxierun.BytesEqual([]byte(r1), []byte(disjoint)):
		return disjoint
	case moxierun.BytesEqual([]byte(r1), []byte(overlaps)):
		if moxierun.BytesEqual([]byte(r2), []byte(disjoint)) {
			return disjoint
		}
		return overlaps
	case moxierun.BytesEqual([]byte(r1), []byte(moreGeneral)), moxierun.BytesEqual([]byte(r1), []byte(moreSpecific)):
		switch {
		case moxierun.BytesEqual([]byte(r2), []byte(equivalent)):
			return r1
		case moxierun.BytesEqual([]byte(r2), []byte(inverseRelationship(r1))):
			return overlaps
		default:
			return r2
		}
	default:
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("unknown relationship %q"), r1))
	}
	panic("moxie: unreachable")
}

func inverseRelationship(r relationship) (rrelationship relationship) {
	switch {
	case moxierun.BytesEqual([]byte(r), []byte(moreSpecific)):
		return moreGeneral
	case moxierun.BytesEqual([]byte(r), []byte(moreGeneral)):
		return moreSpecific
	default:
		return r
	}
	panic("moxie: unreachable")
}

func isLitOrSingle(seg segment) (rok bool) {
	if seg.wild {
		return !seg.multi
	}
	return !moxierun.BytesEqual(seg.s, moxierun.Lit("/"))
}

func describeConflict(p1 *pattern, p2 *pattern) (rb []byte) {
	mrel := p1.compareMethods(p2)
	_ = mrel
	prel := p1.comparePaths(p2)
	_ = prel
	rel := combineRelationships(mrel, prel)
	_ = rel
	if moxierun.BytesEqual([]byte(rel), []byte(equivalent)) {
		return []byte(fmt.Sprintf(moxierun.Lit("%s matches the same requests as %s"), p1, p2))
	}
	if !moxierun.BytesEqual([]byte(rel), []byte(overlaps)) {
		moxierun.Fatal(moxierun.Lit("describeConflict called with non-conflicting patterns"))
	}
	if moxierun.BytesEqual([]byte(prel), []byte(overlaps)) {
		return []byte(fmt.Sprintf(moxierun.Lit(`%[1]s and %[2]s both match some paths, like %[3]q.
But neither is more specific than the other.
%[1]s matches %[4]q, but %[2]s doesn't.
%[2]s matches %[5]q, but %[1]s doesn't.`), p1, p2, commonPath(p1, p2), differencePath(p1, p2), differencePath(p2, p1)))
	}
	if moxierun.BytesEqual([]byte(mrel), []byte(moreGeneral)) && moxierun.BytesEqual([]byte(prel), []byte(moreSpecific)) {
		return []byte(fmt.Sprintf(moxierun.Lit("%s matches more methods than %s, but has a more specific path pattern"), p1, p2))
	}
	if moxierun.BytesEqual([]byte(mrel), []byte(moreSpecific)) && moxierun.BytesEqual([]byte(prel), []byte(moreGeneral)) {
		return []byte(fmt.Sprintf(moxierun.Lit("%s matches fewer methods than %s, but has a more general path pattern"), p1, p2))
	}
	return []byte(fmt.Sprintf(moxierun.Lit("bug: unexpected way for two patterns %s and %s to conflict: methods %s, paths %s"), p1, p2, mrel, prel))
}

func writeMatchingPath(b *bytes.Buffer, segs []segment) {
	for _, s := range segs {
		_ = s
		writeSegment(b, s)
	}
}

func writeSegment(b *bytes.Buffer, s segment) {
	b.WriteByte('/')
	if !s.multi && !moxierun.BytesEqual(s.s, moxierun.Lit("/")) {
		b.WriteString(s.s)
	}
}

func commonPath(p1 *pattern, p2 *pattern) (rb []byte) {
	var b bytes.Buffer
	_ = b
	var segs1, segs2 []segment
	_ = segs1
	_ = segs2
	for segs1, segs2 = p1.segments, p2.segments; int32(len(segs1)) > 0 && int32(len(segs2)) > 0; segs1, segs2 = moxierun.Reslice(segs1, int32(1), int32(len(segs1))), moxierun.Reslice(segs2, int32(1), int32(len(segs2))) {
		if s1 := segs1[0]; s1.wild {
			writeSegment(&b, segs2[0])
		} else {
			writeSegment(&b, s1)
		}
	}
	if int32(len(segs1)) > 0 {
		writeMatchingPath(&b, segs1)
	} else if int32(len(segs2)) > 0 {
		writeMatchingPath(&b, segs2)
	}
	return []byte(b.String())
}

func differencePath(p1 *pattern, p2 *pattern) (rb []byte) {
	var b bytes.Buffer
	_ = b
	var segs1, segs2 []segment
	_ = segs1
	_ = segs2
	for segs1, segs2 = p1.segments, p2.segments; int32(len(segs1)) > 0 && int32(len(segs2)) > 0; segs1, segs2 = moxierun.Reslice(segs1, int32(1), int32(len(segs1))), moxierun.Reslice(segs2, int32(1), int32(len(segs2))) {
		s1 := segs1[0]
		_ = s1
		s2 := segs2[0]
		_ = s2
		if s1.multi && s2.multi {

			b.WriteByte('/')
			return []byte(b.String())
		}
		if s1.multi && !s2.multi {

			b.WriteByte('/')
			if moxierun.BytesEqual(s2.s, moxierun.Lit("/")) {
				if int32(len(s1.s)) != 0 {
					b.WriteString(s1.s)
				} else {
					b.WriteString(moxierun.Lit("x"))
				}
			}
			return []byte(b.String())
		}
		if !s1.multi && s2.multi {
			writeSegment(&b, s1)
		} else if s1.wild && s2.wild {

			writeSegment(&b, s1)
		} else if s1.wild && !s2.wild {

			if !moxierun.BytesEqual(s1.s, s2.s) {
				writeSegment(&b, s1)
			} else {
				b.WriteByte('/')
				b.WriteString(moxierun.Concat([]byte(s2.s), moxierun.Lit("x")))
			}
		} else if !s1.wild && s2.wild {
			writeSegment(&b, s1)
		} else {

			if !moxierun.BytesEqual(s1.s, s2.s) {
				moxierun.Fatal(fmt.Sprintf(moxierun.Lit("literals differ: %q and %q"), s1.s, s2.s))
			}
			writeSegment(&b, s1)
		}
	}
	if int32(len(segs1)) > 0 {

		writeMatchingPath(&b, segs1)
	} else if int32(len(segs2)) > 0 {
		writeMatchingPath(&b, segs2)
	}
	return []byte(b.String())
}

//mxtogo:generated stringer
func (v segment) String() string {
	return string(moxierun.Render(v))
}
