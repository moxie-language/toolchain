package syslist

func KnownOS() (out map[string]bool) {
	return map[string]bool{"js": true, "linux": true}
}

func UnixOS() (out map[string]bool) { return map[string]bool{"linux": true} }

func KnownArch() (out map[string]bool) {
	return map[string]bool{"amd64": true, "arm64": true, "wasm": true}
}
