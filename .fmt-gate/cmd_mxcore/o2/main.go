package main

import (
	"moxieout/moxierun"
	"moxieout/os"
)

const (
	kEOF    int32 = 0
	kIdent        = int32(1)
	kNumber       = int32(2)
	kString       = int32(3)
	kPunct        = int32(4)
)

type tally struct {
	tparam       int32
	iface        int32
	maps         int32
	array        int32
	unsafeSites  int32
	runtimeSites int32
}

type row struct {
	path []byte
	n    tally
}

func (t *tally) total() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*tally).total called on nil"))
	}
	return t.tparam + t.iface + t.maps + t.array
}

func add(dst *tally, s tally) {
	dst.tparam += s.tparam
	dst.iface += s.iface
	dst.maps += s.maps
	dst.array += s.array
	dst.unsafeSites += s.unsafeSites
	dst.runtimeSites += s.runtimeSites
}

func fail(msg []byte) {
	os.Stderr.WriteString(moxierun.ConcatN([][]byte{moxierun.Lit("mxcore: "), []byte(msg), moxierun.Lit("\n")}))
	os.Exit(2)
}

func out(s []byte) { os.Stdout.WriteString(moxierun.Concat([]byte(s), moxierun.Lit("\n"))) }

func itoa(n int32) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := false
	_ = neg
	u := n
	_ = u
	if u < 0 {
		neg = true
		u = -u
	}
	b := make([]byte, 12)
	_ = b
	i := int32(12)
	_ = i
	for u > 0 {
		i--
		b[i] = byte(u%10 + 48)
		u = u / 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return []byte(moxierun.Reslice(b, int32(i), int32(len(b))))
}

func spaces(n int32) (s []byte) {
	if n <= 0 {
		return moxierun.Lit("")
	}
	b := make([]byte, n)
	_ = b
	for i := int32(0); i < n; i++ {
		b[i] = ' '
	}
	return []byte(b)
}

func padRight(s []byte, w int32) (r []byte) {
	return []byte(moxierun.Concat([]byte(s), []byte(spaces(w-int32(int32(len(s)))))))
}

func padLeft(s []byte, w int32) (r []byte) {
	return []byte(moxierun.Concat([]byte(spaces(w-int32(int32(len(s))))), []byte(s)))
}

func endsWith(s []byte, suf []byte) (ok bool) {
	if int32(int32(len(suf))) > int32(int32(len(s))) {
		return false
	}
	off := int32(int32(len(s))) - int32(int32(len(suf)))
	_ = off
	for i := int32(0); i < int32(int32(len(suf))); i++ {
		if s[off+i] != suf[i] {
			return false
		}
	}
	return true
}

