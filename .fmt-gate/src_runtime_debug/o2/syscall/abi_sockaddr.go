package syscall

import "moxieout/moxierun"

var sockOffFamily int32 = 0

var sockOffPort int32 = 2

var sockIn4OffAddr int32 = 4

var sockIn4OffZero int32 = 8

var sockIn4Len int32 = 16

var sockIn6OffFlow int32 = 4

var sockIn6OffAddr int32 = 8

var sockIn6OffScope int32 = 24

var sockIn6Len int32 = 28

var sockUnOffPath int32 = 2

var sockUnPathLen int32 = 108

var sockLlOffProtocol int32 = 2

var sockLlOffIfindex int32 = 4

var sockLlOffHatype int32 = 8

var sockLlOffPkttype int32 = 10

var sockLlOffHalen int32 = 11

var sockLlOffAddr int32 = 12

var sockLlAddrLen int32 = 8

var sockNlOffPad int32 = 2

var sockNlOffPid int32 = 4

var sockNlOffGroups int32 = 8

func sockFamily(b []byte) (v uint16) { return abiGet16(b, sockOffFamily) }

func sockSetFamily(b []byte, v uint16) { abiPut16(b, sockOffFamily, v) }

func sockPort(b []byte) (v int32) {
	w := abiWindow(b, sockOffPort, 2)
	_ = w
	if moxierun.BytesEqual(w, nil) {
		return 0
	}
	return int32(w[0])<<8 | int32(w[1])
}

func sockSetPort(b []byte, v int32) (ok bool) {
	w := abiWindow(b, sockOffPort, 2)
	_ = w
	if moxierun.BytesEqual(w, nil) || v < 0 || v > 0xFFFF {
		return false
	}
	w[0] = byte(v >> 8)
	w[1] = byte(v)
	return true
}

func sockIPv4Addr(b []byte) (w []byte) {
	return []byte(abiWindow(b, sockIn4OffAddr, 4))
}

func sockIPv6Addr(b []byte) (w []byte) {
	return []byte(abiWindow(b, sockIn6OffAddr, 16))
}

func sockUnixPath(b []byte) (w []byte) {
	return []byte(abiWindow(b, sockUnOffPath, sockUnPathLen))
}
