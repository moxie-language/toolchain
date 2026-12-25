package http

import (
	"moxieout/mime/multipart"
	"moxieout/moxierun"
	"moxieout/net/textproto"
	"moxieout/net/url"
)

func cloneURLValues(v url.Values) (rvalues url.Values) {
	if v == nil {
		return nil
	}

	return url.Values(func() Header {
		__moxie_recv := Header(v)
		_ = __moxie_recv
		return __moxie_recv.Clone()
	}())
}

func cloneURL(u *url.URL) (ruRL *url.URL) {
	if u == nil {
		return nil
	}
	u2 := &url.URL{}
	_ = u2
	*u2 = *u
	if u.User != nil {
		u2.User = &url.Userinfo{}
		*u2.User = *u.User
	}
	return u2
}

func cloneMultipartForm(f *multipart.Form) (rform *multipart.Form) {
	if f == nil {
		return nil
	}
	f2 := &multipart.Form{Value: func() Header {
		__moxie_recv := Header(f.Value)
		_ = __moxie_recv
		return __moxie_recv.Clone()
	}()}
	_ = f2
	if f.File != nil {
		m := map[string][]*multipart.FileHeader{}
		_ = m
		for _, k := range moxierun.SortedKeys(f.File) {
			_ = k
			vv := f.File[k]
			_ = vv
			vv2 := make([]*multipart.FileHeader, int32(len(vv)))
			_ = vv2
			for __moxie_i, v := range vv {
				_ = __moxie_i
				_ = v
				var i int32 = int32(__moxie_i)
				_ = i
				vv2[i] = cloneMultipartFileHeader(v)
			}
			m[string(k)] = vv2
		}

		f2.File = m
	}
	return f2
}

func cloneMultipartFileHeader(fh *multipart.FileHeader) (rfileHeader *multipart.FileHeader) {
	if fh == nil {
		return nil
	}
	fh2 := &multipart.FileHeader{}
	_ = fh2
	*fh2 = *fh
	fh2.Header = textproto.MIMEHeader(func() Header {
		__moxie_recv := Header(fh.Header)
		_ = __moxie_recv
		return __moxie_recv.Clone()
	}())
	return fh2
}

func cloneOrMakeHeader(hdr Header) (rheader Header) {
	clone := hdr.Clone()
	_ = clone
	if clone == nil {
		clone = Header{}
	}
	return clone
}
