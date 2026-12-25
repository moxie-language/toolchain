package argon2

import (
	"moxieout/encoding/binary"
	"moxieout/moxierun"

	"moxieout/x/crypto/blake2b"
)

var Version int32 = 0x13

const (
	argon2d  = 0
	argon2i  = 1
	argon2id = 2
)

func Key(password []byte, salt []byte, time uint32, memory uint32, threads uint8, keyLen uint32) (out []byte) {
	out = deriveKey(argon2i, password, salt, nil, nil, time, memory, threads, keyLen)
	return
}

func IDKey(password []byte, salt []byte, time uint32, memory uint32, threads uint8, keyLen uint32) (out []byte) {
	out = deriveKey(argon2id, password, salt, nil, nil, time, memory, threads, keyLen)
	return
}

func deriveKey(mode int32, password []byte, salt []byte, secret []byte, data []byte, time uint32, memory uint32, threads uint8, keyLen uint32) (out []byte) {
	if time < 1 {
		moxierun.Fatal(moxierun.Lit("argon2: number of rounds too small"))
	}
	if threads < 1 {
		moxierun.Fatal(moxierun.Lit("argon2: parallelism degree too low"))
	}
	h0 := initHash(password, salt, secret, data, time, memory, uint32(threads), keyLen, mode)
	_ = h0
	memory = memory / (uint32(syncPoints) * uint32(threads)) * (uint32(syncPoints) * uint32(threads))
	if memory < 2*uint32(syncPoints)*uint32(threads) {
		memory = 2 * uint32(syncPoints) * uint32(threads)
	}
	B := initBlocks(h0, memory, uint32(threads))
	_ = B
	processBlocks(B, time, memory, uint32(threads), mode)
	out = extractKey(B, memory, uint32(threads), keyLen)
	return
}

var blockLength int32 = 128

var syncPoints int32 = 4

func initHash(password []byte, salt []byte, key []byte, data []byte, time uint32, memory uint32, threads uint32, keyLen uint32, mode int32) (h0 []byte) {
	h0 = make([]byte, blake2b.Size+8)
	params := make([]byte, 24)
	_ = params
	tmp := make([]byte, 4)
	_ = tmp
	b2, _ := blake2b.New512(nil)
	_ = b2
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(params, 0, threads)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(params, 4, keyLen)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(params, 8, memory)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(params, 12, time)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(params, 16, uint32(Version))
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(params, 20, uint32(mode))
	}()
	b2.Write(params)
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(tmp, 0, uint32(int32(len(password))))
	}()
	b2.Write(tmp)
	b2.Write(password)
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(tmp, 0, uint32(int32(len(salt))))
	}()
	b2.Write(tmp)
	b2.Write(salt)
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(tmp, 0, uint32(int32(len(key))))
	}()
	b2.Write(tmp)
	b2.Write(key)
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(tmp, 0, uint32(int32(len(data))))
	}()
	b2.Write(tmp)
	b2.Write(data)
	b2.Sum(moxierun.Resize(h0, 0))
	return
}

func initBlocks(h0 []byte, memory uint32, threads uint32) (B [][]uint64) {
	block0 := make([]byte, 1024)
	_ = block0
	B = make([][]uint64, int32(memory))
	for __moxie_i := range B {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		B[i] = make([]uint64, blockLength)
	}
	for lane := uint32(0); lane < threads; lane++ {
		j := lane * (memory / threads)
		_ = j
		func() {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			__moxie_recv.PutUint32At(h0, blake2b.Size+4, lane)
		}()
		func() {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			__moxie_recv.PutUint32At(h0, blake2b.Size, 0)
		}()
		blake2bHash(block0, h0)
		for __moxie_i := range B[j+0] {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			B[j+0][i] = func() uint64 {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint64(moxierun.Reslice(block0, int32(i*8), int32(len(block0))))
			}()
		}
		func() {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			__moxie_recv.PutUint32At(h0, blake2b.Size, 1)
		}()
		blake2bHash(block0, h0)
		for __moxie_i := range B[j+1] {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			B[j+1][i] = func() uint64 {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint64(moxierun.Reslice(block0, int32(i*8), int32(len(block0))))
			}()
		}
	}
	return
}

