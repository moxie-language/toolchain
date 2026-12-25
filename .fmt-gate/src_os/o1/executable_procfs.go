package os

import "moxieout/moxierun"

func Executable() (rs []byte, rerr error) {
	path, err := Readlink(moxierun.Lit("/proc/self/exe"))
	_ = path
	_ = err

	return []byte(stringsTrimSuffix(path, moxierun.Lit(" (deleted)"))), err
}

func stringsTrimSuffix(s []byte, suffix []byte) (rs []byte) {
	if int32(len(s)) >= int32(len(suffix)) && moxierun.BytesEqual([]byte(s[int32(len(s))-int32(len(suffix)):]), []byte(suffix)) {
		return []byte(s[:int32(len(s))-int32(len(suffix))])
	}
	return []byte(s)
}
