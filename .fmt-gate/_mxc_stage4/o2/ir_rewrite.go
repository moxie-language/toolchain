package main

import (
	"moxieout/moxierun"
	"moxieout/runtime"

	"moxieout/moxielang.dev/pkg/mxutil"
)

func isIdentByteAt(src []byte, k int32) (r bool) {
	if k < 0 {
		return false
	}
	ch := src[k]
	_ = ch
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '.'
}

func commaSep(segs [][]byte) (r [][]byte) {
	var out strlist
	_ = out
	for __moxie_i, s := range segs {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			out.add(moxierun.Lit(", "))
		}
		out.add([]byte(s))
	}
	return out
}

func joinStrs(segs [][]byte) (r []byte) {
	n := int32(0)
	_ = n
	for _, s := range segs {
		_ = s
		n += int32(len(s))
	}
	out := make(bytesBuf, n)
	_ = out
	off := int32(0)
	_ = off
	for _, s := range segs {
		_ = s
		if int32(len(s)) > 0 {
			mxutil.CopyAt(out, off, []byte(s))
			off += int32(len(s))
		}
	}
	return out
}

func srcTrimStart(src []byte, from int32, to int32) (s int32) {
	s = from
	for s < to && (src[s] == ' ' || src[s] == '\t' || src[s] == '\r') {
		s++
	}
	return s
}

func srcTrimEnd(src []byte, from int32, to int32) (e int32) {
	e = to
	for e > from && (src[e-1] == ' ' || src[e-1] == '\t' || src[e-1] == '\r') {
		e--
	}
	return e
}

func srcHasPrefix(src []byte, start int32, end int32, prefix []byte) (ok bool) {
	plen := int32(int32(len(prefix)))
	_ = plen
	if end-start < plen {
		return false
	}
	for i := int32(0); i < plen; i++ {
		if src[start+i] != prefix[i] {
			return false
		}
	}
	return true
}

func srcFindByte(src []byte, from int32, to int32, c byte) (idx int32) {
	for i := from; i < to; i++ {
		if src[i] == c {
			return i
		}
	}
	return -1
}

func scanEmbedPragmas(src []byte, pkgDir []byte) {
	cctx.embedVars.clear()
	embedPrefix := moxierun.Lit("//moxie:embed_le ")
	_ = embedPrefix
	embedPrefix2 := moxierun.Lit("//:embed ")
	_ = embedPrefix2
	varPrefix := moxierun.Lit("var ")
	_ = varPrefix
	commentPrefix := moxierun.Lit("//")
	_ = commentPrefix
	pendingPath := moxierun.Lit("")
	_ = pendingPath
	slen := int32(int32(len(src)))
	_ = slen
	i := int32(0)
	_ = i
	for i < slen {

		le := srcFindByte(src, i, slen, '\n')
		_ = le
		if le < 0 {
			le = slen
		}
		ts := srcTrimStart(src, i, le)
		_ = ts
		te := srcTrimEnd(src, i, le)
		_ = te
		tlen := te - ts
		_ = tlen
		if int32(len(pendingPath)) > 0 {
			if tlen == 0 || srcHasPrefix(src, ts, te, commentPrefix) {
				if le < slen {
					i = le + 1
				} else {
					i = slen
				}
				continue
			}
			if srcHasPrefix(src, ts, te, varPrefix) {
				rs := ts + 4
				_ = rs
				sp := srcFindByte(src, rs, te, ' ')
				_ = sp
				if sp > rs {
					varName := moxierun.Reslice(src, int32(rs), int32(sp))
					_ = varName
					vs := srcTrimStart(src, sp+1, te)
					_ = vs
					ve := srcTrimEnd(src, vs, te)
					_ = ve
					typeStr := moxierun.Reslice(src, int32(vs), int32(ve))
					_ = typeStr
					cctx.embedVars.set([]byte(varName), &embedInfo{path: pendingPath, elemType: []byte(typeStr)})
				}
			}
			pendingPath = moxierun.Lit("")
		} else if srcHasPrefix(src, ts, te, embedPrefix) {
			ps := srcTrimStart(src, ts+int32(int32(len(embedPrefix))), te)
			_ = ps
			pe := srcTrimEnd(src, ps, te)
			_ = pe
			if pe > ps {
				pendingPath = moxierun.Reslice(src, int32(ps), int32(pe))
				if int32(len(pkgDir)) != 0 {
					pendingPath = []byte(mxutil.JoinPath([]byte(pkgDir), pendingPath))
				}
			}
		} else if srcHasPrefix(src, ts, te, embedPrefix2) {
			ps := srcTrimStart(src, ts+int32(int32(len(embedPrefix2))), te)
			_ = ps
			pe := srcTrimEnd(src, ps, te)
			_ = pe
			if pe > ps {
				pendingPath = moxierun.Reslice(src, int32(ps), int32(pe))
				if int32(len(pkgDir)) != 0 {
					pendingPath = []byte(mxutil.JoinPath([]byte(pkgDir), pendingPath))
				}
			}
		}
		if le < slen {
			i = le + 1
		} else {
			i = slen
		}
	}
}

