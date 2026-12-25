package mxutil

import (
	"moxieout/moxierun"
	"unsafe"

	"moxieout/moxielang.dev/pkg/mxregexp"
)

//export write

//export mxc_readfile

//export mxc_filesize

//export mxc_getenv

//export mxc_listdir

//export mxc_writefile

//export mxc_mkdir

type ImportSeg struct {
	OutStart int32
	Specs    [][]byte
}

type targetConfig struct {
	os   []byte
	arch []byte
	segs []ImportSeg
}

func (c *targetConfig) setTarget(os []byte, arch []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*targetConfig).setTarget called on nil"))
	}
	c.os = []byte(os)
	c.arch = []byte(arch)
}

func (c *targetConfig) appendSeg(seg ImportSeg) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*targetConfig).appendSeg called on nil"))
	}

	growImportSegs(&c.segs, seg)
}

func (c *targetConfig) resetSegs() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*targetConfig).resetSegs called on nil"))
	}
	c.segs = make([]ImportSeg, 0)
}

type allocSiteTable struct {
	pat   []byte
	fns   [][]byte
	match []int8
	seq   []int32
	names [][]byte
}

func (t *allocSiteTable) reset(pat []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*allocSiteTable).reset called on nil"))
	}
	t.pat = []byte(copyString([]byte(pat)))
	t.fns = nil
	t.match = nil
	t.seq = nil
	t.names = make([][]byte, 0)
}

func (t *allocSiteTable) slot(fn []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*allocSiteTable).slot called on nil"))
	}
	for i = 0; i < int32(int32(len(t.fns))); i++ {
		if moxierun.BytesEqual([]byte(t.fns[i]), []byte(fn)) {
			return i
		}
	}
	growStrings(&t.fns, []byte(fn))
	growI8s(&t.match, int8(-1))
	growI32s(&t.seq, int32(0))
	return int32(int32(len(t.fns))) - 1
}

func (t *allocSiteTable) add(fn []byte) (id int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*allocSiteTable).add called on nil"))
	}
	key := []byte(copyString([]byte(fn)))
	_ = key
	i := t.slot([]byte(key))
	_ = i
	if t.match[i] < 0 {
		r, _ := mxregexp.Match([]byte(t.pat), []byte(key))
		_ = r
		if r {
			t.match[i] = 1
		} else {
			t.match[i] = 0
		}
	}
	if t.match[i] == 0 {
		return -1
	}
	seq := t.seq[i]
	_ = seq
	t.seq[i] = seq + 1
	id = int32(int32(len(t.names)))

	growStrings(&t.names, moxierun.ConcatN([][]byte{[]byte(key), moxierun.Lit("@"), []byte(itoa32(seq))}))
	return id
}

func copyString(s []byte) (r []byte) {
	b := make([]byte, int32(len(s)))
	_ = b
	copy(b, s)
	return []byte(b)
}

func itoa32(n int32) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	buf := make([]byte, 0, 12)
	_ = buf
	k := int32(0)
	_ = k
	for n > 0 {
		buf[k] = byte('0' + n%10)
		k++
		n /= 10
	}
	if neg {
		buf[k] = '-'
		k++
	}
	buf = moxierun.Resize(buf, k)
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return []byte(buf)
}

var allocSites allocSiteTable

func ResetAllocSites(pat []byte) (err []byte) {
	if int32(len(pat)) != 0 {
		_, err = mxregexp.Match([]byte(pat), moxierun.Lit(""))
	}
	allocSites.reset([]byte(pat))
	return []byte(err)
}

func AllocSitesEnabled() (ok bool) { return int32(len(allocSites.pat)) > 0 }

func AllocPattern() (s []byte) { return []byte(allocSites.pat) }

func AddAllocSite(fn []byte) (id int32) { return allocSites.add([]byte(fn)) }

func AllocSiteCount() (n int32) { return int32(int32(len(allocSites.names))) }

func AllocSiteName(i int32) (s []byte) { return []byte(allocSites.names[i]) }

var target targetConfig

func SetTarget(os []byte, arch []byte) { target.setTarget([]byte(os), []byte(arch)) }

