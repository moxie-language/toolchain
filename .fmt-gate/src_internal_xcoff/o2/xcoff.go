package xcoff

import (
	"moxieout/encoding/binary"
	"moxieout/moxierun"
)

type FileHeader32 struct {
	Fmagic   uint16
	Fnscns   uint16
	Ftimedat uint32
	Fsymptr  uint32
	Fnsyms   uint32
	Fopthdr  uint16
	Fflags   uint16
}

type FileHeader64 struct {
	Fmagic   uint16
	Fnscns   uint16
	Ftimedat uint32
	Fsymptr  uint64
	Fopthdr  uint16
	Fflags   uint16
	Fnsyms   uint32
}

var FILHSZ_32 int32 = 20

var FILHSZ_64 int32 = 24

var U802TOCMAGIC uint16 = 0737

var U64_TOCMAGIC uint16 = 0767

var F_RELFLG int64 = 0x0001

var F_EXEC int64 = 0x0002

var F_LNNO int64 = 0x0004

var F_FDPR_PROF int64 = 0x0010

var F_FDPR_OPTI int64 = 0x0020

var F_DSA int64 = 0x0040

var F_VARPG int64 = 0x0100

var F_DYNLOAD int64 = 0x1000

var F_SHROBJ int64 = 0x2000

var F_LOADONLY int64 = 0x4000

type SectionHeader32 struct {
	Sname    []byte
	Spaddr   uint32
	Svaddr   uint32
	Ssize    uint32
	Sscnptr  uint32
	Srelptr  uint32
	Slnnoptr uint32
	Snreloc  uint16
	Snlnno   uint16
	Sflags   uint32
}

type SectionHeader64 struct {
	Sname    []byte
	Spaddr   uint64
	Svaddr   uint64
	Ssize    uint64
	Sscnptr  uint64
	Srelptr  uint64
	Slnnoptr uint64
	Snreloc  uint32
	Snlnno   uint32
	Sflags   uint32
	Spad     uint32
}

var SHDR32_HSZ int64 = 8 + 6*4 + 2 + 2 + 4

var SHDR64_HSZ int64 = 8 + 6*8 + 4 + 4 + 4 + 4

var SYMENT32_HSZ int64 = 8 + 4 + 2 + 2 + 1 + 1

var LDYMSYM32_HSZ int64 = 8 + 4 + 2 + 1 + 1 + 4 + 4

func decodeSectionHeader32(b []byte, sh *SectionHeader32) {
	be := binary.BigEndian()
	_ = be
	sh.Sname = moxierun.Reslice(b, int32(0), int32(8))
	sh.Spaddr = be.Uint32(moxierun.Reslice(b, int32(8), int32(12)))
	sh.Svaddr = be.Uint32(moxierun.Reslice(b, int32(12), int32(16)))
	sh.Ssize = be.Uint32(moxierun.Reslice(b, int32(16), int32(20)))
	sh.Sscnptr = be.Uint32(moxierun.Reslice(b, int32(20), int32(24)))
	sh.Srelptr = be.Uint32(moxierun.Reslice(b, int32(24), int32(28)))
	sh.Slnnoptr = be.Uint32(moxierun.Reslice(b, int32(28), int32(32)))
	sh.Snreloc = be.Uint16(moxierun.Reslice(b, int32(32), int32(34)))
	sh.Snlnno = be.Uint16(moxierun.Reslice(b, int32(34), int32(36)))
	sh.Sflags = be.Uint32(moxierun.Reslice(b, int32(36), int32(40)))
}

func decodeSectionHeader64(b []byte, sh *SectionHeader64) {
	be := binary.BigEndian()
	_ = be
	sh.Sname = moxierun.Reslice(b, int32(0), int32(8))
	sh.Spaddr = be.Uint64(moxierun.Reslice(b, int32(8), int32(16)))
	sh.Svaddr = be.Uint64(moxierun.Reslice(b, int32(16), int32(24)))
	sh.Ssize = be.Uint64(moxierun.Reslice(b, int32(24), int32(32)))
	sh.Sscnptr = be.Uint64(moxierun.Reslice(b, int32(32), int32(40)))
	sh.Srelptr = be.Uint64(moxierun.Reslice(b, int32(40), int32(48)))
	sh.Slnnoptr = be.Uint64(moxierun.Reslice(b, int32(48), int32(56)))
	sh.Snreloc = be.Uint32(moxierun.Reslice(b, int32(56), int32(60)))
	sh.Snlnno = be.Uint32(moxierun.Reslice(b, int32(60), int32(64)))
	sh.Sflags = be.Uint32(moxierun.Reslice(b, int32(64), int32(68)))
	sh.Spad = be.Uint32(moxierun.Reslice(b, int32(68), int32(72)))
}

