//go:build !js

package moxierun

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func trace(string) {}

func EntryDone() {}

func creditWindow() bool { return true }

func wake() {}

// Yield gives the peer domain time to make progress between select passes.
func Yield() { time.Sleep(200 * time.Microsecond) }

var (
	shutdownOnce sync.Once
	shutdownCh   = make(chan struct{})
)

// Shutdown returns the domain's termination channel. The first call installs
// the signal handler; the handler only closes the channel, which is the whole
// event, exactly as the runtime does natively.
func Shutdown() chan struct{} {
	shutdownOnce.Do(func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
		go func() {
			<-ch
			close(shutdownCh)
		}()
	})
	return shutdownCh
}

// Fatal is Moxie's panic: print and exit, with no unwinding and no defers.
// Fatal is Moxie panic: the diagnostic goes to stderr and the process aborts.
// Moxie has no recover, so there is nothing to unwind to; SIGABRT is what the
// reference compiler produces (status 134).
func Fatal(v any) {
	fmt.Fprintln(os.Stderr, "panic:", format(v))
	// 134 is what a SIGABRT death reports; exiting with it avoids Go's own
	// signal handler printing a goroutine dump over the diagnostic.
	os.Exit(134)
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

// ReadStdin reads from the process stdin.
func ReadStdin(p_ *[]byte) (int32, error) {
	p := *p_
	n, err := os.Stdin.Read(p)
	return int32(n), err
}

// StdinReader adapts ReadStdin to io.Reader with Moxie's int32 count.
type StdinReader struct{}

func (StdinReader) Read(p_ *[]byte) (int32, error) { p := *p_; return ReadStdin(&p) }

// WriteOut writes one string to the program's stdout.
func WriteOut(s string) { fmt.Fprint(os.Stdout, s) }

// WriteErr writes one string to the program's stderr.
func WriteErr(s string) { fmt.Fprint(os.Stderr, s) }

// Print writes its arguments to stderr with no separator and no newline.
func Print(a ...any) {
	for _, x := range a {
		fmt.Fprint(os.Stderr, format(x))
	}
}

// Println writes its arguments to stderr, space separated, with a newline.
func Println(a ...any) {
	for i, x := range a {
		if i > 0 {
			fmt.Fprint(os.Stderr, " ")
		}
		fmt.Fprint(os.Stderr, format(x))
	}
	fmt.Fprint(os.Stderr, "\n")
}

// Pid is the process id the hosted program sees.
func Pid() int32 { return int32(os.Getpid()) }
