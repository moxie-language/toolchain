package filepath

import (
	"moxieout/bytes"
	"moxieout/moxierun"
)

func HasPrefix(p []byte, prefix []byte) (ok bool) {
	return bytes.HasPrefix(p, prefix)
}

func splitList(path []byte) (out [][]byte) {
	if int32(len(path)) == 0 {
		return [][]byte{}
	}
	return bytes.Split(path, []byte{byte(ListSeparator)})
}

func abs(path []byte) (out []byte, aerr error) { return unixAbs(path) }

func join(elem [][]byte) (out []byte) {

	for __moxie_i, e := range elem {
		_ = __moxie_i
		_ = e
		var i int32 = int32(__moxie_i)
		_ = i
		if int32(len(e)) != 0 {
			return []byte(Clean(bytes.Join(moxierun.Reslice(elem, int32(i), int32(len(elem))), []byte{byte(Separator)})))
		}
	}
	return moxierun.Lit("")
}

func sameWord(a []byte, b []byte) (ok bool) { return moxierun.BytesEqual(a, b) }
