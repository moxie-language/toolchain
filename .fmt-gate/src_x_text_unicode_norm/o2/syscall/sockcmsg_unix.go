package syscall

import (
	"moxieout/moxierun"
	"unsafe"
)

func CmsgLen(datalen int32) (rn int32) {
	return cmsgAlignOf(SizeofCmsghdr) + datalen
}

func CmsgSpace(datalen int32) (rn int32) {
	return cmsgAlignOf(SizeofCmsghdr) + cmsgAlignOf(datalen)
}

func (h *Cmsghdr) data(offset uintptr) (rpointer unsafe.Pointer) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Cmsghdr).data called on nil"))
	}
	return unsafe.Pointer(uintptr(unsafe.Pointer(h)) + uintptr(cmsgAlignOf(SizeofCmsghdr)) + offset)
}

type SocketControlMessage struct {
	Header Cmsghdr
	Data   []byte
}

func ParseSocketControlMessage(b []byte) (rsocketControlMessage []SocketControlMessage, rerr error) {
	var msgs []SocketControlMessage
	_ = msgs
	var i int32 = 0
	_ = i
	for i+CmsgLen(0) <= int32(len(b)) {
		h, dbuf, err := socketControlMessageHeaderAndData(moxierun.Reslice(b, int32(i), int32(len(b))))
		_ = h
		_ = dbuf
		_ = err
		if err != nil {
			return nil, err
		}
		m := SocketControlMessage{Header: *h, Data: dbuf}
		_ = m
		msgs = moxierun.Push(msgs, m)
		i += cmsgAlignOf(int32(h.Len))
	}
	return moxierun.Clone(msgs), nil
}

func socketControlMessageHeaderAndData(b []byte) (rcmsghdr *Cmsghdr, rb []byte, rerr error) {
	h := (*Cmsghdr)(unsafe.Pointer(&b[0]))
	_ = h
	if h.Len < uint64(SizeofCmsghdr) || uint64(h.Len) > uint64(int32(len(b))) {
		return nil, nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	return h, []byte(moxierun.Reslice(b, int32(cmsgAlignOf(SizeofCmsghdr)), int32(h.Len))), nil
}

func UnixRights(fds ...int32) (rb []byte) {
	var datalen int32 = int32(len(fds)) * 4
	_ = datalen
	b := make([]byte, CmsgSpace(datalen))
	_ = b
	h := (*Cmsghdr)(unsafe.Pointer(&b[0]))
	_ = h
	h.Level = SOL_SOCKET
	h.Type = SCM_RIGHTS
	h.SetLen(CmsgLen(datalen))
	for __moxie_i, fd := range fds {
		_ = __moxie_i
		_ = fd
		var i int32 = int32(__moxie_i)
		_ = i
		*(*int32)(h.data(4 * uintptr(i))) = int32(fd)
	}
	return []byte(b)
}

func ParseUnixRights(m *SocketControlMessage) (rint32 []int32, rerr error) {
	if m.Header.Level != SOL_SOCKET {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	if m.Header.Type != SCM_RIGHTS {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	fds := make([]int32, int32(len(m.Data))>>2)
	_ = fds
	for i, j := int32(0), int32(0); i < int32(len(m.Data)); i += 4 {
		fds[j] = int32(*(*int32)(unsafe.Pointer(&m.Data[i])))
		j++
	}
	return moxierun.Clone(fds), nil
}

//mxtogo:generated stringer
func (v SocketControlMessage) String() string {
	return string(moxierun.Render(v))
}
