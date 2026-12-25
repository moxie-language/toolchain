package mime

import (
	"moxieout/bytes"
	"moxieout/encoding/base64"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/unicode"
	"moxieout/unicode/utf8"
)

type WordEncoder byte

var BEncoding WordEncoder = 'b'

var QEncoding WordEncoder = 'q'

func (e WordEncoder) Encode(charset []byte, s []byte) (rs []byte) {
	if !needsEncoding([]byte(s)) {
		return []byte(s)
	}
	return []byte(e.encodeWord([]byte(charset), []byte(s)))
}

func needsEncoding(s []byte) (rok bool) {
	for _, b := range s {
		_ = b
		if (b < ' ' || b > '~') && b != '\t' {
			return true
		}
	}
	return false
}

func (e WordEncoder) encodeWord(charset []byte, s []byte) (rs []byte) {
	var buf bytes.Buffer
	_ = buf

	buf.Grow(48)
	e.openWord(&buf, []byte(charset))
	if e == BEncoding {
		e.bEncode(&buf, []byte(charset), []byte(s))
	} else {
		e.qEncode(&buf, []byte(charset), []byte(s))
	}
	closeWord(&buf)
	return []byte(buf.String())
}

var maxEncodedWordLen int32 = 75

var maxContentLen int32 = maxEncodedWordLen - int32(len(moxierun.Lit("=?UTF-8?q?"))) - int32(len(moxierun.Lit("?=")))

func _maxBase64Len() (rn int32) {
	return func() int32 {
		__moxie_recv := base64.StdEncoding()
		_ = __moxie_recv
		return __moxie_recv.DecodedLen(maxContentLen)
	}()
}

func (e WordEncoder) bEncode(buf *bytes.Buffer, charset []byte, s []byte) {
	w := base64.NewEncoder(base64.StdEncoding(), buf)
	_ = w

	if !isUTF8([]byte(charset)) || func() int32 {
		__moxie_recv := base64.StdEncoding()
		_ = __moxie_recv
		return __moxie_recv.EncodedLen(int32(len(s)))
	}() <= maxContentLen {
		io.WriteString(w, []byte(s))
		w.Close()
		return
	}
	var currentLen, last, runeLen int32
	_ = currentLen
	_ = last
	_ = runeLen
	for i := int32(0); i < int32(len(s)); i += runeLen {

		_, runeLen = utf8.DecodeRuneInString([]byte(s[i:]))
		if currentLen+runeLen <= _maxBase64Len() {
			currentLen += runeLen
		} else {
			io.WriteString(w, []byte(s[last:i]))
			w.Close()
			e.splitWord(buf, []byte(charset))
			last = i
			currentLen = runeLen
		}
	}
	io.WriteString(w, []byte(s[last:]))
	w.Close()
}

func (e WordEncoder) qEncode(buf *bytes.Buffer, charset []byte, s []byte) {

	if !isUTF8([]byte(charset)) {
		writeQString(buf, []byte(s))
		return
	}
	var currentLen, runeLen int32
	_ = currentLen
	_ = runeLen
	for i := int32(0); i < int32(len(s)); i += runeLen {
		b := s[i]
		_ = b

		var encLen int32
		_ = encLen
		if b >= ' ' && b <= '~' && b != '=' && b != '?' && b != '_' {
			runeLen, encLen = 1, 1
		} else {
			_, runeLen = utf8.DecodeRuneInString([]byte(s[i:]))
			encLen = 3 * runeLen
		}
		if currentLen+encLen > maxContentLen {
			e.splitWord(buf, []byte(charset))
			currentLen = 0
		}
		writeQString(buf, []byte(s[i:i+runeLen]))
		currentLen += encLen
	}
}

func writeQString(buf *bytes.Buffer, s []byte) {
	for i := int32(0); i < int32(len(s)); i++ {
		switch b := s[i]; {
		case b == ' ':
			buf.WriteByte('_')
		case b >= '!' && b <= '~' && b != '=' && b != '?' && b != '_':
			buf.WriteByte(b)
		default:
			buf.WriteByte('=')
			buf.WriteByte(upperhex[b>>4])
			buf.WriteByte(upperhex[b&0x0f])
		}
	}
}

