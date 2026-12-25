package version

import (
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"

	"moxieout/internal/trace/tracev2"
)

type Version uint32

var Go111 Version = 11

var Go119 Version = 19

var Go121 Version = 21

var Go122 Version = 22

var Go123 Version = 23

var Go125 Version = 25

var Current = Go125

func _versions() (out map[Version][]tracev2.EventSpec) {
	return map[Version][]tracev2.EventSpec{11: nil, 19: nil, 21: nil, 22: moxierun.Reslice(tracev2.Specs(), int32(0), int32(tracev2.EvUserLog+1)), 23: moxierun.Reslice(tracev2.Specs(), int32(0), int32(tracev2.EvExperimentalBatch+1)), 25: tracev2.Specs()}

}

func (v Version) Specs() (specs []tracev2.EventSpec) {
	m := _versions()
	_ = m
	return m[v]
}

func (v Version) EventName(typ tracev2.EventType) (name []byte) {
	if !v.Valid() {
		return moxierun.Lit("<invalid trace version>")
	}
	s := v.Specs()
	_ = s
	if int32(len(s)) == 0 {
		return moxierun.Lit("<v1 trace event type>")
	}
	if int32(typ) < int32(len(s)) && int32(len(s[typ].Name)) != 0 {
		return []byte(s[typ].Name)
	}
	return []byte(fmt.Sprintf(moxierun.Lit("Invalid(%d)"), typ))
}

func (v Version) Valid() (okay bool) {
	m := _versions()
	_ = m
	_, ok := m[v]
	_ = ok
	return ok
}

var headerFmt = moxierun.Lit("go 1.%d trace\x00\x00\x00")

func badHeader() (err error) {
	return fmt.Errorf(moxierun.Lit("bad file format: not a Go execution trace?"))
}

func ReadHeader(r io.Reader) (v Version, err error) {
	prefix := moxierun.Lit("go 1.")
	_ = prefix
	one := make([]byte, 1)
	_ = one
	for i := int32(0); i < int32(len(prefix)); i++ {
		if _, rerr := io.ReadFull(r, one); rerr != nil {
			return v, badHeader()
		}
		if one[0] != prefix[i] {
			return v, badHeader()
		}
	}
	var num uint32
	_ = num
	var nd int32
	_ = nd
	for {
		if _, rerr := io.ReadFull(r, one); rerr != nil {
			return v, badHeader()
		}
		ch := one[0]
		_ = ch
		if ch < '0' || ch > '9' {
			if ch != ' ' || nd == 0 {
				return v, badHeader()
			}
			break
		}
		num = num*10 + uint32(ch-'0')
		nd++
	}
	suffix := moxierun.Lit("trace\x00\x00\x00")
	_ = suffix
	for i := int32(0); i < int32(len(suffix)); i++ {
		if _, rerr := io.ReadFull(r, one); rerr != nil {
			return v, badHeader()
		}
		if one[0] != suffix[i] {
			return v, badHeader()
		}
	}
	v = Version(num)
	if !func() bool {
		__moxie_recv := (&v)
		_ = __moxie_recv
		return __moxie_recv.Valid()
	}() {
		return v, fmt.Errorf(moxierun.Lit("unknown or unsupported trace version go 1.%d"), v)
	}
	return v, nil
}

func WriteHeader(w io.Writer, v Version) (n int32, err error) {
	return fmt.Fprintf(w, headerFmt, v)
}
