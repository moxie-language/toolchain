package filepath

import (
	"moxieout/errors"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

var isWindowsDot = false

func volumeNameLen(path []byte) (n int32) { return 0 }

func walkSymlinks(path []byte) (out []byte, werr error) {
	volLen := volumeNameLen(path)
	_ = volLen
	pathSeparator := []byte{byte(os.PathSeparator)}
	_ = pathSeparator
	if volLen < int32(len(path)) && os.IsPathSeparator(path[volLen]) {
		volLen++
	}
	vol := moxierun.Reslice(path, int32(0), int32(volLen))
	_ = vol
	dest := vol
	_ = dest
	var linksWalked int32 = 0
	_ = linksWalked
	for start, end := volLen, volLen; start < int32(len(path)); start = end {
		for start < int32(len(path)) && os.IsPathSeparator(path[start]) {
			start++
		}
		end = start
		for end < int32(len(path)) && !os.IsPathSeparator(path[end]) {
			end++
		}

		if end == start {

			break
		} else if moxierun.BytesEqual(moxierun.Reslice(path, int32(start), int32(end)), moxierun.Lit(".")) {

			continue
		} else if moxierun.BytesEqual(moxierun.Reslice(path, int32(start), int32(end)), moxierun.Lit("..")) {

			var r int32
			_ = r
			for r = int32(len(dest)) - 1; r >= volLen; r-- {
				if os.IsPathSeparator(dest[r]) {
					break
				}
			}
			if r < volLen || moxierun.BytesEqual(moxierun.Reslice(dest, int32(r+1), int32(len(dest))), moxierun.Lit("..")) {

				if int32(len(dest)) > volLen {
					dest = moxierun.Concat([]byte(dest), []byte(pathSeparator))
				}
				dest = moxierun.Concat([]byte(dest), moxierun.Lit(".."))
			} else {

				dest = moxierun.Resize(dest, r)
			}
			continue
		}

		if int32(len(dest)) > volumeNameLen(dest) && !os.IsPathSeparator(dest[int32(len(dest))-1]) {
			dest = moxierun.Concat([]byte(dest), []byte(pathSeparator))
		}
		dest = moxierun.Concat([]byte(dest), moxierun.Reslice(path, int32(start), int32(end)))

		fi, err := os.Lstat(dest)
		_ = fi
		_ = err
		if err != nil {
			return moxierun.Lit(""), err
		}
		mode := fi.Mode()
		_ = mode
		if mode&fs.ModeSymlink == 0 {
			if !mode.IsDir() && end < int32(len(path)) {
				return moxierun.Lit(""), func() error {
					__moxie_iface := syscall.ENOTDIR
					return &__moxie_iface
				}()
			}
			continue
		}

		linksWalked++
		if linksWalked > 255 {
			return moxierun.Lit(""), errors.New(moxierun.Lit("EvalSymlinks: too many links"))
		}
		link, err := os.Readlink(dest)
		_ = link
		_ = err
		if err != nil {
			return moxierun.Lit(""), err
		}
		if isWindowsDot && !IsAbs(link) {

			break
		}
		path = moxierun.Concat([]byte(link), moxierun.Reslice(path, int32(end), int32(len(path))))
		v := volumeNameLen(link)
		_ = v
		if v > 0 {

			if v < int32(len(link)) && os.IsPathSeparator(link[v]) {
				v++
			}
			vol = []byte(link[:v])
			dest = vol
			end = int32(len(vol))
		} else if int32(len(link)) > 0 && os.IsPathSeparator(link[0]) {

			dest = []byte(link[:1])
			end = 1
			vol = []byte(link[:1])
			volLen = 1
		} else {

			var r int32
			_ = r
			for r = int32(len(dest)) - 1; r >= volLen; r-- {
				if os.IsPathSeparator(dest[r]) {
					break
				}
			}
			if r < volLen {
				dest = vol
			} else {
				dest = moxierun.Resize(dest, r)
			}
			end = 0
		}
	}
	return []byte(Clean(dest)), nil
}
