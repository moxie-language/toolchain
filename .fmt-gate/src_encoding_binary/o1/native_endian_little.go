package binary

type nativeEndian struct {
	littleEndian
}

func NativeEndian() (ne *nativeEndian) { return &nativeEndian{} }
