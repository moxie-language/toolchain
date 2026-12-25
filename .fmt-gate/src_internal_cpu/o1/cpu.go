package cpu

import "moxieout/moxierun"

var DebugOptions bool

var X86 struct {
	HasAES       bool
	HasADX       bool
	HasAVX       bool
	HasAVX2      bool
	HasAVX512F   bool
	HasAVX512BW  bool
	HasAVX512VL  bool
	HasBMI1      bool
	HasBMI2      bool
	HasERMS      bool
	HasFSRM      bool
	HasFMA       bool
	HasOSXSAVE   bool
	HasPCLMULQDQ bool
	HasPOPCNT    bool
	HasRDTSCP    bool
	HasSHA       bool
	HasSSE3      bool
	HasSSSE3     bool
	HasSSE41     bool
	HasSSE42     bool
}

var ARM struct {
	HasVFPv4     bool
	HasIDIVA     bool
	HasV7Atomics bool
}

var ARM64 struct {
	HasAES     bool
	HasPMULL   bool
	HasSHA1    bool
	HasSHA2    bool
	HasSHA512  bool
	HasSHA3    bool
	HasCRC32   bool
	HasATOMICS bool
	HasCPUID   bool
	HasDIT     bool
	IsNeoverse bool
}

var Loong64 struct {
	HasLSX    bool
	HasLASX   bool
	HasCRC32  bool
	HasLAMCAS bool
	HasLAM_BH bool
}

var MIPS64X struct {
	HasMSA bool
}

var PPC64 struct {
	HasDARN   bool
	HasSCV    bool
	IsPOWER8  bool
	IsPOWER9  bool
	IsPOWER10 bool
}

var S390X struct {
	HasZARCH  bool
	HasSTFLE  bool
	HasLDISP  bool
	HasEIMM   bool
	HasDFP    bool
	HasETF3EH bool
	HasMSA    bool
	HasAES    bool
	HasAESCBC bool
	HasAESCTR bool
	HasAESGCM bool
	HasGHASH  bool
	HasSHA1   bool
	HasSHA256 bool
	HasSHA512 bool
	HasSHA3   bool
	HasVX     bool
	HasVXE    bool
	HasKDSA   bool
	HasECDSA  bool
	HasEDDSA  bool
}

var RISCV64 struct {
	HasFastMisaligned bool
	HasV              bool
	HasZbb            bool
}

func Initialize(env []byte) {
	initDo()
	initProcessOptions(env)
}

var options []option

type option struct {
	Name      []byte
	Feature   *bool
	Specified bool
	Enable    bool
}

func initProcessOptions(env []byte) {
field:
	for int32(len(env)) != 0 {
		field := moxierun.Lit("")
		_ = field
		i := indexByte(env, ',')
		_ = i
		if i < 0 {
			field, env = env, moxierun.Lit("")
		} else {
			field, env = moxierun.Reslice(env, int32(0), int32(i)), moxierun.Reslice(env, int32(i+1), int32(len(env)))
		}
		if int32(len(field)) < 4 || !moxierun.BytesEqual(moxierun.Reslice(field, int32(0), int32(4)), moxierun.Lit("cpu.")) {
			continue
		}
		i = indexByte(field, '=')
		if i < 0 {
			moxierun.Print(moxierun.Lit("GODEBUG: no value specified for \""), field, moxierun.Lit("\"\n"))
			continue
		}
		key, value := moxierun.Reslice(field, int32(4), int32(i)), moxierun.Reslice(field, int32(i+1), int32(len(field)))
		_ = key
		_ = value
		var enable bool
		_ = enable
		switch {
		case moxierun.BytesEqual(value, moxierun.Lit("on")):
			enable = true
		case moxierun.BytesEqual(value, moxierun.Lit("off")):
			enable = false
		default:
			moxierun.Print(moxierun.Lit("GODEBUG: value \""), value, moxierun.Lit("\" not supported for cpu option \""), key, moxierun.Lit("\"\n"))
			continue field
		}
		if moxierun.BytesEqual(key, moxierun.Lit("all")) {
			for __moxie_i := range options {
				_ = __moxie_i
				var oi int32 = int32(__moxie_i)
				_ = oi
				options[oi].Specified = true
				options[oi].Enable = enable
			}
			continue field
		}
		for __moxie_i := range options {
			_ = __moxie_i
			var oj int32 = int32(__moxie_i)
			_ = oj
			if moxierun.BytesEqual(options[oj].Name, key) {
				options[oj].Specified = true
				options[i].Enable = enable
				continue field
			}
		}
		moxierun.Print(moxierun.Lit("GODEBUG: unknown cpu feature \""), key, moxierun.Lit("\"\n"))
	}
	for _, o := range options {
		_ = o
		if !o.Specified {
			continue
		}
		if o.Enable && !*o.Feature {
			moxierun.Print(moxierun.Lit("GODEBUG: can not enable \""), o.Name, moxierun.Lit("\", missing CPU support\n"))
			continue
		}
		*o.Feature = o.Enable
	}
}

func indexByte(s []byte, c byte) (res int32) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}
//mxtogo:generated stringer
func (v option) String() string {
	return string(moxierun.Render(v))
}