type strPair struct {
	key []byte
	val []byte
}

func pairGet(ps []strPair, k []byte) (v []byte, ok bool) {
	for i := int32(int32(len(ps)) - 1); i >= 0; i-- {
		if moxierun.BytesEqual([]byte(ps[i].key), []byte(k)) {
			return []byte(ps[i].val), true
		}
	}
	return moxierun.Lit(""), false
}

func scanExportPragmas(src []byte) (result []strPair) {
	result = strPairList{}
	exportPrefix := moxierun.Lit("//export ")
	_ = exportPrefix
	wasmPrefix := moxierun.Lit("//:wasmexport ")
	_ = wasmPrefix
	funcPrefix := moxierun.Lit("func ")
	_ = funcPrefix
	commentPrefix := moxierun.Lit("//")
	_ = commentPrefix
	pendingExport := moxierun.Lit("")
	_ = pendingExport
	slen := int32(int32(len(src)))
	_ = slen
	i := int32(0)
	_ = i
	for i < slen {
		le := srcFindByte(src, i, slen, '\n')
		_ = le
		if le < 0 {
			le = slen
		}
		ts := srcTrimStart(src, i, le)
		_ = ts
		te := srcTrimEnd(src, i, le)
		_ = te
		tlen := te - ts
		_ = tlen
		if int32(len(pendingExport)) > 0 {
			if tlen == 0 || srcHasPrefix(src, ts, te, commentPrefix) {
				if le < slen {
					i = le + 1
				} else {
					i = slen
				}
				continue
			}
			if srcHasPrefix(src, ts, te, funcPrefix) {
				rs := ts + 5
				_ = rs
				paren := srcFindByte(src, rs, te, '(')
				_ = paren
				if paren > rs {
					ns := srcTrimStart(src, rs, paren)
					_ = ns
					ne := srcTrimEnd(src, ns, paren)
					_ = ne
					if ne > ns {
						growStrPairs(&result, strPair{key: moxierun.Reslice(src, int32(ns), int32(ne)), val: pendingExport})
					}
				}
			}
			pendingExport = moxierun.Lit("")
		} else if srcHasPrefix(src, ts, te, exportPrefix) {
			ps := srcTrimStart(src, ts+9, te)
			_ = ps
			pe := srcTrimEnd(src, ps, te)
			_ = pe
			if pe > ps {
				pendingExport = moxierun.Reslice(src, int32(ps), int32(pe))
			}
		} else if srcHasPrefix(src, ts, te, wasmPrefix) {

			ps := srcTrimStart(src, ts+14, te)
			_ = ps
			pe := srcTrimEnd(src, ps, te)
			_ = pe
			if pe > ps {
				pendingExport = moxierun.Reslice(src, int32(ps), int32(pe))
			}
		}
		if le < slen {
			i = le + 1
		} else {
			i = slen
		}
	}
	return result
}

func scanExternGlobals(src []byte) (m []strPair) {
	m = strPairList{}
	slen := int32(int32(len(src)))
	_ = slen
	pending := moxierun.Lit("")
	_ = pending
	i := int32(0)
	_ = i
	for i < slen {
		le := srcFindByte(src, i, slen, '\n')
		_ = le
		if le < 0 {
			le = slen
		}
		ts := srcTrimStart(src, i, le)
		_ = ts
		te := srcTrimEnd(src, i, le)
		_ = te
		if srcHasPrefix(src, ts, te, moxierun.Lit("//:extern ")) {
			rs := srcTrimStart(src, ts+10, te)
			_ = rs
			re := srcTrimEnd(src, rs, te)
			_ = re
			if re > rs {
				pending = moxierun.Reslice(src, int32(rs), int32(re))
			}
		} else if te > ts {
			if int32(len(pending)) != 0 {

				vs := ts
				_ = vs
				if srcHasPrefix(src, ts, te, moxierun.Lit("var ")) {
					vs = srcTrimStart(src, ts+4, te)
				}
				ve := vs
				_ = ve
				for ve < te {
					c := src[ve]
					_ = c
					if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
						ve++
						continue
					}
					break
				}
				if ve > vs && int32(len(pending)) != 0 {
					growStrPairs(&m, strPair{key: moxierun.Reslice(src, int32(vs), int32(ve)), val: pending})
				}
			}
			pending = moxierun.Lit("")
		}
		if le < slen {
			i = le + 1
		} else {
			i = slen
		}
	}
	return m
}

