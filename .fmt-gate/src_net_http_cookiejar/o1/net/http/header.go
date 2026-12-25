package http

import (
	"moxieout/bytes"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/net/http/httptrace"
	"moxieout/net/http/internal/ascii"
	"moxieout/net/textproto"
	"moxieout/slices"
	"moxieout/time"

	"moxieout/x/net/http/httpguts"
)

type Header map[string][][]byte

func (h *Header) Add(key []byte, value []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Header).Add called on nil"))
	}
	ck := []byte(textproto.CanonicalMIMEHeaderKey([]byte(key)))
	_ = ck
	(*h)[string(ck)] = moxierun.Push((*h)[string(ck)], []byte(value))
}

func (h *Header) Set(key []byte, value []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Header).Set called on nil"))
	}
	(*h)[string(textproto.CanonicalMIMEHeaderKey([]byte(key)))] = [][]byte{[]byte(value)}
}

func (h *Header) Get(key []byte) (rs []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Header).Get called on nil"))
	}
	if *h == nil {
		return moxierun.Lit("")
	}
	v := (*h)[string(textproto.CanonicalMIMEHeaderKey([]byte(key)))]
	_ = v
	if int32(len(v)) == 0 {
		return moxierun.Lit("")
	}
	return []byte(v[0])
}

func (h *Header) Values(key []byte) (rbyte [][]byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Header).Values called on nil"))
	}
	if *h == nil {
		return nil
	}
	return (*h)[string(textproto.CanonicalMIMEHeaderKey([]byte(key)))]
}

func headerGet(h Header, key []byte) (rs []byte) {
	if v := h[string(key)]; int32(len(v)) > 0 {
		return []byte(v[0])
	}
	return moxierun.Lit("")
}

func headerHas(h Header, key []byte) (rok bool) {
	_, ok := h[string(key)]
	_ = ok
	return ok
}

func (h *Header) Del(key []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Header).Del called on nil"))
	}
	delete(*h, string(textproto.CanonicalMIMEHeaderKey([]byte(key))))
}

func (h *Header) Write(w io.Writer) (rerr error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Header).Write called on nil"))
	}
	return headerWrite(*h, w, nil)
}

func headerWrite(h Header, w io.Writer, trace *httptrace.ClientTrace) (rerr error) {
	return headerWriteSubset(h, w, nil, trace)
}

func (h *Header) Clone() (rheader Header) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Header).Clone called on nil"))
	}
	if *h == nil {
		return nil
	}
	var nv int32 = 0
	_ = nv
	for _, __moxie_key := range moxierun.SortedKeys(*h) {
		_ = __moxie_key
		vv := (*h)[__moxie_key]
		_ = vv
		nv += int32(len(vv))
	}
	sv := make([][]byte, nv)
	_ = sv
	h2 := Header{}
	_ = h2
	for _, k := range moxierun.SortedKeys(*h) {
		_ = k
		vv := (*h)[k]
		_ = vv
		if vv == nil {

			h2[string(k)] = nil
			continue
		}
		var n int32 = int32(copy(sv, vv))
		_ = n
		h2[string(k)] = moxierun.Reslice3(sv, int32(0), int32(n), int32(n))
		sv = moxierun.Reslice(sv, int32(n), int32(len(sv)))
	}

	return h2
}

func _timeFormats() (rbyte [][]byte) {
	return [][]byte{TimeFormat, time.RFC850, time.ANSIC}
}

func ParseTime(text []byte) (t time.Time, err error) {
	for _, layout := range _timeFormats() {
		_ = layout
		t, err = time.Parse(layout, text)
		if err == nil {
			return t, err
		}
	}
	return t, err
}

func newlineToSpace() (rreplacer *bytes.Replacer) {
	return bytes.NewReplacer(moxierun.Lit("\n"), moxierun.Lit(" "), moxierun.Lit("\r"), moxierun.Lit(" "))
}

type stringWriter struct {
	w io.Writer
}

