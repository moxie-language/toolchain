package syscall

import (
	"moxieout/moxierun"
	"unsafe"
)

func nlmAlignOf(msglen int32) (rn int32) {
	return (msglen + NLMSG_ALIGNTO - 1) & ^(NLMSG_ALIGNTO - 1)
}

func rtaAlignOf(attrlen int32) (rn int32) {
	return (attrlen + RTA_ALIGNTO - 1) & ^(RTA_ALIGNTO - 1)
}

type NetlinkRouteRequest struct {
	Header NlMsghdr
	Data   RtGenmsg
}

func (rr *NetlinkRouteRequest) toWireFormat() (rb2 []byte) {
	if rr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*NetlinkRouteRequest).toWireFormat called on nil"))
	}
	b := make([]byte, rr.Header.Len)
	_ = b
	*(*uint32)(unsafe.Pointer(&moxierun.Reslice(b, int32(0), int32(4))[0])) = rr.Header.Len
	*(*uint16)(unsafe.Pointer(&moxierun.Reslice(b, int32(4), int32(6))[0])) = rr.Header.Type
	*(*uint16)(unsafe.Pointer(&moxierun.Reslice(b, int32(6), int32(8))[0])) = rr.Header.Flags
	*(*uint32)(unsafe.Pointer(&moxierun.Reslice(b, int32(8), int32(12))[0])) = rr.Header.Seq
	*(*uint32)(unsafe.Pointer(&moxierun.Reslice(b, int32(12), int32(16))[0])) = rr.Header.Pid
	b[16] = rr.Data.Family
	return []byte(b)
}

func newNetlinkRouteRequest(proto int32, seq int32, family int32) (rb2 []byte) {
	rr := &NetlinkRouteRequest{}
	_ = rr
	rr.Header.Len = uint32(NLMSG_HDRLEN + SizeofRtGenmsg)
	rr.Header.Type = uint16(proto)
	rr.Header.Flags = NLM_F_DUMP | NLM_F_REQUEST
	rr.Header.Seq = uint32(seq)
	rr.Data.Family = uint8(family)
	return []byte(rr.toWireFormat())
}