func isIdentStart(c byte) (ok bool) {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentChar(c byte) (ok bool) {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

func isNumberChar(c byte) (ok bool) {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '.'
}

func identIs(src []byte, t tok, word []byte) (ok bool) {
	if t.end-t.start != int32(int32(len(word))) {
		return false
	}
	for i := int32(0); i < int32(int32(len(word))); i++ {
		if src[t.start+i] != word[i] {
			return false
		}
	}
	return true
}

type lexer struct {
	src         []byte
	n           int32
	pos         int32
	atLineStart bool
}

type tok struct {
	kind  int32
	ch    byte
	start int32
	end   int32
	bol   bool
}

func next(lx *lexer) (t tok) {
	src := lx.src
	_ = src
	n := lx.n
	_ = n
	for lx.pos < n {
		cc := src[lx.pos]
		_ = cc
		if cc == ' ' || cc == '\t' || cc == '\r' {
			lx.pos++
			continue
		}
		if cc == '\n' {
			lx.pos++
			lx.atLineStart = true
			continue
		}
		if cc == '/' && lx.pos+1 < n {
			d := src[lx.pos+1]
			_ = d
			if d == '/' {
				lx.pos += 2
				for lx.pos < n && src[lx.pos] != '\n' {
					lx.pos++
				}
				continue
			}
			if d == '*' {
				lx.pos += 2
				for lx.pos+1 < n && !(src[lx.pos] == '*' && src[lx.pos+1] == '/') {
					if src[lx.pos] == '\n' {
						lx.atLineStart = true
					}
					lx.pos++
				}
				if lx.pos+1 < n {
					lx.pos += 2
				} else {
					lx.pos = n
				}
				continue
			}
		}
		break
	}
	t.bol = lx.atLineStart
	t.start = lx.pos
	t.end = lx.pos
	if lx.pos >= n {
		t.kind = kEOF
		return
	}
	lx.atLineStart = false
	c := src[lx.pos]
	_ = c
	if isIdentStart(c) {
		lx.pos++
		for lx.pos < n && isIdentChar(src[lx.pos]) {
			lx.pos++
		}
		t.kind = kIdent
		t.end = lx.pos
		return
	}
	if c >= '0' && c <= '9' {
		lx.pos++
		for lx.pos < n && isNumberChar(src[lx.pos]) {
			lx.pos++
		}
		t.kind = kNumber
		t.end = lx.pos
		return
	}
	if c == '"' || c == '\'' {
		q := c
		_ = q
		lx.pos++
		for lx.pos < n {
			d := src[lx.pos]
			_ = d
			if d == '\\' && lx.pos+1 < n {
				lx.pos += 2
				continue
			}
			if d == q {
				lx.pos++
				break
			}
			if d == '\n' {
				break
			}
			lx.pos++
		}
		t.kind = kString
		t.end = lx.pos
		return
	}
	if c == '`' {
		lx.pos++
		for lx.pos < n && src[lx.pos] != '`' {
			lx.pos++
		}
		if lx.pos < n {
			lx.pos++
		}
		t.kind = kString
		t.end = lx.pos
		return
	}
	lx.pos++
	t.kind = kPunct
	t.ch = c
	t.end = lx.pos
	return
}

func scanFile(path []byte, t *tally) {
	data, err := os.ReadFile(path)
	_ = data
	_ = err
	if err != nil {
		fail(moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit(": "), []byte(err.Error())}))
	}
	lx := lexer{src: data, n: int32(int32(len(data)))}
	_ = lx

	var brackets []int32
	_ = brackets
	prevCh := byte(0)
	_ = prevCh
	prevDot := false
	_ = prevDot

	pendingTrust := int32(0)
	_ = pendingTrust
	prevWasMap := false
	_ = prevWasMap
	arrayCandidate := false
	_ = arrayCandidate
	candidateLen := false
	_ = candidateLen
	justOpened := false
	_ = justOpened
	nextBracket := int32(0)
	_ = nextBracket
	brace := int32(0)
	_ = brace

	tp := int32(0)
	_ = tp
	recv := int32(0)
	_ = recv
	for {
		tk := next(&lx)
		_ = tk
		if tk.kind == kEOF {
			break
		}
		if pendingTrust != 0 {
			if tk.kind == kPunct && tk.ch == '.' {
				if pendingTrust == 1 {
					t.unsafeSites++
				} else {
					t.runtimeSites++
				}
			}
			pendingTrust = 0
		}
		if arrayCandidate {
			arrayCandidate = false

			ok := tk.kind == kIdent || (tk.kind == kPunct && tk.ch == '*')
			_ = ok
			if !ok && tk.kind == kPunct && tk.ch == '[' && candidateLen {
				ok = true
			}
			if !tk.bol && ok {
				t.array++
			}
		}
		if justOpened {
			justOpened = false

			if tk.kind == kNumber && int32(len(brackets)) > 0 && brackets[int32(len(brackets))-1] == 0 {
				brackets[int32(len(brackets))-1] = 5
			}
		}
		if prevWasMap && tk.kind == kPunct && tk.ch == '[' {
			t.maps++
			nextBracket = 2
		}
		prevWasMap = tk.kind == kIdent && identIs(data, tk, moxierun.Lit("map"))
		if tk.kind == kIdent && identIs(data, tk, moxierun.Lit("interface")) {
			t.iface++
		}

		if tk.kind == kIdent && !prevDot {
			if identIs(data, tk, moxierun.Lit("unsafe")) {
				pendingTrust = 1
			} else if identIs(data, tk, moxierun.Lit("runtime")) {
				pendingTrust = 2
			}
		}
		if tp == 0 {
			if tk.kind == kIdent && tk.bol && brace == 0 {
				if identIs(data, tk, moxierun.Lit("type")) {
					tp = 1
				} else if identIs(data, tk, moxierun.Lit("func")) {
					tp = 2
				}
			}
		} else if tp == 1 {
			if tk.kind == kIdent {
				tp = 3
			} else {
				tp = 0
			}
		} else if tp == 2 {
			if tk.kind == kPunct && tk.ch == '(' {
				tp = 4
				recv = 1
			} else if tk.kind == kIdent {
				tp = 3
			} else {
				tp = 0
			}
		} else if tp == 4 {
			if tk.kind == kPunct && tk.ch == '(' {
				recv++
			} else if tk.kind == kPunct && tk.ch == ')' {
				recv--
				if recv == 0 {
					tp = 5
				}
			}
		} else if tp == 5 {
			if tk.kind == kIdent {
				tp = 3
			} else {
				tp = 0
			}
		} else if tp == 3 {
			if tk.kind == kPunct && tk.ch == '[' {
				t.tparam++
				nextBracket = 1
			}
			tp = 0
		}
		if tk.kind == kPunct {
			if tk.ch == '[' {
				brackets = moxierun.Push(brackets, nextBracket)
				justOpened = true
				nextBracket = 0
			} else if tk.ch == ']' {
				flag := int32(0)
				_ = flag
				if int32(len(brackets)) > 0 {
					flag = brackets[int32(len(brackets))-1]
					brackets = moxierun.Reslice(brackets, int32(0), int32(int32(len(brackets))-1))
				}
				if (flag == 0 || flag == 5) && prevCh != '[' {
					arrayCandidate = true
					candidateLen = flag == 5
				}
			} else if tk.ch == '{' {
				brace++
			} else if tk.ch == '}' {
				if brace > 0 {
					brace--
				}
			}
		}
		prevCh = 0
		prevDot = false
		if tk.kind == kPunct {
			prevCh = tk.ch
			prevDot = tk.ch == '.'
		}
	}
}