func scanLinkdataPragmas(src []byte) {
	cctx.linkDataVars.clear()
	pragmaPrefix := moxierun.Lit("//:linkdata ")
	_ = pragmaPrefix
	varPrefix := moxierun.Lit("var ")
	_ = varPrefix
	slen := int32(int32(len(src)))
	_ = slen
	i := int32(0)
	_ = i
	pending := moxierun.Lit("")
	_ = pending
	var pendingLen int32
	_ = pendingLen
	for i < slen {
		le := srcFindByte(src, i, slen, '\n')
		_ = le
		if le < 0 {
			le = slen
		}
		ts := srcTrimStart(src, i, le)
		_ = ts
		te := srcTrimEnd(src, i, le)
		_ = te
		tlen := te - ts
		_ = tlen
		if int32(len(pending)) > 0 {

			if tlen == 0 || srcHasPrefix(src, ts, te, moxierun.Lit("//")) {
				if le < slen {
					i = le + 1
				} else {
					i = slen
				}
				continue
			}

			ds := ts
			_ = ds
			if srcHasPrefix(src, ds, te, varPrefix) {
				ds = srcTrimStart(src, ds+int32(int32(len(varPrefix))), te)
			}
			ne := ds
			_ = ne
			for ne < te && src[ne] != ' ' && src[ne] != '\t' {
				ne++
			}
			if ne > ds {
				varName := moxierun.Reslice(src, int32(ds), int32(ne))
				_ = varName
				info := &linkDataInfo{target: pending, length: pendingLen}
				_ = info
				cctx.linkDataVars.set([]byte(varName), info)
			}
			pending = moxierun.Lit("")
			pendingLen = 0
		} else if srcHasPrefix(src, ts, te, pragmaPrefix) {
			args := srcTrimStart(src, ts+int32(int32(len(pragmaPrefix))), te)
			_ = args
			ae := srcTrimEnd(src, args, te)
			_ = ae
			sp := srcFindByte(src, args, ae, ' ')
			_ = sp
			if sp > args {
				lenStr := moxierun.Reslice(src, int32(args), int32(sp))
				_ = lenStr
				symStart := srcTrimStart(src, sp+1, ae)
				_ = symStart
				symEnd := srcTrimEnd(src, symStart, ae)
				_ = symEnd
				if symEnd > symStart {
					pending = moxierun.Reslice(src, int32(symStart), int32(symEnd))
					pendingLen = parseInt32([]byte(lenStr))
				}
			}
		}
		if le < slen {
			i = le + 1
		} else {
			i = slen
		}
	}
}

func scanLinknameMap(src []byte) (result []strPair) {
	result = strPairList{}
	prefix := moxierun.Lit("//:linkname ")
	_ = prefix
	slen := int32(int32(len(src)))
	_ = slen
	i := int32(0)
	_ = i
	for i < slen {
		le := srcFindByte(src, i, slen, '\n')
		_ = le
		if le < 0 {
			le = slen
		}
		ts := srcTrimStart(src, i, le)
		_ = ts
		te := srcTrimEnd(src, i, le)
		_ = te
		if srcHasPrefix(src, ts, te, prefix) {
			rs := srcTrimStart(src, ts+12, te)
			_ = rs
			re := srcTrimEnd(src, rs, te)
			_ = re
			if re > rs {

				sp := srcFindByte(src, rs, re, ' ')
				_ = sp
				if sp < 0 {
					sp = srcFindByte(src, rs, re, '\t')
				}
				if sp > rs {
					localName := moxierun.Reslice(src, int32(rs), int32(sp))
					_ = localName
					ts2 := srcTrimStart(src, sp+1, re)
					_ = ts2
					if ts2 < re {
						targetName := moxierun.Reslice(src, int32(ts2), int32(re))
						_ = targetName
						growStrPairs(&result, strPair{key: []byte(localName), val: []byte(targetName)})
					}
				}
			}
		}
		if le < slen {
			i = le + 1
		} else {
			i = slen
		}
	}
	return result
}