func (e WordEncoder) openWord(buf *bytes.Buffer, charset []byte) {
	buf.WriteString(moxierun.Lit("=?"))
	buf.WriteString([]byte(charset))
	buf.WriteByte('?')
	buf.WriteByte(byte(e))
	buf.WriteByte('?')
}

func closeWord(buf *bytes.Buffer) { buf.WriteString(moxierun.Lit("?=")) }

func (e WordEncoder) splitWord(buf *bytes.Buffer, charset []byte) {
	closeWord(buf)
	buf.WriteByte(' ')
	e.openWord(buf, []byte(charset))
}

func isUTF8(charset []byte) (rok bool) {
	return bytes.EqualFold([]byte(charset), moxierun.Lit("UTF-8"))
}

var upperhex = moxierun.Lit("0123456789ABCDEF")

type WordDecoder struct {
	CharsetReader func(charset []byte, input io.Reader) (io.Reader, error)
}

func (d *WordDecoder) Decode(word []byte) (rs []byte, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mime.(*WordDecoder).Decode called on nil"))
	}

	if int32(len(word)) < 8 || !bytes.HasPrefix([]byte(word), moxierun.Lit("=?")) || !bytes.HasSuffix([]byte(word), moxierun.Lit("?=")) || bytes.Count([]byte(word), moxierun.Lit("?")) != 4 {
		return moxierun.Lit(""), errInvalidWord
	}
	word = []byte(word[2 : int32(len(word))-2])

	charset, text, _ := bytes.Cut([]byte(word), moxierun.Lit("?"))
	_ = charset
	_ = text
	if int32(len(charset)) == 0 {
		return moxierun.Lit(""), errInvalidWord
	}
	encoding, text, _ := bytes.Cut(text, moxierun.Lit("?"))
	_ = encoding
	_ = text
	if int32(len(encoding)) != 1 {
		return moxierun.Lit(""), errInvalidWord
	}
	content, err := decode(encoding[0], text)
	_ = content
	_ = err
	if err != nil {
		return moxierun.Lit(""), err
	}
	var buf bytes.Buffer
	_ = buf
	if verr := d.convert(&buf, charset, content); verr != nil {
		return moxierun.Lit(""), verr
	}
	return []byte(buf.String()), nil
}

func (d *WordDecoder) DecodeHeader(header []byte) (rs []byte, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mime.(*WordDecoder).DecodeHeader called on nil"))
	}

	i := bytes.Index([]byte(header), moxierun.Lit("=?"))
	_ = i
	if i == -1 {
		return []byte(header), nil
	}
	var buf bytes.Buffer
	_ = buf
	buf.WriteString([]byte(header[:i]))
	header = []byte(header[i:])
	betweenWords := false
	_ = betweenWords
	for {
		start := bytes.Index([]byte(header), moxierun.Lit("=?"))
		_ = start
		if start == -1 {
			break
		}
		cur := start + int32(len(moxierun.Lit("=?")))
		_ = cur
		qi := bytes.Index([]byte(header[cur:]), moxierun.Lit("?"))
		_ = qi
		if qi == -1 {
			break
		}
		charset := []byte(header[cur : cur+qi])
		_ = charset
		cur += qi + int32(len(moxierun.Lit("?")))
		if int32(len(header)) < cur+int32(len(moxierun.Lit("Q??="))) {
			break
		}
		encoding := header[cur]
		_ = encoding
		cur++
		if header[cur] != '?' {
			break
		}
		cur++
		j := bytes.Index([]byte(header[cur:]), moxierun.Lit("?="))
		_ = j
		if j == -1 {
			break
		}
		text := []byte(header[cur : cur+j])
		_ = text
		end := cur + j + int32(len(moxierun.Lit("?=")))
		_ = end
		content, err := decode(encoding, []byte(text))
		_ = content
		_ = err
		if err != nil {

			betweenWords = false
			buf.WriteString([]byte(header[:end]))
			header = []byte(header[end:])
			continue
		}

		if start > 0 && (!betweenWords || hasNonWhitespace([]byte(header[:start]))) {
			buf.WriteString([]byte(header[:start]))
		}
		if cerr := d.convert(&buf, []byte(charset), content); cerr != nil {
			return moxierun.Lit(""), cerr
		}
		header = []byte(header[end:])
		betweenWords = true
	}
	if int32(len(header)) > 0 {
		buf.WriteString([]byte(header))
	}
	return []byte(buf.String()), nil
}

