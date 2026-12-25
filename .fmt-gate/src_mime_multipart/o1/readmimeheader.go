package multipart

import (
	"moxieout/net/textproto"
)

func readMIMEHeader(r *textproto.Reader, maxMemory int64, maxHeaders int64) (rmIMEHeader textproto.MIMEHeader, rerr error) {
	return r.ReadMIMEHeader()
}
