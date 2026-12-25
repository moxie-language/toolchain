//go:build !tinygo && !js

package os

import (
	"errors"
	gos "os"
	"strconv"
)

// Process is a started child process.
type Process struct{ p *gos.Process }

func (p *Process) Kill() error {
	if p.p == nil {
		return nil
	}
	return p.p.Kill()
}

func (p *Process) Pid() int32 {
	if p.p == nil {
		return 0
	}
	return int32(p.p.Pid)
}

func (p *Process) Wait() (*ProcessState, error) {
	st, err := p.p.Wait()
	if err != nil {
		return nil, err
	}
	return &ProcessState{code: int32(st.ExitCode())}, nil
}

// ProcessState carries the exit code of a waited process.
type ProcessState struct{ code int32 }

func (s *ProcessState) String() []byte  { return []byte(strconv.Itoa(int(s.code))) }
func (s *ProcessState) ExitCode() int32 { return s.code }
func (s *ProcessState) Success() bool   { return s.code == 0 }

// StartProcess starts a child process. argv[0] is the program name, as in Go.
func StartProcess(name []byte, argv [][]byte, attr *ProcAttr) (*Process, error) {
	args := make([]string, len(argv))
	for i := range argv {
		args[i] = string(argv[i])
	}
	var dir string
	var env []string
	var files []*gos.File
	if attr != nil {
		dir = string(attr.Dir)
		for _, e := range attr.Env {
			env = append(env, string(e))
		}
		for _, f := range attr.Files {
			if f == nil {
				files = append(files, nil)
				continue
			}
			files = append(files, f.f)
		}
	}
	p, err := gos.StartProcess(string(name), args, &gos.ProcAttr{Dir: dir, Env: env, Files: files})
	if err != nil {
		return nil, err
	}
	return &Process{p: p}, nil
}

// Pipe returns a connected read/write pair.
func Pipe() (*File, *File, error) {
	r, w, err := gos.Pipe()
	if err != nil {
		return nil, nil, err
	}
	return &File{f: r}, &File{f: w}, nil
}

var errProcessUnsupported = errors.New("os: process operation not supported")
