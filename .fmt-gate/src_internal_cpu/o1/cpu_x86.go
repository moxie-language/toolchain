package cpu

import "moxieout/moxierun"

func cpuid(eaxArg uint32, ecxArg uint32) (eax uint32, ebx uint32, ecx uint32, edx uint32) {
	return 0, 0, 0, 0
}

func xgetbv() (eax uint32, edx uint32) { return 0, 0 }

func getGOAMD64level() (out int32) { return 1 }

var cpuid_SSE3 uint32 = 1 << 0

var cpuid_PCLMULQDQ uint32 = 1 << 1

var cpuid_SSSE3 uint32 = 1 << 9

var cpuid_FMA uint32 = 1 << 12

var cpuid_SSE41 uint32 = 1 << 19

var cpuid_SSE42 uint32 = 1 << 20

var cpuid_POPCNT uint32 = 1 << 23

var cpuid_AES uint32 = 1 << 25

var cpuid_OSXSAVE uint32 = 1 << 27

var cpuid_AVX uint32 = 1 << 28

var cpuid_BMI1 uint32 = 1 << 3

var cpuid_AVX2 uint32 = 1 << 5

var cpuid_BMI2 uint32 = 1 << 8

var cpuid_ERMS uint32 = 1 << 9

var cpuid_AVX512F uint32 = 1 << 16

var cpuid_ADX uint32 = 1 << 19

var cpuid_SHA uint32 = 1 << 29

var cpuid_AVX512BW uint32 = 1 << 30

var cpuid_AVX512VL uint32 = 1 << 31

var cpuid_FSRM uint32 = 1 << 4

var cpuid_RDTSCP uint32 = 1 << 27

var maxExtendedFunctionInformation uint32

