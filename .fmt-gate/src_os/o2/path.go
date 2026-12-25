package os

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func MkdirAll(path []byte, perm FileMode) (rerr error) {

	dir, err := Stat(path)
	_ = dir
	_ = err
	if err == nil {
		if dir.IsDir() {
			return nil
		}
		return &PathError{Op: moxierun.Lit("mkdir"), Path: []byte(path), Err: syscall.ENOTDIR}
	}
	var i int32 = int32(len(path))
	_ = i
	for i > 0 && IsPathSeparator(path[i-1]) {

		i--
	}
	var j int32 = i
	_ = j
	for j > 0 && !IsPathSeparator(path[j-1]) {

		j--
	}
	if j > 1 {

		err = MkdirAll(fixRootDirectory(path[:j-1]), perm)
		if err != nil {
			return err
		}
	}

	err = Mkdir(path, perm)
	if err != nil {

		d, err1 := Lstat(path)
		_ = d
		_ = err1
		if err1 == nil && d.IsDir() {
			return nil
		}
		return err
	}
	return nil
}

func RemoveAll(path []byte) (rerr error) { return removeAll(path) }

func endsWithDot(path []byte) (rok bool) {
	if moxierun.BytesEqual([]byte(path), moxierun.Lit(".")) {
		return true
	}
	if int32(len(path)) >= 2 && path[int32(len(path))-1] == '.' && IsPathSeparator(path[int32(len(path))-2]) {
		return true
	}
	return false
}
