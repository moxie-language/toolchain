package x509

import (
	"moxieout/bytes"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/path/filepath"
	"moxieout/runtime"
)

var certFileEnv = moxierun.Lit("SSL_CERT_FILE")

var certDirEnv = moxierun.Lit("SSL_CERT_DIR")

func (c *Certificate) systemVerify(opts *VerifyOptions) (chains [][]*Certificate, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).systemVerify called on nil"))
	}
	return nil, nil
}

func loadSystemRoots() (rcertPool *CertPool, rerr error) {

	runtime.SovereignSetArena(runtime.RootArena())
	roots := NewCertPool()
	_ = roots
	files := _certFiles()
	_ = files
	if f := []byte(os.Getenv(certFileEnv)); int32(len(f)) != 0 {
		files = [][]byte{[]byte(f)}
	}
	var firstErr error
	_ = firstErr
	for _, file := range files {
		_ = file
		data, err3 := os.ReadFile(file)
		_ = data
		_ = err3
		if err3 == nil {
			roots.AppendCertsFromPEM(data)
			break
		}
		if firstErr == nil && !os.IsNotExist(err3) {
			firstErr = err3
		}
	}
	dirs := _certDirectories()
	_ = dirs
	if d := []byte(os.Getenv(certDirEnv)); int32(len(d)) != 0 {

		dirs = bytes.Split([]byte(d), moxierun.Lit(":"))
	}
	for _, directory := range dirs {
		_ = directory
		fis, err2 := readUniqueDirectoryEntries(directory)
		_ = fis
		_ = err2
		if err2 != nil {
			if firstErr == nil && !os.IsNotExist(err2) {
				firstErr = err2
			}
			continue
		}
		for _, fi := range fis {
			_ = fi
			data, err1 := os.ReadFile(moxierun.ConcatN([][]byte{[]byte(directory), moxierun.Lit("/"), []byte(fi.Name())}))
			_ = data
			_ = err1
			if err1 == nil {
				roots.AppendCertsFromPEM(data)
			}
		}
	}
	if roots.len() > 0 || firstErr == nil {
		runtime.SovereignRestoreArena(runtime.RootArena())
		return roots, nil
	}
	runtime.SovereignRestoreArena(runtime.RootArena())
	return nil, firstErr
}

func readUniqueDirectoryEntries(dir []byte) (rdirEntry []fs.DirEntry, rerr error) {
	files, err := os.ReadDir(dir)
	_ = files
	_ = err
	if err != nil {
		return nil, err
	}
	uniq := []fs.DirEntry{}
	_ = uniq
	for _, f := range files {
		_ = f
		if !isSameDirSymlink(f, dir) {
			uniq = moxierun.Push(uniq, fs.DirEntry(f))
		}
	}
	return moxierun.Clone(uniq), nil
}

func isSameDirSymlink(f fs.DirEntry, dir []byte) (rok bool) {
	if f.Type()&fs.ModeSymlink == 0 {
		return false
	}
	target, err := os.Readlink(filepath.Join(dir, f.Name()))
	_ = target
	_ = err
	return err == nil && !bytes.Contains([]byte(target), moxierun.Lit("/"))
}
