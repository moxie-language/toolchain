package bytes

import (
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type Replacer struct {
	done   bool
	r      replacer
	oldnew [][]byte
}

type replacer interface {
	Replace(s []byte) []byte
	WriteString(w io.Writer, s []byte) (n int32, err error)
}

func NewReplacer(oldnew ...[]byte) (rep *Replacer) {
	if int32(len(oldnew))%2 == 1 {
		moxierun.Fatal(moxierun.Lit("bytes.NewReplacer: odd argument count"))
	}
	return &Replacer{oldnew: moxierun.Push([][]byte(nil), oldnew...)}
}

func (r *Replacer) buildOnce() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Replacer).buildOnce called on nil"))
	}
	r.r = r.build()
	r.oldnew = nil
}

func (b *Replacer) build() (rp replacer) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Replacer).build called on nil"))
	}
	oldnew := b.oldnew
	_ = oldnew
	if int32(len(oldnew)) == 2 && int32(len(oldnew[0])) > 1 {
		return makeSingleStringReplacer(oldnew[0], oldnew[1])
	}
	allNewBytes := true
	_ = allNewBytes
	for i := int32(0); i < int32(len(oldnew)); i += 2 {
		if int32(len(oldnew[i])) != 1 {
			return makeGenericReplacer(oldnew)
		}
		if int32(len(oldnew[i+1])) != 1 {
			allNewBytes = false
		}
	}
	if allNewBytes {
		br := byteReplacer{r: make([]byte, 256)}
		_ = br
		for __moxie_i := range br.r {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			br.r[i] = byte(i)
		}

		for i := int32(int32(len(oldnew)) - 2); i >= 0; i -= 2 {
			o := oldnew[i][0]
			_ = o
			n := oldnew[i+1][0]
			_ = n
			br.r[o] = n
		}
		return &br
	}
	r := byteStringReplacer{replacements: make([][]byte, 256), present: make([]bool, 256), toReplace: make([][]byte, 0, int32(len(oldnew))/2)}
	_ = r

	for i := int32(int32(len(oldnew)) - 2); i >= 0; i -= 2 {
		o := oldnew[i][0]
		_ = o
		n := oldnew[i+1]
		_ = n

		if !r.present[o] {

			r.toReplace = moxierun.Push(r.toReplace, []byte([]byte{o}))
		}
		r.replacements[o] = []byte(n)
		r.present[o] = true
	}
	return &r
}

func (r *Replacer) Replace(s []byte) (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Replacer).Replace called on nil"))
	}
	if !r.done {
		r.done = true
		r.buildOnce()
	}
	return []byte(r.r.Replace(s))
}

func (r *Replacer) WriteString(w io.Writer, s []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Replacer).WriteString called on nil"))
	}
	if !r.done {
		r.done = true
		r.buildOnce()
	}
	return r.r.WriteString(w, s)
}

type trieNode struct {
	value    []byte
	priority int32
	prefix   []byte
	next     *trieNode
	table    []*trieNode
}