func TargetOS() (s []byte) { return []byte(target.os) }

func TargetArch() (s []byte) { return []byte(target.arch) }

func ConcatImportSegs() (segs []ImportSeg) { return target.segs }

func ResetConcatImportSegs() { target.resetSegs() }

func AppendConcatImportSeg(seg ImportSeg) { target.appendSeg(seg) }

func WriteStr(fd int32, s []byte) {
	if int32(len(s)) > 0 {
		cWrite(fd, unsafe.Pointer(unsafe.SliceData([]byte(s))), uint32(int32(len(s))))
	}
}

func FileExists(path []byte) (ok bool) {
	if int32(len(path)) == 0 {
		return false
	}
	pp := unsafe.Pointer(unsafe.SliceData([]byte(path)))
	_ = pp
	pl := int32(int32(len(path)))
	_ = pl
	return cFilesize(pp, pl) >= 0
}

func ReadFile(path []byte) (data []byte, ok bool) {
	if int32(len(path)) == 0 {
		return nil, false
	}
	pp := unsafe.Pointer(unsafe.SliceData([]byte(path)))
	_ = pp
	pl := int32(int32(len(path)))
	_ = pl
	sz := cFilesize(pp, pl)
	_ = sz
	if sz < 0 {
		return nil, false
	}
	if sz == 0 {
		sz = 65536
	}
	buf := make([]byte, sz)
	_ = buf
	n := cReadfile(pp, pl, unsafe.Pointer(unsafe.SliceData(buf)), sz)
	_ = n
	if n < 0 {
		return nil, false
	}
	if n == sz {

		return []byte(buf), true
	}
	exact := make([]byte, n)
	_ = exact
	if n > 0 {
		copy(exact, buf)
	}
	return []byte(exact), true
}

func FileSize(path []byte) (n int32) {
	if int32(len(path)) == 0 {
		return -1
	}
	pp := unsafe.Pointer(unsafe.SliceData([]byte(path)))
	_ = pp
	return cFilesize(pp, int32(int32(len(path))))
}

func ReadFileInto(path []byte, buf []byte) (n int32) {
	if int32(len(path)) == 0 || int32(len(buf)) == 0 {
		return -1
	}
	pp := unsafe.Pointer(unsafe.SliceData([]byte(path)))
	_ = pp
	return cReadfile(pp, int32(int32(len(path))), unsafe.Pointer(unsafe.SliceData(buf)), int32(int32(len(buf))))
}

func WriteFile(path []byte, data []byte, mode uint32) {
	if int32(len(path)) == 0 {
		return
	}
	cWritefile(unsafe.Pointer(unsafe.SliceData([]byte(path))), int32(int32(len(path))), unsafe.Pointer(unsafe.SliceData(data)), int32(int32(len(data))), mode)
}

func MkdirAll(path []byte, mode uint32) {
	if int32(len(path)) == 0 {
		return
	}
	cMkdir(unsafe.Pointer(unsafe.SliceData([]byte(path))), int32(int32(len(path))), mode)
}

func Getenv(name []byte) (s []byte) {
	buf := make([]byte, 4096)
	_ = buf
	n := cGetenv(unsafe.Pointer(unsafe.SliceData([]byte(name))), int32(int32(len(name))), unsafe.Pointer(unsafe.SliceData(buf)), int32(int32(len(buf))))
	_ = n
	if n <= 0 {
		return moxierun.Lit("")
	}
	return []byte(moxierun.Reslice(buf, int32(0), int32(n)))
}

func Setenv(name []byte, val []byte) (ok bool) {

	nb := make([]byte, int32(len(name))+1)
	_ = nb
	for i := int32(0); i < int32(int32(len(name))); i++ {
		nb[i] = name[i]
	}
	vb := make([]byte, int32(len(val))+1)
	_ = vb
	for i := int32(0); i < int32(int32(len(val))); i++ {
		vb[i] = val[i]
	}
	return cSetenv(unsafe.Pointer(unsafe.SliceData(nb)), unsafe.Pointer(unsafe.SliceData(vb)), 1) == 0
}

//export setenv

