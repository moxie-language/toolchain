//go:build js && wasm

package moxierun

import (
	"fmt"
	"io"
	"sync"
	"syscall/js"
)

func trace(s string) { js.Global().Get("console").Call("log", s) }

// EntryDone tells the worker bootstrap that the program returned.
func EntryDone() {
	if fn := js.Global().Get("__moxieWorkerDone"); fn.Truthy() {
		fn.Invoke()
	}
}

func creditWindow() bool { return true }

func wake() {
	select {
	case yieldCh <- struct{}{}:
	default:
	}
}

// Yield gives the JS event loop a chance to deliver port frames. Blocking on
// the Go channel is what lets the TinyGo scheduler return to the browser; a
// timer then wakes the caller.
var yieldOnce sync.Once
var yieldCh = make(chan struct{}, 1)

func Yield() {
	yieldOnce.Do(func() {
		js.Global().Set("__moxieWake", js.FuncOf(func(js.Value, *[]js.Value) any {
			select {
			case yieldCh <- struct{}{}:
			default:
			}
			return nil
		}))
	})
	if d := js.Global().Get("__moxieDrain"); d.Truthy() {
		d.Invoke()
	}
	if d := js.Global().Get("__moxieDrain"); d.Truthy() {
		select {
		case <-yieldCh:
			return
		default:
		}
	}
	<-yieldCh
}

var (
	shutdownOnce sync.Once
	shutdownCh   = make(chan struct{})
)

// Shutdown returns the domain's termination channel. Under wasm the JS host
// closes it by calling the exported __moxieShutdown function.
func Shutdown() chan struct{} {
	shutdownOnce.Do(func() {
		js.Global().Set("__moxieShutdown", js.FuncOf(func(js.Value, *[]js.Value) any {
			select {
			case <-shutdownCh:
			default:
				close(shutdownCh)
			}
			return nil
		}))
	})
	return shutdownCh
}

// write sends one message to the JS host. The shim installs __moxieWrite; the
// fallback is TinyGo's console output.
func write(s string, isErr bool) {
	if w := js.Global().Get("__moxieWrite"); w.Truthy() {
		w.Invoke(s, isErr)
		return
	}
	fmt.Print(s)
}

var shutdownChanOnce sync.Once
var shutdownChanValue *Chan[struct{}]

// ShutdownChan is the bounded-build form of Shutdown: a runtime channel that
// closes when the host signals termination.
func ShutdownChan() *Chan[struct{}] {
	shutdownChanOnce.Do(func() {
		shutdownChanValue = NewChan[struct{}](1)
		go func() {
			<-Shutdown()
			shutdownChanValue.Close()
		}()
	})
	return shutdownChanValue
}

// ReadStdin asks the JS host for up to len(p) bytes. An empty answer is EOF.
func ReadStdin(p_ *[]byte) (int32, error) {
	p := *p_
	fn := js.Global().Get("__moxieRead")
	if !fn.Truthy() {
		return 0, io.EOF
	}
	s := fn.Invoke(len(p)).String()
	if s == "" {
		return 0, io.EOF
	}
	n := copy(p, s)
	return int32(n), nil
}

// StdinReader adapts ReadStdin to io.Reader with Moxie's int32 count.
type StdinReader struct{}

func (StdinReader) Read(p_ *[]byte) (int32, error) { p := *p_; return ReadStdin(p) }

// WriteOut writes one string to the host's stdout channel.
func WriteOut(s string) { write(s, false) }

// WriteErr writes one string to the host's stderr channel.
func WriteErr(s string) { write(s, true) }

// Fatal is Moxie's panic: report and stop. A wasm program cannot exit the
// process, so the JS host is told the exit code and the Go panic unwinds.
func Fatal(v any) {
	println("panic:", format(v))
	write(format(v)+"\n", true)
	if e := js.Global().Get("__moxieExit"); e.Truthy() {
		e.Invoke(2)
	}
	panic("moxie fatal")
}

// Print writes its arguments to stderr with no separator and no newline.
func Print(a ...any) {
	for _, x := range a {
		write(format(x), true)
	}
}

// Println writes its arguments to stderr, space separated, with a newline.
func Println(a ...any) {
	var b []byte
	for i, x := range a {
		if i > 0 {
			b = append(b, ' ')
		}
		b = append(b, format(x)...)
	}
	b = append(b, '\n')
	write(string(b), true)
}

func Pid() int32 { return 0 }