func trieAdd(t *trieNode, key []byte, val []byte, priority int32, r *genericReplacer) {
	if int32(len(key)) == 0 {
		if t.priority == 0 {
			t.value = val
			t.priority = priority
		}
		return
	}
	if int32(len(t.prefix)) != 0 {

		var n int32
		_ = n
		for ; n < int32(len(t.prefix)) && n < int32(len(key)); n++ {
			if t.prefix[n] != key[n] {
				break
			}
		}
		if n == int32(len(t.prefix)) {
			trieAdd(t.next, moxierun.Reslice(key, int32(n), int32(len(key))), val, priority, r)
		} else if n == 0 {

			var prefixNode *trieNode
			_ = prefixNode
			if int32(len(t.prefix)) == 1 {
				prefixNode = t.next
			} else {
				prefixNode = &trieNode{prefix: moxierun.Reslice(t.prefix, int32(1), int32(len(t.prefix))), next: t.next}
			}
			keyNode := &trieNode{}
			_ = keyNode
			t.table = make([]*trieNode, r.tableSize)
			t.table[r.mapping[t.prefix[0]]] = prefixNode
			t.table[r.mapping[key[0]]] = keyNode
			t.prefix = moxierun.Lit("")
			t.next = nil
			trieAdd(keyNode, moxierun.Reslice(key, int32(1), int32(len(key))), val, priority, r)
		} else {

			next := &trieNode{prefix: moxierun.Reslice(t.prefix, int32(n), int32(len(t.prefix))), next: t.next}
			_ = next
			t.prefix = moxierun.Resize(t.prefix, n)
			t.next = next
			trieAdd(next, moxierun.Reslice(key, int32(n), int32(len(key))), val, priority, r)
		}
	} else if t.table != nil {

		m := r.mapping[key[0]]
		_ = m
		if t.table[m] == nil {
			t.table[m] = &trieNode{}
		}
		trieAdd(t.table[m], moxierun.Reslice(key, int32(1), int32(len(key))), val, priority, r)
	} else {
		t.prefix = key
		t.next = &trieNode{}
		trieAdd(t.next, moxierun.Lit(""), val, priority, r)
	}
}

func hasPrefixAt(s []byte, ip int32, prefix []byte) (ok bool) {
	if int32(len(s))-ip < int32(len(prefix)) {
		return false
	}
	for k := int32(0); k < int32(len(prefix)); k++ {
		if s[ip+k] != prefix[k] {
			return false
		}
	}
	return true
}

func (r *genericReplacer) lookup(s []byte, ignoreRoot bool) (val []byte, keylen int32, found bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*genericReplacer).lookup called on nil"))
	}
	var bestPriority int32 = 0
	_ = bestPriority
	node := &r.root
	_ = node
	var n int32 = 0
	_ = n
	ip := int32(0)
	_ = ip
	for node != nil {
		if node.priority > bestPriority && !(ignoreRoot && node == &r.root) {
			bestPriority = node.priority
			val = node.value
			keylen = n
			found = true
		}
		if ip == int32(len(s)) {
			break
		}
		if node.table != nil {
			index := r.mapping[s[ip]]
			_ = index
			if int32(index) == r.tableSize {
				break
			}
			node = node.table[index]
			ip++
			n++
		} else if int32(len(node.prefix)) != 0 && hasPrefixAt(s, ip, node.prefix) {
			n += int32(len(node.prefix))
			ip += int32(len(node.prefix))
			node = node.next
		} else {
			break
		}
	}
	return val, keylen, found
}

type genericReplacer struct {
	root      trieNode
	tableSize int32
	mapping   []byte
}

func makeGenericReplacer(oldnew [][]byte) (rep *genericReplacer) {
	r := &genericReplacer{mapping: make([]byte, 256)}
	_ = r

	for i := int32(0); i < int32(len(oldnew)); i += 2 {
		key := oldnew[i]
		_ = key
		for j := int32(0); j < int32(len(key)); j++ {
			r.mapping[key[j]] = 1
		}
	}
	for _, b := range r.mapping {
		_ = b
		r.tableSize += int32(b)
	}
	var index byte
	_ = index
	for __moxie_i, b := range r.mapping {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		if b == 0 {
			r.mapping[i] = byte(r.tableSize)
		} else {
			r.mapping[i] = index
			index++
		}
	}

	r.root.table = make([]*trieNode, r.tableSize)
	for i := int32(0); i < int32(len(oldnew)); i += 2 {
		trieAdd(&r.root, oldnew[i], oldnew[i+1], int32(len(oldnew))-i, r)
	}
	return r
}

type stringWriter struct {
	w io.Writer
}

func (w *stringWriter) WriteString(s []byte) (n int32, rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*stringWriter).WriteString called on nil"))
	}
	return w.w.Write([]byte(s))
}

