package pprof

import (
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
)

var ErrUnimplemented error

type Profile struct {
}

func StartCPUProfile(w io.Writer) (out error) { return nil }

func StopCPUProfile() {
}

func WriteHeapProfile(w io.Writer) (out error) { return nil }

func Lookup(name []byte) (out *Profile) { return nil }

func (p Profile) Name() (out []byte) { return moxierun.Lit("") }

func (p Profile) Count() (out int32) { return 0 }

func (p Profile) WriteTo(w io.Writer, debug int32) (out error) {
	return ErrUnimplemented
}

func Profiles() (out []*Profile) { return nil }

func init() { ErrUnimplemented = errors.New(moxierun.Lit("runtime/pprof: unimplemented")) }

//mxtogo:generated stringer
func (v Profile) String() string {
	return string(moxierun.Render(v))
}