//export malloc

//export free

func ListFiles(dir []byte, ext []byte) (ss [][]byte) {
	buf := make([]byte, 65536)
	_ = buf
	n := cListdir(unsafe.Pointer(unsafe.SliceData([]byte(dir))), int32(int32(len(dir))), unsafe.Pointer(unsafe.SliceData(buf)), int32(int32(len(buf))))
	_ = n
	if n <= 0 {
		return nil
	}

	count := int32(0)
	_ = count
	start := int32(0)
	_ = start
	for i := int32(0); i < n; i++ {
		if buf[i] == 0 {
			if HasSuffix(moxierun.Reslice(buf, int32(start), int32(i)), []byte(ext)) {
				count = count + 1
			}
			start = i + 1
		}
	}
	if count == 0 {
		return nil
	}
	result := make([][]byte, count)
	_ = result
	start = int32(0)
	ri := int32(0)
	_ = ri
	for i := int32(0); i < n; i++ {
		if buf[i] == 0 {
			if HasSuffix(moxierun.Reslice(buf, int32(start), int32(i)), []byte(ext)) {
				result[ri] = moxierun.Reslice(buf, int32(start), int32(i))
				ri = ri + 1
			}
			start = i + 1
		}
	}

	for i := int32(1); i < int32(int32(len(result))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(result[j]), []byte(result[j-1])); j-- {
			result[j], result[j-1] = result[j-1], result[j]
		}
	}
	return result
}

func SplitLines(s []byte) (ss [][]byte) {
	n := int32(1)
	_ = n
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == '\n' {
			n++
		}
	}
	result := make([][]byte, n)
	_ = result
	k := int32(0)
	_ = k
	start := int32(0)
	_ = start
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == '\n' {
			if i > start {
				result[k] = s[start:i]
				k++
			}
			start = i + 1
		}
	}
	if start < int32(int32(len(s))) {
		result[k] = s[start:]
		k++
	}
	return moxierun.Reslice(result, int32(0), int32(k))
}

func HasPrefix(s []byte, prefix []byte) (ok bool) {
	return int32(len(s)) >= int32(len(prefix)) && moxierun.BytesEqual([]byte(s[:int32(len(prefix))]), []byte(prefix))
}

func HasSuffix(s []byte, suffix []byte) (ok bool) {
	return int32(len(s)) >= int32(len(suffix)) && moxierun.BytesEqual([]byte(s[int32(len(s))-int32(len(suffix)):]), []byte(suffix))
}

func TrimSpace(s []byte) (sv []byte) {
	i := int32(0)
	_ = i
	for i < int32(int32(len(s))) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	j := int32(int32(len(s)))
	_ = j
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n' || s[j-1] == '\r') {
		j--
	}
	return []byte(s[i:j])
}

func JoinPath(a []byte, b []byte) (s []byte) {
	if int32(len(a)) == 0 {
		return []byte(b)
	}
	if a[int32(len(a))-1] == '/' {
		return []byte(moxierun.Concat([]byte(a), []byte(b)))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(a), moxierun.Lit("/"), []byte(b)}))
}

func PathBase(path []byte) (s []byte) {
	for i := int32(int32(len(path))) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return []byte(path[i+1:])
		}
	}
	return []byte(path)
}

func PathDir(path []byte) (s []byte) {
	for i := int32(int32(len(path))) - 1; i >= 0; i-- {
		if path[i] == '/' {
			if i == 0 {
				return moxierun.Lit("/")
			}
			return []byte(path[:i])
		}
	}
	return moxierun.Lit(".")
}

func SplitSlash(s []byte) (ss [][]byte) {
	n := int32(1)
	_ = n
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == '/' {
			n++
		}
	}
	parts := make([][]byte, n)
	_ = parts
	k := int32(0)
	_ = k
	start := int32(0)
	_ = start
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == '/' {
			parts[k] = s[start:i]
			k++
			start = i + 1
		}
	}
	parts[k] = s[start:]
	k++
	return moxierun.Reslice(parts, int32(0), int32(k))
}

