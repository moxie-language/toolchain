//go:build tinygo || js

package os

import "errors"

// The browser and bare-metal targets have no child processes or pipes.

func procUnsupported(op string) error {
	return errors.New("os: " + op + " is not available on this target")
}

type Process struct{}

func (p *Process) Kill() error                  { return procUnsupported("Process.Kill") }
func (p *Process) Pid() int32                   { return 0 }
func (p *Process) Wait() (*ProcessState, error) { return nil, procUnsupported("Process.Wait") }

type ProcessState struct{}

func (s *ProcessState) String() []byte  { return nil }
func (s *ProcessState) ExitCode() int32 { return 0 }
func (s *ProcessState) Success() bool   { return false }

func StartProcess(name []byte, argv [][]byte, attr *ProcAttr) (*Process, error) {
	return nil, procUnsupported("StartProcess")
}

func Pipe() (*File, *File, error) { return nil, nil, procUnsupported("Pipe") }