func collect(path []byte, outv *[][]byte) {
	info, err := os.Stat(path)
	_ = info
	_ = err
	if err != nil {
		fail(moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit(": "), []byte(err.Error())}))
	}
	if !info.IsDir() {
		if endsWith([]byte(path), moxierun.Lit(".mx")) {
			*outv = moxierun.Push(*outv, []byte(path))
		}
		return
	}
	ents, err := os.ReadDir(path)
	_ = ents
	_ = err
	if err != nil {
		fail(moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit(": "), []byte(err.Error())}))
	}
	for i := int32(0); i < int32(int32(len(ents))); i++ {
		name := []byte(ents[i].Name())
		_ = name
		if int32(len(name)) == 0 || moxierun.BytesEqual([]byte(name), moxierun.Lit("tmp")) || name[0] == '.' {
			continue
		}
		p := moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit("/"), []byte(name)})
		_ = p
		if ents[i].IsDir() {
			collect(p, outv)
		} else if endsWith([]byte(name), moxierun.Lit(".mx")) {
			*outv = moxierun.Push(*outv, p)
		}
	}
}

func printTable(rows []row, total tally, md bool) {
	width := int32(44)
	_ = width
	if md {
		out(moxierun.Lit("| file | tparam | iface | map | array | unsafe | runtime | total |"))
		out(moxierun.Lit("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |"))
	} else {
		out(moxierun.ConcatN([][]byte{moxierun.Lit("core census: "), []byte(itoa(int32(int32(len(rows))))), moxierun.Lit(" files")}))
		out(moxierun.ConcatN([][]byte{[]byte(padRight(moxierun.Lit("file"), width)), []byte(padLeft(moxierun.Lit("tparam"), 7)), []byte(padLeft(moxierun.Lit("iface"), 7)), []byte(padLeft(moxierun.Lit("map"), 7)), []byte(padLeft(moxierun.Lit("array"), 7)), []byte(padLeft(moxierun.Lit("unsafe"), 7)), []byte(padLeft(moxierun.Lit("runtime"), 8)), []byte(padLeft(moxierun.Lit("total"), 7))}))
	}
	for i := int32(0); i < int32(int32(len(rows))); i++ {
		r := rows[i]
		_ = r
		if md {
			out(moxierun.ConcatN([][]byte{moxierun.Lit("| "), []byte(r.path), moxierun.Lit(" | "), []byte(itoa(r.n.tparam)), moxierun.Lit(" | "), []byte(itoa(r.n.iface)), moxierun.Lit(" | "), []byte(itoa(r.n.maps)), moxierun.Lit(" | "), []byte(itoa(r.n.array)), moxierun.Lit(" | "), []byte(itoa(r.n.unsafeSites)), moxierun.Lit(" | "), []byte(itoa(r.n.runtimeSites)), moxierun.Lit(" | "), []byte(itoa(r.n.total())), moxierun.Lit(" |")}))
		} else {
			out(moxierun.ConcatN([][]byte{[]byte(padRight([]byte(r.path), width)), []byte(padLeft([]byte(itoa(r.n.tparam)), 7)), []byte(padLeft([]byte(itoa(r.n.iface)), 7)), []byte(padLeft([]byte(itoa(r.n.maps)), 7)), []byte(padLeft([]byte(itoa(r.n.array)), 7)), []byte(padLeft([]byte(itoa(r.n.unsafeSites)), 7)), []byte(padLeft([]byte(itoa(r.n.runtimeSites)), 8)), []byte(padLeft([]byte(itoa(r.n.total())), 7))}))
		}
	}
	if md {
		out(moxierun.ConcatN([][]byte{moxierun.Lit("| **TOTAL** | "), []byte(itoa(total.tparam)), moxierun.Lit(" | "), []byte(itoa(total.iface)), moxierun.Lit(" | "), []byte(itoa(total.maps)), moxierun.Lit(" | "), []byte(itoa(total.array)), moxierun.Lit(" | "), []byte(itoa(total.unsafeSites)), moxierun.Lit(" | "), []byte(itoa(total.runtimeSites)), moxierun.Lit(" | "), []byte(itoa(total.total())), moxierun.Lit(" |")}))
	} else {
		out(moxierun.ConcatN([][]byte{[]byte(padRight(moxierun.Lit("TOTAL"), width)), []byte(padLeft([]byte(itoa(total.tparam)), 7)), []byte(padLeft([]byte(itoa(total.iface)), 7)), []byte(padLeft([]byte(itoa(total.maps)), 7)), []byte(padLeft([]byte(itoa(total.array)), 7)), []byte(padLeft([]byte(itoa(total.unsafeSites)), 7)), []byte(padLeft([]byte(itoa(total.runtimeSites)), 8)), []byte(padLeft([]byte(itoa(total.total())), 7))}))
	}
}