func CleanPath(path []byte) (s []byte) {
	parts := SplitSlash([]byte(path))
	_ = parts
	out := make([][]byte, int32(len(parts)))
	_ = out
	k := int32(0)
	_ = k
	for _, p := range parts {
		_ = p
		if moxierun.BytesEqual([]byte(p), moxierun.Lit(".")) || int32(len(p)) == 0 {
			continue
		}
		if moxierun.BytesEqual([]byte(p), moxierun.Lit("..")) && k > 0 && !moxierun.BytesEqual([]byte(out[k-1]), moxierun.Lit("..")) {
			k--
		} else {
			out[k] = p
			k++
		}
	}
	if k == 0 {
		return moxierun.Lit(".")
	}
	result := []byte(out[0])
	_ = result
	for i := int32(1); i < k; i++ {
		result = moxierun.ConcatN([][]byte{[]byte(result), moxierun.Lit("/"), []byte(out[i])})
	}
	if int32(len(path)) > 0 && path[0] == '/' {
		result = moxierun.Concat(moxierun.Lit("/"), []byte(result))
	}
	return []byte(result)
}

func JoinStrings(ss [][]byte, sep []byte) (s []byte) {
	if int32(len(ss)) == 0 {
		return moxierun.Lit("")
	}
	n := int32(0)
	_ = n
	for _, vs := range ss {
		_ = vs
		n += int32(int32(len(vs)))
	}
	n += int32(int32(len(sep))) * (int32(int32(len(ss))) - 1)
	buf := make([]byte, 0, n)
	_ = buf
	off := int32(0)
	_ = off
	for __moxie_i, sv := range ss {
		_ = __moxie_i
		_ = sv
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			CopyAt(buf, off, []byte(sep))
			off += int32(int32(len(sep)))
		}
		CopyAt(buf, off, []byte(sv))
		off += int32(int32(len(sv)))
	}
	return []byte(buf)
}

func AppendUniq(ss [][]byte, s []byte) (ss2 [][]byte) {
	for _, x := range ss {
		_ = x
		if moxierun.BytesEqual([]byte(x), []byte(s)) {
			return ss
		}
	}
	growStrings(&ss, []byte(s))
	return ss
}

func SplitBySpace(s []byte) (ss [][]byte) {

	n := int32(0)
	_ = n
	inWord0 := false
	_ = inWord0
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			inWord0 = false
		} else if !inWord0 {
			n++
			inWord0 = true
		}
	}
	result := make([][]byte, n)
	_ = result
	k := int32(0)
	_ = k
	start := int32(0)
	_ = start
	inWord := false
	_ = inWord
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			if inWord {
				result[k] = s[start:i]
				k++
				inWord = false
			}
		} else {
			if !inWord {
				start = i
				inWord = true
			}
		}
	}
	if inWord {
		result[k] = s[start:]
		k++
	}
	return moxierun.Reslice(result, int32(0), int32(k))
}

func SafeName(pkg []byte) (s []byte) {
	b := make([]byte, int32(len(pkg)))
	_ = b
	for i := int32(0); i < int32(int32(len(pkg))); i++ {
		if pkg[i] == '/' {
			b[i] = '_'
		} else {
			b[i] = pkg[i]
		}
	}
	return []byte(b)
}

func SimpleItoa(n int32) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := false
	_ = neg
	if n < 0 {
		neg = true
		n = -n
	}
	buf := make([]byte, 20)
	_ = buf
	i := int32(19)
	_ = i
	for n > 0 {
		buf[i] = byte(n%10) + '0'
		n /= 10
		i--
	}
	if neg {
		buf[i] = '-'
		i--
	}
	return []byte(moxierun.Reslice(buf, int32(i+1), int32(len(buf))))
}

func SimpleItoa64(n int64) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := false
	_ = neg
	if n < 0 {
		neg = true
		n = -n
	}
	buf := make([]byte, 20)
	_ = buf
	i := int32(19)
	_ = i
	for n > 0 {
		buf[i] = byte(n%10) + '0'
		n /= 10
		i--
	}
	if neg {
		buf[i] = '-'
		i--
	}
	return []byte(moxierun.Reslice(buf, int32(i+1), int32(len(buf))))
}

