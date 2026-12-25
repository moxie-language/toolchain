package cpu

import (
	"moxieout/bytes"
	"moxieout/moxierun"
	"moxieout/os"
)

var Initialized bool

var X86 struct {
	HasAES              bool
	HasADX              bool
	HasAVX              bool
	HasAVX2             bool
	HasAVX512           bool
	HasAVX512F          bool
	HasAVX512CD         bool
	HasAVX512ER         bool
	HasAVX512PF         bool
	HasAVX512VL         bool
	HasAVX512BW         bool
	HasAVX512DQ         bool
	HasAVX512IFMA       bool
	HasAVX512VBMI       bool
	HasAVX5124VNNIW     bool
	HasAVX5124FMAPS     bool
	HasAVX512VPOPCNTDQ  bool
	HasAVX512VPCLMULQDQ bool
	HasAVX512VNNI       bool
	HasAVX512GFNI       bool
	HasAVX512VAES       bool
	HasAVX512VBMI2      bool
	HasAVX512BITALG     bool
	HasAVX512BF16       bool
	HasAMXTile          bool
	HasAMXInt8          bool
	HasAMXBF16          bool
	HasBMI1             bool
	HasBMI2             bool
	HasCX16             bool
	HasERMS             bool
	HasFMA              bool
	HasOSXSAVE          bool
	HasPCLMULQDQ        bool
	HasPOPCNT           bool
	HasRDRAND           bool
	HasRDSEED           bool
	HasSSE2             bool
	HasSSE3             bool
	HasSSSE3            bool
	HasSSE41            bool
	HasSSE42            bool
	HasAVXIFMA          bool
	HasAVXVNNI          bool
	HasAVXVNNIInt8      bool
}

var ARM64 struct {
	HasFP       bool
	HasASIMD    bool
	HasEVTSTRM  bool
	HasAES      bool
	HasPMULL    bool
	HasSHA1     bool
	HasSHA2     bool
	HasCRC32    bool
	HasATOMICS  bool
	HasFPHP     bool
	HasASIMDHP  bool
	HasCPUID    bool
	HasASIMDRDM bool
	HasJSCVT    bool
	HasFCMA     bool
	HasLRCPC    bool
	HasDCPOP    bool
	HasSHA3     bool
	HasSM3      bool
	HasSM4      bool
	HasASIMDDP  bool
	HasSHA512   bool
	HasSVE      bool
	HasSVE2     bool
	HasASIMDFHM bool
	HasDIT      bool
	HasI8MM     bool
}

var ARM struct {
	HasSWP      bool
	HasHALF     bool
	HasTHUMB    bool
	Has26BIT    bool
	HasFASTMUL  bool
	HasFPA      bool
	HasVFP      bool
	HasEDSP     bool
	HasJAVA     bool
	HasIWMMXT   bool
	HasCRUNCH   bool
	HasTHUMBEE  bool
	HasNEON     bool
	HasVFPv3    bool
	HasVFPv3D16 bool
	HasTLS      bool
	HasVFPv4    bool
	HasIDIVA    bool
	HasIDIVT    bool
	HasVFPD32   bool
	HasLPAE     bool
	HasEVTSTRM  bool
	HasAES      bool
	HasPMULL    bool
	HasSHA1     bool
	HasSHA2     bool
	HasCRC32    bool
}

var Loong64 struct {
	HasLSX    bool
	HasLASX   bool
	HasCRC32  bool
	HasLAM_BH bool
	HasLAMCAS bool
}

var MIPS64X struct {
	HasMSA bool
}

var PPC64 struct {
	HasDARN  bool
	HasSCV   bool
	IsPOWER8 bool
	IsPOWER9 bool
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
}

var RISCV64 struct {
	HasFastMisaligned bool
	HasC              bool
	HasV              bool
	HasZba            bool
	HasZbb            bool
	HasZbs            bool
	HasZvbb           bool
	HasZvbc           bool
	HasZvkb           bool
	HasZvkt           bool
	HasZvkg           bool
	HasZvkn           bool
	HasZvknc          bool
	HasZvkng          bool
	HasZvks           bool
	HasZvksc          bool
	HasZvksg          bool
}

var options []option

type option struct {
	Name      []byte
	Feature   *bool
	Specified bool
	Enable    bool
	Required  bool
}

func init() {
	env := []byte(os.Getenv(moxierun.Lit("GODEBUG")))
	_ = env
field:
	for int32(len(env)) != 0 {
		field := moxierun.Lit("")
		_ = field
		i := bytes.IndexByte([]byte(env), ',')
		_ = i
		if i < 0 {
			field, env = env, moxierun.Lit("")
		} else {
			field, env = env[:i], env[i+1:]
		}
		if int32(len(field)) < 4 || !moxierun.BytesEqual(moxierun.Reslice(field, int32(0), int32(4)), moxierun.Lit("cpu.")) {
			continue
		}
		i = bytes.IndexByte(field, '=')
		if i < 0 {
			moxierun.Print(moxierun.Lit("GODEBUG sys/cpu: no value specified for \""), field, moxierun.Lit("\"\n"))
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
			moxierun.Print(moxierun.Lit("GODEBUG sys/cpu: value \""), value, moxierun.Lit("\" not supported for cpu option \""), key, moxierun.Lit("\"\n"))
			continue field
		}
		if moxierun.BytesEqual(key, moxierun.Lit("all")) {
			for __moxie_i := range options {
				_ = __moxie_i
				var idx int32 = int32(__moxie_i)
				_ = idx
				options[idx].Specified = true
				options[idx].Enable = enable || options[idx].Required
			}
			continue field
		}
		for __moxie_i := range options {
			_ = __moxie_i
			var idx int32 = int32(__moxie_i)
			_ = idx
			if moxierun.BytesEqual(options[idx].Name, key) {
				options[idx].Specified = true
				options[idx].Enable = enable
				continue field
			}
		}
		moxierun.Print(moxierun.Lit("GODEBUG sys/cpu: unknown cpu feature \""), key, moxierun.Lit("\"\n"))
	}
	for _, o := range options {
		_ = o
		if !o.Specified {
			continue
		}
		if o.Enable && !*o.Feature {
			moxierun.Print(moxierun.Lit("GODEBUG sys/cpu: can not enable \""), o.Name, moxierun.Lit("\", missing CPU support\n"))
			continue
		}
		if !o.Enable && o.Required {
			moxierun.Print(moxierun.Lit("GODEBUG sys/cpu: can not disable \""), o.Name, moxierun.Lit("\", required CPU feature\n"))
			continue
		}
		*o.Feature = o.Enable
	}
}

//mxtogo:generated stringer
func (v option) String() string {
	return string(moxierun.Render(v))
}