func (w *stringWriter) WriteString(s []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*stringWriter).WriteString called on nil"))
	}
	return w.w.Write([]byte(s))
}

type keyValues struct {
	key    []byte
	values [][]byte
}

type headerSorter struct {
	kvs []keyValues
}

func headerSortedKeyValues(h Header, exclude map[string]bool) (kvs []keyValues, hs *headerSorter) {
	hs = &headerSorter{}
	if int32(cap(hs.kvs)) < int32(len(h)) {
		hs.kvs = make([]keyValues, 0, int32(len(h)))
	}
	kvs = moxierun.Resize(hs.kvs, 0)
	for _, k := range moxierun.SortedKeys(h) {
		_ = k
		vv := h[k]
		_ = vv
		if !exclude[string(k)] {
			kvs = moxierun.Push(kvs, keyValues{[]byte(k), vv})
		}
	}

	hs.kvs = kvs
	slices.SortFunc(hs.kvs, func(a keyValues, b keyValues) int32 {
		return bytes.Compare([]byte(a.key), []byte(b.key))
	})
	return moxierun.Clone(kvs), hs
}

func (h *Header) WriteSubset(w io.Writer, exclude map[string]bool) (rerr error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Header).WriteSubset called on nil"))
	}
	return headerWriteSubset(*h, w, exclude, nil)
}

func headerWriteSubset(h Header, w io.Writer, exclude map[string]bool, trace *httptrace.ClientTrace) (rerr error) {
	ws, ok := w.(io.StringWriter)
	_ = ws
	_ = ok
	if !ok {
		ws = func() io.StringWriter {
			__moxie_iface_tmp := stringWriter{w}
			return &__moxie_iface_tmp
		}()
	}
	kvs, sorter := headerSortedKeyValues(h, exclude)
	_ = kvs
	_ = sorter
	_ = sorter
	var formattedVals [][]byte
	_ = formattedVals
	for _, kv := range kvs {
		_ = kv
		if !httpguts.ValidHeaderFieldName([]byte(kv.key)) {

			continue
		}
		for _, v := range kv.values {
			_ = v
			v = func() []byte {
				__moxie_recv := newlineToSpace()
				_ = __moxie_recv
				return __moxie_recv.Replace(v)
			}()
			v = textproto.TrimString(v)
			for _, s := range [][]byte{[]byte(kv.key), moxierun.Lit(": "), v, moxierun.Lit("\r\n")} {
				_ = s
				if _, err := ws.WriteString(s); err != nil {
					return err
				}
			}
			if trace != nil {
				formattedVals = moxierun.Push(formattedVals, v)
			}
		}
		if trace != nil {
			httptrace.WroteHeaderField(trace, []byte(kv.key), formattedVals)
			formattedVals = nil
		}
	}
	return nil
}

func CanonicalHeaderKey(s []byte) (rs []byte) {
	return []byte(textproto.CanonicalMIMEHeaderKey([]byte(s)))
}

func hasToken(v []byte, token []byte) (rok bool) {
	if int32(len(token)) > int32(len(v)) || int32(len(token)) == 0 {
		return false
	}
	if moxierun.BytesEqual([]byte(v), []byte(token)) {
		return true
	}
	for sp := int32(0); sp <= int32(len(v))-int32(len(token)); sp++ {

		if b := v[sp]; b != token[0] && b|0x20 != token[0] {
			continue
		}

		if sp > 0 && !isTokenBoundary(v[sp-1]) {
			continue
		}

		if endPos := int32(sp + int32(len(token))); endPos != int32(len(v)) && !isTokenBoundary(v[endPos]) {
			continue
		}
		if ascii.EqualFold([]byte(v[sp:sp+int32(len(token))]), []byte(token)) {
			return true
		}
	}
	return false
}

func isTokenBoundary(b byte) (rok bool) {
	return b == ' ' || b == ',' || b == '\t'
}

//mxtogo:generated stringer
func (v stringWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v keyValues) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v headerSorter) String() string {
	return string(moxierun.Render(v))
}
