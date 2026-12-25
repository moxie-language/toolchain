package net

import (
	"moxieout/internal/bytealg"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/time"
)

type parseFile struct {
	file  *os.File
	data  []byte
	atEOF bool
}

func (f *parseFile) close() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*parseFile).close called on nil"))
	}
	f.file.Close()
}

func (f *parseFile) getLineFromData() (s []byte, ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*parseFile).getLineFromData called on nil"))
	}
	data := f.data
	_ = data
	var i int32 = 0
	_ = i

	var n int32
	_ = n
	for i = 0; i < int32(len(data)); i++ {
		if data[i] == '\n' {
			s = moxierun.Reslice(data, int32(0), int32(i))
			ok = true

			i++
			n = int32(len(data)) - i
			mxutil.CopyFrom(data, data, i)
			f.data = moxierun.Reslice(data, int32(0), int32(n))
			return s, ok
		}
	}
	if f.atEOF && int32(len(f.data)) > 0 {

		s = data
		f.data = moxierun.Reslice(f.data, int32(0), int32(0))
		ok = true
	}
	return s, ok
}

func (f *parseFile) readLine() (s []byte, ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*parseFile).readLine called on nil"))
	}
	if s, ok = f.getLineFromData(); ok {
		return s, ok
	}
	if int32(len(f.data)) < int32(cap(f.data)) {
		var ln int32 = int32(len(f.data))
		_ = ln

		n, err := io.ReadFullIntoN(f.file, moxierun.Resize(f.data, int32(cap(f.data))), ln, int32(cap(f.data))-ln)
		_ = n
		_ = err
		if n >= 0 {
			f.data = moxierun.Reslice(f.data, int32(0), int32(ln+n))
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			f.atEOF = true
		}
	}
	s, ok = f.getLineFromData()
	return s, ok
}

func (f *parseFile) stat() (mtime time.Time, size int64, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*parseFile).stat called on nil"))
	}
	st, err := f.file.Stat()
	_ = st
	_ = err
	if err != nil {
		return time.Time{}, 0, err
	}
	return st.ModTime(), st.Size(), nil
}

func open(name []byte) (rparseFile *parseFile, rerr error) {
	fd, err := os.Open(name)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return &parseFile{fd, make([]byte, 0, 64*1024), false}, nil
}

func stat(name []byte) (mtime time.Time, size int64, err error) {
	st, err := os.Stat(name)
	_ = st
	_ = err
	if err != nil {
		return time.Time{}, 0, err
	}
	return st.ModTime(), st.Size(), nil
}

func countAnyByte(s []byte, t []byte) (rn int32) {
	var n int32 = 0
	_ = n
	for i := int32(0); i < int32(len(s)); i++ {
		if bytealg.IndexByteString([]byte(t), s[i]) >= 0 {
			n++
		}
	}
	return n
}

func splitAtBytes(s []byte, t []byte) (rbyte [][]byte) {
	a := make([][]byte, 1+countAnyByte(s, t))
	_ = a
	var n int32 = 0
	_ = n
	var last int32 = 0
	_ = last
	for i := int32(0); i < int32(len(s)); i++ {
		if bytealg.IndexByteString([]byte(t), s[i]) >= 0 {
			if last < i {
				a[n] = []byte(s[last:i])
				n++
			}
			last = i + 1
		}
	}
	if last < int32(len(s)) {
		a[n] = []byte(s[last:])
		n++
	}
	return moxierun.Reslice(a, int32(0), int32(n))
}

func getFields(s []byte) (rbyte [][]byte) { return splitAtBytes(s, moxierun.Lit(" \r\t\n")) }

var big int32 = 0xFFFFFF

func dtoi(s []byte) (n int32, i int32, ok bool) {
	n = 0
	for i = 0; i < int32(len(s)) && '0' <= s[i] && s[i] <= '9'; i++ {
		n = n*10 + int32(s[i]-'0')
		if n >= big {
			return big, i, false
		}
	}
	if i == 0 {
		return 0, 0, false
	}
	return n, i, true
}

func xtoi(s []byte) (n int32, i int32, ok bool) {
	n = 0
	for i = 0; i < int32(len(s)); i++ {
		if '0' <= s[i] && s[i] <= '9' {
			n *= 16
			n += int32(s[i] - '0')
		} else if 'a' <= s[i] && s[i] <= 'f' {
			n *= 16
			n += int32(s[i]-'a') + 10
		} else if 'A' <= s[i] && s[i] <= 'F' {
			n *= 16
			n += int32(s[i]-'A') + 10
		} else {
			break
		}
		if n >= big {
			return 0, i, false
		}
	}
	if i == 0 {
		return 0, i, false
	}
	return n, i, true
}

func xtoi2(s []byte, e byte) (rn byte, rok bool) {
	if int32(len(s)) > 2 && s[2] != e {
		return 0, false
	}
	n, ei, ok := xtoi(s[:2])
	_ = n
	_ = ei
	_ = ok
	return byte(n), ok && ei == 2
}

func hasUpperCase(s []byte) (rok bool) {
	for i := range s {
		_ = i
		if 'A' <= s[i] && s[i] <= 'Z' {
			return true
		}
	}
	return false
}

func lowerASCIIBytes(x []byte) {
	for __moxie_i, b := range x {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		if 'A' <= b && b <= 'Z' {
			x[i] += 'a' - 'A'
		}
	}
}

func lowerASCII(b byte) (rn byte) {
	if 'A' <= b && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func trimSpace(x []byte) (rs []byte) {

	ip := int32(0)
	_ = ip
	for ip < int32(len(x)) && isSpace(x[ip]) {
		ip++
	}
	if ip > 0 {
		x = []byte(x[ip:])
	}
	for int32(len(x)) > 0 && isSpace(x[int32(len(x))-1]) {
		x = []byte(moxierun.Resize(x, int32(len(x))-1))
	}
	return []byte(x)
}

func isSpace(b byte) (rok bool) {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func removeComment(line []byte) (rs []byte) {
	if i := bytealg.IndexByteString([]byte(line), '#'); i != -1 {
		return []byte(line[:i])
	}
	return []byte(line)
}

type fieldSink interface {
	add(field []byte) (err error)
}

func foreachField(x []byte, sink fieldSink) (rerr error) {
	x = []byte(trimSpace(x))
	for int32(len(x)) > 0 {
		sp := bytealg.IndexByteString([]byte(x), ' ')
		_ = sp
		if sp == -1 {
			return sink.add(x)
		}
		if field := []byte(trimSpace(x[:sp])); int32(len(field)) > 0 {
			if err := sink.add(field); err != nil {
				return err
			}
		}
		x = []byte(trimSpace(x[sp+1:]))
	}
	return nil
}

func stringsHasSuffixFold(s []byte, suffix []byte) (rok bool) {
	return int32(len(s)) >= int32(len(suffix)) && stringsEqualFold(s[int32(len(s))-int32(len(suffix)):], suffix)
}

func stringsEqualFold(s []byte, t []byte) (rok bool) {
	if int32(len(s)) != int32(len(t)) {
		return false
	}
	for i := int32(0); i < int32(len(s)); i++ {
		if lowerASCII(s[i]) != lowerASCII(t[i]) {
			return false
		}
	}
	return true
}

//mxtogo:generated stringer
func (v parseFile) String() string {
	return string(moxierun.Render(v))
}