func scanWasmImportMap(src []byte, pkgPath []byte, out *strsTab) {
	if !mxutil.HasPrefix([]byte(cctx.compileTargetTriple), moxierun.Lit("wasm32")) {
		return
	}
	wasmPrefix := moxierun.Lit("//:wasmimport ")
	_ = wasmPrefix
	funcPrefix := moxierun.Lit("func ")
	_ = funcPrefix
	slen := int32(int32(len(src)))
	_ = slen
	i := int32(0)
	_ = i
	for i < slen {
		le := srcFindByte(src, i, slen, '\n')
		_ = le
		if le < 0 {
			le = slen
		}
		ts := srcTrimStart(src, i, le)
		_ = ts
		te := srcTrimEnd(src, i, le)
		_ = te
		if !srcHasPrefix(src, ts, te, wasmPrefix) {
			if le < slen {
				i = le + 1
			} else {
				i = slen
			}
			continue
		}

		rs := ts + int32(int32(len(wasmPrefix)))
		_ = rs
		sp := srcFindByte(src, rs, te, ' ')
		_ = sp
		if sp < 0 {
			sp = srcFindByte(src, rs, te, '\t')
		}
		if sp < 0 {
			if le < slen {
				i = le + 1
			} else {
				i = slen
			}
			continue
		}
		mod := moxierun.Reslice(src, int32(rs), int32(sp))
		_ = mod
		ns := srcTrimStart(src, sp+1, te)
		_ = ns
		ne := srcTrimEnd(src, ns, te)
		_ = ne
		impName := moxierun.Reslice(src, int32(ns), int32(ne))
		_ = impName

		j := le
		_ = j
		if j < slen {
			j++
		}
		for j < slen {
			fle := srcFindByte(src, j, slen, '\n')
			_ = fle
			if fle < 0 {
				fle = slen
			}
			fts := srcTrimStart(src, j, fle)
			_ = fts
			fte := srcTrimEnd(src, j, fle)
			_ = fte
			if !srcHasPrefix(src, fts, fte, funcPrefix) {
				if fle < slen {
					j = fle + 1
				} else {
					j = slen
				}
				continue
			}

			rs2 := fts + 5
			_ = rs2
			if rs2 < fte && src[rs2] == '(' {
				depth := int32(1)
				_ = depth
				k := rs2 + 1
				_ = k
				for k < fte && depth > 0 {
					if src[k] == '(' {
						depth++
					}
					if src[k] == ')' {
						depth--
					}
					k++
				}
				rs2 = srcTrimStart(src, k, fte)
			}
			paren := srcFindByte(src, rs2, fte, '(')
			_ = paren
			if paren < 0 {
				break
			}
			fns := srcTrimStart(src, rs2, paren)
			_ = fns
			fne := srcTrimEnd(src, fns, paren)
			_ = fne
			if fne > fns {
				funcName := moxierun.Reslice(src, int32(fns), int32(fne))
				_ = funcName
				sym := moxierun.ConcatN([][]byte{[]byte(pkgPath), moxierun.Lit("."), []byte(funcName)})
				_ = sym
				if out.a == nil {
					*out = newStrsTab(runtime.RootArena())
				}
				out.set(sym, [][]byte{[]byte(mod), []byte(impName)})
			}
			break
		}
		if le < slen {
			i = le + 1
		} else {
			i = slen
		}
	}
}

func rewriteShutdownWord(src []byte) (buf []byte) {
	var n int32 = int32(len(src))
	_ = n

	occ := int32(0)
	_ = occ
	for k := int32(0); k+8 <= n; k++ {
		if src[k] == 's' && src[k+1] == 'h' && src[k+2] == 'u' && src[k+3] == 't' && src[k+4] == 'd' && src[k+5] == 'o' && src[k+6] == 'w' && src[k+7] == 'n' && !isIdentPartByte(src, k-1) && !isIdentPartByte(src, k+8) {
			occ++
		}
	}
	if occ == 0 {
		return []byte(src)
	}
	out := make(bytesBuf, 0, n+occ*5)
	_ = out
	last := int32(0)
	_ = last
	changed := false
	_ = changed
	i := int32(0)
	_ = i
	for i < n {
		c := src[i]
		_ = c
		if c == '/' && i+1 < n && src[i+1] == '/' {
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i += 2
			continue
		}
		if c == '"' || c == '\'' {
			quote := c
			_ = quote
			i++
			for i < n {
				if src[i] == '\\' {
					i += 2
					continue
				}
				if src[i] == quote {
					i++
					break
				}
				i++
			}
			continue
		}
		if c == '`' {
			i++
			for i < n && src[i] != '`' {
				i++
			}
			i++
			continue
		}
		if isIdentStartByte(c) {
			j := i + 1
			_ = j
			for j < n && isIdentPartByte(src, j) {
				j++
			}
			if j-i == 8 && src[i] == 's' && shutdownAt(src, i) && shutdownValueUse(src, i, j) {
				out = appendCopy(out, src, last, i)
				out = appendLit(out, moxierun.Lit("__shutdown()"))
				last = j
				changed = true
			}
			i = j
			continue
		}
		i++
	}
	if !changed {
		return []byte(src)
	}
	out = appendCopy(out, src, last, n)
	return out
}

