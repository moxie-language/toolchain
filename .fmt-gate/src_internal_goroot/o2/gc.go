package goroot

import (
	"moxieout/bytes"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/os/exec"
	"moxieout/path/filepath"
)

func IsStandardPackage(goroot []byte, compiler []byte, path []byte) (out bool) {
	switch {
	case moxierun.BytesEqual(compiler, moxierun.Lit("gc")):
		dir := filepath.Join(goroot, moxierun.Lit("src"), path)
		dirents, err := os.ReadDir(dir)
		if err != nil {
			return false
		}
		for _, dirent := range dirents {
			_ = dirent
			if bytes.HasSuffix([]byte(dirent.Name()), moxierun.Lit(".go")) {
				return true
			}
		}
		return false
	case moxierun.BytesEqual(compiler, moxierun.Lit("gccgo")):
		return gccgoSearch.isStandard(path)
	default:
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("unknown compiler "), []byte(compiler)))
	}
	panic("moxie: unreachable")
}

type gccgoDirs struct {
	done bool
	dirs [][]byte
}

var gccgoSearch gccgoDirs

func (gd *gccgoDirs) init() {
	if gd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: goroot.(*gccgoDirs).init called on nil"))
	}
	gccgo := []byte(os.Getenv(moxierun.Lit("GCCGO")))
	_ = gccgo
	if int32(len(gccgo)) == 0 {
		gccgo = moxierun.Lit("gccgo")
	}
	bin, err := exec.LookPath(gccgo)
	_ = bin
	_ = err
	if err != nil {
		return
	}
	allDirs, err := func() ([]byte, error) {
		__moxie_recv := exec.Command(bin, moxierun.Lit("-print-search-dirs"))
		_ = __moxie_recv
		return __moxie_recv.Output()
	}()
	_ = allDirs
	_ = err
	if err != nil {
		return
	}
	versionB, err := func() ([]byte, error) {
		__moxie_recv := exec.Command(bin, moxierun.Lit("-dumpversion"))
		_ = __moxie_recv
		return __moxie_recv.Output()
	}()
	_ = versionB
	_ = err
	if err != nil {
		return
	}
	version := bytes.TrimSpace([]byte(versionB))
	_ = version
	machineB, err := func() ([]byte, error) {
		__moxie_recv := exec.Command(bin, moxierun.Lit("-dumpmachine"))
		_ = __moxie_recv
		return __moxie_recv.Output()
	}()
	_ = machineB
	_ = err
	if err != nil {
		return
	}
	machine := bytes.TrimSpace([]byte(machineB))
	_ = machine
	dirsEntries := bytes.Split([]byte(allDirs), moxierun.Lit("\n"))
	_ = dirsEntries
	var prefix = moxierun.Lit("libraries: =")
	_ = prefix
	var dirs [][]byte
	_ = dirs
	for _, dirEntry := range dirsEntries {
		_ = dirEntry
		if bytes.HasPrefix(dirEntry, prefix) {
			dirs = filepath.SplitList(bytes.TrimPrefix(dirEntry, prefix))
			break
		}
	}
	if int32(len(dirs)) == 0 {
		return
	}
	var lastDirs [][]byte
	_ = lastDirs
	for _, dir := range dirs {
		_ = dir
		goDir := filepath.Join(dir, moxierun.Lit("go"), version)
		_ = goDir
		if fi, err := os.Stat(goDir); err == nil && fi.IsDir() {
			gd.dirs = moxierun.Push(gd.dirs, goDir)
			goDir = filepath.Join(goDir, machine)
			if fi, err = os.Stat(goDir); err == nil && fi.IsDir() {
				gd.dirs = moxierun.Push(gd.dirs, goDir)
			}
		}
		if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
			lastDirs = moxierun.Push(lastDirs, dir)
		}
	}
	gd.dirs = moxierun.Push(gd.dirs, lastDirs...)
}

func (gd *gccgoDirs) isStandard(path []byte) (out bool) {
	if gd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: goroot.(*gccgoDirs).isStandard called on nil"))
	}

	i := bytes.Index(path, moxierun.Lit("/"))
	_ = i
	if i < 0 {
		i = int32(len(path))
	}
	if bytes.Contains(moxierun.Reslice(path, int32(0), int32(i)), moxierun.Lit(".")) {
		return false
	}
	if moxierun.BytesEqual(path, moxierun.Lit("unsafe")) {

		return true
	}
	if !gd.done {
		gd.done = true
		gd.init()
	}
	if gd.dirs == nil {

		return true
	}
	for _, dir := range gd.dirs {
		_ = dir
		full := moxierun.Concat([]byte(filepath.Join(dir, path)), moxierun.Lit(".gox"))
		_ = full
		if fi, err := os.Stat(full); err == nil && !fi.IsDir() {
			return true
		}
	}
	return false
}

//mxtogo:generated stringer
func (v gccgoDirs) String() string {
	return string(moxierun.Render(v))
}