func decode(encoding byte, text []byte) (rb []byte, rerr error) {
	switch encoding {
	case 'B', 'b':
		return func() ([]byte, error) {
			__moxie_recv := base64.StdEncoding()
			_ = __moxie_recv
			return __moxie_recv.DecodeString([]byte(text))
		}()
	case 'Q', 'q':
		return qDecode([]byte(text))
	default:
		return nil, errInvalidWord
	}
	panic("moxie: unreachable")
}

func (d *WordDecoder) convert(buf *bytes.Buffer, charset []byte, content []byte) (rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mime.(*WordDecoder).convert called on nil"))
	}
	switch {
	case bytes.EqualFold(moxierun.Lit("utf-8"), []byte(charset)):
		buf.Write(content)
	case bytes.EqualFold(moxierun.Lit("iso-8859-1"), []byte(charset)):
		for _, c := range content {
			_ = c
			buf.WriteRune(rune(c))
		}
	case bytes.EqualFold(moxierun.Lit("us-ascii"), []byte(charset)):
		for _, c := range content {
			_ = c
			if c >= utf8.RuneSelf {
				buf.WriteRune(unicode.ReplacementChar)
			} else {
				buf.WriteByte(c)
			}
		}
	default:
		if d.CharsetReader == nil {
			return fmt.Errorf(moxierun.Lit("mime: unhandled charset %q"), charset)
		}
		r, err := d.CharsetReader(bytes.ToLower([]byte(charset)), bytes.NewReader(content))
		if err != nil {
			return err
		}
		if _, err = io.Copy(buf, r); err != nil {
			return err
		}
	}
	return nil
}

func hasNonWhitespace(s []byte) (rok bool) {
	for _, b := range s {
		_ = b
		switch b {

		case ' ', '\t', '\n', '\r':
		default:
			return true
		}
	}
	return false
}

func qDecode(s []byte) (rb []byte, rerr error) {
	dec := make([]byte, int32(len(s)))
	_ = dec
	var n int32 = 0
	_ = n
	for i := int32(0); i < int32(len(s)); i++ {
		switch c := s[i]; {
		case c == '_':
			dec[n] = ' '
		case c == '=':
			if i+2 >= int32(len(s)) {
				return nil, errInvalidWord
			}
			b, err := readHexByte(s[i+1], s[i+2])
			if err != nil {
				return nil, err
			}
			dec[n] = b
			i += 2
		case (c <= '~' && c >= ' ') || c == '\n' || c == '\r' || c == '\t':
			dec[n] = c
		default:
			return nil, errInvalidWord
		}
		n++
	}
	return []byte(moxierun.Reslice(dec, int32(0), int32(n))), nil
}

func readHexByte(a byte, b byte) (rn byte, rerr error) {
	var hb, lb byte
	_ = hb
	_ = lb
	var err error
	_ = err
	if hb, err = fromHex(a); err != nil {
		return 0, err
	}
	if lb, err = fromHex(b); err != nil {
		return 0, err
	}
	return hb<<4 | lb, nil
}

func fromHex(b byte) (rn byte, rerr error) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', nil
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, nil

	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, nil
	}
	return 0, fmt.Errorf(moxierun.Lit("mime: invalid hex byte %#02x"), b)
}

//mxtogo:generated stringer
func (v WordDecoder) String() string {
	return string(moxierun.Render(v))
}
