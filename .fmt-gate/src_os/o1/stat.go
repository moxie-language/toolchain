package os

func Stat(name []byte) (rfileInfo FileInfo, rerr error) {
	return statNolog(name)
}

func Lstat(name []byte) (rfileInfo FileInfo, rerr error) {
	return lstatNolog(name)
}
