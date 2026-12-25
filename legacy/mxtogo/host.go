package mxtogo

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"
)

// externBody is the Go implementation of one //export declaration. These are
// the host boundary: the Moxie source declares the symbol without a body and
// the native link provides it from host.c. The transpiled program provides it
// from Go instead.
var externBody = map[string]string{
	// cRun execs and waits. Returning 0 without running anything is what the
	// stub did, and it is the worst possible answer: the compiler's link step
	// reads the exit code to decide whether the toolchain succeeded, so every
	// command "succeeded" and the build claimed an output file it never made.
	"cRun": `func cRun(argv unsafe.Pointer, argc int32) int32 {
	args := hostArgv(argv, argc)
	if len(args) == 0 {
		return -1
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return int32(ee.ExitCode())
		}
		os.Stderr.WriteString("mxtogo: run " + args[0] + ": " + err.Error() + "\n")
		return -1
	}
	return 0
}`,
	// One worker, because the parallel build path is fork-based and the Go host
	// cannot fork (cSpawnWorker/cWaitAny are stubs that refuse). Reporting
	// runtime.NumCPU() here made the compiler schedule three bitcode jobs it
	// then had no way to run: the pool panicked inside cWaitAny and clang was
	// handed .ll files that were never written.
	"cNproc": `func cNproc() int32 { return 1 }`,
	// The probe asks whether this binary's package globals are thread-local,
	// which is the precondition for the parallel build path. On the Go host they
	// are not (and cSpawnWorker has no fork to run them in), so the honest
	// answer is 0: the compiler then forces one worker instead of finding out
	// later that two build units shared a package variable.
	"cDetectTLS": `func cDetectTLS() int32 { return 0 }`,
	"cFreeMem": `func cFreeMem() int64 {
	// MemAvailable, not MemFree: a build needs the reclaimable part too, and
	// a hardcoded number sizes the worker pool against a machine that does
	// not exist.
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return -1
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "MemAvailable:") {
			f := strings.Fields(line)
			if len(f) >= 2 {
				if kb, err := strconv.ParseInt(f[1], 10, 64); err == nil {
					return kb * 1024
				}
			}
		}
	}
	return -1
}`,
	// The spawn boundary is a native-only capability: it forks the process and
	// shares the compiler's own address space. The Go host has no fork, so a
	// build that asks for workers must fail here rather than run them
	// serially and silently report a parallel build.
	"cSpawnWorker": `func cSpawnWorker(a, b, c unsafe.Pointer) int32 {
		panic("mxtogo: cSpawnWorker is not available on the Go host; build with one worker")
	}`,
	"cFork": `func cFork() int32 {
		panic("mxtogo: cFork is not available on the Go host; build with one worker")
	}`,
	// runPool starts its jobs with cRunAsync and reaps them with cWaitAny even
	// when it is given one worker, so both have to work on the Go host. The
	// return convention is the C one: the pid when the child exited 0, -pid
	// when it did not, and -1 when there is nothing left to reap.
	"cWaitAny": `func cWaitAny() int32 {
	hostRunMu.Lock()
	if len(hostRuns) == 0 {
		hostRunMu.Unlock()
		return -1
	}
	cmd := hostRuns[0]
	hostRuns = hostRuns[1:]
	hostRunMu.Unlock()
	pid := int32(cmd.Process.Pid)
	if err := cmd.Wait(); err != nil {
		return -pid
	}
	return pid
}`,
	"cRunAsync": `func cRunAsync(argv unsafe.Pointer, argc int32) int32 {
	args := hostArgv(argv, argc)
	if len(args) == 0 {
		return -1
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		os.Stderr.WriteString("mxtogo: start " + args[0] + ": " + err.Error() + "\n")
		return -1
	}
	hostRunMu.Lock()
	hostRuns = append(hostRuns, cmd)
	hostRunMu.Unlock()
	return int32(cmd.Process.Pid)
}`,
	"cWrite": `func cWrite(fd int32, buf unsafe.Pointer, count uint32) (n int32) {
	if count == 0 {
		return 0
	}
	b := unsafe.Slice((*byte)(buf), int(count))
	written, err := syscall.Write(int(fd), b)
	if err != nil {
		return -1
	}
	return int32(written)
}`,
	"cReadfile": `func cReadfile(path unsafe.Pointer, pathLen int32, buf unsafe.Pointer, bufCap int32) (n int32) {
	f, err := os.Open(hostText(path, pathLen))
	if err != nil {
		return -1
	}
	defer f.Close()
	dst := unsafe.Slice((*byte)(buf), int(bufCap))
	total := 0
	for total < len(dst) {
		got, err := f.Read(dst[total:])
		total += got
		if err != nil {
			break
		}
	}
	return int32(total)
}`,
	"cFilesize": `func cFilesize(path unsafe.Pointer, pathLen int32) (n int32) {
	st, err := os.Stat(hostText(path, pathLen))
	if err != nil {
		return -1
	}
	return int32(st.Size())
}`,
	"cGetenv": `func cGetenv(name unsafe.Pointer, nameLen int32, buf unsafe.Pointer, bufCap int32) (n int32) {
	v := os.Getenv(hostText(name, nameLen))
	if v == "" {
		return 0
	}
	dst := unsafe.Slice((*byte)(buf), int(bufCap))
	return int32(copy(dst, v))
}`,
	"cListdir": `func cListdir(dir unsafe.Pointer, dirLen int32, buf unsafe.Pointer, bufCap int32) (n int32) {
	entries, err := os.ReadDir(hostText(dir, dirLen))
	if err != nil {
		return 0
	}
	dst := unsafe.Slice((*byte)(buf), int(bufCap))
	pos := 0
	for _, e := range entries {
		name := e.Name()
		if pos+len(name)+1 > len(dst) {
			break
		}
		copy(dst[pos:], name)
		pos += len(name)
		dst[pos] = 0
		pos++
	}
	return int32(pos)
}`,
	"cWritefile": `func cWritefile(path unsafe.Pointer, pathLen int32, data unsafe.Pointer, dataLen int32, mode uint32) (n int32) {
	f, err := os.OpenFile(hostText(path, pathLen), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.FileMode(mode))
	if err != nil {
		return -1
	}
	defer f.Close()
	src := unsafe.Slice((*byte)(data), int(dataLen))
	written, err := f.Write(src)
	if err != nil {
		return -1
	}
	return int32(written)
}`,
	"cMkdir": `func cMkdir(path unsafe.Pointer, pathLen int32, mode uint32) (n int32) {
	os.MkdirAll(hostText(path, pathLen), os.FileMode(mode))
	return 0
}`,
	"cSetenv": `func cSetenv(name unsafe.Pointer, val unsafe.Pointer, replace int32) (r0 int32) {
	os.Setenv(hostCString(name), hostCString(val))
	return 0
}`,
	"cMalloc": `func cMalloc(size int32) (r0 unsafe.Pointer) {
	if size <= 0 {
		return nil
	}
	b := make([]byte, size)
	p := unsafe.Pointer(&b[0])
	hostMu.Lock()
	hostAllocs[uintptr(p)] = b
	hostMu.Unlock()
	return p
}`,
	"cFree": `func cFree(ptr unsafe.Pointer) {
	hostMu.Lock()
	delete(hostAllocs, uintptr(ptr))
	hostMu.Unlock()
}`,
}