func shutdownAt(src []byte, start int32) (ok bool) {
	var w = moxierun.Lit("shutdown")
	_ = w
	for k := int32(0); k < 8; k++ {
		if start+k >= int32(len(src)) || src[start+k] != w[k] {
			return false
		}
	}
	return true
}

func isIdentPartByte(src []byte, k int32) (ok bool) {
	if k < 0 || k >= int32(len(src)) {
		return false
	}
	b := src[k]
	_ = b
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func shutdownValueUse(src []byte, start int32, end int32) (ok bool) {
	k := start - 1
	_ = k
	for k >= 0 && (src[k] == ' ' || src[k] == '\t') {
		k--
	}
	if k >= 0 && src[k] == '.' {
		return false
	}

	if k >= 0 && src[k] == ')' {
		return false
	}
	if k >= 0 && (wordEndsAt(src, k+1, moxierun.Lit("var")) || wordEndsAt(src, k+1, moxierun.Lit("type")) || wordEndsAt(src, k+1, moxierun.Lit("func"))) {
		return false
	}
	j := end
	_ = j
	for j < int32(len(src)) && (src[j] == ' ' || src[j] == '\t') {
		j++
	}
	if j < int32(len(src)) {
		nc := src[j]
		_ = nc
		if isIdentStartByte(nc) {
			return false
		}
		switch nc {
		case '[':
			return false
		}
	}
	return true
}

func isIdentStartByte(b byte) (ok bool) {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func appendCopy(dst []byte, src []byte, from int32, to int32) (r []byte) {
	r = dst
	if to <= from {
		return []byte(r)
	}
	for k := from; k < to; k++ {
		growU8s(&r, src[k])
	}
	return []byte(r)
}

func appendLit(dst []byte, s []byte) (r []byte) {
	r = dst
	for k := int32(0); k < int32(int32(len(s))); k++ {
		growU8s(&r, s[k])
	}
	return []byte(r)
}

func stripDuplicatePackageClauses2(src []byte) (buf []byte) {

	count := int32(0)
	_ = count
	for i := int32(0); i < int32(len(src)); i++ {
		if i == 0 || src[i-1] == '\n' {
			j := i
			_ = j
			for j < int32(len(src)) && (src[j] == ' ' || src[j] == '\t') {
				j++
			}
			if int32(len(src))-j >= 8 && src[j] == 'p' && src[j+1] == 'a' && src[j+2] == 'c' && src[j+3] == 'k' && src[j+4] == 'a' && src[j+5] == 'g' && src[j+6] == 'e' && src[j+7] == ' ' {
				count++
			}
		}
	}
	if count <= 1 {
		return []byte(src)
	}

	out := make(bytesBuf, int32(len(src)))
	_ = out
	copy(out, src)
	found := false
	_ = found
	for i := int32(0); i < int32(len(out)); i++ {
		if i == 0 || out[i-1] == '\n' {
			ls := i
			_ = ls
			for ls < int32(len(out)) && (out[ls] == ' ' || out[ls] == '\t') {
				ls++
			}
			if int32(len(out))-ls >= 8 && out[ls] == 'p' && out[ls+1] == 'a' && out[ls+2] == 'c' && out[ls+3] == 'k' && out[ls+4] == 'a' && out[ls+5] == 'g' && out[ls+6] == 'e' && out[ls+7] == ' ' {
				if found {

					for k := i; k < int32(len(out)) && out[k] != '\n'; k++ {
						out[k] = ' '
					}
				}
				found = true
			}
		}
	}
	return out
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

//mxtogo:generated stringer
func (v strPair) String() string {
	return string(moxierun.Render(v))
}