func processBlocks(B [][]uint64, time uint32, memory uint32, threads uint32, mode int32) {
	lanes := memory / threads
	_ = lanes
	segments := lanes / uint32(syncPoints)
	_ = segments
	for n := uint32(0); n < time; n++ {
		for slice := uint32(0); slice < uint32(syncPoints); slice++ {
			for lane := uint32(0); lane < threads; lane++ {
				processSegment(B, n, slice, lane, memory, time, threads, segments, lanes, mode)
			}
		}
	}
}

func processSegment(B [][]uint64, n uint32, slice uint32, lane uint32, memory uint32, time uint32, threads uint32, segments uint32, lanes uint32, mode int32) {
	addresses := make([]uint64, blockLength)
	_ = addresses
	in := make([]uint64, blockLength)
	_ = in
	zero := make([]uint64, blockLength)
	_ = zero
	if mode == argon2i || (mode == argon2id && n == 0 && slice < uint32(syncPoints)/2) {
		in[0] = uint64(n)
		in[1] = uint64(lane)
		in[2] = uint64(slice)
		in[3] = uint64(memory)
		in[4] = uint64(time)
		in[5] = uint64(mode)
	}
	index := uint32(0)
	_ = index
	if n == 0 && slice == 0 {
		index = 2
		if mode == argon2i || mode == argon2id {
			in[6]++
			processBlock(addresses, in, zero)
			processBlock(addresses, addresses, zero)
		}
	}
	offset := lane*lanes + slice*segments + index
	_ = offset
	var random uint64
	_ = random
	for index < segments {
		prev := offset - 1
		_ = prev
		if index == 0 && slice == 0 {
			prev += lanes
		}
		if mode == argon2i || (mode == argon2id && n == 0 && slice < uint32(syncPoints)/2) {
			if index%uint32(blockLength) == 0 {
				in[6]++
				processBlock(addresses, in, zero)
				processBlock(addresses, addresses, zero)
			}
			random = addresses[index%uint32(blockLength)]
		} else {
			random = B[prev][0]
		}
		newOffset := indexAlpha(random, lanes, segments, threads, n, slice, lane, index)
		_ = newOffset
		processBlockXOR(B[offset], B[prev], B[newOffset])
		index, offset = index+1, offset+1
	}
}

func extractKey(B [][]uint64, memory uint32, threads uint32, keyLen uint32) (key []byte) {
	lanes := memory / threads
	_ = lanes
	for lane := uint32(0); lane < threads-1; lane++ {
		for __moxie_i, v := range B[(lane*lanes)+lanes-1] {
			_ = __moxie_i
			_ = v
			var i int32 = int32(__moxie_i)
			_ = i
			B[memory-1][i] ^= v
		}
	}
	buf := make([]byte, 1024)
	_ = buf
	for __moxie_i, v := range B[memory-1] {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		func() {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			__moxie_recv.PutUint64At(buf, i*8, v)
		}()
	}
	key = make([]byte, int32(keyLen))
	blake2bHash(key, buf)
	return
}

func indexAlpha(rand uint64, lanes uint32, segments uint32, threads uint32, n uint32, slice uint32, lane uint32, index uint32) (ref uint32) {
	refLane := uint32(rand>>32) % threads
	_ = refLane
	if n == 0 && slice == 0 {
		refLane = lane
	}
	m, s := 3*segments, ((slice+1)%uint32(syncPoints))*segments
	_ = m
	_ = s
	if lane == refLane {
		m += index
	}
	if n == 0 {
		m, s = slice*segments, 0
		if slice == 0 || lane == refLane {
			m += index
		}
	}
	if index == 0 || lane == refLane {
		m--
	}
	ref = phi(rand, uint64(m), uint64(s), refLane, lanes)
	return
}

func phi(rand uint64, m uint64, s uint64, lane uint32, lanes uint32) (ref uint32) {
	p := rand & 0xFFFFFFFF
	_ = p
	p = (p * p) >> 32
	p = (p * m) >> 32
	ref = lane*lanes + uint32((s+m-(p+1))%uint64(lanes))
	return
}
