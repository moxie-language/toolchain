package fs

import (
	"moxieout/moxierun"
	"moxieout/time"
)

func FormatFileInfo(info FileInfo) (out []byte) {
	name := []byte(info.Name())
	_ = name
	b := make([]byte, 0, 40+int32(len(name)))
	_ = b
	fm := info.Mode()
	_ = fm
	b = moxierun.Push(b, []byte(fm.String())...)
	b = moxierun.Push(b, ' ')
	size := info.Size()
	_ = size
	var usize uint64
	_ = usize
	if size >= 0 {
		usize = uint64(size)
	} else {
		b = moxierun.Push(b, '-')
		usize = uint64(-size)
	}
	buf := make([]byte, 20)
	_ = buf
	var i int32 = int32(len(buf)) - 1
	_ = i
	for usize >= 10 {
		q := usize / 10
		_ = q
		buf[i] = byte('0' + usize - q*10)
		i--
		usize = q
	}
	buf[i] = byte('0' + usize)
	b = moxierun.Push(b, moxierun.Reslice(buf, int32(i), int32(len(buf)))...)
	b = moxierun.Push(b, ' ')
	b = moxierun.Push(b, func() []byte {
		__moxie_recv := info.ModTime()
		_ = __moxie_recv
		return __moxie_recv.Format(time.DateTime)
	}()...)
	b = moxierun.Push(b, ' ')
	b = moxierun.Push(b, []byte(name)...)
	if info.IsDir() {
		b = moxierun.Push(b, '/')
	}
	return []byte([]byte(b))
}

func FormatDirEntry(dir DirEntry) (out []byte) {
	name := []byte(dir.Name())
	_ = name
	b := make([]byte, 0, 5+int32(len(name)))
	_ = b

	fm := dir.Type()
	_ = fm
	mode := fm.String()
	_ = mode
	mode = string(string(moxierun.Resize([]byte(mode), int32(len(mode))-9)))
	b = moxierun.Push(b, []byte(mode)...)
	b = moxierun.Push(b, ' ')
	b = moxierun.Push(b, []byte(name)...)
	if dir.IsDir() {
		b = moxierun.Push(b, '/')
	}
	return []byte([]byte(b))
}