func decodeSymEnt32(b []byte, se *SymEnt32) {
	be := binary.BigEndian()
	_ = be
	se.Nname = moxierun.Reslice(b, int32(0), int32(8))
	se.Nvalue = be.Uint32(moxierun.Reslice(b, int32(8), int32(12)))
	se.Nscnum = be.Uint16(moxierun.Reslice(b, int32(12), int32(14)))
	se.Ntype = be.Uint16(moxierun.Reslice(b, int32(14), int32(16)))
	se.Nsclass = b[16]
	se.Nnumaux = b[17]
}

func decodeLoaderSymbol32(b []byte, l *LoaderSymbol32) {
	be := binary.BigEndian()
	_ = be
	l.Lname = moxierun.Reslice(b, int32(0), int32(8))
	l.Lvalue = be.Uint32(moxierun.Reslice(b, int32(8), int32(12)))
	l.Lscnum = be.Uint16(moxierun.Reslice(b, int32(12), int32(14)))
	l.Lsmtype = b[14]
	l.Lsmclas = b[15]
	l.Lifile = be.Uint32(moxierun.Reslice(b, int32(16), int32(20)))
	l.Lparm = be.Uint32(moxierun.Reslice(b, int32(20), int32(24)))
}

var STYP_DWARF uint32 = 0x0010

var STYP_TEXT uint32 = 0x0020

var STYP_DATA uint32 = 0x0040

var STYP_BSS uint32 = 0x0080

var STYP_EXCEPT uint32 = 0x0100

var STYP_INFO uint32 = 0x0200

var STYP_TDATA uint32 = 0x0400

var STYP_TBSS uint32 = 0x0800

var STYP_LOADER uint32 = 0x1000

var STYP_DEBUG uint32 = 0x2000

var STYP_TYPCHK uint32 = 0x4000

var STYP_OVRFLO uint32 = 0x8000

var SSUBTYP_DWINFO uint32 = 0x10000

var SSUBTYP_DWLINE uint32 = 0x20000

var SSUBTYP_DWPBNMS int64 = 0x30000

var SSUBTYP_DWPBTYP int64 = 0x40000

var SSUBTYP_DWARNGE int64 = 0x50000

var SSUBTYP_DWABREV uint32 = 0x60000

var SSUBTYP_DWSTR uint32 = 0x70000

var SSUBTYP_DWRNGES uint32 = 0x80000

var SSUBTYP_DWLOC int64 = 0x90000

var SSUBTYP_DWFRAME int64 = 0xA0000

var SSUBTYP_DWMAC int64 = 0xB0000

type SymEnt32 struct {
	Nname   []byte
	Nvalue  uint32
	Nscnum  uint16
	Ntype   uint16
	Nsclass uint8
	Nnumaux uint8
}

type SymEnt64 struct {
	Nvalue  uint64
	Noffset uint32
	Nscnum  uint16
	Ntype   uint16
	Nsclass uint8
	Nnumaux uint8
}

var SYMESZ int64 = 18

var N_DEBUG int64 = -2

var N_ABS int64 = -1

var N_UNDEF int64 = 0

var SYM_V_INTERNAL int64 = 0x1000

var SYM_V_HIDDEN int64 = 0x2000

var SYM_V_PROTECTED int64 = 0x3000

var SYM_V_EXPORTED int64 = 0x4000

var SYM_TYPE_FUNC uint16 = 0x0020

var C_NULL int32 = 0

var C_EXT int32 = 2

var C_STAT int32 = 3

var C_BLOCK int32 = 100

var C_FCN int32 = 101

var C_FILE int32 = 103

var C_HIDEXT int32 = 107

var C_BINCL int32 = 108

var C_EINCL int32 = 109

var C_WEAKEXT int32 = 111

var C_DWARF int32 = 112

var C_GSYM int32 = 128

var C_LSYM int32 = 129

var C_PSYM int32 = 130

var C_RSYM int32 = 131

var C_RPSYM int32 = 132

var C_STSYM int32 = 133

var C_BCOMM int32 = 135

var C_ECOML int32 = 136

var C_ECOMM int32 = 137

var C_DECL int32 = 140

var C_ENTRY int32 = 141

var C_FUN int32 = 142

var C_BSTAT int32 = 143

var C_ESTAT int32 = 144

var C_GTLS int32 = 145

var C_STTLS int32 = 146

type AuxFcn32 struct {
	Xexptr   uint32
	Xfsize   uint32
	Xlnnoptr uint32
	Xendndx  uint32
	Xpad     uint16
}

type AuxFcn64 struct {
	Xlnnoptr uint64
	Xfsize   uint32
	Xendndx  uint32
	Xpad     uint8
	Xauxtype uint8
}