func NetlinkRIB(proto int32, family int32) (rb2 []byte, rerr2 error) {
	s, err := Socket(AF_NETLINK, SOCK_RAW|SOCK_CLOEXEC, NETLINK_ROUTE)
	_ = s
	_ = err
	if err != nil {
		return nil, err
	}
	defer Close(s)
	sa := &SockaddrNetlink{Family: uint16(AF_NETLINK)}
	_ = sa
	if berr := Bind(s, sa); berr != nil {
		return nil, berr
	}
	wb := newNetlinkRouteRequest(proto, 1, family)
	_ = wb
	if serr := Sendto(s, wb, 0, sa); serr != nil {
		return nil, serr
	}
	lsa, err := Getsockname(s)
	_ = lsa
	_ = err
	if err != nil {
		return nil, err
	}
	lsanl, ok := lsa.(*SockaddrNetlink)
	_ = lsanl
	_ = ok
	if !ok {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	var tab []byte
	_ = tab
	rb := make([]byte, Getpagesize())
	_ = rb
	rbNew := &rb
	_ = rbNew
done:
	for {
		rbuf := *rbNew
		_ = rbuf
		nr, _, rerr := Recvfrom(s, rbuf, 0)
		_ = nr
		_ = rerr
		if rerr != nil {
			return nil, rerr
		}
		if nr < NLMSG_HDRLEN {
			return nil, func() error {
				__moxie_iface := EINVAL
				return &__moxie_iface
			}()
		}
		rbuf = moxierun.Resize(rbuf, nr)
		tab = moxierun.Push(tab, rbuf...)
		msgs, merr := ParseNetlinkMessage(rbuf)
		_ = msgs
		_ = merr
		if merr != nil {
			return nil, merr
		}
		for _, m := range msgs {
			_ = m
			if m.Header.Seq != 1 || m.Header.Pid != lsanl.Pid {
				return nil, func() error {
					__moxie_iface := EINVAL
					return &__moxie_iface
				}()
			}
			if m.Header.Type == NLMSG_DONE {
				break done
			}
			if m.Header.Type == NLMSG_ERROR {
				return nil, func() error {
					__moxie_iface := EINVAL
					return &__moxie_iface
				}()
			}
		}
	}
	return []byte(tab), nil
}

type NetlinkMessage struct {
	Header NlMsghdr
	Data   []byte
}

func ParseNetlinkMessage(b []byte) (rnetlinkMessage []NetlinkMessage, rerr error) {
	var msgs []NetlinkMessage
	_ = msgs
	for int32(len(b)) >= NLMSG_HDRLEN {
		h, dbuf, dlen, err := netlinkMessageHeaderAndData(b)
		_ = h
		_ = dbuf
		_ = dlen
		_ = err
		if err != nil {
			return nil, err
		}
		m := NetlinkMessage{Header: *h, Data: moxierun.Reslice(dbuf, int32(0), int32(int32(h.Len)-NLMSG_HDRLEN))}
		_ = m
		msgs = moxierun.Push(msgs, m)
		b = moxierun.Reslice(b, int32(dlen), int32(len(b)))
	}
	return moxierun.Clone(msgs), nil
}

func netlinkMessageHeaderAndData(b []byte) (rnlMsghdr *NlMsghdr, rb []byte, rn int32, rerr error) {
	h := (*NlMsghdr)(unsafe.Pointer(&b[0]))
	_ = h
	l := nlmAlignOf(int32(h.Len))
	_ = l
	if int32(h.Len) < NLMSG_HDRLEN || l > int32(len(b)) {
		return nil, nil, 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	return h, []byte(moxierun.Reslice(b, int32(NLMSG_HDRLEN), int32(len(b)))), l, nil
}

type NetlinkRouteAttr struct {
	Attr  RtAttr
	Value []byte
}

func ParseNetlinkRouteAttr(m *NetlinkMessage) (rnetlinkRouteAttr []NetlinkRouteAttr, rerr error) {
	var b []byte
	_ = b
	switch m.Header.Type {
	case 0x10, 0x11:
		b = moxierun.Reslice(m.Data, int32(SizeofIfInfomsg), int32(len(m.Data)))
	case 0x14, 0x15:
		b = moxierun.Reslice(m.Data, int32(SizeofIfAddrmsg), int32(len(m.Data)))
	case 0x18, 0x19:
		b = moxierun.Reslice(m.Data, int32(SizeofRtMsg), int32(len(m.Data)))
	default:
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	var attrs []NetlinkRouteAttr
	_ = attrs
	for int32(len(b)) >= SizeofRtAttr {
		a, vbuf, alen, err := netlinkRouteAttrAndValue(b)
		_ = a
		_ = vbuf
		_ = alen
		_ = err
		if err != nil {
			return nil, err
		}
		ra := NetlinkRouteAttr{Attr: *a, Value: moxierun.Reslice(vbuf, int32(0), int32(int32(a.Len)-SizeofRtAttr))}
		_ = ra
		attrs = moxierun.Push(attrs, ra)
		b = moxierun.Reslice(b, int32(alen), int32(len(b)))
	}
	return moxierun.Clone(attrs), nil
}

func netlinkRouteAttrAndValue(b []byte) (rrtAttr *RtAttr, rb []byte, rn int32, rerr error) {
	a := (*RtAttr)(unsafe.Pointer(&b[0]))
	_ = a
	if int32(a.Len) < SizeofRtAttr || int32(a.Len) > int32(len(b)) {
		return nil, nil, 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	return a, []byte(moxierun.Reslice(b, int32(SizeofRtAttr), int32(len(b)))), rtaAlignOf(int32(a.Len)), nil
}

//mxtogo:generated stringer
func (v NetlinkRouteRequest) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v NetlinkMessage) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v NetlinkRouteAttr) String() string {
	return string(moxierun.Render(v))
}
