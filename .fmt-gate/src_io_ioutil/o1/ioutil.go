package ioutil

import (
	"moxieout/bytes"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/slices"
)

//go:fix inline
func ReadAll(r io.Reader) (data []byte, rerr error) { return io.ReadAll(r) }

//go:fix inline
func ReadFile(filename []byte) (data []byte, rerr error) {
	return os.ReadFile(filename)
}

//go:fix inline
func WriteFile(filename []byte, data []byte, perm fs.FileMode) (rerr error) {
	return os.WriteFile(filename, data, perm)
}

func ReadDir(dirname []byte) (infos []fs.FileInfo, rerr error) {
	f, err := os.Open(dirname)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	list, err := f.Readdir(-1)
	_ = list
	_ = err
	f.Close()
	if err != nil {
		return nil, err
	}
	slices.SortFunc(list, func(a os.FileInfo, b os.FileInfo) int32 {
		return bytes.Compare([]byte(a.Name()), []byte(b.Name()))
	})
	infos = make([]fs.FileInfo, int32(len(list)))
	for i := int32(0); i < int32(len(list)); i++ {
		infos[i] = fs.FileInfo(list[i])
	}
	return moxierun.Clone(infos), nil
}

//go:fix inline
func NopCloser(r io.Reader) (rc io.ReadCloser) { return io.NopCloser(r) }
