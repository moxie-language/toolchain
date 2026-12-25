package fs

type StatFS interface {
	FS
	Stat(name []byte) (FileInfo, error)
}

func Stat(fsys FS, name []byte) (info FileInfo, rerr error) {
	if sfs, ok := fsys.(StatFS); ok {
		return sfs.Stat(name)
	}
	file, err := fsys.Open(name)
	_ = file
	_ = err
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return file.Stat()
}