func getStringWriter(w io.Writer) (out io.StringWriter) {
	sw, ok := w.(io.StringWriter)
	_ = sw
	_ = ok
	if !ok {
		sw = &stringWriter{w}
	}
	return sw
}

func (r *genericReplacer) Replace(s []byte) (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*genericReplacer).Replace called on nil"))
	}
	var buf Buffer
	_ = buf
	r.WriteString(&buf, s)
	return []byte(buf.Bytes())
}

func (r *genericReplacer) WriteString(w io.Writer, s []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*genericReplacer).WriteString called on nil"))
	}
	sw := getStringWriter(w)
	_ = sw
	var last, wn int32
	_ = last
	_ = wn
	var prevMatchEmpty bool
	_ = prevMatchEmpty
	for i := int32(0); i <= int32(len(s)); {

		if i != int32(len(s)) && r.root.priority == 0 {
			index := int32(r.mapping[s[i]])
			_ = index
			if index == r.tableSize || r.root.table[index] == nil {
				i++
				continue
			}
		}

		val, keylen, match := r.lookup(moxierun.Reslice(s, int32(i), int32(len(s))), prevMatchEmpty)
		_ = val
		_ = keylen
		_ = match
		prevMatchEmpty = match && keylen == 0
		if match {
			wn, err = sw.WriteString(moxierun.Reslice(s, int32(last), int32(i)))
			n += wn
			if err != nil {
				return n, err
			}
			wn, err = sw.WriteString(val)
			n += wn
			if err != nil {
				return n, err
			}
			i += keylen
			last = i
			continue
		}
		i++
	}
	if last != int32(len(s)) {
		wn, err = sw.WriteString(moxierun.Reslice(s, int32(last), int32(len(s))))
		n += wn
	}
	return n, err
}

type singleStringReplacer struct {
	finder *stringFinder
	value  []byte
}

func makeSingleStringReplacer(pattern []byte, value []byte) (rep *singleStringReplacer) {
	return &singleStringReplacer{finder: makeStringFinder(pattern), value: value}
}

func (r *singleStringReplacer) Replace(s []byte) (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*singleStringReplacer).Replace called on nil"))
	}
	var buf Buffer
	_ = buf
	var (
		i       int32 = int32(0)
		matched       = false
	)
	_ = i
	_ = matched
	for {
		match := r.finder.next(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = match
		if match == -1 {
			break
		}
		matched = true
		buf.Grow(match + int32(len(r.value)))
		buf.WriteString(moxierun.Reslice(s, int32(i), int32(i+match)))
		buf.WriteString(r.value)
		i += match + int32(len(r.finder.pattern))
	}
	if !matched {
		return []byte(s)
	}
	buf.WriteString(moxierun.Reslice(s, int32(i), int32(len(s))))
	return []byte([]byte(buf.String()))
}

func (r *singleStringReplacer) WriteString(w io.Writer, s []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*singleStringReplacer).WriteString called on nil"))
	}
	sw := getStringWriter(w)
	_ = sw
	var i, wn int32
	_ = i
	_ = wn
	for {
		match := r.finder.next(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = match
		if match == -1 {
			break
		}
		wn, err = sw.WriteString(moxierun.Reslice(s, int32(i), int32(i+match)))
		n += wn
		if err != nil {
			return n, err
		}
		wn, err = sw.WriteString(r.value)
		n += wn
		if err != nil {
			return n, err
		}
		i += match + int32(len(r.finder.pattern))
	}
	wn, err = sw.WriteString(moxierun.Reslice(s, int32(i), int32(len(s))))
	n += wn
	return n, err
}

type byteReplacer struct {
	r []byte
}

func (r *byteReplacer) Replace(s []byte) (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*byteReplacer).Replace called on nil"))
	}
	var buf []byte
	_ = buf
	for i := int32(0); i < int32(len(s)); i++ {
		b := s[i]
		_ = b
		if r.r[b] != b {
			if moxierun.BytesEqual(buf, nil) {

				buf = Clone(s)
			}
			buf[i] = r.r[b]
		}
	}
	if moxierun.BytesEqual(buf, nil) {
		return []byte(s)
	}
	return []byte([]byte(buf))
}

