package moxierun

import (
	"net"
	"testing"
	"time"
)

func TestDomainChannelRoundTrip(t *testing.T) {
	a, b := net.Pipe()
	da := newDomain(&frameWriter{w: a})
	db := newDomain(&frameWriter{w: b})
	go da.pump(a)
	go db.pump(b)

	ca := NewChan[int32](1)
	ca.dec = codecOf[int32]
	ca.bind(&frameWriter{w: a}, 1)
	da.bind(1, ca.deliver, ca.deliverClose, ca.credit)

	cb := NewChan[int32](1)
	cb.dec = codecOf[int32]
	cb.bind(&frameWriter{w: b}, 1)
	db.bind(1, cb.deliver, cb.deliverClose, cb.credit)

	ca.Send(42)
	select {
	case v := <-cb.local:
		if v != 42 {
			t.Fatalf("got %d", v)
		}
	case <-time.After(time.Second):
		t.Fatal("child did not receive")
	}

	cb.Send(7)
	select {
	case v := <-ca.local:
		if v != 7 {
			t.Fatalf("got %d", v)
		}
	case <-time.After(time.Second):
		t.Fatal("parent did not receive")
	}

	ca.Close()
	select {
	case _, ok := <-cb.local:
		if ok {
			t.Fatal("close did not propagate")
		}
	case <-time.After(time.Second):
		t.Fatal("close did not arrive")
	}
}
