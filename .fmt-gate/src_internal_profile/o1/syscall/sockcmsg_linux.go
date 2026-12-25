package syscall

import "unsafe"

func UnixCredentials(ucred *Ucred) (rb []byte) {
	b := make([]byte, CmsgSpace(SizeofUcred))
	_ = b
	h := (*Cmsghdr)(unsafe.Pointer(&b[0]))
	_ = h
	h.Level = SOL_SOCKET
	h.Type = SCM_CREDENTIALS
	h.SetLen(CmsgLen(SizeofUcred))
	*(*Ucred)(h.data(0)) = *ucred
	return []byte(b)
}

func ParseUnixCredentials(m *SocketControlMessage) (rucred *Ucred, rerr error) {
	if m.Header.Level != SOL_SOCKET {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	if m.Header.Type != SCM_CREDENTIALS {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	if uintptr(int32(len(m.Data))) < unsafe.Sizeof(Ucred{}) {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	ucred := *(*Ucred)(unsafe.Pointer(&m.Data[0]))
	_ = ucred
	return &ucred, nil
}
