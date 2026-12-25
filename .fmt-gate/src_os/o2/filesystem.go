package os

import "moxieout/moxierun"

func hasPrefix(s []byte, prefix []byte) (rok bool) {
	return int32(len(s)) >= int32(len(prefix)) && moxierun.BytesEqual([]byte(s[:int32(len(prefix))]), []byte(prefix))
}

type mountTable struct {
	mounts []mountPoint
}

var mountsHolder *mountTable

func (m *mountTable) add(prefix []byte, filesystem Filesystem) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*mountTable).add called on nil"))
	}
	m.mounts = moxierun.Push(m.mounts, mountPoint{[]byte(prefix), filesystem})
}

type mountPoint struct {
	prefix     []byte
	filesystem Filesystem
}

type Filesystem interface {
	OpenFile(name []byte, flag int32, perm FileMode) (uintptr, error)
	Mkdir(name []byte, perm FileMode) error
	Remove(name []byte) error
}

type FileHandle interface {
	Read(b []byte) (n int32, err error)
	ReadAt(b []byte, offset int64) (n int32, err error)
	Seek(offset int64, whence int32) (newoffset int64, err error)
	Sync() (err error)
	Write(b []byte) (n int32, err error)
	WriteAt(b []byte, offset int64) (n int32, err error)
	Close() (err error)
}

func findMount(path []byte) (rfilesystem Filesystem, rs []byte) {
	initFS()
	mounts := mountsHolder.mounts
	_ = mounts
	for i := int32(int32(len(mounts)) - 1); i >= 0; i-- {
		mount := mounts[i]
		_ = mount
		if hasPrefix(path, mount.prefix) {
			return moxierun.Clone(mount.filesystem), []byte(path[int32(len(mount.prefix))-1:])
		}
	}
	if isOS {

		return moxierun.Clone(mounts[0].filesystem), []byte(path)
	}
	return nil, []byte(path)
}

func Mount(prefix []byte, filesystem Filesystem) {
	if prefix[0] != '/' || prefix[int32(len(prefix))-1] != '/' {
		moxierun.Fatal(moxierun.Lit("os.Mount: invalid prefix"))
	}
	mountsHolder.add(prefix, filesystem)
}
//mxtogo:generated stringer
func (v mountTable) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v mountPoint) String() string {
	return string(moxierun.Render(v))
}