type AuxSect64 struct {
	Xscnlen  uint64
	Xnreloc  uint64
	pad      uint8
	Xauxtype uint8
}

type AuxCSect32 struct {
	Xscnlen   uint32
	Xparmhash uint32
	Xsnhash   uint16
	Xsmtyp    uint8
	Xsmclas   uint8
	Xstab     uint32
	Xsnstab   uint16
}

type AuxCSect64 struct {
	Xscnlenlo uint32
	Xparmhash uint32
	Xsnhash   uint16
	Xsmtyp    uint8
	Xsmclas   uint8
	Xscnlenhi uint32
	Xpad      uint8
	Xauxtype  uint8
}

var _AUX_EXCEPT int64 = 255

var _AUX_FCN int64 = 254

var _AUX_SYM int64 = 253

var _AUX_FILE int64 = 252

var _AUX_CSECT int64 = 251

var _AUX_SECT int64 = 250

var XTY_ER int32 = 0

var XTY_SD int32 = 1

var XTY_LD int32 = 2

var XTY_CM int32 = 3

var XFT_FN int32 = 0

var XFT_CT int32 = 1

var XFT_CV int32 = 2

var XFT_CD int32 = 128

var XMC_PR int32 = 0

var XMC_RO int32 = 1

var XMC_DB int32 = 2

var XMC_TC int32 = 3

var XMC_UA int32 = 4

var XMC_RW int32 = 5

var XMC_GL int32 = 6

var XMC_XO int32 = 7

var XMC_SV int32 = 8

var XMC_BS int32 = 9

var XMC_DS int32 = 10

var XMC_UC int32 = 11

var XMC_TC0 int32 = 15

var XMC_TD int32 = 16

var XMC_SV64 int32 = 17

var XMC_SV3264 int32 = 18

var XMC_TL int32 = 20

var XMC_UL int32 = 21

var XMC_TE int32 = 22

type LoaderHeader32 struct {
	Lversion uint32
	Lnsyms   uint32
	Lnreloc  uint32
	Listlen  uint32
	Lnimpid  uint32
	Limpoff  uint32
	Lstlen   uint32
	Lstoff   uint32
}

type LoaderHeader64 struct {
	Lversion uint32
	Lnsyms   uint32
	Lnreloc  uint32
	Listlen  uint32
	Lnimpid  uint32
	Lstlen   uint32
	Limpoff  uint64
	Lstoff   uint64
	Lsymoff  uint64
	Lrldoff  uint64
}

var LDHDRSZ_32 int64 = 32

var LDHDRSZ_64 int64 = 56

type LoaderSymbol32 struct {
	Lname   []byte
	Lvalue  uint32
	Lscnum  uint16
	Lsmtype uint8
	Lsmclas uint8
	Lifile  uint32
	Lparm   uint32
}

type LoaderSymbol64 struct {
	Lvalue  uint64
	Loffset uint32
	Lscnum  uint16
	Lsmtype uint8
	Lsmclas uint8
	Lifile  uint32
	Lparm   uint32
}

type Reloc32 struct {
	Rvaddr  uint32
	Rsymndx uint32
	Rsize   uint8
	Rtype   uint8
}

type Reloc64 struct {
	Rvaddr  uint64
	Rsymndx uint32
	Rsize   uint8
	Rtype   uint8
}

var R_POS int64 = 0x00

var R_NEG int64 = 0x01

var R_REL int64 = 0x02

var R_TOC int64 = 0x03

var R_TRL int64 = 0x12

var R_TRLA int64 = 0x13

var R_GL int64 = 0x05

var R_TCL int64 = 0x06

var R_RL int64 = 0x0C

var R_RLA int64 = 0x0D

var R_REF int64 = 0x0F

var R_BA int64 = 0x08

var R_RBA int64 = 0x18

var R_BR int64 = 0x0A

var R_RBR int64 = 0x1A

var R_TLS int64 = 0x20

var R_TLS_IE int64 = 0x21

var R_TLS_LD int64 = 0x22

var R_TLS_LE int64 = 0x23

var R_TLSM int64 = 0x24

var R_TLSML int64 = 0x25

var R_TOCU int64 = 0x30

var R_TOCL int64 = 0x31

//mxtogo:generated stringer
func (v FileHeader32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v FileHeader64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SectionHeader32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SectionHeader64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SymEnt32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SymEnt64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AuxFcn32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AuxFcn64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AuxSect64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AuxCSect32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AuxCSect64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LoaderHeader32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LoaderHeader64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LoaderSymbol32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LoaderSymbol64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Reloc32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Reloc64) String() string {
	return string(moxierun.Render(v))
}
