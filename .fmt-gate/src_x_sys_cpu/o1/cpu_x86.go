package cpu

import (
	"moxieout/moxierun"
	"moxieout/runtime"
)

func init() {
	options = []option{{Name: moxierun.Lit("adx"), Feature: &X86.HasADX}, {Name: moxierun.Lit("aes"), Feature: &X86.HasAES}, {Name: moxierun.Lit("avx"), Feature: &X86.HasAVX}, {Name: moxierun.Lit("avx2"), Feature: &X86.HasAVX2}, {Name: moxierun.Lit("avx512"), Feature: &X86.HasAVX512}, {Name: moxierun.Lit("avx512f"), Feature: &X86.HasAVX512F}, {Name: moxierun.Lit("avx512cd"), Feature: &X86.HasAVX512CD}, {Name: moxierun.Lit("avx512er"), Feature: &X86.HasAVX512ER}, {Name: moxierun.Lit("avx512pf"), Feature: &X86.HasAVX512PF}, {Name: moxierun.Lit("avx512vl"), Feature: &X86.HasAVX512VL}, {Name: moxierun.Lit("avx512bw"), Feature: &X86.HasAVX512BW}, {Name: moxierun.Lit("avx512dq"), Feature: &X86.HasAVX512DQ}, {Name: moxierun.Lit("avx512ifma"), Feature: &X86.HasAVX512IFMA}, {Name: moxierun.Lit("avx512vbmi"), Feature: &X86.HasAVX512VBMI}, {Name: moxierun.Lit("avx512vnniw"), Feature: &X86.HasAVX5124VNNIW}, {Name: moxierun.Lit("avx5124fmaps"), Feature: &X86.HasAVX5124FMAPS}, {Name: moxierun.Lit("avx512vpopcntdq"), Feature: &X86.HasAVX512VPOPCNTDQ}, {Name: moxierun.Lit("avx512vpclmulqdq"), Feature: &X86.HasAVX512VPCLMULQDQ}, {Name: moxierun.Lit("avx512vnni"), Feature: &X86.HasAVX512VNNI}, {Name: moxierun.Lit("avx512gfni"), Feature: &X86.HasAVX512GFNI}, {Name: moxierun.Lit("avx512vaes"), Feature: &X86.HasAVX512VAES}, {Name: moxierun.Lit("avx512vbmi2"), Feature: &X86.HasAVX512VBMI2}, {Name: moxierun.Lit("avx512bitalg"), Feature: &X86.HasAVX512BITALG}, {Name: moxierun.Lit("avx512bf16"), Feature: &X86.HasAVX512BF16}, {Name: moxierun.Lit("amxtile"), Feature: &X86.HasAMXTile}, {Name: moxierun.Lit("amxint8"), Feature: &X86.HasAMXInt8}, {Name: moxierun.Lit("amxbf16"), Feature: &X86.HasAMXBF16}, {Name: moxierun.Lit("bmi1"), Feature: &X86.HasBMI1}, {Name: moxierun.Lit("bmi2"), Feature: &X86.HasBMI2}, {Name: moxierun.Lit("cx16"), Feature: &X86.HasCX16}, {Name: moxierun.Lit("erms"), Feature: &X86.HasERMS}, {Name: moxierun.Lit("fma"), Feature: &X86.HasFMA}, {Name: moxierun.Lit("osxsave"), Feature: &X86.HasOSXSAVE}, {Name: moxierun.Lit("pclmulqdq"), Feature: &X86.HasPCLMULQDQ}, {Name: moxierun.Lit("popcnt"), Feature: &X86.HasPOPCNT}, {Name: moxierun.Lit("rdrand"), Feature: &X86.HasRDRAND}, {Name: moxierun.Lit("rdseed"), Feature: &X86.HasRDSEED}, {Name: moxierun.Lit("sse3"), Feature: &X86.HasSSE3}, {Name: moxierun.Lit("sse41"), Feature: &X86.HasSSE41}, {Name: moxierun.Lit("sse42"), Feature: &X86.HasSSE42}, {Name: moxierun.Lit("ssse3"), Feature: &X86.HasSSSE3}, {Name: moxierun.Lit("avxifma"), Feature: &X86.HasAVXIFMA}, {Name: moxierun.Lit("avxvnni"), Feature: &X86.HasAVXVNNI}, {Name: moxierun.Lit("avxvnniint8"), Feature: &X86.HasAVXVNNIInt8}, {Name: moxierun.Lit("sse2"), Feature: &X86.HasSSE2, Required: moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("amd64"))}}

}

