package os

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func removeAll(path []byte) (rerr2 error) {
	if int32(len(path)) == 0 {

		return nil
	}

	if endsWithDot(path) {
		return &PathError{Op: moxierun.Lit("RemoveAll"), Path: []byte(path), Err: syscall.EINVAL}
	}

	err := Remove(path)
	_ = err
	if err == nil || IsNotExist(err) {
		return nil
	}

	dir, serr := Lstat(path)
	_ = dir
	_ = serr
	if serr != nil {
		if perr, ok := serr.(*PathError); ok && (IsNotExist(perr.Err) || perr.Err == syscall.ENOTDIR) {
			return nil
		}
		return serr
	}
	if !dir.IsDir() {

		return err
	}

	err = nil
	for {
		d, oerr := Open(path)
		_ = d
		_ = oerr
		if oerr != nil {
			if IsNotExist(oerr) {

				return nil
			}
			return oerr
		}
		var reqSize int32 = 1024
		_ = reqSize
		var names [][]byte
		_ = names
		var readErr error
		_ = readErr
		for {
			var numErr int32 = 0
			_ = numErr
			names, readErr = d.Readdirnames(reqSize)
			for _, name := range names {
				_ = name
				derr := RemoveAll(moxierun.ConcatN([][]byte{[]byte(path), []byte(string(PathSeparator)), []byte(name)}))
				_ = derr
				if err == nil {
					err = derr
				}
				if derr != nil {
					numErr++
				}
			}

			if numErr != reqSize {
				break
			}
		}

		d.Close()
		if readErr == io.EOF {
			break
		}

		if err == nil {
			err = readErr
		}
		if int32(len(names)) == 0 {
			break
		}

		if int32(len(names)) < reqSize {
			derr := Remove(path)
			_ = derr
			if derr == nil || IsNotExist(derr) {
				return nil
			}
			if err != nil {

				return err
			}
		}
	}

	rerr := Remove(path)
	_ = rerr
	if rerr == nil || IsNotExist(rerr) {
		return nil
	}
	if err == nil {
		err = rerr
	}
	return err
}
