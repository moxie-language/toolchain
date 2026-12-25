//go:build !js

package os

import gos "os"

func UserHomeDir() ([]byte, error) {
	d, err := gos.UserHomeDir()
	return []byte(d), err
}

// ProcessState is opaque to Moxie code; the os/exec surface exposes it only as
// a handle.

func Getuid() int32 { return int32(gos.Getuid()) }

func Geteuid() int32 { return int32(gos.Geteuid()) }

func Getgid() int32 { return int32(gos.Getgid()) }

func Getegid() int32 { return int32(gos.Getegid()) }

func Readlink(name []byte) ([]byte, error) {
	t, err := gos.Readlink(string(name))
	return []byte(t), err
}

func Symlink(oldname, newname []byte) error {
	return gos.Symlink(string(oldname), string(newname))
}

func Link(oldname, newname []byte) error {
	return gos.Link(string(oldname), string(newname))
}

func Chown(name []byte, uid, gid int32) error {
	return gos.Chown(string(name), int(uid), int(gid))
}

func Lchown(name []byte, uid, gid int32) error {
	return gos.Lchown(string(name), int(uid), int(gid))
}

func Truncate(name []byte, size int64) error {
	return gos.Truncate(string(name), size)
}

func CreateTemp(dir, pattern []byte) (*File, error) {
	f, err := gos.CreateTemp(string(dir), string(pattern))
	if err != nil {
		return nil, err
	}
	return &File{f: f}, nil
}

func MkdirTemp(dir, pattern []byte) ([]byte, error) {
	d, err := gos.MkdirTemp(string(dir), string(pattern))
	return []byte(d), err
}
