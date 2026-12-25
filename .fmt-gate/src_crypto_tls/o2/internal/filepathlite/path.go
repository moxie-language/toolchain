package filepathlite

import (
	"moxieout/errors"
	"moxieout/internal/stringslite"
	"moxieout/io/fs"
	"moxieout/moxierun"
)

var errInvalidPath error

type lazybuf struct {
	path       []byte
	buf        []byte
	w          int32
	volAndPath []byte
	volLen     int32
}

func (b *lazybuf) index(i int32) (c byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: filepathlite.(*lazybuf).index called on nil"))
	}
	if !moxierun.BytesEqual(b.buf, nil) {
		return b.buf[i]
	}
	return b.path[i]
}

func (b *lazybuf) append(c byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: filepathlite.(*lazybuf).append called on nil"))
	}
	if moxierun.BytesEqual(b.buf, nil) {
		if b.w < int32(len(b.path)) && b.path[b.w] == c {
			b.w++
			return
		}
		b.buf = make([]byte, int32(len(b.path)))
		copy(b.buf, moxierun.Reslice(b.path, int32(0), int32(b.w)))
	}
	b.buf[b.w] = c
	b.w++
}

func (b *lazybuf) prepend(prefix ...byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: filepathlite.(*lazybuf).prepend called on nil"))
	}
	b.buf = moxierun.Push(prefix, b.buf...)
	b.w += int32(len(prefix))
}

func (b *lazybuf) string() (out []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: filepathlite.(*lazybuf).string called on nil"))
	}
	if moxierun.BytesEqual(b.buf, nil) {
		return []byte(moxierun.Reslice(b.volAndPath, int32(0), int32(b.volLen+b.w)))
	}
	return []byte(moxierun.Concat(moxierun.Reslice(b.volAndPath, int32(0), int32(b.volLen)), []byte(moxierun.Reslice(b.buf, int32(0), int32(b.w)))))
}

func Clean(path []byte) (ret []byte) {
	originalPath := path
	_ = originalPath
	volLen := volumeNameLen(path)
	_ = volLen
	path = moxierun.Reslice(path, int32(volLen), int32(len(path)))
	if int32(len(path)) == 0 {
		if volLen > 1 && IsPathSeparator(originalPath[0]) && IsPathSeparator(originalPath[1]) {

			return []byte(FromSlash(originalPath))
		}
		return []byte(moxierun.Concat([]byte(originalPath), moxierun.Lit(".")))
	}
	rooted := IsPathSeparator(path[0])
	_ = rooted
	var n int32 = int32(len(path))
	_ = n
	out := lazybuf{path: path, volAndPath: originalPath, volLen: volLen}
	_ = out
	var (
		r      int32 = int32(0)
		dotdot int32 = int32(0)
	)
	_ = r
	_ = dotdot
	if rooted {
		out.append(byte(Separator))
		r, dotdot = 1, 1
	}
	for r < n {
		switch {
		case IsPathSeparator(path[r]):

			r++
		case path[r] == '.' && (r+1 == n || IsPathSeparator(path[r+1])):

			r++
		case path[r] == '.' && path[r+1] == '.' && (r+2 == n || IsPathSeparator(path[r+2])):

			r += 2
			switch {
			case out.w > dotdot:

				out.w--
				for out.w > dotdot && !IsPathSeparator(out.index(out.w)) {
					out.w--
				}
			case !rooted:

				if out.w > 0 {
					out.append(byte(Separator))
				}
				out.append(byte('.'))
				out.append(byte('.'))
				dotdot = out.w
			}
		default:

			if rooted && out.w != 1 || !rooted && out.w != 0 {
				out.append(byte(Separator))
			}

			for ; r < n && !IsPathSeparator(path[r]); r++ {
				out.append(path[r])
			}
		}
	}

	if out.w == 0 {
		out.append(byte('.'))
	}
	postClean(&out)
	return []byte(FromSlash(out.string()))
}

func IsLocal(path []byte) (okay bool) { return isLocal(path) }