func (r *byteReplacer) WriteString(w io.Writer, s []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*byteReplacer).WriteString called on nil"))
	}
	sw := getStringWriter(w)
	_ = sw
	var last int32 = 0
	_ = last
	for i := int32(0); i < int32(len(s)); i++ {
		b := s[i]
		_ = b
		if r.r[b] == b {
			continue
		}
		if last != i {
			wn, werr1 := sw.WriteString(moxierun.Reslice(s, int32(last), int32(i)))
			_ = wn
			_ = werr1
			n += wn
			if werr1 != nil {
				return n, werr1
			}
		}
		last = i + 1
		nw, werr2 := w.Write(moxierun.Reslice(r.r, int32(b), int32(int32(b)+1)))
		_ = nw
		_ = werr2
		n += nw
		if werr2 != nil {
			return n, werr2
		}
	}
	if last != int32(len(s)) {
		nw2, werr3 := sw.WriteString(moxierun.Reslice(s, int32(last), int32(len(s))))
		_ = nw2
		_ = werr3
		n += nw2
		if werr3 != nil {
			return n, werr3
		}
	}
	return n, nil
}

type byteStringReplacer struct {
	replacements [][]byte
	present      []bool
	toReplace    [][]byte
}

var countCutOff int32 = 8

func (r *byteStringReplacer) Replace(s []byte) (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*byteStringReplacer).Replace called on nil"))
	}
	var newSize int32 = int32(len(s))
	_ = newSize
	anyChanges := false
	_ = anyChanges

	if int32(len(r.toReplace))*countCutOff <= int32(len(s)) {
		for _, x := range r.toReplace {
			_ = x
			if c := Count(s, x); c != 0 {

				newSize += c * (int32(len(r.replacements[x[0]])) - 1)
				anyChanges = true
			}
		}
	} else {
		for i := int32(0); i < int32(len(s)); i++ {
			b := s[i]
			_ = b
			if r.present[b] {

				newSize += int32(len(r.replacements[b])) - 1
				anyChanges = true
			}
		}
	}
	if !anyChanges {
		return []byte(s)
	}
	buf := make([]byte, newSize)
	_ = buf
	var j int32 = 0
	_ = j
	for i := int32(0); i < int32(len(s)); i++ {
		b := s[i]
		_ = b
		if r.present[b] {
			j += mxutil.CopyAt(buf, j, r.replacements[b])
		} else {
			buf[j] = b
			j++
		}
	}
	return []byte([]byte(buf))
}

func (r *byteStringReplacer) WriteString(w io.Writer, s []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*byteStringReplacer).WriteString called on nil"))
	}
	sw := getStringWriter(w)
	_ = sw
	var last int32 = 0
	_ = last
	for i := int32(0); i < int32(len(s)); i++ {
		b := s[i]
		_ = b
		if !r.present[b] {
			continue
		}
		if last != i {
			wn, werr1 := sw.WriteString(moxierun.Reslice(s, int32(last), int32(i)))
			_ = wn
			_ = werr1
			n += wn
			if werr1 != nil {
				return n, werr1
			}
		}
		last = i + 1
		wn2, werr2 := w.Write(r.replacements[b])
		_ = wn2
		_ = werr2
		n += wn2
		if werr2 != nil {
			return n, werr2
		}
	}
	if last != int32(len(s)) {
		var nw int32
		_ = nw
		nw, err = sw.WriteString(moxierun.Reslice(s, int32(last), int32(len(s))))
		n += nw
	}
	return n, err
}

//mxtogo:generated stringer
func (v Replacer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v trieNode) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v genericReplacer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v stringWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v singleStringReplacer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v byteReplacer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v byteStringReplacer) String() string {
	return string(moxierun.Render(v))
}
