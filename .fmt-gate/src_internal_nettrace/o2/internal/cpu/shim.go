// Package cpu is the host feature report. The generic math paths are correct
// without AVX/FMA/vector dispatch, so every flag stays false.
package cpu

type x86Feature struct {
	HasADX       bool
	HasAES       bool
	HasAVX       bool
	HasAVX2      bool
	HasBMI2      bool
	HasFMA       bool
	HasPCLMULQDQ bool
	HasSHA       bool
	HasSSE41     bool
	HasSSE42     bool
	HasSSSE3     bool
}

type arm64Feature struct {
	HasAES     bool
	HasATOMICS bool
	HasCRC32   bool
	HasDIT     bool
	HasPMULL   bool
	HasSHA1    bool
	HasSHA2    bool
	HasSHA3    bool
	HasSHA512  bool
}

type loong64Feature struct {
	HasLASX bool
	HasLSX  bool
}

type s390xFeature struct {
	HasAES    bool
	HasAESCBC bool
	HasAESCTR bool
	HasAESGCM bool
	HasECDSA  bool
	HasGHASH  bool
	HasSHA256 bool
	HasSHA3   bool
	HasSHA512 bool
}

var X86 x86Feature
var ARM64 arm64Feature
var Loong64 loong64Feature
var S390X s390xFeature

const CacheLineSize = 64
