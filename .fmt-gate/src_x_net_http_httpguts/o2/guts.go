package httpguts

import (
	"moxieout/bytes"
	"moxieout/moxierun"
	"moxieout/net/textproto"
)

func ValidTrailerHeader(name []byte) (out bool) {
	name = []byte(textproto.CanonicalMIMEHeaderKey(name))
	if bytes.HasPrefix(name, moxierun.Lit("If-")) || _badTrailer()[string(name)] {
		return false
	}
	return true
}

func _badTrailer() map[string]bool {
	return map[string]bool{"Authorization": true, "Cache-Control": true, "Connection": true, "Content-Encoding": true, "Content-Length": true, "Content-Range": true, "Content-Type": true, "Expect": true, "Host": true, "Keep-Alive": true, "Max-Forwards": true, "Pragma": true, "Proxy-Authenticate": true, "Proxy-Authorization": true, "Proxy-Connection": true, "Range": true, "Realm": true, "Te": true, "Trailer": true, "Transfer-Encoding": true, "Www-Authenticate": true}
}