func unixIsLocal(path []byte) (okay bool) {
	if IsAbs(path) || int32(len(path)) == 0 {
		return false
	}
	hasDots := false
	_ = hasDots
	for p := path; int32(len(p)) != 0; {
		var part []byte
		_ = part
		part, p, _ = stringslite.Cut(p, moxierun.Lit("/"))
		if moxierun.BytesEqual(part, moxierun.Lit(".")) || moxierun.BytesEqual(part, moxierun.Lit("..")) {
			hasDots = true
			break
		}
	}
	if hasDots {
		path = Clean(path)
	}
	if moxierun.BytesEqual(path, moxierun.Lit("..")) || stringslite.HasPrefix(path, moxierun.Lit("../")) {
		return false
	}
	return true
}

func Localize(path []byte) (out []byte, err error) {
	if !fs.ValidPath(path) {
		return moxierun.Lit(""), errInvalidPath
	}
	return localize(path)
}

func ToSlash(path []byte) (out []byte) {
	if Separator == '/' {
		return []byte(path)
	}
	return []byte(replaceStringByte(path, byte(Separator), byte('/')))
}

func FromSlash(path []byte) (out []byte) {
	if Separator == '/' {
		return []byte(path)
	}
	return []byte(replaceStringByte(path, byte('/'), byte(Separator)))
}

func replaceStringByte(s []byte, old byte, new byte) (out []byte) {
	if stringslite.IndexByte(s, old) == -1 {
		return []byte(s)
	}
	n := []byte(s)
	_ = n
	for __moxie_i := range n {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if n[i] == old {
			n[i] = new
		}
	}
	return []byte([]byte(n))
}

func Split(path []byte) (dir []byte, file []byte) {
	vol := VolumeName(path)
	_ = vol
	var i int32 = int32(len(path)) - 1
	_ = i
	for i >= int32(len(vol)) && !IsPathSeparator(path[i]) {
		i--
	}
	return []byte(moxierun.Reslice(path, int32(0), int32(i+1))), []byte(moxierun.Reslice(path, int32(i+1), int32(len(path))))
}

func Ext(path []byte) (out []byte) {
	for i := int32(int32(len(path)) - 1); i >= 0 && !IsPathSeparator(path[i]); i-- {
		if path[i] == '.' {
			return []byte(moxierun.Reslice(path, int32(i), int32(len(path))))
		}
	}
	return moxierun.Lit("")
}

func Base(path []byte) (out []byte) {
	if int32(len(path)) == 0 {
		return moxierun.Lit(".")
	}

	for int32(len(path)) > 0 && IsPathSeparator(path[int32(len(path))-1]) {
		path = moxierun.Reslice(path, int32(0), int32(int32(len(path))-1))
	}

	path = moxierun.Reslice(path, int32(int32(len(VolumeName(path)))), int32(len(path)))
	var i int32 = int32(len(path)) - 1
	_ = i
	for i >= 0 && !IsPathSeparator(path[i]) {
		i--
	}
	if i >= 0 {
		path = moxierun.Reslice(path, int32(i+1), int32(len(path)))
	}

	if int32(len(path)) == 0 {
		return []byte([]byte{byte(Separator)})
	}
	return []byte(path)
}

func Dir(path []byte) (out []byte) {
	vol := VolumeName(path)
	_ = vol
	var i int32 = int32(len(path)) - 1
	_ = i
	for i >= int32(len(vol)) && !IsPathSeparator(path[i]) {
		i--
	}
	dir := Clean(moxierun.Reslice(path, int32(int32(len(vol))), int32(i+1)))
	_ = dir
	if moxierun.BytesEqual(dir, moxierun.Lit(".")) && int32(len(vol)) > 2 {

		return []byte(vol)
	}
	return []byte(moxierun.Concat([]byte(vol), []byte(dir)))
}

func VolumeName(path []byte) (out []byte) {
	return []byte(FromSlash(moxierun.Reslice(path, int32(0), int32(volumeNameLen(path)))))
}

func VolumeNameLen(path []byte) (n int32) { return volumeNameLen(path) }

func init() { errInvalidPath = errors.New(moxierun.Lit("invalid path")) }

//mxtogo:generated stringer
func (v lazybuf) String() string {
	return string(moxierun.Render(v))
}
