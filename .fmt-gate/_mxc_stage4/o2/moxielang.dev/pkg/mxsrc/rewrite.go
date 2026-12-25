package mxsrc

import "moxieout/moxierun"

type chunkList [][]byte

func (l *chunkList) add(v []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxsrc.(*chunkList).add called on nil"))
	}
	growChunkList(&(*l), v)
}

func JoinChunks(chunks [][]byte) (r []byte) {
	n := int32(0)
	_ = n
	for _, c := range chunks {
		_ = c
		n += int32(len(c))
	}
	out := make([]byte, n)
	_ = out
	off := int32(0)
	_ = off
	for _, c := range chunks {
		_ = c
		for j := int32(0); j < int32(len(c)); j++ {
			out[off+j] = c[j]
		}
		off += int32(len(c))
	}
	return []byte(out)
}

func LIndexByte(b []byte, c byte) (n int32) {
	for i := int32(0); i < int32(int32(len(b))); i++ {
		if b[i] == c {
			return i
		}
	}
	return -1
}

func LIndexFrom(s []byte, from int32, sep []byte) (n int32) {
	n = int32(len(sep))
	if n == 0 {
		return from
	}
	if from < 0 {
		from = 0
	}
	if from > int32(int32(len(s))) || n > int32(int32(len(s)))-from {
		return -1
	}
	c0 := sep[0]
	_ = c0
	for i := from; i <= int32(int32(len(s)))-n; i++ {
		if s[i] != c0 {
			continue
		}
		hit := true
		_ = hit
		for j := int32(1); j < n; j++ {
			if s[i+j] != sep[j] {
				hit = false
				break
			}
		}
		if hit {
			return i
		}
	}
	return -1
}

func hasPrefixAt(src []byte, at int32, sep []byte) (r bool) {
	n := int32(int32(len(sep)))
	_ = n
	if at < 0 || at+n > int32(int32(len(src))) {
		return false
	}
	for k := int32(0); k < n; k++ {
		if src[at+k] != sep[k] {
			return false
		}
	}
	return true
}

func skipQuoted(src []byte, i int32) (j int32) {
	q := src[i]
	_ = q
	j = i + 1
	n := int32(int32(len(src)))
	_ = n
	raw := q == '`'
	_ = raw
	for j < n {
		if !raw && src[j] == '\\' {
			j = j + 2
			continue
		}
		if src[j] == q {
			return j + 1
		}
		j++
	}
	return n
}

func skipComment(src []byte, i int32) (j int32) {
	n := int32(int32(len(src)))
	_ = n
	if i+1 >= n || src[i] != '/' {
		return i
	}
	if src[i+1] == '/' {
		j = i + 2
		for j < n && src[j] != '\n' {
			j++
		}
		return j
	}
	if src[i+1] == '*' {
		j = i + 2
		for j+1 < n {
			if src[j] == '*' && src[j+1] == '/' {
				return j + 2
			}
			j++
		}
		return n
	}
	return i
}

func findCodeMarker(src []byte, from int32, sep []byte) (n int32) {
	n = int32(int32(len(src)))
	i := from
	_ = i
	for i < n {
		j := skipComment(src, i)
		_ = j
		if j != i {
			i = j
			continue
		}
		c := src[i]
		_ = c
		if c == '"' || c == '\'' || c == '`' {
			i = skipQuoted(src, i)
			continue
		}
		if hasPrefixAt(src, i, sep) {
			return i
		}
		i++
	}
	return -1
}

func LIndex(s []byte, sep []byte) (n int32) {
	n = int32(len(sep))
	if n == 0 {
		return 0
	}
	if n > int32(len(s)) {
		return -1
	}
	c0 := sep[0]
	_ = c0
	for i := int32(0); i <= int32(int32(len(s)))-int32(n); i++ {
		if s[i] == c0 {
			match := true
			_ = match
			for j := int32(1); j < int32(n); j++ {
				if s[i+j] != sep[j] {
					match = false
					break
				}
			}
			if match {
				return i
			}
		}
	}
	return -1
}

