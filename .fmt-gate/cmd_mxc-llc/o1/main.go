package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/os"
)

func main() {
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-moxierun.Shutdown():
				return
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
				}
			}
		}
	}

	args := os.Args
	_ = args
	var in []byte
	_ = in
	var out []byte
	_ = out
	for i := int32(1); i < int32(int32(len(args))); i++ {
		a := []byte(args[i])
		_ = a
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("--check")) || moxierun.BytesEqual([]byte(a), moxierun.Lit("-check")) {
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-o")) {
			if i+1 >= int32(int32(len(args))) {
				fail(moxierun.Lit("usage: mxc-llc <in.ll> [-o out.o] [--check]"))
			}
			i++
			out = []byte(args[i])
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("--version")) || moxierun.BytesEqual([]byte(a), moxierun.Lit("-version")) {
			os.Stdout.WriteString(moxierun.Lit("mxc-llc m3\n"))
			return
		}

		if strHasPrefix([]byte(a), moxierun.Lit("-O")) || moxierun.BytesEqual([]byte(a), moxierun.Lit("-function-sections")) || moxierun.BytesEqual([]byte(a), moxierun.Lit("-data-sections")) || moxierun.BytesEqual([]byte(a), moxierun.Lit("-filetype=obj")) {
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-poison")) {
			emitOpts.poison = true
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-check")) {
			emitOpts.check = true
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-canary")) {
			emitOpts.canary = true
			continue
		}
		if strHasPrefix([]byte(a), moxierun.Lit("-filetype=")) {
			fail(moxierun.ConcatN([][]byte{moxierun.Lit("only -filetype=obj is supported, not '"), []byte(a[10:]), moxierun.Lit("'")}))
		}
		if strHasPrefix([]byte(a), moxierun.Lit("-mtriple=")) {
			if !strHasPrefix([]byte(a[9:]), moxierun.Lit("x86_64")) {
				fail(moxierun.ConcatN([][]byte{moxierun.Lit("only x86_64 is implemented, not '"), []byte(a[9:]), moxierun.Lit("'")}))
			}
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-relocation-model=static")) {
			continue
		}
		if strHasPrefix([]byte(a), moxierun.Lit("-relocation-model=")) {
			fail(moxierun.ConcatN([][]byte{moxierun.Lit("this backend emits static addressing only, not '"), []byte(a[18:]), moxierun.Lit("'")}))
		}
		if int32(len(a)) > 0 && a[0] == '-' {
			fail(moxierun.Concat(moxierun.Lit("unknown flag "), []byte(a)))
		}
		if int32(len(in)) != 0 {
			fail(moxierun.Lit("one input module at a time"))
		}
		in = []byte(a)
	}
	if int32(len(in)) == 0 {
		fail(moxierun.Lit("usage: mxc-llc <in.ll> [-o out.o] [--check]"))
	}
	if strHasSuffix([]byte(in), moxierun.Lit(".bc")) {
		fail(moxierun.ConcatN([][]byte{moxierun.Lit("bitcode input: convert first with 'llvm-dis "), []byte(in), moxierun.Lit(" -o "), []byte(in[:int32(len(in))-3]), moxierun.Lit(".ll'")}))
	}
	if !processFile([]byte(in), []byte(out)) {
		os.Exit(1)
	}
}

func fail(msg []byte) {
	os.Stderr.WriteString(moxierun.ConcatN([][]byte{moxierun.Lit("mxc-llc: "), []byte(msg), moxierun.Lit("\n")}))
	os.Exit(2)
}

func processFile(path []byte, out []byte) (ok bool) {
	data, err := os.ReadFile(path)
	_ = data
	_ = err
	if err != nil {
		os.Stderr.WriteString(moxierun.ConcatN([][]byte{moxierun.Lit("mxc-llc: "), []byte(path), moxierun.Lit(": "), []byte(err.Error()), moxierun.Lit("\n")}))
		return false
	}
	n := int32(int32(len(data)))
	_ = n
	nt := countTypeDefs(data, n)
	_ = nt
	nd := countDefines(data, n)
	_ = nd
	nl := countLabels(data, n)
	_ = nl
	ng := countGlobals(data, n)
	_ = ng
	ni := countInstrLines(data, n)
	_ = ni
	if ni < 16 {
		ni = 16
	}
	tt := &TypeTab{src: data, recs: make([]TypeRec, 4*ni+64), fields: make([]int32, 8*ni+64), fstack: make([]int32, 256), nameOff: make([]int32, nt), nameLen: make([]int32, nt), bodyOff: make([]int32, nt), bodyTy: make([]int32, nt), state: make([]uint8, nt)}
	_ = tt
	tt.initScalars()
	m := &Mod{src: data, tt: tt, vals: make([]Val, ni+32*nd+64), instrs: make([]Instr, ni+16), ops: make([]Operand, 8*ni+4096), blocks: make([]Block, nl+nd+16), funcs: make([]Func, nd+8), globals: make([]Global, ng+8), symRecs: make([]Sym2, nd+ng+128)}
	_ = m
	m.syms.init((nd+ng)*2 + 128)
	c := Ctx{src: data, tt: tt, mod: m, codegen: int32(len(out)) != 0}
	_ = c
	c.vt.init(ni + 32*nd + 64)
	collectTypeDefs(data, n, &c)
	p := P{ok: true, ctx: &c}
	_ = p
	p.lx.src = data
	p.lx.n = n
	p.lx.line = 1
	parseModule(&p)
	if !p.ok {
		os.Stderr.WriteString(moxierun.ConcatN([][]byte{moxierun.Lit("mxc-llc: "), []byte(path), moxierun.Lit(":"), []byte(itoa32(p.line)), moxierun.Lit(": "), []byte(p.errMsg), moxierun.Lit("\n")}))
		return false
	}
	if int32(len(out)) != 0 {
		return writeObject([]byte(out), &c)
	}
	line := moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit(": funcs="), []byte(mxutil.SimpleItoa(c.funcs)), moxierun.Lit(" declares="), []byte(mxutil.SimpleItoa(c.declares)), moxierun.Lit(" globals="), []byte(mxutil.SimpleItoa(c.globals)), moxierun.Lit(" blocks="), []byte(mxutil.SimpleItoa(c.blocks)), moxierun.Lit(" instrs="), []byte(mxutil.SimpleItoa(c.instrs)), moxierun.Lit(" allocas="), []byte(mxutil.SimpleItoa(c.allocas)), moxierun.Lit(" frame="), []byte(mxutil.SimpleItoa64(c.frame))})
	_ = line
	os.Stdout.WriteString(moxierun.Concat([]byte(line), moxierun.Lit("\n")))
	return true
}
