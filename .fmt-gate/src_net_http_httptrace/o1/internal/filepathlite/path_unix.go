package filepathlite

import (
	"moxieout/internal/bytealg"
	"moxieout/internal/stringslite"
	"moxieout/moxierun"
)

var Separator = '/'

var ListSeparator = ':'

func IsPathSeparator(c uint8) (okay bool) { return byte(Separator) == c }

func isLocal(path []byte) (okay bool) { return unixIsLocal(path) }

func localize(path []byte) (out []byte, err error) {
	if bytealg.IndexByteString(path, 0) >= 0 {
		return moxierun.Lit(""), errInvalidPath
	}
	return []byte(path), nil
}

func IsAbs(path []byte) (okay bool) { return stringslite.HasPrefix(path, moxierun.Lit("/")) }

func volumeNameLen(path []byte) (n int32) { return 0 }