func LTrimSpace(s []byte) (buf []byte) {
	start := int32(0)
	_ = start
	for start < int32(int32(len(s))) && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	stop := int32(int32(len(s)))
	_ = stop
	for stop > start && (s[stop-1] == ' ' || s[stop-1] == '\t' || s[stop-1] == '\n' || s[stop-1] == '\r') {
		stop--
	}
	return []byte(moxierun.Reslice(s, int32(start), int32(stop)))
}

func LIndexByteFrom(s []byte, from int32, c byte) (n int32) {
	if from < 0 {
		from = 0
	}
	for i := from; i < int32(int32(len(s))); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func trimRange(src []byte, from int32, to int32) (a int32, b int32) {
	a = from
	for a < to && (src[a] == ' ' || src[a] == '\t' || src[a] == '\n' || src[a] == '\r') {
		a++
	}
	b = to
	for b > a && (src[b-1] == ' ' || src[b-1] == '\t' || src[b-1] == '\n' || src[b-1] == '\r') {
		b--
	}
	return a, b
}

func sliceLiteralScan(src []byte, start int32) (lbrack int32, closeIdx int32, colonIdx int32, ok bool) {
	lbrack = findSliceTypeStart(src, start)
	if lbrack < 0 {
		return -1, -1, -1, false
	}
	closeIdx = findMatchingBrace(src, start)
	if closeIdx < 0 {
		return -1, -1, -1, false
	}
	colonIdx = LIndexByteFrom(src, start+2, ':')
	if colonIdx >= closeIdx {
		colonIdx = -1
	}
	return lbrack, closeIdx, colonIdx, true
}

func putStr(out []byte, o int32, s []byte) (n int32) {
	for i := int32(0); i < int32(int32(len(s))); i++ {
		out[o] = s[i]
		o++
	}
	return o
}

func putRange(out []byte, o int32, src []byte, from int32, to int32) (n int32) {
	for i := from; i < to; i++ {
		out[o] = src[i]
		o++
	}
	return o
}

func emitSliceLiteral(out []byte, o int32, src []byte, lbrack int32, start int32, closeIdx int32, colonIdx int32) (n int32) {
	a, b := trimRange(src, start+2, closeIdx)
	_ = a
	_ = b
	a2 := int32(0)
	_ = a2
	b2 := int32(0)
	_ = b2
	if colonIdx >= 0 {
		a, b = trimRange(src, start+2, colonIdx)
		a2, b2 = trimRange(src, colonIdx+1, closeIdx)
	}
	o = putStr(out, o, moxierun.Lit("__slicealloc("))
	o = putRange(out, o, src, lbrack, start)
	o = putStr(out, o, moxierun.Lit(", "))
	o = putRange(out, o, src, a, b)
	if colonIdx >= 0 {
		o = putStr(out, o, moxierun.Lit(", "))
		o = putRange(out, o, src, a2, b2)
	}
	return putStr(out, o, moxierun.Lit(")"))
}

func trimmedLen(src []byte, from int32, to int32) (n int32) {
	a, b := trimRange(src, from, to)
	_ = a
	_ = b
	return b - a
}

func sliceLiteralOutLen(src []byte, lbrack int32, start int32, closeIdx int32, colonIdx int32) (n int32) {
	n = (start - lbrack) + 16
	if colonIdx < 0 {
		return n + trimmedLen(src, start+2, closeIdx)
	}
	n += trimmedLen(src, start+2, colonIdx) + 2
	return n + trimmedLen(src, colonIdx+1, closeIdx)
}

func RewriteSliceMakeLiterals(src []byte) (buf []byte) {
	bc := moxierun.Lit("{:")
	_ = bc
	n := int32(int32(len(src)))
	_ = n
	outLen := n
	_ = outLen
	matches := int32(0)
	_ = matches
	i := int32(0)
	_ = i
	for i < n {
		start := findCodeMarker(src, i, bc)
		_ = start
		if start < 0 {
			break
		}
		lbrack, closeIdx, colonIdx, ok := sliceLiteralScan(src, start)
		_ = lbrack
		_ = closeIdx
		_ = colonIdx
		_ = ok
		if !ok {
			i = start + 2
			continue
		}
		outLen += sliceLiteralOutLen(src, lbrack, start, closeIdx, colonIdx) - (closeIdx + 1 - start)
		matches++
		i = closeIdx + 1
	}
	if matches == 0 {
		return []byte(src)
	}
	out := make([]byte, outLen)
	_ = out
	o := int32(0)
	_ = o
	i = 0
	for i < n {
		start := findCodeMarker(src, i, bc)
		_ = start
		if start < 0 {
			o = putRange(out, o, src, i, n)
			break
		}
		lbrack, closeIdx, colonIdx, ok := sliceLiteralScan(src, start)
		_ = lbrack
		_ = closeIdx
		_ = colonIdx
		_ = ok
		if !ok {
			o = putRange(out, o, src, i, start+2)
			i = start + 2
			continue
		}
		o = putRange(out, o, src, i, lbrack)
		o = emitSliceLiteral(out, o, src, lbrack, start, closeIdx, colonIdx)
		i = closeIdx + 1
	}

	return []byte(moxierun.Reslice(out, int32(0), int32(o)))
}

func isIdentByteAt(src []byte, k int32) (r bool) {
	if k < 0 {
		return false
	}
	ch := src[k]
	_ = ch
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '.'
}

func followsConstruct(src []byte, start int32) (r bool) {
	k := start - 1
	_ = k
	for k >= 0 && (src[k] == ' ' || src[k] == '\t') {
		k--
	}
	if k < 0 {
		return false
	}
	if src[k] == ')' || src[k] == ']' {
		return true
	}
	for _, kw := range [][]byte{moxierun.Lit("chan"), moxierun.Lit("map"), moxierun.Lit("func"), moxierun.Lit("struct"), moxierun.Lit("interface")} {
		_ = kw
		if wordEndsAt(src, k+1, []byte(kw)) {
			return true
		}
	}
	return false
}

func wordEndsAt(src []byte, end int32, word []byte) (r bool) {
	n := int32(int32(len(word)))
	_ = n
	if end < n {
		return false
	}
	for i := int32(0); i < n; i++ {
		if src[end-n+i] != word[i] {
			return false
		}
	}
	return !isIdentByteAt(src, end-n-1)
}

func findSliceTypeStart(src []byte, braceIdx int32) (n int32) {
	j := braceIdx - 1
	_ = j
	for j >= 0 && (src[j] == ' ' || src[j] == '\t' || src[j] == '\n') {
		j--
	}
	if j < 0 {
		return -1
	}
	var depth int32 = 0
	_ = depth
	var parenDepth int32 = 0
	_ = parenDepth
	var braceDepth int32 = 0
	_ = braceDepth
	inTag := false
	_ = inTag
	var candidate int32 = -1
	_ = candidate
	var identStart int32 = -1
	_ = identStart
	for j >= 0 {
		ch := src[j]
		_ = ch
		if ch == '`' {
			inTag = !inTag
			j--
			continue
		}
		if inTag {
			j--
			continue
		}
		if ch == '}' {
			braceDepth++
			j--
			continue
		}
		if ch == '{' {
			if braceDepth > 0 {
				braceDepth--
			}
			j--
			continue
		}
		if braceDepth > 0 {
			j--
			continue
		}
		if ch == ')' {
			parenDepth++
		} else if ch == '(' {
			if parenDepth > 0 {
				parenDepth--
			} else {
				if candidate >= 0 {
					return candidate
				}
				if identStart >= 0 {
					return identStart
				}
				return -1
			}
		} else if parenDepth > 0 {
			j--
			continue
		}
		if ch == ']' {
			depth++
		} else if ch == '[' {
			depth--
			if depth == 0 && !isIdentByteAt(src, j-1) {

				candidate = j
			}
		} else if depth == 0 && parenDepth == 0 {
			if candidate >= 0 {
				return candidate
			}
			if ch == ' ' || ch == '\t' || ch == '\n' {

				if identStart >= 0 && !followsConstruct(src, identStart) {
					return identStart
				}
				j--
				continue
			}
			if ch == '*' || ch == '(' || ch == ')' {
				j--
				continue
			}
			if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '.' {

				identStart = j
				j--
				continue
			}
			if identStart >= 0 {
				return identStart
			}
			return -1
		}
		j--
	}
	if candidate >= 0 {
		return candidate
	}
	if identStart >= 0 {
		return identStart
	}
	return -1
}

func findMatchingBrace(src []byte, openIdx int32) (n int32) {
	var depth int32 = 1
	_ = depth
	for i := openIdx + 1; i < int32(len(src)); i++ {
		j := skipComment(src, i)
		_ = j
		if j != i {
			i = j - 1
			continue
		}
		c := src[i]
		_ = c
		if c == '"' || c == '\'' || c == '`' {

			i = skipQuoted(src, i) - 1
			continue
		}
		if c == '{' {
			depth++
		} else if c == '}' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func RewriteChanMakeLiterals(src []byte) (buf []byte) {
	chanKw := moxierun.Lit("chan ")
	_ = chanKw
	var chunks chunkList
	_ = chunks
	started := false
	_ = started
	var i int32 = 0
	_ = i
	for i < int32(len(src)) {
		idx := findCodeMarker(src, i, chanKw)
		_ = idx
		if idx < 0 {
			if started {
				chunks.add(moxierun.Reslice(src, int32(i), int32(len(src))))
			}
			break
		}
		j := idx + 5
		_ = j
		for j < int32(len(src)) && (src[j] == ' ' || src[j] == '\t') {
			j++
		}
		if j >= int32(len(src)) {
			if started {
				chunks.add(moxierun.Reslice(src, int32(i), int32(len(src))))
			}
			break
		}
		if src[j] == '<' && j+1 < int32(len(src)) && src[j+1] == '-' {
			if started {
				chunks.add(moxierun.Reslice(src, int32(i), int32(j+2)))
			}
			i = j + 2
			continue
		}
		for j < int32(len(src)) && (src[j] != '{' && src[j] != '\n' && src[j] != ';' && src[j] != '(' && src[j] != ')') {
			if src[j] == ' ' || src[j] == '\t' {
				break
			}
			j++
		}
		if j >= int32(len(src)) || src[j] != '{' {
			if !started {
				i = idx + 4
			} else {
				chunks.add(moxierun.Reslice(src, int32(i), int32(idx+4)))
				i = idx + 4
			}
			continue
		}
		braceOpen := j
		_ = braceOpen
		endsStruct := braceOpen >= 6 && moxierun.BytesEqual(moxierun.Reslice(src, int32(braceOpen-6), int32(braceOpen)), moxierun.Lit("struct"))
		_ = endsStruct
		endsIface := braceOpen >= 9 && moxierun.BytesEqual(moxierun.Reslice(src, int32(braceOpen-9), int32(braceOpen)), moxierun.Lit("interface"))
		_ = endsIface
		if endsStruct || endsIface {
			typeClose := findMatchingBrace(src, braceOpen)
			_ = typeClose
			if typeClose < 0 {
				if !started {
					i = idx + 4
				} else {
					chunks.add(moxierun.Reslice(src, int32(i), int32(idx+4)))
					i = idx + 4
				}
				continue
			}
			k := typeClose + 1
			_ = k
			if k >= int32(len(src)) || src[k] != '{' {
				if !started {
					i = typeClose + 1
				} else {
					chunks.add(moxierun.Reslice(src, int32(i), int32(typeClose+1)))
					i = typeClose + 1
				}
				continue
			}
			braceOpen = k
		}
		closeIdx := findMatchingBrace(src, braceOpen)
		_ = closeIdx
		if closeIdx < 0 {
			if !started {
				i = idx + 4
			} else {
				chunks.add(moxierun.Reslice(src, int32(i), int32(idx+4)))
				i = idx + 4
			}
			continue
		}
		inner := LTrimSpace(moxierun.Reslice(src, int32(braceOpen+1), int32(closeIdx)))
		_ = inner

		if int32(len(inner)) > 0 && inner[0] == ':' {
			inner = LTrimSpace(moxierun.Reslice(inner, int32(1), int32(len(inner))))
		}
		chanType := moxierun.Reslice(src, int32(idx), int32(braceOpen))
		_ = chanType
		for int32(len(chanType)) > 0 && (chanType[int32(len(chanType))-1] == ' ' || chanType[int32(len(chanType))-1] == '\t') {
			chanType = moxierun.Resize(chanType, int32(len(chanType))-1)
		}
		if !started {
			chunks.add(moxierun.Reslice(src, int32(0), int32(idx)))
			started = true
		} else {
			chunks.add(moxierun.Reslice(src, int32(i), int32(idx)))
		}

		depth, budget := splitChanSpec(inner)
		_ = depth
		_ = budget
		if int32(len(depth)) == 0 {
			depth = moxierun.Lit("1")
		}
		chunks.add(moxierun.Lit("__slicealloc("))
		chunks.add(chanType)
		chunks.add(moxierun.Lit(", "))
		chunks.add(depth)
		if int32(len(budget)) > 0 {
			chunks.add(moxierun.Lit(", "))
			chunks.add(budget)
		}
		chunks.add(moxierun.Lit(")"))
		i = closeIdx + 1
	}
	if !started {
		return []byte(src)
	}
	return []byte(JoinChunks(chunks))
}

func splitChanSpec(inner []byte) (depth []byte, budget []byte) {
	parens := int32(0)
	_ = parens
	brackets := int32(0)
	_ = brackets
	braces := int32(0)
	_ = braces
	for i := int32(0); i < int32(len(inner)); i++ {
		switch inner[i] {
		case '(':
			parens++
		case ')':
			parens--
		case '[':
			brackets++
		case ']':
			brackets--
		case '{':
			braces++
		case '}':
			braces--
		case ':':
			if parens == 0 && brackets == 0 && braces == 0 {
				return []byte(LTrimSpace(moxierun.Reslice(inner, int32(0), int32(i)))), []byte(LTrimSpace(moxierun.Reslice(inner, int32(i+1), int32(len(inner)))))
			}
		}
	}
	return []byte(LTrimSpace(inner)), nil
}

func RewriteEdgeDecls(src []byte) (buf []byte) {
	var chunks chunkList
	_ = chunks
	i := int32(0)
	_ = i
	last := int32(0)
	_ = last
	for i < int32(len(src)) {
		k := findCodeMarker(src, i, moxierun.Lit("edge["))
		_ = k
		if k < 0 {
			break
		}
		e0 := k
		_ = e0

		if e0 > 0 && isIdentByteAt(src, e0-1) {
			i = e0 + 5
			continue
		}
		open := e0 + 4
		_ = open
		rb := edgeMatchDelim(src, open, '[', ']')
		_ = rb
		if rb < 0 {
			i = e0 + 5
			continue
		}
		j := rb + 1
		_ = j
		for j < int32(len(src)) && edgeSpace(src[j]) {
			j = j + 1
		}
		if j >= int32(len(src)) || src[j] != '{' {
			i = e0 + 5
			continue
		}
		rc := findMatchingBrace(src, j)
		_ = rc
		if rc < 0 {
			i = e0 + 5
			continue
		}

		b := e0 - 1
		_ = b
		for b >= 0 && edgeSpace(src[b]) {
			b = b - 1
		}

		if b < 1 || src[b] != '=' || src[b-1] != ':' {
			i = e0 + 5
			continue
		}
		b = b - 2
		for b >= 0 && edgeSpace(src[b]) {
			b = b - 1
		}
		cEnd := b + 1
		_ = cEnd
		for b >= 0 && edgeIdentBody(src[b]) {
			b = b - 1
		}
		cStart := b + 1
		_ = cStart
		if cStart >= cEnd {
			i = e0 + 5
			continue
		}
		for b >= 0 && edgeSpace(src[b]) {
			b = b - 1
		}
		if b < 0 || src[b] != ',' {
			i = e0 + 5
			continue
		}
		b = b - 1
		for b >= 0 && edgeSpace(src[b]) {
			b = b - 1
		}
		pEnd := b + 1
		_ = pEnd
		for b >= 0 && edgeIdentBody(src[b]) {
			b = b - 1
		}
		pStart := b + 1
		_ = pStart
		if pStart >= pEnd {
			i = e0 + 5
			continue
		}

		if pStart > 0 {
			pc := src[pStart-1]
			_ = pc
			if !(pc == ';' || pc == '{' || pc == '}' || pc == '\n' || pc == '\t' || pc == ' ') {
				i = e0 + 5
				continue
			}
		}
		paren := moxierun.Reslice(src, int32(pStart), int32(pEnd))
		_ = paren
		cname := moxierun.Reslice(src, int32(cStart), int32(cEnd))
		_ = cname
		types := LTrimSpace(moxierun.Reslice(src, int32(open+1), int32(rb)))
		_ = types
		depth := LTrimSpace(moxierun.Reslice(src, int32(j+1), int32(rc)))
		_ = depth
		if int32(len(types)) == 0 {
			i = e0 + 5
			continue
		}
		if int32(len(depth)) == 0 {
			depth = moxierun.Lit("1")
		}

		inText, outText, okArgs := splitEdgeArgs(types)
		_ = inText
		_ = outText
		_ = okArgs
		if !okArgs {
			i = e0 + 5
			continue
		}
		childType := moxierun.Lit("Edge[")
		_ = childType
		growBytesN(&childType, outText)
		growBytesN(&childType, moxierun.Lit(", "))
		growBytesN(&childType, inText)
		growBytesN(&childType, moxierun.Lit("]"))
		chunks.add(moxierun.Reslice(src, int32(last), int32(pStart)))
		chunks.add(moxierun.Lit("var "))
		chunks.add(paren)
		chunks.add(moxierun.Lit(" Edge["))
		chunks.add(types)
		chunks.add(moxierun.Lit("]; var "))
		chunks.add(cname)
		chunks.add(moxierun.Lit(" "))
		chunks.add(childType)
		chunks.add(moxierun.Lit("; __edgealloc(&"))
		chunks.add(paren)
		chunks.add(moxierun.Lit(", &"))
		chunks.add(cname)
		chunks.add(moxierun.Lit(", Edge["))
		chunks.add(types)
		chunks.add(moxierun.Lit("]{}"))
		chunks.add(moxierun.Lit(", "))
		chunks.add(depth)
		chunks.add(moxierun.Lit(")"))
		for nl := pStart; nl <= rc; nl++ {
			if src[nl] == '\n' {
				chunks.add(moxierun.Lit("\n"))
			}
		}
		last = rc + 1
		i = rc + 1
	}
	if int32(len(chunks)) == 0 {
		return []byte(src)
	}
	chunks.add(moxierun.Reslice(src, int32(last), int32(len(src))))
	return []byte(JoinChunks(chunks))
}

func edgeSpace(c byte) (ok bool) {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func edgeIdentBody(c byte) (ok bool) {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func edgeMatchDelim(src []byte, open int32, oc byte, cc byte) (n int32) {
	d := int32(0)
	_ = d
	for i := open; i < int32(len(src)); i++ {
		if src[i] == oc {
			d = d + 1
		} else if src[i] == cc {
			d = d - 1
			if d == 0 {
				return i
			}
		}
	}
	return -1
}

func splitEdgeArgs(b []byte) (ins []byte, outs []byte, ok bool) {
	d := int32(0)
	_ = d
	for i := int32(0); i < int32(len(b)); i++ {
		switch b[i] {
		case '[', '(', '{':
			d = d + 1
		case ']', ')', '}':
			d = d - 1
		case ',':
			if d == 0 {
				return []byte(LTrimSpace(moxierun.Reslice(b, int32(0), int32(i)))), []byte(LTrimSpace(moxierun.Reslice(b, int32(i+1), int32(len(b))))), true
			}
		}
	}
	return nil, nil, false
}