func ParseInt64(s []byte) (n int64) {
	for i := int32(0); i < int32(int32(len(s))); i++ {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int64(c-'0')
	}
	return n
}

func FnvHash(data []byte) (s []byte) {
	h := uint32(2166136261)
	_ = h
	for i := int32(0); i < int32(int32(len(data))); i++ {
		h ^= uint32(data[i])
		h *= uint32(16777619)
	}
	hex := moxierun.Lit("0123456789abcdef")
	_ = hex
	buf := make([]byte, 8)
	_ = buf
	for i := int32(7); i >= 0; i-- {
		buf[i] = hex[h&0xf]
		h >>= 4
	}
	return []byte(buf)
}

func FileContainsPart(base []byte, part []byte) (ok bool) {
	var plen int32 = int32(len(part))
	_ = plen
	for i := int32(0); i <= int32(len(base))-plen; i++ {
		if moxierun.BytesEqual([]byte(base[i:i+plen]), []byte(part)) {
			before := i == 0 || base[i-1] == '_'
			_ = before
			after := i+plen == int32(len(base)) || base[i+plen] == '_'
			_ = after
			if before && after {
				return true
			}
		}
	}
	return false
}

func ExtractQuoted(s []byte) (sv []byte) {
	start := int32(-1)
	_ = start
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == '"' {
			if start < 0 {
				start = i + 1
			} else {
				return []byte(s[start:i])
			}
		}
	}
	return moxierun.Lit("")
}

func IsRemotePath(path []byte) (ok bool) {
	slash := int32(-1)
	_ = slash
	for i := int32(0); i < int32(int32(len(path))); i++ {
		if path[i] == '/' {
			slash = i
			break
		}
	}
	if slash < 0 {
		return false
	}
	host := []byte(path[:slash])
	_ = host
	for i := int32(0); i < int32(int32(len(host))); i++ {
		if host[i] == '.' {
			return true
		}
	}
	return false
}

func CopyAt(dst []byte, off int32, src []byte) (n int32) {
	return CopyRange(dst, off, src, 0, int32(len(src)))
}

func CopyRange(dst []byte, dstOff int32, src []byte, srcOff int32, n int32) (m int32) {
	m = n
	if avail := int32(int32(len(dst))) - dstOff; m > avail {
		m = avail
	}
	if avail := int32(int32(len(src))) - srcOff; m > avail {
		m = avail
	}

	i := int32(0)
	_ = i
	for i+32 <= m {
		d := (*uint64)(unsafe.Pointer(&dst[dstOff+i]))
		_ = d
		s := (*uint64)(unsafe.Pointer(&src[srcOff+i]))
		_ = s
		*d = *s
		d = (*uint64)(unsafe.Pointer(&dst[dstOff+i+8]))
		s = (*uint64)(unsafe.Pointer(&src[srcOff+i+8]))
		*d = *s
		d = (*uint64)(unsafe.Pointer(&dst[dstOff+i+16]))
		s = (*uint64)(unsafe.Pointer(&src[srcOff+i+16]))
		*d = *s
		d = (*uint64)(unsafe.Pointer(&dst[dstOff+i+24]))
		s = (*uint64)(unsafe.Pointer(&src[srcOff+i+24]))
		*d = *s
		i += 32
	}
	for i+8 <= m {
		d := (*uint64)(unsafe.Pointer(&dst[dstOff+i]))
		_ = d
		s := (*uint64)(unsafe.Pointer(&src[srcOff+i]))
		_ = s
		*d = *s
		i += 8
	}
	for i < m {
		dst[dstOff+i] = src[srcOff+i]
		i++
	}
	return m
}

func CopyFrom(dst []byte, src []byte, srcOff int32) (n int32) {
	return CopyRange(dst, 0, src, srcOff, int32(int32(len(src)))-srcOff)
}

func (v ImportSeg) String() string {
	return string(moxierun.Render(v))
}

func (v targetConfig) String() string {
	return string(moxierun.Render(v))
}

func (v allocSiteTable) String() string {
	return string(moxierun.Render(v))
}
