package pem

import (
	"moxieout/bytes"
	"moxieout/encoding/base64"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/slices"
)

type Block struct {
	Type    []byte
	Headers map[string][]byte
	Bytes   []byte
}

func getLine(data []byte) (line []byte, rest []byte, consumed int32) {
	i := bytes.IndexByte(data, '\n')
	_ = i
	var j int32
	_ = j
	if i < 0 {
		i = int32(len(data))
		j = i
	} else {
		j = i + 1
		if i > 0 && data[i-1] == '\r' {
			i--
		}
	}
	return []byte(bytes.TrimRight(moxierun.Reslice(data, int32(0), int32(i)), moxierun.Lit(" \t"))), []byte(moxierun.Reslice(data, int32(j), int32(len(data)))), j
}

func removeSpacesAndTabs(data []byte) (out []byte) {
	if !bytes.ContainsAny(data, moxierun.Lit(" \t")) {

		return []byte(data)
	}
	result := make([]byte, int32(len(data)))
	_ = result
	var n int32 = 0
	_ = n
	for _, b := range data {
		_ = b
		if b == ' ' || b == '\t' {
			continue
		}
		result[n] = b
		n++
	}
	return []byte(moxierun.Reslice(result, int32(0), int32(n)))
}

var pemStart = moxierun.Lit("\n-----BEGIN ")

var pemEnd = moxierun.Lit("\n-----END ")

var pemEndOfLine = moxierun.Lit("-----")

var colon = moxierun.Lit(":")

func Decode(data []byte) (p *Block, rest []byte) {

	rest = data
	for {

		endIndex := bytes.Index(rest, pemEnd)
		_ = endIndex
		if endIndex < 0 {
			return nil, []byte(data)
		}
		endTrailerIndex := endIndex + int32(len(pemEnd))
		_ = endTrailerIndex
		beginIndex := bytes.LastIndex(moxierun.Reslice(rest, int32(0), int32(endIndex)), moxierun.Reslice(pemStart, int32(1), int32(len(pemStart))))
		_ = beginIndex
		if beginIndex < 0 || beginIndex > 0 && rest[beginIndex-1] != '\n' {
			return nil, []byte(data)
		}
		rest = moxierun.Reslice(rest, int32(beginIndex+int32(len(pemStart))-1), int32(len(rest)))
		endIndex -= beginIndex + int32(len(pemStart)) - 1
		endTrailerIndex -= beginIndex + int32(len(pemStart)) - 1
		var typeLine []byte
		_ = typeLine
		var consumed int32
		_ = consumed
		typeLine, rest, consumed = getLine(rest)
		if !bytes.HasSuffix(typeLine, pemEndOfLine) {
			continue
		}
		endIndex -= consumed
		endTrailerIndex -= consumed
		typeLine = moxierun.Reslice(typeLine, int32(0), int32(int32(len(typeLine))-int32(len(pemEndOfLine))))
		p = &Block{Headers: map[string][]byte{}, Type: []byte(typeLine)}
		for {

			if int32(len(rest)) == 0 {
				return nil, []byte(data)
			}
			line, next, nb := getLine(rest)
			_ = line
			_ = next
			_ = nb
			key, val, ok := bytes.Cut(line, colon)
			_ = key
			_ = val
			_ = ok
			if !ok {
				break
			}

			key = bytes.TrimSpace(key)
			val = bytes.TrimSpace(val)
			p.Headers[string([]byte(key))] = []byte(val)
			rest = next
			endIndex -= nb
			endTrailerIndex -= nb
		}

		if int32(len(p.Headers)) > 0 && endIndex < 0 {
			continue
		}

		endTrailer := moxierun.Reslice(rest, int32(endTrailerIndex), int32(len(rest)))
		_ = endTrailer
		var endTrailerLen int32 = int32(len(typeLine)) + int32(len(pemEndOfLine))
		_ = endTrailerLen
		if int32(len(endTrailer)) < endTrailerLen {
			continue
		}
		restOfEndLine := moxierun.Reslice(endTrailer, int32(endTrailerLen), int32(len(endTrailer)))
		_ = restOfEndLine
		endTrailer = moxierun.Resize(endTrailer, endTrailerLen)
		if !bytes.HasPrefix(endTrailer, typeLine) || !bytes.HasSuffix(endTrailer, pemEndOfLine) {
			continue
		}

		if s, _, _ := getLine(restOfEndLine); int32(len(s)) != 0 {
			continue
		}
		p.Bytes = []byte{}
		if endIndex > 0 {
			base64Data := removeSpacesAndTabs(moxierun.Reslice(rest, int32(0), int32(endIndex)))
			_ = base64Data
			p.Bytes = make([]byte, func() int32 {
				__moxie_recv := base64.StdEncoding()
				_ = __moxie_recv
				return __moxie_recv.DecodedLen(int32(len(base64Data)))
			}())
			n, err := func() (int32, error) {
				__moxie_recv := base64.StdEncoding()
				_ = __moxie_recv
				return __moxie_recv.Decode(p.Bytes, base64Data)
			}()
			_ = n
			_ = err
			if err != nil {
				continue
			}
			p.Bytes = moxierun.Resize(p.Bytes, n)
		}

		_, rest, _ = getLine(moxierun.Reslice(rest, int32(endIndex+int32(len(pemEnd))-1), int32(len(rest))))
		return p, []byte(rest)
	}
	panic("moxie: unreachable")
}

