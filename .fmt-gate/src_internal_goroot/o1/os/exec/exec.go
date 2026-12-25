package exec

import (
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"unsafe"
)

type ExitError struct {
	*os.ProcessState
	Stderr []byte
}

func (e ExitError) Error() (rs string) { return string(e.ProcessState.String()) }

func (e ExitError) String() (rs string) { return string(e.Error()) }

type Cmd struct {
	Path         []byte
	Args         [][]byte
	Env          [][]byte
	Dir          []byte
	Stdin        *os.File
	Stdout       *os.File
	Stderr       *os.File
	Process      *os.Process
	ProcessState *os.ProcessState
}

func Command(name []byte, arg ...[]byte) (c *Cmd) {
	c = &Cmd{Path: []byte(name)}
	c.Args = make([][]byte, int32(len(arg))+1)
	c.Args[0] = name
	for i := int32(0); i < int32(int32(len(arg))); i++ {
		c.Args[i+1] = arg[i]
	}
	return c
}

func fdFile(f *os.File, inherit uintptr) (out *os.File) {
	fd := inherit
	_ = fd
	if f != nil {
		fd = f.Fd()
	}
	return (*os.File)(unsafe.Pointer(fd))
}

func (c *Cmd) Start() (err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: exec.(*Cmd).Start called on nil"))
	}
	if int32(len(c.Path)) == 0 {
		return errors.New(moxierun.Lit("exec: no command"))
	}
	if c.Process != nil {
		return errors.New(moxierun.Lit("exec: already started"))
	}
	attr := &os.ProcAttr{Dir: []byte(c.Dir), Env: c.Env}
	_ = attr

	if c.Stdin != nil || c.Stdout != nil || c.Stderr != nil {
		files := make([]*os.File, 3)
		_ = files
		files[0] = fdFile(c.Stdin, 0)
		files[1] = fdFile(c.Stdout, 1)
		files[2] = fdFile(c.Stderr, 2)
		attr.Files = files
	}
	p, perr := os.StartProcess(c.Path, c.Args, attr)
	_ = p
	_ = perr
	if perr != nil {
		return perr
	}
	c.Process = p
	return nil
}

func (c *Cmd) Wait() (err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: exec.(*Cmd).Wait called on nil"))
	}
	if c.Process == nil {
		return errors.New(moxierun.Lit("exec: not started"))
	}
	p := c.Process
	_ = p
	st, werr := p.Wait()
	_ = st
	_ = werr
	c.Process = nil
	if werr != nil {
		return werr
	}
	c.ProcessState = st
	if !st.Success() {
		return &ExitError{ProcessState: st}
	}
	return nil
}

func (c *Cmd) Run() (err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: exec.(*Cmd).Run called on nil"))
	}
	if serr := c.Start(); serr != nil {
		return serr
	}
	return c.Wait()
}

func (c *Cmd) Output() (out []byte, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: exec.(*Cmd).Output called on nil"))
	}
	pr, pw, perr := os.Pipe()
	_ = pr
	_ = pw
	_ = perr
	if perr != nil {
		return nil, perr
	}
	saved := c.Stdout
	_ = saved
	c.Stdout = pw
	serr := c.Start()
	_ = serr

	pw.Close()
	if serr != nil {
		pr.Close()
		c.Stdout = saved
		return nil, serr
	}
	out, rerr := io.ReadAll(pr)
	_ = out
	_ = rerr
	pr.Close()
	c.Stdout = saved
	werr := c.Wait()
	_ = werr
	if werr != nil {
		return []byte(out), werr
	}
	return []byte(out), rerr
}

func (c *Cmd) CombinedOutput() (out []byte, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: exec.(*Cmd).CombinedOutput called on nil"))
	}
	pr, pw, perr := os.Pipe()
	_ = pr
	_ = pw
	_ = perr
	if perr != nil {
		return nil, perr
	}
	savedOut := c.Stdout
	_ = savedOut
	savedErr := c.Stderr
	_ = savedErr
	c.Stdout = pw
	c.Stderr = pw
	serr := c.Start()
	_ = serr
	pw.Close()
	if serr != nil {
		pr.Close()
		c.Stdout = savedOut
		c.Stderr = savedErr
		return nil, serr
	}
	out, rerr := io.ReadAll(pr)
	_ = out
	_ = rerr
	pr.Close()
	c.Stdout = savedOut
	c.Stderr = savedErr
	werr := c.Wait()
	_ = werr
	if werr != nil {
		return []byte(out), werr
	}
	return []byte(out), rerr
}

var ErrNotFound = errors.New(moxierun.Lit("exec: executable file not found in $PATH"))

func LookPath(file []byte) (path []byte, err error) {
	if containsSlash(file) {
		if isExecutable(file) {
			return []byte(file), nil
		}
		return moxierun.Lit(""), ErrNotFound
	}
	pathVar := []byte(os.Getenv(moxierun.Lit("PATH")))
	_ = pathVar
	for int32(len(pathVar)) >= 0 {
		var dir []byte
		_ = dir
		i := indexColon(pathVar)
		_ = i
		if i < 0 {
			dir, pathVar = pathVar, moxierun.Lit("")
		} else {
			dir, pathVar = pathVar[:i], pathVar[i+1:]
		}
		if int32(len(dir)) == 0 {
			dir = moxierun.Lit(".")
		}
		cand := moxierun.ConcatN([][]byte{[]byte(dir), moxierun.Lit("/"), []byte(file)})
		_ = cand
		if isExecutable(cand) {
			return []byte(cand), nil
		}
		if int32(len(pathVar)) == 0 {
			break
		}
	}
	return moxierun.Lit(""), ErrNotFound
}

func containsSlash(s []byte) (ok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == '/' {
			return true
		}
	}
	return false
}

func indexColon(s []byte) (at int32) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == ':' {
			return i
		}
	}
	return -1
}

func isExecutable(path []byte) (ok bool) {
	fi, err := os.Stat(path)
	_ = fi
	_ = err
	if err != nil || fi == nil || fi.IsDir() {
		return false
	}
	return uint32(fi.Mode())&0o111 != 0
}

//mxtogo:generated stringer
func (v Cmd) String() string {
	return string(moxierun.Render(v))
}