const hostHelpers = `func hostText(p unsafe.Pointer, n int32) string {
	if p == nil || n <= 0 {
		return ""
	}
	return string(unsafe.Slice((*byte)(p), int(n)))
}

func hostCString(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	var b []byte
	for i := 0; ; i++ {
		c := *(*byte)(unsafe.Add(p, i))
		if c == 0 {
			break
		}
		b = append(b, c)
		if i > 1<<20 {
			break
		}
	}
	return string(b)
}

func hostArgv(argv unsafe.Pointer, argc int32) []string {
	if argv == nil || argc <= 0 {
		return nil
	}
	ps := unsafe.Slice((*unsafe.Pointer)(argv), int(argc))
	out := make([]string, int(argc))
	for i, p := range ps {
		out[i] = hostCString(p)
	}
	return out
}

`

func hostText(p unsafe.Pointer, n int32) string {
	if p == nil || n <= 0 {
		return ""
	}
	return string(unsafe.Slice((*byte)(p), int(n)))
}

func hostCString(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	var b []byte
	for i := 0; ; i++ {
		c := *(*byte)(unsafe.Add(p, i))
		if c == 0 {
			break
		}
		b = append(b, c)
		if i > 1<<20 {
			break
		}
	}
	return string(b)
}

func hostArgv(argv unsafe.Pointer, argc int32) []string {
	if argv == nil || argc <= 0 {
		return nil
	}
	ps := unsafe.Slice((*unsafe.Pointer)(argv), int(argc))
	out := make([]string, int(argc))
	for i, p := range ps {
		out[i] = hostCString(p)
	}
	return out
}

// writeHost emits the boundary file for a package that declared //export
// symbols. A symbol with no Go implementation is a named error: the transpiled
// program would otherwise link a call to a function that does not exist.
func writeHost(dir, pkgName string, exports []*ast.FuncDecl) error {
	var b strings.Builder
	b.WriteString("// Code generated by mxtogo: host boundary for //export symbols.\n\n")
	b.WriteString("package " + pkgName + "\n\n")
	var body strings.Builder
	body.WriteString(hostHelpers)
	var names []string
	for _, fd := range exports {
		names = append(names, fd.Name.Name)
	}
	body.WriteString("var (\n\thostRunMu sync.Mutex\n\thostRuns  []*exec.Cmd\n)\n\n")
	if needsAllocs(names) {
		body.WriteString("var (\n\thostMu     sync.Mutex\n\thostAllocs = map[uintptr][]byte{}\n)\n\n")
	}
	for _, fd := range exports {
		name := fd.Name.Name
		if impl, ok := externBody[name]; ok {
			body.WriteString(impl)
			body.WriteString("\n\n")
			continue
		}
		stub := &ast.FuncDecl{
			Name: fd.Name,
			Type: fd.Type,
			Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
				Fun: ast.NewIdent("panic"),
				Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING,
					Value: strconv.Quote("mxtogo host: extern " + name + " is not implemented")}},
			}}}},
		}
		var buf bytes.Buffer
		if err := format.Node(&buf, token.NewFileSet(), stub); err != nil {
			return err
		}
		body.WriteString(buf.String())
		body.WriteString("\n\n")
	}
	src := body.String()
	var imports []string
	for _, imp := range []string{"os", "sync", "syscall", "unsafe", "runtime", "os/exec", "strconv", "strings"} {
		// The package name is the last path element, and it is that name the
		// body uses: "os/exec." never appears in generated code.
		ref := imp
		if i := strings.LastIndex(imp, "/"); i >= 0 { ref = imp[i+1:] }
		if strings.Contains(src, ref+".") {
			imports = append(imports, "\t\""+imp+"\"\n")
		}
	}
	if len(imports) > 0 {
		b.WriteString("import (\n")
		for _, imp := range imports {
			b.WriteString(imp)
		}
		b.WriteString(")\n\n")
	}
	b.WriteString(src)
	path := filepath.Join(dir, "host.go")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return nil
}

func needsAllocs(exports []string) bool {
	for _, n := range exports {
		if n == "cMalloc" || n == "cFree" {
			return true
		}
	}
	return false
}
