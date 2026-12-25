package syntax

import (
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime"
	"unsafe"
)

type Mode uint32

const (
	CheckBranches Mode = 1 << 0

	KeepComments = Mode(1 << 1)
)

type Error struct {
	Pos token.Pos
	Msg []byte
}

func (err Error) Error() (s string) {
	return string(moxierun.ConcatN([][]byte{[]byte(err.Pos.String()), moxierun.Lit(": "), []byte(err.Msg)}))
}

func (err Error) String() (s string) { return string(err.Error()) }

type ErrorHandler func(err error)

type Pragma unsafe.Pointer

type PragmaHandler func(pos token.Pos, blank bool, text []byte, current Pragma) Pragma

func Parse(base *token.PosBase, src io.Reader, errh ErrorHandler, pragh PragmaHandler, mode Mode) (_ *File, first error) {
	var p Parser
	_ = p
	p.init(base, src, errh, pragh, mode)
	p.Next()
	return p.fileOrNil(), p.First
}

func ParseBytes(base *token.PosBase, src []byte, errh ErrorHandler, pragh PragmaHandler, mode Mode) (_ *File, first error) {
	return ParseBytesArena(base, src, errh, pragh, mode, nil)
}

func ParseBytesArena(base *token.PosBase, src []byte, errh ErrorHandler, pragh PragmaHandler, mode Mode, arena *runtime.Arena) (_ *File, first error) {
	var p Parser
	_ = p
	p.Arena = arena
	p.initBytes(base, src, errh, pragh, mode)
	if arena == nil {
		return parseTop(&p)
	}
	saved := runtime.CurrentArena()
	_ = saved
	runtime.SetCurrentArena(arena)
	f, e := parseTop(&p)
	_ = f
	_ = e
	runtime.SetCurrentArena(saved)
	return f, e
}

func parseTop(p *Parser) (_ *File, first error) {
	p.Next()
	return p.fileOrNil(), p.First
}

func ParseFile(filename []byte, errh ErrorHandler, pragh PragmaHandler, mode Mode) (_ *File, err error) {
	f, err := os.Open(filename)
	_ = f
	_ = err
	if err != nil {
		if errh != nil {
			errh(err)
		}
		return nil, err
	}
	defer f.Close()
	return Parse(token.NewFileBase([]byte(filename)), f, errh, pragh, mode)
}

//mxtogo:generated stringer
func (v ErrorHandler) String() string {
	return string("func(err error)")
}

//mxtogo:generated stringer
func (v PragmaHandler) String() string {
	return string("func(pos token.Pos, blank bool, text string, current Pragma) Pragma")
}