func initDo() {
	options = []option{{Name: moxierun.Lit("adx"), Feature: &X86.HasADX}, {Name: moxierun.Lit("aes"), Feature: &X86.HasAES}, {Name: moxierun.Lit("erms"), Feature: &X86.HasERMS}, {Name: moxierun.Lit("fsrm"), Feature: &X86.HasFSRM}, {Name: moxierun.Lit("pclmulqdq"), Feature: &X86.HasPCLMULQDQ}, {Name: moxierun.Lit("rdtscp"), Feature: &X86.HasRDTSCP}, {Name: moxierun.Lit("sha"), Feature: &X86.HasSHA}}
	level := getGOAMD64level()
	_ = level
	if level < 2 {

		options = moxierun.Push(options, option{Name: moxierun.Lit("popcnt"), Feature: &X86.HasPOPCNT}, option{Name: moxierun.Lit("sse3"), Feature: &X86.HasSSE3}, option{Name: moxierun.Lit("sse41"), Feature: &X86.HasSSE41}, option{Name: moxierun.Lit("sse42"), Feature: &X86.HasSSE42}, option{Name: moxierun.Lit("ssse3"), Feature: &X86.HasSSSE3})
	}
	if level < 3 {

		options = moxierun.Push(options, option{Name: moxierun.Lit("avx"), Feature: &X86.HasAVX}, option{Name: moxierun.Lit("avx2"), Feature: &X86.HasAVX2}, option{Name: moxierun.Lit("bmi1"), Feature: &X86.HasBMI1}, option{Name: moxierun.Lit("bmi2"), Feature: &X86.HasBMI2}, option{Name: moxierun.Lit("fma"), Feature: &X86.HasFMA})
	}
	if level < 4 {

		options = moxierun.Push(options, option{Name: moxierun.Lit("avx512f"), Feature: &X86.HasAVX512F}, option{Name: moxierun.Lit("avx512bw"), Feature: &X86.HasAVX512BW}, option{Name: moxierun.Lit("avx512vl"), Feature: &X86.HasAVX512VL})
	}
	maxID, _, _, _ := cpuid(0, 0)
	_ = maxID
	if maxID < 1 {
		return
	}
	maxExtendedFunctionInformation, _, _, _ = cpuid(0x80000000, 0)
	_, _, ecx1, _ := cpuid(1, 0)
	_ = ecx1
	X86.HasSSE3 = isSet(ecx1, cpuid_SSE3)
	X86.HasPCLMULQDQ = isSet(ecx1, cpuid_PCLMULQDQ)
	X86.HasSSSE3 = isSet(ecx1, cpuid_SSSE3)
	X86.HasSSE41 = isSet(ecx1, cpuid_SSE41)
	X86.HasSSE42 = isSet(ecx1, cpuid_SSE42)
	X86.HasPOPCNT = isSet(ecx1, cpuid_POPCNT)
	X86.HasAES = isSet(ecx1, cpuid_AES)

	X86.HasOSXSAVE = isSet(ecx1, cpuid_OSXSAVE)

	X86.HasFMA = isSet(ecx1, cpuid_FMA) && X86.HasOSXSAVE
	osSupportsAVX := false
	_ = osSupportsAVX
	osSupportsAVX512 := false
	_ = osSupportsAVX512

	if X86.HasOSXSAVE {
		eax, _ := xgetbv()
		_ = eax

		osSupportsAVX = isSet(eax, 1<<1) && isSet(eax, 1<<2)

		osSupportsAVX512 = osSupportsAVX && isSet(eax, 1<<5) && isSet(eax, 1<<6) && isSet(eax, 1<<7)
	}
	X86.HasAVX = isSet(ecx1, cpuid_AVX) && osSupportsAVX
	if maxID < 7 {
		return
	}
	_, ebx7, _, edx7 := cpuid(7, 0)
	_ = ebx7
	_ = edx7
	X86.HasBMI1 = isSet(ebx7, cpuid_BMI1)
	X86.HasAVX2 = isSet(ebx7, cpuid_AVX2) && osSupportsAVX
	X86.HasBMI2 = isSet(ebx7, cpuid_BMI2)
	X86.HasERMS = isSet(ebx7, cpuid_ERMS)
	X86.HasADX = isSet(ebx7, cpuid_ADX)
	X86.HasSHA = isSet(ebx7, cpuid_SHA)
	X86.HasAVX512F = isSet(ebx7, cpuid_AVX512F) && osSupportsAVX512
	if X86.HasAVX512F {
		X86.HasAVX512BW = isSet(ebx7, cpuid_AVX512BW)
		X86.HasAVX512VL = isSet(ebx7, cpuid_AVX512VL)
	}
	X86.HasFSRM = isSet(edx7, cpuid_FSRM)
	var maxExtendedInformation uint32
	_ = maxExtendedInformation
	maxExtendedInformation, _, _, _ = cpuid(0x80000000, 0)
	if maxExtendedInformation < 0x80000001 {
		return
	}
	_, _, _, edxExt1 := cpuid(0x80000001, 0)
	_ = edxExt1
	X86.HasRDTSCP = isSet(edxExt1, cpuid_RDTSCP)
}

func isSet(hwc uint32, value uint32) (okay bool) { return hwc&value != 0 }

func Name() (out []byte) {
	if maxExtendedFunctionInformation < 0x80000004 {
		return moxierun.Lit("")
	}
	data := make([]byte, 0, 3*4*4)
	_ = data
	var eax, ebx, ecx, edx uint32
	_ = eax
	_ = ebx
	_ = ecx
	_ = edx
	eax, ebx, ecx, edx = cpuid(0x80000002, 0)
	data = appendBytes(data, eax, ebx, ecx, edx)
	eax, ebx, ecx, edx = cpuid(0x80000003, 0)
	data = appendBytes(data, eax, ebx, ecx, edx)
	eax, ebx, ecx, edx = cpuid(0x80000004, 0)
	data = appendBytes(data, eax, ebx, ecx, edx)

	for int32(len(data)) > 0 && data[0] == ' ' {
		data = moxierun.Reslice(data, int32(1), int32(len(data)))
	}

	for __moxie_i, c := range data {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if c == '\x00' {
			data = moxierun.Resize(data, i)
			break
		}
	}
	return []byte([]byte(data))
}

func appendBytes(b []byte, args ...uint32) (out []byte) {
	for _, arg := range args {
		_ = arg
		b = moxierun.Push(b, byte((arg >> 0)), byte((arg >> 8)), byte((arg >> 16)), byte((arg >> 24)))
	}
	return []byte(b)
}
