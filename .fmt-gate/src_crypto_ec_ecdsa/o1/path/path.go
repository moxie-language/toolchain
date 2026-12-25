package path

import (
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
)

type lazybuf struct {
	s   []byte
	buf []byte
	w   int32
}

func (b *lazybuf) index(i int32) (out byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: path.(*lazybuf).index called on nil"))
	}
	if !moxierun.BytesEqual(b.buf, nil) {
		return b.buf[i]
	}
	return b.s[i]
}

func (b *lazybuf) append(c byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: path.(*lazybuf).append called on nil"))
	}
	if moxierun.BytesEqual(b.buf, nil) {
		if b.w < int32(len(b.s)) && b.s[b.w] == c {
			b.w++
			return
		}
		b.buf = make([]byte, int32(len(b.s)))
		copy(b.buf, moxierun.Reslice(b.s, int32(0), int32(b.w)))
	}
	b.buf[b.w] = c
	b.w++
}

func (b *lazybuf) str() (out []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: path.(*lazybuf).str called on nil"))
	}
	if moxierun.BytesEqual(b.buf, nil) {
		return []byte(moxierun.Reslice(b.s, int32(0), int32(b.w)))
	}
	return []byte([]byte(moxierun.Reslice(b.buf, int32(0), int32(b.w))))
}

func Clean(path []byte) (cleaned []byte) {
	if int32(len(path)) == 0 {
		return moxierun.Lit(".")
	}
	rooted := path[0] == byte('/')
	_ = rooted
	var n int32 = int32(len(path))
	_ = n

	out := lazybuf{s: path}
	_ = out
	var (
		r      int32 = int32(0)
		dotdot int32 = int32(0)
	)
	_ = r
	_ = dotdot
	if rooted {
		out.append(byte('/'))
		r, dotdot = 1, 1
	}
	for r < n {
		switch {
		case path[r] == byte('/'):

			r++
		case path[r] == '.' && (r+1 == n || path[r+1] == byte('/')):

			r++
		case path[r] == '.' && path[r+1] == '.' && (r+2 == n || path[r+2] == byte('/')):

			r += 2
			switch {
			case out.w > dotdot:

				out.w--
				for out.w > dotdot && out.index(out.w) != byte('/') {
					out.w--
				}
			case !rooted:

				if out.w > 0 {
					out.append(byte('/'))
				}
				out.append('.')
				out.append('.')
				dotdot = out.w
			}
		default:

			if rooted && out.w != 1 || !rooted && out.w != 0 {
				out.append(byte('/'))
			}

			for ; r < n && path[r] != byte('/'); r++ {
				out.append(path[r])
			}
		}
	}

	if out.w == 0 {
		return moxierun.Lit(".")
	}
	return []byte(out.str())
}

func Split(path []byte) (dir []byte, file []byte) {
	i := bytealg.LastIndexByteString(path, '/')
	_ = i
	return []byte(moxierun.Reslice(path, int32(0), int32(i+1))), []byte(moxierun.Reslice(path, int32(i+1), int32(len(path))))
}

func Join(elem ...[]byte) (out []byte) {
	var size int32 = 0
	_ = size
	for _, e := range elem {
		_ = e
		size += int32(len(e))
	}
	if size == 0 {
		return moxierun.Lit("")
	}
	buf := make([]byte, 0, size+int32(len(elem))-1)
	_ = buf
	for _, e := range elem {
		_ = e
		if int32(len(buf)) > 0 || int32(len(e)) != 0 {
			if int32(len(buf)) > 0 {
				buf = moxierun.Push(buf, '/')
			}
			buf = moxierun.Push(buf, e...)
		}
	}
	return []byte(Clean([]byte(buf)))
}

func Ext(path []byte) (out []byte) {
	for i := int32(int32(len(path)) - 1); i >= 0 && path[i] != byte('/'); i-- {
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

	for int32(len(path)) > 0 && path[int32(len(path))-1] == byte('/') {
		path = moxierun.Reslice(path, int32(0), int32(int32(len(path))-1))
	}

	if i := bytealg.LastIndexByteString(path, '/'); i >= 0 {
		path = moxierun.Reslice(path, int32(i+1), int32(len(path)))
	}

	if int32(len(path)) == 0 {
		return moxierun.Lit("/")
	}
	return []byte(path)
}

func IsAbs(path []byte) (ok bool) {
	return int32(len(path)) > 0 && path[0] == byte('/')
}

func Dir(path []byte) (out []byte) {
	dir, _ := Split(path)
	_ = dir
	return []byte(Clean(dir))
}

//mxtogo:generated stringer
func (v lazybuf) String() string {
	return string(moxierun.Render(v))
}
