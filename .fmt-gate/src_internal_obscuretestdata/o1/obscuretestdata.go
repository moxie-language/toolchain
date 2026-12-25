package obscuretestdata

import (
	"moxieout/encoding/base64"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
)

func Rot13(data []byte) (dst []byte) {
	out := make([]byte, int32(len(data)))
	_ = out
	copy(out, data)
	for __moxie_i, c := range out {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		switch {
		case 'A' <= c && c <= 'M' || 'a' <= c && c <= 'm':
			out[i] = c + 13
		case 'N' <= c && c <= 'Z' || 'n' <= c && c <= 'z':
			out[i] = c - 13
		}
	}
	return []byte(out)
}

func DecodeToTempFile(name []byte) (path []byte, derr error) {
	f, ferr := os.Open(name)
	_ = f
	_ = ferr
	if ferr != nil {
		return moxierun.Lit(""), ferr
	}
	defer f.Close()
	tmp, terr := os.CreateTemp(moxierun.Lit(""), moxierun.Lit("obscuretestdata-decoded-"))
	_ = tmp
	_ = terr
	if terr != nil {
		return moxierun.Lit(""), terr
	}
	if _, werr := io.Copy(tmp, base64.NewDecoder(base64.StdEncoding(), f)); werr != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return moxierun.Lit(""), werr
	}
	if cerr := tmp.Close(); cerr != nil {
		os.Remove(tmp.Name())
		return moxierun.Lit(""), cerr
	}
	return []byte(tmp.Name()), nil
}

func ReadFile(name []byte) (data []byte, derr error) {
	f, err := os.Open(name)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(base64.NewDecoder(base64.StdEncoding(), f))
}
