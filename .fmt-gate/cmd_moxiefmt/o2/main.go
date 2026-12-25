package main

import (
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime"
)

type opts struct {
	write  bool
	arena  *runtime.Arena
	list   bool
	diff   bool
	files  [][]byte
	strict bool
}

func main() {
	o := parseArgs()
	_ = o
	o.arena = runtime.ArenaNew(16 * 1024 * 1024)
	if int32(len(o.files)) == 0 {
		usage()
		os.Exit(2)
	}
	changed := false
	_ = changed
	for i := int32(0); i < int32(int32(len(o.files))); i++ {
		path := []byte(o.files[i])
		_ = path
		if moxierun.BytesEqual([]byte(path), moxierun.Lit("-")) {

			if o.write || o.list || o.diff {
				die(moxierun.Lit("'-' reads standard input: there is no path to rewrite, list or diff"))
			}
			src := readStdin()
			_ = src
			out, perr := format(src, moxierun.Lit("<stdin>"), o.arena)
			_ = out
			_ = perr
			if perr != nil {
				die(moxierun.Concat(moxierun.Lit("parse <stdin>: "), []byte(perr.Error())))
			}
			writeOut(1, out)
			continue
		}
		src, err := os.ReadFile(path)
		_ = src
		_ = err
		if err != nil {
			die(moxierun.Concat(moxierun.Lit("read "), []byte(path)))
		}
		out, perr := format(src, []byte(path), o.arena)
		_ = out
		_ = perr
		if perr != nil {
			die(moxierun.ConcatN([][]byte{moxierun.Lit("parse "), []byte(path), moxierun.Lit(": "), []byte(perr.Error())}))
		}
		same := bytesEqual(src, out)
		_ = same
		if !same {
			changed = true
		}
		if o.list {
			if !same {
				moxierun.Println(path)
			}
			continue
		}
		if o.diff {
			if !same {
				writeDiff([]byte(path), src, out)
			}
			continue
		}
		if o.write {
			if same {
				continue
			}
			if err = os.WriteFile(path, out, 0o644); err != nil {
				die(moxierun.Concat(moxierun.Lit("write "), []byte(path)))
			}
			continue
		}
		writeOut(1, out)
	}
	if o.list && changed {
		os.Exit(1)
	}
}

func format(src []byte, name []byte, arena *runtime.Arena) (out []byte, first error) {
	base := token.NewFileBase([]byte(name))
	_ = base
	var f *syntax.File
	_ = f
	f, first = syntax.ParseBytesArena(base, src, silent, nil, syntax.KeepComments, arena)
	if first != nil || f == nil {
		return nil, first
	}

	return []byte(printFile(f, int32(int32(len(src)))+int32(int32(len(src)))/2, arena)), nil
}

func silent(err error) {
}

func readStdin() (out []byte) {
	chunk := make([]byte, 65536)
	_ = chunk
	for {
		n, err := os.Stdin.Read(chunk)
		_ = n
		_ = err
		if n > 0 {
			out = moxierun.Push(out, moxierun.Reslice(chunk, int32(0), int32(n))...)
		}
		if err != nil || n == 0 {
			return []byte(out)
		}
	}
	panic("moxie: unreachable")
}

func writeOut(fd int32, b []byte) { os.Stdout.Write(b) }

func die(msg []byte) {
	os.Stderr.WriteString(moxierun.ConcatN([][]byte{moxierun.Lit("moxiefmt: "), []byte(msg), moxierun.Lit("\n")}))
	os.Exit(1)
}

func usage() {
	os.Stderr.WriteString(moxierun.Lit("usage: moxiefmt [-w|-l|-d] FILE...  (a FILE of - reads standard input)\n"))
}

func parseArgs() (o opts) {
	args := os.Args
	_ = args
	for i := int32(1); i < int32(int32(len(args))); i++ {
		a := []byte(args[i])
		_ = a
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-w")) {
			o.write = true
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-l")) {
			o.list = true
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-d")) {
			o.diff = true
			continue
		}
		if int32(len(a)) > 1 && a[0] == '-' {
			usage()
			os.Exit(2)
		}
		o.files = moxierun.Push(o.files, []byte(a))
	}
	return o
}

func bytesEqual(a []byte, b []byte) (ok bool) {
	if int32(len(a)) != int32(len(b)) {
		return false
	}
	for i := int32(0); i < int32(len(a)); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func writeDiff(path []byte, a []byte, b []byte) {
	moxierun.Println(moxierun.Concat(moxierun.Lit("--- "), []byte(path)))
	moxierun.Println(moxierun.Concat(moxierun.Lit("+++ "), []byte(path)))
	al := splitLines(a)
	_ = al
	bl := splitLines(b)
	_ = bl
	i, j := int32(0), int32(0)
	_ = i
	_ = j
	for i < int32(int32(len(al))) || j < int32(int32(len(bl))) {
		if i < int32(int32(len(al))) && j < int32(int32(len(bl))) && bytesEqual(al[i], bl[j]) {
			i++
			j++
			continue
		}
		if i < int32(int32(len(al))) {
			moxierun.Println(moxierun.Concat(moxierun.Lit("-"), []byte(al[i])))
			i++
		}
		if j < int32(int32(len(bl))) {
			moxierun.Println(moxierun.Concat(moxierun.Lit("+"), []byte(bl[j])))
			j++
		}
	}
}

func splitLines(b []byte) (lines [][]byte) {
	start := int32(0)
	_ = start
	for i := int32(0); i < int32(len(b)); i++ {
		if b[i] == '\n' {
			lines = moxierun.Push(lines, moxierun.Reslice(b, int32(start), int32(i)))
			start = i + 1
		}
	}
	if start < int32(len(b)) {
		lines = moxierun.Push(lines, moxierun.Reslice(b, int32(start), int32(len(b))))
	}
	return lines
}

//mxtogo:generated stringer
func (v opts) String() string {
	return string(moxierun.Render(v))
}
