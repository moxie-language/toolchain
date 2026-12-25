package os

import "moxieout/moxierun"

var PathSeparator uint8 = '/'

var PathListSeparator uint8 = ':'

func IsPathSeparator(c uint8) (rok bool) { return PathSeparator == c }

func basename(name []byte) (rs []byte) {
	var i int32 = int32(len(name)) - 1
	_ = i

	for ; i > 0 && name[i] == '/'; i-- {
		name = []byte(moxierun.Resize(name, i))
	}

	for i--; i >= 0; i-- {
		if name[i] == '/' {
			name = []byte(name[i+1:])
			break
		}
	}
	return []byte(name)
}

func fixRootDirectory(p []byte) (rs []byte) { return []byte(p) }
