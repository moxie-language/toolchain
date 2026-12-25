package strconv

import "moxieout/internal/bytealg"

func index(s []byte, c byte) (ret int32) {
	return bytealg.IndexByteString(s, c)
}
