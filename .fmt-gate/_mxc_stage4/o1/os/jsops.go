//go:build js

package os

import "errors"

// The browser target has no filesystem identity operations, symlinks, process
// uid or temp-directory creation. These return an error naming the operation
// rather than pretending to succeed.

func unavailable(op []byte) error {
	return errors.New(string(op) + " is not available on the browser target")
}

func UserHomeDir() ([]byte, error) { return nil, unavailable([]byte("os.UserHomeDir")) }

func Getuid() int32  { return 0 }
func Geteuid() int32 { return 0 }
func Getgid() int32  { return 0 }
func Getegid() int32 { return 0 }

func Readlink(name []byte) ([]byte, error)     { return nil, unavailable([]byte("os.Readlink")) }
func Symlink(oldname, newname []byte) error    { return unavailable([]byte("os.Symlink")) }
func Link(oldname, newname []byte) error       { return unavailable([]byte("os.Link")) }
func Chown(name []byte, uid, gid int32) error  { return unavailable([]byte("os.Chown")) }
func Lchown(name []byte, uid, gid int32) error { return unavailable([]byte("os.Lchown")) }
func Truncate(name []byte, size int64) error   { return unavailable([]byte("os.Truncate")) }

func CreateTemp(dir, pattern []byte) (*File, error) { return nil, unavailable([]byte("os.CreateTemp")) }
func MkdirTemp(dir, pattern []byte) ([]byte, error) { return nil, unavailable([]byte("os.MkdirTemp")) }