func main() {
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-moxierun.Shutdown():
				return
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
				}
			}
		}
	}

	var paths [][]byte
	_ = paths
	gate := false
	_ = gate
	md := false
	_ = md
	got := false
	_ = got
	args := os.Args
	_ = args
	for i := int32(1); i < int32(int32(len(args))); i++ {
		a := []byte(args[i])
		_ = a
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-gate")) {
			gate = true
		} else if moxierun.BytesEqual([]byte(a), moxierun.Lit("-md")) {
			md = true
		} else if int32(len(a)) > 0 && a[0] == '-' {
			fail(moxierun.Concat(moxierun.Lit("unknown flag "), []byte(a)))
		} else {
			collect([]byte(a), &paths)
			got = true
		}
	}
	if !got {
		collect(moxierun.Lit("_mxc_stage4"), &paths)
	}
	if int32(len(paths)) == 0 {
		fail(moxierun.Lit("no .mx files found"))
	}
	var rows []row
	_ = rows
	var total tally
	_ = total
	for i := int32(0); i < int32(int32(len(paths))); i++ {
		var t tally
		_ = t
		scanFile([]byte(paths[i]), &t)
		rows = moxierun.Push(rows, row{[]byte(paths[i]), t})
		add(&total, t)
	}
	printTable(rows, total, md)
	if gate && total.total() > 0 {
		os.Exit(1)
	}
}

//mxtogo:generated stringer
func (v tally) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v row) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v lexer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v tok) String() string {
	return string(moxierun.Render(v))
}
