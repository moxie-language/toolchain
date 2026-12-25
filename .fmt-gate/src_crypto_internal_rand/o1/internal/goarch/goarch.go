package goarch

//go:generate go run gengoarch.go
type ArchFamilyType int32

const (
	AMD64 ArchFamilyType = 0
	ARM64                = ArchFamilyType(1)
	WASM                 = ArchFamilyType(2)
)

var PtrSize int32 = 4 << (^uintptr(0) >> 63)

var BigEndian = false

var Int64Align int32 = PtrSize
