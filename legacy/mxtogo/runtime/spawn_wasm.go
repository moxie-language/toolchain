//go:build js && wasm

package moxierun

import (
	"bytes"
	"encoding/base64"
	"sync"
	"syscall/js"
)

type jsTx struct{ id int }

func (t *jsTx) sendFrame(kind uint16, id uint32, payload_ *[]byte) error {
	payload := *payload_
	var b bytes.Buffer
	if err := writeFrame(&b, frame{kind: kind, id: id, data: payload}); err != nil {
		return err
	}
	js.Global().Call("__moxieSendFrame", t.id, base64.StdEncoding.EncodeToString(b.Bytes()))
	return nil
}

var (
	wasmMu   sync.Mutex
	wasmDom  = map[int]*Domain{}
	wasmDone = map[int]*Chan[struct{}]{}
	wasmOnce sync.Once
)

func wasmBind(id int, d *Domain, done *Chan[struct{}]) {
	wasmOnce.Do(func() {
		js.Global().Set("__moxieParentFrame", js.FuncOf(func(_ js.Value, a *[]js.Value) any {
			wasmMu.Lock()
			dom := wasmDom[a[0].Int()]
			wasmMu.Unlock()
			if dom == nil {
				return nil
			}
			raw, err := base64.StdEncoding.DecodeString(a[1].String())
			if err != nil {
				return nil
			}
			f, err := readFrame(bytes.NewReader(raw))
			if err == nil {
				dom.dispatch(f)
			}
			return nil
		}))
		js.Global().Set("__moxieDomainExit", js.FuncOf(func(_ js.Value, a *[]js.Value) any {
			wasmMu.Lock()
			c := wasmDone[a[0].Int()]
			wasmMu.Unlock()
			wasmMu.Lock()
			dom := wasmDom[a[0].Int()]
			wasmMu.Unlock()
			if dom != nil {
				dom.closeAll()
			}
			if c != nil {
				c.Close()
			}
			return nil
		}))
	})
	wasmMu.Lock()
	wasmDom[id] = d
	wasmDone[id] = done
	wasmMu.Unlock()
}

// SpawnDomain starts a Worker with a fresh wasm instance and binds the channel
// arguments to MessageChannel ports owned by the shim.
func SpawnDomain(entry string, args ...Arg) *Chan[struct{}] {
	wire := make([]wireArg, len(args))
	for i, a := range args {
		wire[i] = wireArg{Chan: a.Chan, Depth: a.Depth, Data: a.Data}
	}
	payload, err := Encode(wire)
	if err != nil {
		Fatal(err)
	}
	var fb bytes.Buffer
	if err := writeFrame(&fb, frame{kind: kindStart, id: 0, data: payload}); err != nil {
		Fatal(err)
	}
	id := js.Global().Call("__moxieSpawn", entry, base64.StdEncoding.EncodeToString(fb.Bytes())).Int()
	tx := &jsTx{id: id}
	dom := newDomain(tx)
	for i, a := range args {
		if a.Chan && a.bind != nil {
			a.bind(tx, uint32(i+1), dom)
		}
	}
	done := NewChan[struct{}](1)
	wasmBind(id, dom, done)
	return done
}

// platformTransport and domainInput are the wasm halves of DomainStart.
func platformTransport() transport { return &jsTx{id: 0} }

func readStart() (frame, error) {
	raw, err := base64.StdEncoding.DecodeString(js.Global().Get("__moxieStart").String())
	if err != nil {
		return frame{}, err
	}
	return readFrame(bytes.NewReader(raw))
}

func (d *Domain) start() {
	if dr := js.Global().Get("__moxieDrain"); dr.Truthy() {
		defer dr.Invoke()
	}
	js.Global().Set("__moxieDeliverFrame", js.FuncOf(func(_ js.Value, a *[]js.Value) any {
		raw, err := base64.StdEncoding.DecodeString(a[0].String())
		if err != nil {
			return nil
		}
		f, err := readFrame(bytes.NewReader(raw))
		if err == nil {
			d.dispatch(f)
		}
		return nil
	}))
}
