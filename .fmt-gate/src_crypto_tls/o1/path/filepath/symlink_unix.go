package filepath

func evalSymlinks(path []byte) (out []byte, eerr error) {
	return walkSymlinks(path)
}