var pemLineLength int32 = 64

type lineBreaker struct {
	line []byte
	used int32
	out  io.Writer
}

var nl = moxierun.Lit("\n")

func (l *lineBreaker) Write(b []byte) (n int32, err error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: pem.(*lineBreaker).Write called on nil"))
	}
	if l.used+int32(len(b)) < pemLineLength {
		mxutil.CopyAt(l.line, l.used, b)
		l.used += int32(len(b))
		return int32(len(b)), nil
	}
	n, err = l.out.Write(moxierun.Reslice(l.line, int32(0), int32(l.used)))
	if err != nil {
		return n, err
	}
	var excess int32 = pemLineLength - l.used
	_ = excess
	l.used = 0
	n, err = l.out.Write(moxierun.Reslice(b, int32(0), int32(excess)))
	if err != nil {
		return n, err
	}
	n, err = l.out.Write(nl)
	if err != nil {
		return n, err
	}
	return l.Write(moxierun.Reslice(b, int32(excess), int32(len(b))))
}

func (l *lineBreaker) Close() (err error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: pem.(*lineBreaker).Close called on nil"))
	}
	if l.used > 0 {
		_, err = l.out.Write(moxierun.Reslice(l.line, int32(0), int32(l.used)))
		if err != nil {
			return
		}
		_, err = l.out.Write(nl)
	}
	return
}

func writeHeader(out io.Writer, k []byte, v []byte) (werr error) {
	_, err := out.Write([]byte(moxierun.ConcatN([][]byte{[]byte(k), moxierun.Lit(": "), []byte(v), moxierun.Lit("\n")})))
	_ = err
	return err
}

func Encode(out io.Writer, b *Block) (eerr error) {
	for _, k := range moxierun.SortedKeys(b.Headers) {
		_ = k
		if bytes.Contains([]byte(k), moxierun.Lit(":")) {
			return errors.New(moxierun.Lit("pem: cannot encode a header key that contains a colon"))
		}
	}

	if _, err := out.Write(moxierun.Reslice(pemStart, int32(1), int32(len(pemStart)))); err != nil {
		return err
	}
	if _, err := out.Write([]byte(moxierun.Concat([]byte(b.Type), moxierun.Lit("-----\n")))); err != nil {
		return err
	}
	if int32(len(b.Headers)) > 0 {
		var procType = moxierun.Lit("Proc-Type")
		_ = procType
		h := make([][]byte, 0, int32(len(b.Headers)))
		_ = h
		hasProcType := false
		_ = hasProcType
		for _, k := range moxierun.SortedKeys(b.Headers) {
			_ = k
			if moxierun.BytesEqual([]byte(k), procType) {
				hasProcType = true
				continue
			}
			h = moxierun.Push(h, []byte(k))
		}

		if hasProcType {
			if err := writeHeader(out, procType, b.Headers[string(procType)]); err != nil {
				return err
			}
		}

		slices.SortFunc(h, bytes.Compare)
		for _, k := range h {
			_ = k
			if err := writeHeader(out, k, b.Headers[string(k)]); err != nil {
				return err
			}
		}
		if _, err := out.Write(nl); err != nil {
			return err
		}
	}
	var breaker lineBreaker
	_ = breaker
	breaker.line = make([]byte, pemLineLength)
	breaker.out = out
	b64 := base64.NewEncoder(base64.StdEncoding(), &breaker)
	_ = b64
	if _, err := b64.Write(b.Bytes); err != nil {
		return err
	}
	b64.Close()
	breaker.Close()
	if _, err := out.Write(moxierun.Reslice(pemEnd, int32(1), int32(len(pemEnd)))); err != nil {
		return err
	}
	_, werr := out.Write([]byte(moxierun.Concat([]byte(b.Type), moxierun.Lit("-----\n"))))
	_ = werr
	return werr
}

func EncodeToMemory(b *Block) (out []byte) {
	var buf bytes.Buffer
	_ = buf
	if err := Encode(&buf, b); err != nil {
		return nil
	}
	return []byte(buf.Bytes())
}

//mxtogo:generated stringer
func (v Block) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v lineBreaker) String() string {
	return string(moxierun.Render(v))
}
