//go:build !js

package moxierun

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
)

type frameWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (t *frameWriter) sendFrame(kind uint16, id uint32, payload_ *[]byte) error {
	payload := *payload_
	t.mu.Lock()
	defer t.mu.Unlock()
	return writeFrame(t.w, frame{kind: kind, id: id, data: payload})
}

// SpawnDomain starts this executable as a domain running entry, hands it the
// channel and value arguments, and returns the breaker. The child's stdin
// carries parent-to-child frames and its stdout carries child-to-parent frames.
func SpawnDomain(entry string, args ...Arg) *Chan[struct{}] {
	exe, err := os.Executable()
	if err != nil {
		Fatal(err)
	}
	cmd := exec.Command(exe, "--moxie-entry="+entry)
	inPipe, err := cmd.StdinPipe()
	if err != nil {
		Fatal(err)
	}
	outPipe, err := cmd.StdoutPipe()
	if err != nil {
		Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		Fatal(err)
	}

	tx := &frameWriter{w: inPipe}
	dom := newDomain(tx)
	wire := make([]wireArg, len(args))
	for i, a := range args {
		wire[i] = wireArg{Chan: a.Chan, Depth: a.Depth, Data: a.Data}
		if a.Chan {
			if a.bind != nil {
				a.bind(tx, uint32(i+1), dom)
			}
		}
	}
	payload, err := Encode(wire)
	if err != nil {
		Fatal(err)
	}
	if err := tx.sendFrame(kindStart, 0, &payload); err != nil {
		Fatal(err)
	}

	go dom.pumpLoop(outPipe)
	done := NewChan[struct{}](1)
	go func() {
		if err := cmd.Wait(); err != nil {
			fmt.Fprintf(os.Stderr, "moxie domain %s: %v\n", entry, err)
		}
		dom.closeAll()
		done.Close()
	}()
	return done
}

// pumpLoop is the read side of the domain transport.
func (d *Domain) pumpLoop(r io.Reader) { d.pump(r) }

// platformTransport, readStart and start are the native stdio halves of
// DomainStart.
func platformTransport() transport { return &frameWriter{w: os.Stdout} }

func readStart() (frame, error) { return readFrame(os.Stdin) }

func (d *Domain) start() { go d.pump(os.Stdin) }