func cpuid(eaxArg uint32, ecxArg uint32) (eax uint32, ebx uint32, ecx uint32, edx uint32) {
	return 0, 0, 0, 0
}

func xgetbv() (eax uint32, edx uint32) { return 0, 0 }

func init() {
	Initialized = true
	maxID, _, _, _ := cpuid(0, 0)
	_ = maxID
	if maxID < 1 {
		return
	}
	_, _, ecx1, edx1 := cpuid(1, 0)
	_ = ecx1
	_ = edx1
	X86.HasSSE2 = isSet(26, edx1)
	X86.HasSSE3 = isSet(0, ecx1)
	X86.HasPCLMULQDQ = isSet(1, ecx1)
	X86.HasSSSE3 = isSet(9, ecx1)
	X86.HasFMA = isSet(12, ecx1)
	X86.HasCX16 = isSet(13, ecx1)
	X86.HasSSE41 = isSet(19, ecx1)
	X86.HasSSE42 = isSet(20, ecx1)
	X86.HasPOPCNT = isSet(23, ecx1)
	X86.HasAES = isSet(25, ecx1)
	X86.HasOSXSAVE = isSet(27, ecx1)
	X86.HasRDRAND = isSet(30, ecx1)
	var osSupportsAVX, osSupportsAVX512 bool
	_ = osSupportsAVX
	_ = osSupportsAVX512

	if X86.HasOSXSAVE {
		eax, _ := xgetbv()
		_ = eax

		osSupportsAVX = isSet(1, eax) && isSet(2, eax)

		osSupportsAVX512 = osSupportsAVX && isSet(5, eax) && isSet(6, eax) && isSet(7, eax)
	}
	X86.HasAVX = isSet(28, ecx1) && osSupportsAVX
	if maxID < 7 {
		return
	}
	eax7, ebx7, ecx7, edx7 := cpuid(7, 0)
	_ = eax7
	_ = ebx7
	_ = ecx7
	_ = edx7
	X86.HasBMI1 = isSet(3, ebx7)
	X86.HasAVX2 = isSet(5, ebx7) && osSupportsAVX
	X86.HasBMI2 = isSet(8, ebx7)
	X86.HasERMS = isSet(9, ebx7)
	X86.HasRDSEED = isSet(18, ebx7)
	X86.HasADX = isSet(19, ebx7)
	X86.HasAVX512 = isSet(16, ebx7) && osSupportsAVX512
	if X86.HasAVX512 {
		X86.HasAVX512F = true
		X86.HasAVX512CD = isSet(28, ebx7)
		X86.HasAVX512ER = isSet(27, ebx7)
		X86.HasAVX512PF = isSet(26, ebx7)
		X86.HasAVX512VL = isSet(31, ebx7)
		X86.HasAVX512BW = isSet(30, ebx7)
		X86.HasAVX512DQ = isSet(17, ebx7)
		X86.HasAVX512IFMA = isSet(21, ebx7)
		X86.HasAVX512VBMI = isSet(1, ecx7)
		X86.HasAVX5124VNNIW = isSet(2, edx7)
		X86.HasAVX5124FMAPS = isSet(3, edx7)
		X86.HasAVX512VPOPCNTDQ = isSet(14, ecx7)
		X86.HasAVX512VPCLMULQDQ = isSet(10, ecx7)
		X86.HasAVX512VNNI = isSet(11, ecx7)
		X86.HasAVX512GFNI = isSet(8, ecx7)
		X86.HasAVX512VAES = isSet(9, ecx7)
		X86.HasAVX512VBMI2 = isSet(6, ecx7)
		X86.HasAVX512BITALG = isSet(12, ecx7)
	}
	X86.HasAMXTile = isSet(24, edx7)
	X86.HasAMXInt8 = isSet(25, edx7)
	X86.HasAMXBF16 = isSet(22, edx7)

	if eax7 >= 1 {
		eax71, _, _, edx71 := cpuid(7, 1)
		_ = eax71
		_ = edx71
		if X86.HasAVX512 {
			X86.HasAVX512BF16 = isSet(5, eax71)
		}
		if X86.HasAVX {
			X86.HasAVXIFMA = isSet(23, eax71)
			X86.HasAVXVNNI = isSet(4, eax71)
			X86.HasAVXVNNIInt8 = isSet(4, edx71)
		}
	}
}

func isSet(bitpos int32, value uint32) (out bool) {
	return value&(uint32(1)<<uint32(bitpos)) != 0
}
