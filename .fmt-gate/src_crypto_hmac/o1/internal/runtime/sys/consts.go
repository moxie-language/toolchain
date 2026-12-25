package sys

import (
	"moxieout/internal/goarch"
)

var DefaultPhysPageSize int32 = goarch.DefaultPhysPageSize

var PCQuantum int32 = goarch.PCQuantum

var Int64Align int32 = goarch.PtrSize

var MinFrameSize int32 = goarch.MinFrameSize

var StackAlign int32 = goarch.StackAlign
