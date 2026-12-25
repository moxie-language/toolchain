package fs

import (
	"moxieout/io"
	"moxieout/moxierun"
)

type ReadFileFS interface {
	FS
	ReadFile(name []byte) ([]byte, error)
}

func ReadFile(fsys FS, name []byte) (out []byte, oerr error) {
	if rfs, ok := fsys.(ReadFileFS); ok {
		return rfs.ReadFile(name)
	}
	file, err := fsys.Open(name)
	_ = file
	_ = err
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var size int32
	_ = size
	if info, serr := file.Stat(); serr == nil {
		size64 := info.Size()
		_ = size64
		if int64(int32(size64)) == size64 {
			size = int32(size64)
		}
	}
	data := make([]byte, 0, size+1)
	_ = data
	for {
		if int32(len(data)) >= int32(cap(data)) {

			nb := make([]byte, int32(len(data)), int32(cap(data))*2)
			_ = nb
			copy(nb, data)
			data = nb
		}
		var lb int32 = int32(len(data))
		_ = lb
		n, rerr := io.ReadIntoN(file, moxierun.Resize(data, int32(cap(data))), lb)
		_ = n
		_ = rerr
		data = moxierun.Resize(data, lb+n)
		if rerr != nil {
			if rerr == io.EOF {
				rerr = nil
			}
			return []byte(data), rerr
		}
	}
	panic("moxie: unreachable")
}
