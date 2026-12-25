package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime"
	"unsafe"
)

type emitKV struct {
	k []byte
	v []byte
}

type emitKVI struct {
	k []byte
	v int32
}

type gtEnt struct {
	name []byte
	g    *SSAGlobal
}

type gtTab struct {
	ents []gtEnt
	n    int32
}

func (t *gtTab) reset(capacity int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*gtTab).reset called on nil"))
	}
	t.ents = make([]gtEnt, capacity)
	t.n = 0
}

func (t *gtTab) add(name []byte, g *SSAGlobal) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*gtTab).add called on nil"))
	}
	if t.n >= int32(int32(len(t.ents))) {
		moxierun.Fatal(moxierun.Lit("loadToGlobal: declared capacity exceeded"))
	}
	t.ents[t.n] = gtEnt{name: []byte(name), g: g}
	t.n++
}

func (t *gtTab) sort() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*gtTab).sort called on nil"))
	}
	for i := int32(1); i < t.n; i++ {
		e := t.ents[i]
		_ = e
		j := i - 1
		_ = j
		for j >= 0 && moxierun.BytesLess([]byte(e.name), []byte(t.ents[j].name)) {
			t.ents[j+1] = t.ents[j]
			j--
		}
		t.ents[j+1] = e
	}
}

func (t *gtTab) find(name []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*gtTab).find called on nil"))
	}
	lo, hi := int32(0), t.n
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].name), []byte(name)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].name), []byte(name)) {
		return lo
	}
	return -1
}

type irEmitter struct {
	curKind             int32
	site                []byte
	members             []SSAMember
	segs                [][]byte
	segBytes            int32
	buf                 []byte
	outFile             *os.File
	operandBuf          []SSAValue
	spawnWrappers       mxutil.StrTab
	spawnWrapperTexts   [][]byte
	pendSpawnWrappers   [][]byte
	wasmSpawnTargets    []*wasmSpawnTarget
	wasmSpawnIndex      mxutil.StrTab
	pendKeepIface       []types.Type
	keepIfaceTypes      []types.Type
	triple              []byte
	ptrBits             int32
	pkg                 *SSAPackage
	valName             strBySSA
	nextReg             int32
	emitBlk             int32
	extDecls            strStrGrow
	extGlobals          strStrGrow
	strConst            [][]byte
	strMap              mxutil.StrTab
	strLitIndex         intByConst
	strPushCount        int32
	strStaleCount       int32
	arrConsts           [][]byte
	pendArrConsts       [][]byte
	curFunc             *SSAFunction
	tailOn              bool
	tailLabel           []byte
	tailArgNames        [][]byte
	typeIDs             mxutil.StrTab
	typeIDNext          int32
	allocTypes          strBySSA
	regTypes            strStrGrow
	hoisted             ssaTab
	wasmAttrID          int32
	wasmAttrs           [][][]byte
	blockExitLabel      strByI32
	nameUsed            mxutil.StrTab
	missingStores       ssaTab
	missingVals         []SSAValue
	globalTypes         strStrGrow
	globalDeclTypes     strStrGrow
	loadToGlobal        gtTab
	allocBlock          ssaTab
	allocBlocks         []int32
	storedTo            mxutil.StrTab
	usedAs              mxutil.StrTab
	faByBase            ptrsByStr
	mulByBase           strsTab
	devByAddr           ptrsByStr
	ldByName            ptrsByStr
	retLoadIdx          mxutil.StrTab
	calls               []*SSACall
	dispCache           implByStr
	deferList           []*SSADefer
	deferID             int32
	deferFrame          []byte
	deferLanding        []byte
	deferCheckpointOn   bool
	noCheckpoint        bool
	fingerprintOnly     bool
	blockDead           bool
	currentEmitBlock    *SSABasicBlock
	sretType            []byte
	pendingPhiTruncs    []phiTrunc
	pendExtDecls        []emitKV
	pendExtGlobals      []emitKV
	pendStrConsts       [][]byte
	pendTypeIDs         []emitKVI
	pendGlobalDeclTypes []emitKV
	pendWasmAttrs       [][][]byte
	definedSyms         [][]byte
	accOut              []byte
	arenaActive         bool
	arenaBorrowed       bool
	stableReg           bool
	sovereignGroupReg   []byte
	parentArenaReg      []byte
	initArenaNum        int32
	typeCache           strByType
	descNames           strByType
	pendTypeDescs       typeByStr
	emittedPkgpaths     strSetGrow
	emittedTails        [][]byte
	compileArena        *runtime.Arena
}

type phiTrunc struct {
	rawReg []byte
	dstReg []byte
	from   []byte
	to     []byte
}

func (e *irEmitter) init(pkg *SSAPackage, triple []byte, srcLen int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).init called on nil"))
	}
	if pkg == nil {
		pkg = &SSAPackage{Pkg: types.NewTCPackage(moxierun.Lit(""), moxierun.Lit("")), Members: memberByStr{}}
	}
	var ptrBits int32 = 64
	_ = ptrBits
	if int32(len(triple)) >= 4 && moxierun.BytesEqual([]byte(triple[:4]), moxierun.Lit("wasm")) {
		ptrBits = 32
	}
	e.segs = make([][]byte, 0, 1024)
	e.triple = []byte(triple)
	e.ptrBits = ptrBits
	e.pkg = pkg
	e.wasmSpawnTargets = pkg.wasmSpawnTargets
	e.wasmSpawnIndex = pkg.wasmSpawnIndex
	e.valName.clear()
	e.extDecls = newStrStrGrow(runtime.RootArena())
	e.extGlobals = newStrStrGrow(runtime.RootArena())
	e.strMap = mxutil.StrTab{}
	e.strLitIndex.clear()
	e.typeIDs = mxutil.StrTab{}
	e.globalDeclTypes = newStrStrGrow(runtime.RootArena())
	e.globalTypes = newStrStrGrow(runtime.RootArena())
	e.allocTypes.clear()
	e.regTypes = newStrStrGrow(runtime.RootArena())
	e.blockExitLabel.clear()
	e.nameUsed = mxutil.StrTab{}
	e.compileArena = runtime.CurrentArena()
	e.typeCache.clear()
	e.spawnWrappers = mxutil.StrTab{}
	e.wasmAttrID = 99

	rootSave := runtime.CurrentArena()
	_ = rootSave
	runtime.SetCurrentArena(runtime.RootArena())
	e.typeIDs.Reserve(4096)
	e.spawnWrappers.Reserve(512)
	e.wasmSpawnIndex.Reserve(512)

	e.strMap.Reserve(8192)
	e.nameUsed.Reserve(4096)
	runtime.SetCurrentArena(rootSave)
}

func (e *irEmitter) w(s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).w called on nil"))
	}
	if e.deferCheckpointOn && !e.noCheckpoint && int32(len(e.deferFrame)) != 0 && (mxutil.HasPrefix([]byte(s), moxierun.Lit("  call ")) || (int32(len(s)) >= 8 && mxutil.HasPrefix([]byte(s), moxierun.Lit("  %")) && segHasCall([]byte(s)))) {
		e.emitCallCheckpoint()
	}
	growStrings(&e.segs, []byte(s))
	e.segBytes += int32(int32(len(s)))

}

func (e *irEmitter) appendEmitKV(kv emitKV) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).appendEmitKV called on nil"))
	}
	growEmitKVs(&e.pendExtDecls, kv)
}

func (e *irEmitter) appendEmitKVPend(kv emitKV) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).appendEmitKVPend called on nil"))
	}
	growEmitKVs(&e.pendExtGlobals, kv)
}

func segHasCall(s []byte) (ok bool) {
	for i := int32(0); i+7 <= int32(len(s)); i++ {
		if s[i] == ' ' && s[i+1] == '=' && s[i+2] == ' ' && s[i+3] == 'c' && s[i+4] == 'a' && s[i+5] == 'l' && s[i+6] == 'l' && s[i+7] == ' ' {
			return true
		}
	}
	return false
}

func (e *irEmitter) emitCallCheckpoint() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitCallCheckpoint called on nil"))
	}
	e.site = moxierun.Lit("emitCall")
	if !e.deferCheckpointOn || int32(len(e.deferFrame)) == 0 {
		return
	}
	e.deferCheckpointOn = false
	e.nextReg++
	ck := moxierun.Concat(moxierun.Lit("%ckpt"), []byte(irItoa(e.nextReg)))
	_ = ck
	e.nextReg++
	eq := moxierun.Concat(moxierun.Lit("%ckp"), []byte(irItoa(e.nextReg)))
	_ = eq
	cont := moxierun.Concat(moxierun.Lit("ck.cont"), []byte(irItoa(e.nextReg)))
	_ = cont
	if e.ptrBits == 32 {

		e.w(moxierun.Lit("  "))
		e.w(ck)
		e.w(moxierun.Lit(" = call i64 @runtime.moxie_longjmp_checkpoint(ptr "))
		e.w([]byte(e.deferFrame))
		e.w(moxierun.Lit(")\n"))
		e.declareRuntime(moxierun.Lit("runtime.moxie_longjmp_checkpoint"), moxierun.Lit("i64"), moxierun.Lit("ptr"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w(ck)
		e.w(moxierun.Lit(` = call i64 asm sideeffect "leaq 1f(%rip), %rax\0Amovq %rax, 8($1)\0Axorq %rax, %rax\0A1:", "={rax},{rbx},~{rbx},~{rcx},~{rdx},~{rsi},~{rdi},~{rbp},~{r8},~{r9},~{r10},~{r11},~{r12},~{r13},~{r14},~{r15},~{xmm0},~{xmm1},~{xmm2},~{xmm3},~{xmm4},~{xmm5},~{xmm6},~{xmm7},~{xmm8},~{xmm9},~{xmm10},~{xmm11},~{xmm12},~{xmm13},~{xmm14},~{xmm15},~{fpsr},~{fpcr},~{flags},~{dirflag},~{memory}"(ptr `))
		e.w([]byte(e.deferFrame))
		e.w(moxierun.Lit(")\n"))
	}
	e.w(moxierun.Lit("  "))
	e.w(eq)
	e.w(moxierun.Lit(" = icmp eq i64 "))
	e.w(ck)
	e.w(moxierun.Lit(", 0\n"))
	e.w(moxierun.Lit("  br i1 "))
	e.w(eq)
	e.w(moxierun.Lit(", label %"))
	e.w(cont)
	e.w(moxierun.Lit(", label %"))
	e.w([]byte(e.deferLanding))
	e.w(moxierun.Lit("\n"))
	e.w(cont)
	e.w(moxierun.Lit(":\n"))

	if e.currentEmitBlock != nil {
		e.blockExitLabel.set(e.currentEmitBlock.Index, moxierun.Concat(moxierun.Lit("%"), []byte(cont)))
	}
	e.deferCheckpointOn = true
}

func (e *irEmitter) assembleSegs() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).assembleSegs called on nil"))
	}
	n := int32(0)
	_ = n
	for _, s := range e.segs {
		_ = s
		n += int32(len(s))
	}
	e.buf = make([]byte, n)
	off := int32(0)
	_ = off
	for _, s := range e.segs {
		_ = s
		for j := int32(0); j < int32(len(s)); j++ {
			e.buf[off+j] = s[j]
		}
		off += int32(len(s))
	}
	e.segs = moxierun.Resize(e.segs, 0)
}

func (e *irEmitter) flush() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).flush called on nil"))
	}
	e.assembleSegs()
	if e.outFile != nil && int32(len(e.buf)) > 0 {
		n, werr := e.outFile.Write(e.buf)
		_ = n
		_ = werr
		if werr != nil || n != int32(len(e.buf)) {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("DBG flush write n="), []byte(ssaItoa(n)), moxierun.Lit(" want="), []byte(ssaItoa(int32(len(e.buf)))), moxierun.Lit(" err="), []byte(werr.Error()), moxierun.Lit("\n")}))
		}
	} else if e.outFile == nil && int32(len(e.buf)) > 0 {
		var cur int32 = int32(len(e.accOut))
		_ = cur
		var need int32 = cur + int32(len(e.buf))
		_ = need
		if need > int32(cap(e.accOut)) {
			var nc int32 = int32(cap(e.accOut)) * 2
			_ = nc
			if nc < need {
				nc = need
			}
			if nc < 4096 {
				nc = 4096
			}

			fnArena := runtime.CurrentArena()
			_ = fnArena
			runtime.SetCurrentArena(e.compileArena)
			nb := make([]byte, cur, nc)
			_ = nb
			copy(nb, e.accOut)
			runtime.SetCurrentArena(fnArena)
			e.accOut = nb
		}
		e.accOut = moxierun.Resize(e.accOut, need)
		mxutil.CopyRange(e.accOut, cur, e.buf, 0, need-cur)
	}
	e.buf = nil
}

func (e *irEmitter) flushDedup() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).flushDedup called on nil"))
	}
	e.assembleSegs()
	if e.outFile == nil || int32(len(e.buf)) == 0 {
		e.buf = nil
		return
	}

	seen := mxutil.StrTab{}
	_ = seen
	out := make(bytesBuf, 0, int32(len(e.buf)))
	_ = out
	ls := int32(0)
	_ = ls
	n := int32(int32(len(e.buf)))
	_ = n
	for ls < n {
		le := ls
		_ = le
		for le < n && e.buf[le] != '\n' {
			le++
		}
		if le < n {
			le++
		}
		line := moxierun.Reslice(e.buf, int32(ls), int32(le))
		_ = line

		isDeclare := int32(len(line)) > 8 && line[0] == 'd' && line[1] == 'e' && line[2] == 'c' && line[3] == 'l' && line[4] == 'a' && line[5] == 'r' && line[6] == 'e' && line[7] == ' '
		_ = isDeclare

		isDefine := int32(len(line)) > 7 && line[0] == 'd' && line[1] == 'e' && line[2] == 'f' && line[3] == 'i' && line[4] == 'n' && line[5] == 'e' && line[6] == ' '
		_ = isDefine

		isDesc := int32(len(line)) > 22 && line[0] == '@' && line[1] == '"' && line[2] == 'r' && line[3] == 'e' && line[4] == 'f' && line[5] == 'l' && line[6] == 'e' && line[7] == 'c' && line[8] == 't' && line[9] == '/' && line[10] == 't' && line[11] == 'y' && line[12] == 'p' && line[13] == 'e' && line[14] == 's' && line[15] == '.'
		_ = isDesc
		if isDeclare || isDefine || isDesc {
			dup := false
			_ = dup
			lineName := []byte(line)
			_ = lineName
			if isDesc {
				nameEnd := int32(0)
				_ = nameEnd
				for bi := int32(0); bi < int32(len(line)); bi++ {
					if line[bi] == ' ' {
						nameEnd = bi
						break
					}
				}
				if nameEnd > 0 {
					lineName = []byte(line[:nameEnd])
				}
			}

			if seen.Has([]byte(lineName)) {
				dup = true
			}
			if dup {
				if isDefine {

					for ls < n {
						if e.buf[ls] == '}' {
							ls++
							if ls < n && e.buf[ls] == '\n' {
								ls++
							}
							break
						}
						ls++
					}
				} else {
					ls = le
				}
				continue
			}
			seen.Set([]byte(lineName), 1)
		}
		for j := ls; j < le; j++ {
			out.add(e.buf[j])
		}
		ls = le
	}
	e.outFile.Write(out)
	e.buf = nil
}

func (e *irEmitter) hoistAllocaText(start int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).hoistAllocaText called on nil"))
	}

	n := int32(0)
	_ = n
	for i := start; i < int32(int32(len(e.segs))); i++ {
		n += int32(len(e.segs[i]))
	}
	body := make([]byte, n)
	_ = body
	off := int32(0)
	_ = off
	for i := start; i < int32(int32(len(e.segs))); i++ {
		s := []byte(e.segs[i])
		_ = s
		for j := int32(0); j < int32(len(s)); j++ {
			body[off+j] = s[j]
		}
		off += int32(len(s))
	}
	e.segs = moxierun.Resize(e.segs, start)
	marker := moxierun.Lit("bb.entry:\n")
	_ = marker
	mlen := int32(int32(len(marker)))
	_ = mlen
	insert := int32(-1)
	_ = insert
	for i := int32(0); i+mlen <= int32(int32(len(body))); i++ {
		match := true
		_ = match
		for k := int32(0); k < mlen; k++ {
			if body[i+k] != marker[k] {
				match = false
				break
			}
		}
		if match && (i == 0 || body[i-1] == '\n') {
			insert = i + mlen
			break
		}
	}
	if insert < 0 {
		growStrings(&e.segs, body)
		return
	}

	blen := int32(int32(len(body)))
	_ = blen
	allocaBytes := int32(0)
	_ = allocaBytes
	moved := false
	_ = moved
	ls := insert
	_ = ls
	for ls < blen {
		le := ls
		_ = le
		for le < blen && body[le] != '\n' {
			le++
		}
		if le < blen {
			le++
		}
		lineLen := le - ls
		_ = lineLen
		if lineLen > 13 && body[ls] == ' ' && body[ls+1] == ' ' && body[ls+2] == '%' {
			for k := ls + 3; k+10 <= le; k++ {
				if body[k] == ' ' && body[k+1] == '=' && body[k+2] == ' ' && body[k+3] == 'a' && body[k+4] == 'l' && body[k+5] == 'l' && body[k+6] == 'o' && body[k+7] == 'c' && body[k+8] == 'a' && body[k+9] == ' ' {
					allocaBytes += lineLen
					moved = true
					break
				}
			}
		}
		ls = le
	}
	if !moved {
		growStrings(&e.segs, body)
		return
	}

	out := make(bytesBuf, int32(int32(len(body))))
	_ = out
	for i := int32(0); i < insert; i++ {
		out[i] = body[i]
	}
	wp := insert
	_ = wp
	wr := insert + allocaBytes
	_ = wr
	ls = insert
	for ls < blen {
		le := ls
		_ = le
		for le < blen && body[le] != '\n' {
			le++
		}
		if le < blen {
			le++
		}
		lineLen := le - ls
		_ = lineLen
		isAlloca := false
		_ = isAlloca
		if lineLen > 13 && body[ls] == ' ' && body[ls+1] == ' ' && body[ls+2] == '%' {
			for k := ls + 3; k+10 <= le; k++ {
				if body[k] == ' ' && body[k+1] == '=' && body[k+2] == ' ' && body[k+3] == 'a' && body[k+4] == 'l' && body[k+5] == 'l' && body[k+6] == 'o' && body[k+7] == 'c' && body[k+8] == 'a' && body[k+9] == ' ' {
					isAlloca = true
					break
				}
			}
		}
		if isAlloca {
			for j := int32(0); j < lineLen; j++ {
				out[wp+j] = body[ls+j]
			}
			wp += lineLen
		} else {
			for j := int32(0); j < lineLen; j++ {
				out[wr+j] = body[ls+j]
			}
			wr += lineLen
		}
		ls = le
	}
	growStrings(&e.segs, out)
}

func (e *irEmitter) regName(v SSAValue) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).regName called on nil"))
	}
	if ssaIsNil(v) {
		e.nextReg++
		return []byte(moxierun.Concat(moxierun.Lit("%r"), []byte(irItoa(e.nextReg))))
	}
	if nm, ok := e.valName.get(v); ok {
		return []byte(nm)
	}
	name := []byte(safeSSAName(v))
	_ = name
	if int32(len(name)) == 0 {
		e.nextReg++
		name = moxierun.Concat(moxierun.Lit("r"), []byte(irItoa(e.nextReg)))
	}
	n := moxierun.Concat(moxierun.Lit("%"), []byte(name))
	_ = n
	for e.nameUsed.Has(n) {
		e.nextReg++
		n = moxierun.Concat(moxierun.Lit("%r"), []byte(irItoa(e.nextReg)))
	}
	e.valName.set(v, n)
	e.nameUsed.Set(n, 1)
	return []byte(n)
}

func (e *irEmitter) setRegType(v SSAValue, reg []byte, typ []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).setRegType called on nil"))
	}
	e.allocTypes.set(v, []byte(typ))
	if int32(len(reg)) > 0 && reg[0] == '%' {
		e.regTypes.set([]byte(reg), []byte(typ))
	}
}

func (e *irEmitter) nextReg2(prefix []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).nextReg2 called on nil"))
	}
	e.nextReg++
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(prefix), []byte(irItoa(e.nextReg))}))
}

func (e *irEmitter) declareRuntime(name []byte, retType []byte, params []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).declareRuntime called on nil"))
	}
	if int32(len(params)) != 0 {
		params = moxierun.Concat([]byte(params), moxierun.Lit(", ptr"))
	} else {
		params = moxierun.Lit("ptr")
	}
	e.appendEmitKV(emitKV{[]byte(name), moxierun.ConcatN([][]byte{[]byte(retType), moxierun.Lit(" @"), []byte(name), moxierun.Lit("("), []byte(params), moxierun.Lit(")")})})
}

func (e *irEmitter) declareIntrinsic(name []byte, retType []byte, params []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).declareIntrinsic called on nil"))
	}
	e.appendEmitKV(emitKV{[]byte(name), moxierun.ConcatN([][]byte{[]byte(retType), moxierun.Lit(" @"), []byte(name), moxierun.Lit("("), []byte(params), moxierun.Lit(")")})})
}

func (e *irEmitter) emitZeroInit(reg []byte, at []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitZeroInit called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	fn := moxierun.Concat(moxierun.Lit("llvm.memset.p0."), []byte(ipt))
	_ = fn
	e.nextReg++
	sz := moxierun.Concat(moxierun.Lit("%zi"), []byte(irItoa(e.nextReg)))
	_ = sz
	e.w(moxierun.Lit("  "))
	e.w(sz)
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w([]byte(at))
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  call void @"))
	e.w(fn)
	e.w(moxierun.Lit("(ptr "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(", i8 0, "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(sz)
	e.w(moxierun.Lit(", i1 false)\n"))
	e.declareIntrinsic(fn, moxierun.Lit("void"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, i8, "), []byte(ipt), moxierun.Lit(", i1")}))
}

func (e *irEmitter) declareExternalGlobal(g *SSAGlobal) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).declareExternalGlobal called on nil"))
	}
	if g.pkg == nil || g.pkg == e.pkg {
		return
	}
	name := []byte(e.globalName(g))
	_ = name
	if e.extGlobals.has([]byte(name)) {
		return
	}
	for _, p := range e.pendExtGlobals {
		_ = p
		if moxierun.BytesEqual([]byte(p.k), []byte(name)) {
			return
		}
	}
	typ := []byte(e.llvmType(g.typ))
	_ = typ
	if p := types.AsPointer(types.SafeUnderlying(g.typ)); p != nil {
		if p.Base != nil {
			typ = []byte(e.llvmType(p.Base))
		} else {
			typ = moxierun.Lit("ptr")
		}
	}
	if moxierun.BytesEqual([]byte(typ), moxierun.Lit("void")) {
		typ = moxierun.Lit("i1")
	}
	e.appendEmitKVPend(emitKV{[]byte(name), []byte(typ)})
}

func (e *irEmitter) externDropsCtx(fn *SSAFunction) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).externDropsCtx called on nil"))
	}
	if fn == nil {
		return false
	}
	if int32(len(fn.externalSymbol)) != 0 {
		return true
	}
	if int32(len(cctx.compileExportMap)) == 0 {
		return false
	}
	if _, hit := pairGet(cctx.compileExportMap, []byte(fn.name)); hit {
		return true
	}

	sym := []byte(e.funcSymbol(fn))
	_ = sym
	if int32(len(sym)) > 0 && sym[0] == '@' {
		sym = []byte(sym[1:])
	}
	if int32(len(sym)) >= 2 && sym[0] == '"' && sym[int32(len(sym))-1] == '"' {
		sym = []byte(sym[1 : int32(len(sym))-1])
	}
	for pi := int32(0); pi < int32(len(cctx.compileExportMap)); pi++ {
		if moxierun.BytesEqual([]byte(cctx.compileExportMap[pi].val), []byte(sym)) {
			return true
		}
	}
	return false
}

func (e *irEmitter) declareExternalFunc(fn *SSAFunction) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).declareExternalFunc called on nil"))
	}
	if fn == nil || int32(len(fn.Blocks)) > 0 {
		return
	}
	sym := []byte(e.funcSymbol(fn))
	_ = sym
	if e.extDecls.has([]byte(sym)) {
		return
	}
	for _, p := range e.pendExtDecls {
		_ = p
		if moxierun.BytesEqual([]byte(p.k), []byte(sym)) {
			return
		}
	}
	retType := []byte(e.funcRetType(fn))
	_ = retType
	useSret := needsSret([]byte(retType))
	_ = useSret
	isIntrinsic := mxutil.HasPrefix([]byte(sym), moxierun.Lit("@llvm.")) || mxutil.HasPrefix([]byte(sym), moxierun.Lit("@\"llvm."))
	_ = isIntrinsic
	isExport := e.externDropsCtx(fn)
	_ = isExport
	skipCtx := isIntrinsic || isExport
	_ = skipCtx
	params := moxierun.Lit("")
	_ = params
	if useSret {
		params = moxierun.Lit("ptr")
	}
	var psegs strlist
	_ = psegs
	if int32(len(params)) != 0 {
		psegs.add(params)
	}
	hasRecv := fn.Signature != nil && fn.Signature.Recv != nil
	_ = hasRecv
	if hasRecv {
		psegs.add(moxierun.Lit("ptr"))
	}
	if fn.Signature != nil && fn.Signature.Params != nil {
		for i := int32(0); i < fn.Signature.Params.Len(); i++ {
			pt := []byte(e.llvmType(fn.Signature.Params.At(i).Typ))
			_ = pt
			if int32(len(pt)) == 0 || moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) {
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("BUG-DECL: empty param type in "), []byte(sym), moxierun.Lit(" param "), []byte(irItoa(int32(i))), moxierun.Lit("\n")}))
				pt = moxierun.Lit("ptr")
			}
			psegs.add([]byte(pt))
		}
	}
	if !skipCtx {
		psegs.add(moxierun.Lit("ptr"))
	}
	params = []byte(joinStrs(commaSep([][]byte(psegs))))
	if useSret {
		e.appendEmitKV(emitKV{[]byte(sym), moxierun.ConcatN([][]byte{moxierun.Lit("void "), []byte(sym), moxierun.Lit("("), []byte(params), moxierun.Lit(")")})})
	} else {
		e.appendEmitKV(emitKV{[]byte(sym), moxierun.ConcatN([][]byte{[]byte(retType), moxierun.Lit(" "), []byte(sym), moxierun.Lit("("), []byte(params), moxierun.Lit(")")})})
	}
}

func (e *irEmitter) addStringConst(s []byte) (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).addStringConst called on nil"))
	}
	if existing, ok := e.strMap.Get([]byte(s)); ok {
		return existing
	}
	var base int32 = int32(len(e.strConst))
	_ = base
	for __moxie_i, ps := range e.pendStrConsts {
		_ = __moxie_i
		_ = ps
		var i int32 = int32(__moxie_i)
		_ = i
		if moxierun.BytesEqual([]byte(ps), []byte(s)) {
			return int32(base + i)
		}
	}
	idx := int32(base + int32(len(e.pendStrConsts)))
	_ = idx
	growStrings(&e.pendStrConsts, []byte(s))
	return idx
}

func (e *irEmitter) stringConstOperand(c *SSAConst, s []byte) (txt []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).stringConstOperand called on nil"))
	}
	idx, ok := e.strLitIndex.get(c)
	_ = idx
	_ = ok
	if !ok {
		idx = int32(int32(len(e.strConst)) + int32(len(e.pendStrConsts)))
		growStrings(&e.pendStrConsts, []byte(s))
		e.strLitIndex.set(c, idx)
		e.strPushCount++
		if e.strPushCount%20000 == 0 {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  STRPUSH n="), []byte(mxutil.SimpleItoa(e.strPushCount)), moxierun.Lit(" pend="), []byte(mxutil.SimpleItoa(int32(int32(len(e.pendStrConsts))))), moxierun.Lit(" strconst="), []byte(mxutil.SimpleItoa(int32(int32(len(e.strConst))))), moxierun.Lit("\n")}))
		}
	} else if have, ok2 := e.strConstTextAt(idx); ok2 && !moxierun.BytesEqual([]byte(have), []byte(s)) {

		e.strStaleCount++
		if e.strStaleCount < 8 || e.strStaleCount%4096 == 0 {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  STRSTALE n="), []byte(mxutil.SimpleItoa(e.strStaleCount)), moxierun.Lit(" idx="), []byte(irItoa(idx)), moxierun.Lit(" want=["), []byte(s), moxierun.Lit("] have=["), []byte(have), moxierun.Lit("]\n")}))
		}
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	slen := []byte(irItoa64(int64(int32(len(s)))))
	_ = slen
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("{ ptr "), []byte(e.strConstGlobal(idx)), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(slen), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(slen), moxierun.Lit(" }")}))
}

func (e *irEmitter) strConstGlobal(idx int32) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).strConstGlobal called on nil"))
	}
	return []byte(moxierun.Concat(moxierun.Lit("@.str."), []byte(irItoa(idx))))
}

func (e *irEmitter) strConstTextAt(idx int32) (s []byte, ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).strConstTextAt called on nil"))
	}
	if idx < 0 {
		return []byte(s), false
	}
	if idx < int32(int32(len(e.strConst))) {
		return []byte(e.strConst[idx]), true
	}
	j := idx - int32(int32(len(e.strConst)))
	_ = j
	if j < int32(int32(len(e.pendStrConsts))) {
		return []byte(e.pendStrConsts[j]), true
	}
	return []byte(s), false
}

func (e *irEmitter) resolveAllNamedTypes() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).resolveAllNamedTypes called on nil"))
	}
	if e.pkg == nil || e.pkg.Pkg == nil || e.pkg.Pkg.Scope == nil {
		return
	}
	scope := e.pkg.Pkg.Scope
	_ = scope
	for _, name := range scope.Names() {
		_ = name
		obj := scope.Lookup([]byte(name))
		_ = obj
		if obj == nil {
			continue
		}
		tn := types.AsTypeName(obj)
		_ = tn
		ok := tn != nil
		_ = ok
		if !ok || tn == nil {
			continue
		}
		named := types.AsNamed(tn.Typ)
		_ = named
		ok2 := named != nil
		_ = ok2
		if !ok2 || named == nil {
			continue
		}
		if named.Under != nil {
			continue
		}
		u := types.SafeUnderlying(named.Type())
		_ = u
		if u != nil && u != named.Type() {
			named.Under = u
		}
	}
}

func emitNextMemberName(e *irEmitter, emitted *mxutil.StrTab) (name []byte) {
	for mi4 := int32(0); mi4 < e.pkg.Members.n; mi4++ {
		k := []byte(e.pkg.Members.keys[mi4])
		_ = k

		k = []byte(e.pkg.Members.keys[mi4])
		m := e.pkg.Members.vals[mi4]
		_ = m
		if emitted.Has([]byte(k)) {
			continue
		}
		if (*SSAFunction)(memberFunc(m)) == nil {
			continue
		}
		if int32(len(name)) == 0 || moxierun.BytesLess([]byte(k), []byte(name)) {
			name = []byte(k)
		}
	}
	return []byte(name)
}

func ssaValTag(v SSAValue) (s []byte) {
	switch ssaKind(v) {
	case ValKindConst:
		return moxierun.Lit("const")
	case ValKindGlobal:
		return moxierun.Lit("global")
	case ValKindFunc:
		return moxierun.Lit("func")
	case ValKindParam:
		return moxierun.Lit("param")
	case ValKindFreeVar:
		return moxierun.Lit("free")
	case ValKindBuiltin:
		return moxierun.Lit("builtin")
	}
	if !ssaIsNil(v) {
		return moxierun.Lit("reg")
	}
	return moxierun.Lit("other")
}

func emitBuiltMember(e *irEmitter, fn *SSAFunction) {

	e.operandBuf = moxierun.Resize(make([]SSAValue, 64), 0)

	e.strLitIndex.clear()

	if fn != nil && fn.Signature != nil && cctx != nil && cctx.compileArena != nil {
		if ds := types.AsSignature(durableForMember(fn.Signature.Type())); ds != nil {
			fn.Signature = ds
		}
	}
	emitFunctionOf(e, fn)
	emitAnonFuncsOf(e, fn)
	e.flush()
	e.segs = nil
	e.segBytes = 0
	e.buf = nil
	e.operandBuf = nil
	e.valName.clear()
	e.nameUsed = mxutil.StrTab{}
	e.allocTypes.clear()
	e.regTypes = strStrGrow{}
	e.blockExitLabel.clear()
	e.typeCache.clear()
	e.hoisted.Clear()
	e.pendingPhiTruncs = nil
	e.deferList = nil
	e.allocBlock.Clear()
	e.storedTo.Clear()
	e.usedAs.Clear()
	e.faByBase.clear()
	e.mulByBase.clear()
	e.devByAddr.clear()
	e.ldByName.clear()
	e.retLoadIdx = mxutil.StrTab{}
	e.calls = nil
	e.dispCache.clear()
	e.missingStores.Clear()
	e.missingVals = nil
	fn.Blocks = nil
	fn.Locals = nil
	fn.Params = nil
	fn.FreeVars = nil
	fn.NamedResults = nil
}

func emitAllFunctions(e *irEmitter, compileArena *runtime.Arena) {

	gcap := uint64(0)
	_ = gcap
	gn := int32(0)
	_ = gn
	for ai := int32(0); ai < cctx.dispTier2Arena.idx.Slots(); ai++ {
		_, arow, okA := cctx.dispTier2Arena.rowAt(ai)
		_ = arow
		_ = okA
		if !okA {
			continue
		}
		ga := cctx.dispTier2Arena.vals[arow]
		_ = ga
		if ga == nil {
			continue
		}
		gn++
		gcap += runtime.ArenaUsed(ga)
	}
	rnreg, rbytes := runtime.ArenaRootUsage()
	_ = rnreg
	_ = rbytes
	cau, cac := uint64(0), uint64(0)
	_ = cau
	_ = cac
	if cctx.compileArena != nil {
		cau = runtime.ArenaUsed(cctx.compileArena)
		cac = runtime.ArenaCap(cctx.compileArena)
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EAF0 enter n="), []byte(mxutil.SimpleItoa(int32(int32(len(e.members))))), moxierun.Lit(" rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB acap="), []byte(mxutil.SimpleItoa(int32(runtime.LiveArenaCap() >> 20))), moxierun.Lit("MB cau="), []byte(mxutil.SimpleItoa(int32(cau >> 20))), moxierun.Lit("MB cac="), []byte(mxutil.SimpleItoa(int32(cac >> 20))), moxierun.Lit("MB graphs="), []byte(mxutil.SimpleItoa(gn)), moxierun.Lit("/"), []byte(mxutil.SimpleItoa(int32(gcap >> 20))), moxierun.Lit("MB root="), []byte(mxutil.SimpleItoa(int32(rnreg))), moxierun.Lit("/"), []byte(mxutil.SimpleItoa(int32(rbytes >> 20))), moxierun.Lit("MB\n")}))

	mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit("    EAF0top\n"), []byte(runtime.LiveArenaTop(12))))
	mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit("    EAF0cen "), []byte(runtime.LiveArenaCensus())))

	mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit("    EAF0big\n"), []byte(runtime.BigAllocReport())))

	genN := int32(0)
	_ = genN
	for si := int32(0); si < cctx.genericPkgScopes.idx.Slots(); si++ {
		gn2, _, okK := cctx.genericPkgScopes.rowAt(si)
		_ = gn2
		_ = okK
		if !okK {
			continue
		}
		if genN >= 8 {
			break
		}
		genN++
		lu, ok := cctx.dispLastUse.Get([]byte(gn2))
		_ = lu
		_ = ok
		if !ok {
			lu = -1
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EAF0gen pkg="), []byte(gn2), moxierun.Lit(" lastuse="), []byte(mxutil.SimpleItoa(lu)), moxierun.Lit(" cur="), []byte(mxutil.SimpleItoa(cctx.curPkgIdx)), moxierun.Lit("\n")}))
	}
	runtime.ResetBigAllocs()
	fnArena := runtime.ArenaNew(8 * 1024 * 1024)
	_ = fnArena
	mxutil.WriteStr(2, moxierun.Lit("    EAF0 arena ok\n"))
	nf := int32(0)
	_ = nf
	emitted := mxutil.StrTab{}
	_ = emitted
	uP3Prev := uint64(0)
	_ = uP3Prev

	tdiag := int32(len(getenv(moxierun.Lit("MOXIE_TIME_DIAG")))) != 0
	_ = tdiag

	for {

		emitSelSave := runtime.CurrentArena()
		_ = emitSelSave
		runtime.SetCurrentArena(fnArena)
		name := []byte(emitNextMemberName(e, &emitted))
		_ = name
		runtime.SetCurrentArena(emitSelSave)
		uI := uint64(0)
		_ = uI
		if cctx.compileArena != nil {
			uI = runtime.ArenaUsed(cctx.compileArena)
		}
		if int32(len(name)) == 0 {
			break
		}
		emitted.Set([]byte(name), 1)
		uJ := uint64(0)
		_ = uJ
		if cctx.compileArena != nil {
			uJ = runtime.ArenaUsed(cctx.compileArena)
		}
		fn := (*SSAFunction)(e.pkg.Func([]byte(name)))
		_ = fn
		if fn == nil {
			continue
		}

		uH := uint64(0)
		_ = uH
		if cctx.compileArena != nil {
			uH = runtime.ArenaUsed(cctx.compileArena)
		}
		nf++
		tM0 := runtime.NowNano()
		_ = tM0

		memberSave := runtime.CurrentArena()
		_ = memberSave
		runtime.SetCurrentArena(fnArena)

		runtime.SovereignRegStable(compileArena)

		d0 := runtime.FnStackDepth()
		_ = d0
		cctx.memberArena = fnArena

		uA := uint64(0)
		_ = uA
		if cctx.compileArena != nil {
			uA = runtime.ArenaUsed(cctx.compileArena)
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    PH4 nf="), []byte(mxutil.SimpleItoa(nf)), moxierun.Lit(" fn="), []byte(name), moxierun.Lit(" sel="), []byte(mxutil.SimpleItoa64((int64(uI) - int64(uP3Prev)) >> 10)), moxierun.Lit("KB mark="), []byte(mxutil.SimpleItoa64((int64(uJ) - int64(uI)) >> 10)), moxierun.Lit("KB fsel="), []byte(mxutil.SimpleItoa64((int64(uH) - int64(uJ)) >> 10)), moxierun.Lit("KB enter="), []byte(mxutil.SimpleItoa64((int64(uA) - int64(uH)) >> 10)), moxierun.Lit("KB\n")}))
		e.pkg.BuildBody([]byte(name))
		tB := runtime.NowNano()
		_ = tB

		if cur := runtime.CurrentArena(); cur != fnArena {
			d1 := runtime.FnStackDepth()
			_ = d1
			which := moxierun.Lit("unknown")
			_ = which
			if cur == nil {
				which = moxierun.Lit("nil")
			}
			if cctx.compileArena != nil && cur == cctx.compileArena {
				which = moxierun.Lit("compileArena")
			}
			if cur == runtime.RootArena() {
				which = moxierun.Lit("rootArena")
			}
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  LEAK build left a frame open for "), []byte(name), moxierun.Lit(" current="), []byte(which), moxierun.Lit(" used="), []byte(mxutil.SimpleItoa(int32(runtime.ArenaUsed(cur) >> 20))), moxierun.Lit("MB cap="), []byte(mxutil.SimpleItoa(int32(runtime.ArenaCap(cur) >> 20))), moxierun.Lit("MB d="), []byte(mxutil.SimpleItoa64(int64(uintptr(unsafe.Pointer(cur))-uintptr(unsafe.Pointer(fnArena))) >> 20)), moxierun.Lit("MB depth "), []byte(mxutil.SimpleItoa(d0)), moxierun.Lit("->"), []byte(mxutil.SimpleItoa(d1)), moxierun.Lit("\n")}))
			base := uintptr(unsafe.Pointer(fnArena))
			_ = base

			if cctx.compileArena != nil {
				b := int64(base)
				_ = b
				ca := (int64(uintptr(unsafe.Pointer(cctx.compileArena))) - b) >> 20
				_ = ca
				ea := (int64(uintptr(unsafe.Pointer(e.compileArena))) - b) >> 20
				_ = ea
				cu := (int64(uintptr(unsafe.Pointer(cur))) - b) >> 20
				_ = cu
				d5 := (int64(runtime.SovereignSlotArena(d0-1)) - b) >> 20
				_ = d5
				d6 := (int64(runtime.SovereignSlotArena(d0)) - b) >> 20
				_ = d6
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    ids cctxCA="), []byte(mxutil.SimpleItoa64(ca)), moxierun.Lit(" eCA="), []byte(mxutil.SimpleItoa64(ea)), moxierun.Lit("MB cur="), []byte(mxutil.SimpleItoa64(cu)), moxierun.Lit("MB d5="), []byte(mxutil.SimpleItoa64(d5)), moxierun.Lit("MB d6="), []byte(mxutil.SimpleItoa64(d6)), moxierun.Lit("MB\n")}))
			}
			swN := runtime.CurSwitchCount()
			_ = swN
			swK := swN - 24
			_ = swK
			if swK < 0 {
				swK = 0
			}
			for k := swK; k < swN; k++ {

				so, sn, sd, sk := runtime.CurSwitchAt(k)
				_ = so
				_ = sn
				_ = sd
				_ = sk
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    ev#"), []byte(mxutil.SimpleItoa(k)), moxierun.Lit(" k="), []byte(mxutil.SimpleItoa(int32(sk))), moxierun.Lit(" d="), []byte(mxutil.SimpleItoa(sd)), moxierun.Lit(" old="), []byte(mxutil.SimpleItoa64(int64(so-base) >> 20)), moxierun.Lit("MB new="), []byte(mxutil.SimpleItoa64(int64(sn-base) >> 20)), moxierun.Lit("MB\n")}))
			}
		}

		fB := uint64(0)
		_ = fB
		if fnArena != nil {
			fB = runtime.ArenaUsed(fnArena)
		}
		scanGlobalTypesOf(e, fn)
		tG := runtime.NowNano()
		_ = tG

		checkGlobalMutation(fn)
		tGM := runtime.NowNano()
		_ = tGM
		checkClosureCaptureOf(e.pkg, fn)
		tCC := runtime.NowNano()
		_ = tCC
		checkDuplicateCasesOf(e.pkg, fn)
		tDC := runtime.NowNano()
		_ = tDC
		checkSovereignLoopDeclOf(e.pkg, fn)
		tSL := runtime.NowNano()
		_ = tSL
		if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
			scanWasmSpawnTarget(e.pkg, fn)
		}
		checkUseAfterFree(fn)

		checkIfaceAssignments()
		tIF := runtime.NowNano()
		_ = tIF

		if cctx.emitDiag {
			cau2, cac2 := uint64(0), uint64(0)
			_ = cau2
			_ = cac2
			if cctx.compileArena != nil {
				cau2 = runtime.ArenaUsed(cctx.compileArena)
				cac2 = runtime.ArenaCap(cctx.compileArena)
			}
			cnts, byts := runtime.AllocHistogram()
			_ = cnts
			_ = byts
			hist := moxierun.Lit("")
			_ = hist
			totAlloc := int32(0)
			_ = totAlloc
			for bi := int32(0); bi < int32(int32(len(byts))); bi++ {
				totAlloc += int32(cnts[bi])
				if bi >= 12 && bi < 21 {
					hist = moxierun.ConcatN([][]byte{[]byte(hist), moxierun.Lit(" "), []byte(mxutil.SimpleItoa(bi)), moxierun.Lit(":"), []byte(mxutil.SimpleItoa(int32((byts[bi] >> 20))))})
				}
			}
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EAF nf="), []byte(mxutil.SimpleItoa(nf)), moxierun.Lit(" in rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB cau="), []byte(mxutil.SimpleItoa(int32(cau2 >> 20))), moxierun.Lit("MB cac="), []byte(mxutil.SimpleItoa(int32(cac2 >> 20))), moxierun.Lit("MB net="), []byte(mxutil.SimpleItoa(int32(runtime.SysMapNet() >> 20))), moxierun.Lit("MB acap="), []byte(mxutil.SimpleItoa(int32(runtime.LiveArenaCap() >> 20))), moxierun.Lit("MB na="), []byte(mxutil.SimpleItoa(int32(totAlloc / 1000))), moxierun.Lit("k hist"), []byte(hist), moxierun.Lit(" durN="), []byte(mxutil.SimpleItoa(cctx.durScopes)), moxierun.Lit(" dur="), []byte(mxutil.SimpleItoa(int32(cctx.durBytes >> 20))), moxierun.Lit("MB ptd="), []byte(mxutil.SimpleItoa(e.pendTypeDescs.len())), moxierun.Lit(" dsym="), []byte(mxutil.SimpleItoa(int32(int32(len(e.definedSyms))))), moxierun.Lit(" arr="), []byte(mxutil.SimpleItoa(int32(int32(len(e.arrConsts))))), moxierun.Lit(" kif="), []byte(mxutil.SimpleItoa(int32(int32(len(e.keepIfaceTypes))))), moxierun.Lit(" smap="), []byte(mxutil.SimpleItoa(int32(e.strMap.Len()))), moxierun.Lit(" edecl="), []byte(mxutil.SimpleItoa(int32(e.extDecls.len()))), moxierun.Lit(" eglob="), []byte(mxutil.SimpleItoa(int32(e.extGlobals.len()))), moxierun.Lit(" tid="), []byte(mxutil.SimpleItoa(int32(e.typeIDs.Len()))), moxierun.Lit(" fb="), []byte(mxutil.SimpleItoa(int32(fB >> 20))), moxierun.Lit("MB fn="), []byte(fn.name), moxierun.Lit(" blocks="), []byte(mxutil.SimpleItoa(int32(int32(len(fn.Blocks))))), moxierun.Lit("\n")}))
		}

		cctx.durScopes = 0
		cctx.durBytes = 0
		if cctx.emitDiag && rssPeak(moxierun.Concat(moxierun.Lit("emit "), []byte(fn.name))) {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    NEWPEAK rss="), []byte(mxutil.SimpleItoa(int32(cctx.peakRSSKB / 1024))), moxierun.Lit("MB at emit "), []byte(fn.name), moxierun.Lit(" pool="), []byte(mxutil.SimpleItoa(e.strPoolBytes() >> 10)), moxierun.Lit("KB nstr="), []byte(mxutil.SimpleItoa(int32(int32(len(e.strConst)) + int32(len(e.pendStrConsts))))), moxierun.Lit("\n")}))
		}
		tM1 := int64(0)
		_ = tM1
		if cctx.emitDiag {
			tM1 = runtime.NowNano()
		}
		tC := runtime.NowNano()
		_ = tC
		emitBuiltMember(e, fn)
		tE := runtime.NowNano()
		_ = tE
		tM2 := int64(0)
		_ = tM2
		if cctx.emitDiag {
			tM2 = runtime.NowNano()
		}
		if cctx.emitDiag && (nf <= 24 || nf%64 == 0) {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    TIME nf="), []byte(mxutil.SimpleItoa(nf)), moxierun.Lit(" build="), []byte(mxutil.SimpleItoa(int32((tM1 - tM0) / 1000000))), moxierun.Lit("ms emit="), []byte(mxutil.SimpleItoa(int32((tM2 - tM1) / 1000000))), moxierun.Lit("ms\n")}))
		}

		for {
			built := moxierun.Lit("")
			_ = built
			for mi4 := int32(0); mi4 < e.pkg.Members.n; mi4++ {
				k := []byte(e.pkg.Members.keys[mi4])
				_ = k
				m := e.pkg.Members.vals[mi4]
				_ = m
				if emitted.Has([]byte(k)) {
					continue
				}
				f := (*SSAFunction)(memberFunc(m))
				_ = f
				if f == nil || f.Blocks == nil {
					continue
				}

				if recvProvisional([]byte(f.name)) {
					continue
				}
				if int32(len(built)) == 0 || moxierun.BytesLess([]byte(k), built) {
					built = []byte(k)
				}
			}
			if int32(len(built)) == 0 {
				break
			}
			emitted.Set(built, 1)
			bf := (*SSAFunction)(e.pkg.Func(built))
			_ = bf
			nf++
			emitBuiltMember(e, bf)
		}

		fE := uint64(0)
		_ = fE
		if fnArena != nil {
			fE = runtime.ArenaUsed(fnArena)
		}
		runtime.SovereignRegRestore()
		runtime.SetCurrentArena(memberSave)
		e.mergeAccumulators()
		uE := uint64(0)
		_ = uE
		if cctx.compileArena != nil {
			uE = runtime.ArenaUsed(cctx.compileArena)
		}

		if cctx.emitDiag {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EAFU nf="), []byte(mxutil.SimpleItoa(nf)), moxierun.Lit(" used="), []byte(mxutil.SimpleItoa(int32(runtime.ArenaUsed(fnArena) >> 20))), moxierun.Lit("MB pre="), []byte(mxutil.SimpleItoa64(int64(uA) >> 10)), moxierun.Lit("KB bc="), []byte(mxutil.SimpleItoa64((int64(uE) - int64(uA)) >> 10)), moxierun.Lit("KB em=0KB fe="), []byte(mxutil.SimpleItoa(int32(fE >> 20))), moxierun.Lit("MB\n")}))
		}
		uP2 := uint64(0)
		_ = uP2
		if cctx.compileArena != nil {
			uP2 = runtime.ArenaUsed(cctx.compileArena)
		}

		runtime.ArenaReset(fnArena)

		uF := uint64(0)
		_ = uF
		if cctx.compileArena != nil {
			uF = runtime.ArenaUsed(cctx.compileArena)
		}

		if runtime.SovCheckpoint() {
			interruptNow()
		}
		uG := uint64(0)
		_ = uG
		if cctx.compileArena != nil {
			uG = runtime.ArenaUsed(cctx.compileArena)
		}
		uP3 := uint64(0)
		_ = uP3
		if cctx.compileArena != nil {
			uP3 = runtime.ArenaUsed(cctx.compileArena)
		}
		uP3Prev = uP3
		tT := runtime.NowNano()
		_ = tT
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    PH2 nf="), []byte(mxutil.SimpleItoa(nf)), moxierun.Lit(" eafu="), []byte(mxutil.SimpleItoa64((int64(uP2) - int64(uE)) >> 10)), moxierun.Lit("KB reset="), []byte(mxutil.SimpleItoa64((int64(uF) - int64(uP2)) >> 10)), moxierun.Lit("KB chk="), []byte(mxutil.SimpleItoa64((int64(uG) - int64(uF)) >> 10)), moxierun.Lit("KB ph2="), []byte(mxutil.SimpleItoa64((int64(uP3) - int64(uG)) >> 10)), moxierun.Lit("KB\n")}))
		if tdiag {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    TB nf="), []byte(mxutil.SimpleItoa(nf)), moxierun.Lit(" fn="), []byte(name), moxierun.Lit(" build="), []byte(mxutil.SimpleItoa(int32((tB - tM0) / 1000000))), moxierun.Lit("ms checks="), []byte(mxutil.SimpleItoa(int32((tC - tB) / 1000000))), moxierun.Lit("ms emit="), []byte(mxutil.SimpleItoa(int32((tE - tC) / 1000000))), moxierun.Lit("ms tail="), []byte(mxutil.SimpleItoa(int32((tT - tE) / 1000000))), moxierun.Lit("ms scan="), []byte(mxutil.SimpleItoa(int32((tG - tB) / 1000000))), moxierun.Lit("ms mut="), []byte(mxutil.SimpleItoa(int32((tGM - tG) / 1000000))), moxierun.Lit("ms clo="), []byte(mxutil.SimpleItoa(int32((tCC - tGM) / 1000000))), moxierun.Lit("ms dup="), []byte(mxutil.SimpleItoa(int32((tDC - tCC) / 1000000))), moxierun.Lit("ms sov="), []byte(mxutil.SimpleItoa(int32((tSL - tDC) / 1000000))), moxierun.Lit("ms iface="), []byte(mxutil.SimpleItoa(int32((tIF - tSL) / 1000000))), moxierun.Lit("ms\n")}))
		}
	}

	runtime.SovDrainCompactions(64)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EAF1big nf="), []byte(mxutil.SimpleItoa(nf)), moxierun.Lit("\n"), []byte(runtime.BigAllocReport())}))
	runtime.ArenaFree(fnArena)

	recvClassReset()
}

func scanGlobalTypesOf(e *irEmitter, fn *SSAFunction) {
	if fn == nil || fn.Blocks == nil {
		return
	}

	loads := int32(0)
	_ = loads
	for _, b := range fn.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if st := (*SSAStore)(asStore(instr)); st != nil && !ssaIsNil(st.Addr) && !ssaIsNil(st.Val) {
				if g := (*SSAGlobal)(asSSAGlobal(st.Addr)); g != nil {
					vt := []byte(e.llvmType((st.Val).SSAType()))
					_ = vt
					if !moxierun.BytesEqual([]byte(vt), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(vt), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(vt), moxierun.Lit("i1")) && int32(len(vt)) != 0 {
						name := []byte(e.globalName(g))
						_ = name
						gt := moxierun.Lit("")
						_ = gt
						if p := types.AsPointer(types.SafeUnderlying(g.typ)); p != nil {
							gt = []byte(e.llvmType(p.Base))
						}
						if int32(len(gt)) != 0 && !moxierun.BytesEqual(gt, moxierun.Lit("ptr")) && !moxierun.BytesEqual(gt, moxierun.Lit("i8")) && gt[0] == '{' && vt[0] != '{' {
							vt = gt
						}
						e.globalTypes.set([]byte(name), []byte(vt))
					}
				}
			}
			load := (*SSAUnOp)(asUnOp(instr))
			_ = load
			if load != nil && load.Op == OpMul && asSSAGlobal(load.X) != nil {
				loads++
			}
		}
	}
	e.loadToGlobal.reset(loads)
	for _, b := range fn.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			load := (*SSAUnOp)(asUnOp(instr))
			_ = load
			if load == nil || load.Op != OpMul {
				continue
			}
			g := (*SSAGlobal)(asSSAGlobal(load.X))
			_ = g
			if g == nil {
				continue
			}
			e.loadToGlobal.add([]byte(func() []byte {
				__moxie_recv := (ssaMake(unsafe.Pointer(load)))
				_ = __moxie_recv
				return __moxie_recv.SSAName()
			}()), g)
		}
	}
	e.loadToGlobal.sort()
	for _, b := range fn.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if ret := (*SSAReturn)(asReturn(instr)); ret != nil {
				if fn.Signature == nil {
					continue
				}
				rets := fn.Signature.Results
				_ = rets
				if rets == nil || rets.Len() == 0 {
					continue
				}
				for __moxie_i, res := range ret.Results {
					_ = __moxie_i
					_ = res
					var i int32 = int32(__moxie_i)
					_ = i
					if i >= rets.Len() {
						break
					}
					if gi := e.loadToGlobal.find([]byte((res).SSAName())); gi >= 0 {
						g := e.loadToGlobal.ents[gi].g
						_ = g
						rt := rets.At(i)
						_ = rt
						if rt == nil {
							continue
						}
						expectType := []byte(e.llvmType(rt.Typ))
						_ = expectType
						if !moxierun.BytesEqual([]byte(expectType), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(expectType), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(expectType), moxierun.Lit("i1")) && int32(len(expectType)) != 0 {
							name := []byte(e.globalName(g))
							_ = name
							if !e.globalTypes.has([]byte(name)) {
								e.globalTypes.set([]byte(name), []byte(expectType))
							}
						}
					}
				}
			}
			call := (*SSACall)(asCall(instr))
			_ = call
			if call == nil {
				continue
			}
			callee := call.Call.Value
			_ = callee
			if ssaIsNil(callee) {
				continue
			}
			var sig *types.Signature
			_ = sig
			if cfn := (*SSAFunction)(asSSAFunction(callee)); cfn != nil && (cfn != nil && cfn.Signature != nil) {
				sig = cfn.Signature
			} else {
				ct := (callee).SSAType()
				_ = ct
				if ct != nil {
					sig = types.AsSignature(types.SafeUnderlying(ct))
				}
			}
			if sig == nil {
				continue
			}
			params := sig.Params
			_ = params
			if params == nil || params.Len() == 0 {
				continue
			}
			var recvOff int32 = 0
			_ = recvOff
			if sig.Recv != nil {
				recvOff = 1
			}
			for __moxie_i, arg := range call.Call.Args {
				_ = __moxie_i
				_ = arg
				var i int32 = int32(__moxie_i)
				_ = i
				if ssaIsNil(arg) {
					continue
				}
				var sigIdx int32 = i - recvOff
				_ = sigIdx
				if sigIdx < 0 || sigIdx >= params.Len() {
					continue
				}
				pt := params.At(sigIdx)
				_ = pt
				if pt == nil {
					continue
				}
				gi := e.loadToGlobal.find([]byte((arg).SSAName()))
				_ = gi
				if gi < 0 {
					continue
				}
				g := e.loadToGlobal.ents[gi].g
				_ = g
				expectType := []byte(e.llvmType(pt.Typ))
				_ = expectType
				name := []byte(e.globalName(g))
				_ = name
				if !moxierun.BytesEqual([]byte(expectType), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(expectType), moxierun.Lit("i1")) && int32(len(expectType)) != 0 {
					if !e.globalTypes.has([]byte(name)) {
						e.globalTypes.set([]byte(name), []byte(expectType))
					}
				}
			}
		}
	}
	for _, b := range fn.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if rng := (*SSARange)(asRange(instr)); rng != nil && !ssaIsNil(rng.X) {
				if gi := e.loadToGlobal.find([]byte((rng.X).SSAName())); gi >= 0 {
					g := e.loadToGlobal.ents[gi].g
					_ = g
					name := []byte(e.globalName(g))
					_ = name
					if !e.globalTypes.has([]byte(name)) {
						e.globalTypes.set([]byte(name), moxierun.Lit("ptr"))
					}
				}
			}
			if mu := (*SSAMapUpdate)(asMapUpdate(instr)); mu != nil && !ssaIsNil(mu.Map) {
				if gi := e.loadToGlobal.find([]byte((mu.Map).SSAName())); gi >= 0 {
					g := e.loadToGlobal.ents[gi].g
					_ = g
					name := []byte(e.globalName(g))
					_ = name
					if !e.globalTypes.has([]byte(name)) {
						e.globalTypes.set([]byte(name), moxierun.Lit("ptr"))
					}
				}
			}
			if lu := (*SSALookup)(asLookup(instr)); lu != nil && !ssaIsNil(lu.X) {
				if gi := e.loadToGlobal.find([]byte((lu.X).SSAName())); gi >= 0 {
					g := e.loadToGlobal.ents[gi].g
					_ = g
					name := []byte(e.globalName(g))
					_ = name
					if !e.globalTypes.has([]byte(name)) {
						e.globalTypes.set([]byte(name), moxierun.Lit("ptr"))
					}
				}
			}
			bop := (*SSABinOp)(asBinOp(instr))
			_ = bop
			if bop == nil {
				continue
			}
			if ssaIsNil(bop.X) || ssaIsNil(bop.Y) {
				continue
			}
			gix := e.loadToGlobal.find([]byte((bop.X).SSAName()))
			_ = gix
			giy := e.loadToGlobal.find([]byte((bop.Y).SSAName()))
			_ = giy
			if gix >= 0 {
				gx := e.loadToGlobal.ents[gix].g
				_ = gx
				yt := []byte(e.llvmType((bop.Y).SSAType()))
				_ = yt
				if !moxierun.BytesEqual([]byte(yt), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(yt), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(yt), moxierun.Lit("i1")) && int32(len(yt)) != 0 {
					name := []byte(e.globalName(gx))
					_ = name
					if !e.globalTypes.has([]byte(name)) {
						e.globalTypes.set([]byte(name), []byte(yt))
					}
				}
			}
			if giy >= 0 {
				gy := e.loadToGlobal.ents[giy].g
				_ = gy
				xt := []byte(e.llvmType((bop.X).SSAType()))
				_ = xt
				if !moxierun.BytesEqual([]byte(xt), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(xt), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(xt), moxierun.Lit("i1")) && int32(len(xt)) != 0 {
					name := []byte(e.globalName(gy))
					_ = name
					if !e.globalTypes.has([]byte(name)) {
						e.globalTypes.set([]byte(name), []byte(xt))
					}
				}
			}
		}
	}

	if cctx != nil {
		cctx.scanDrainTick++
		if cctx.scanDrainTick&7 == 0 {
			runtime.SovDrainCompactions(8)
		}
	} else {
		runtime.SovDrainCompactions(8)
	}
}

func emitIR(e *irEmitter) (s []byte) {

	compileArena := runtime.CurrentArena()
	_ = compileArena
	runtime.SovereignRegStable(compileArena)

	buildMembers(e)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EM1 members n="), []byte(mxutil.SimpleItoa(int32(int32(len(e.members))))), moxierun.Lit(" rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))
	dl := []byte(e.dataLayout())
	_ = dl
	if int32(len(dl)) != 0 {
		e.w(moxierun.Lit("target datalayout = \""))
		e.w([]byte(dl))
		e.w(moxierun.Lit("\"\n"))
	}
	e.w(moxierun.Lit("target triple = \""))
	e.w([]byte(e.triple))
	e.w(moxierun.Lit("\"\n\n"))
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EM2 triple rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))
	e.resolveAllNamedTypes()
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EM3 named types rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))

	e.pendTypeDescs.clear()
	e.pendTypeDescs.reserve(4096)
	for _, m := range e.members {
		_ = m
		fn := (*SSAFunction)(memberFunc(m))
		_ = fn
		if fn != nil && e.pkg.HasBody([]byte(fn.name)) && fn.Signature != nil {
			if fn.Signature.Results != nil {
				for i := int32(0); i < int32(fn.Signature.Results.Len()); i++ {
					e.collectAllTypeDescs(fn.Signature.Results.At(i).Typ)
				}
			}
			if fn.Signature.Recv != nil {
				e.collectAllTypeDescs(fn.Signature.Recv.Typ)
			}
		}
		g := (*SSAGlobal)(memberGlobal(m))
		_ = g
		if g != nil && g.typ != nil {
			e.collectAllTypeDescs(g.typ)
		}
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EM4 descs n="), []byte(mxutil.SimpleItoa(e.pendTypeDescs.len())), moxierun.Lit(" rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))

	if e.pkg != nil && e.pkg.Pkg != nil && e.pkg.Pkg.Scope != nil {
		scope := e.pkg.Pkg.Scope
		_ = scope
		names := scope.Names()
		_ = names
		for _, name := range names {
			_ = name
			obj := scope.Lookup([]byte(name))
			_ = obj
			if obj == nil {
				continue
			}
			tn := types.AsTypeName(obj)
			_ = tn
			ok := tn != nil
			_ = ok
			if !ok || tn.Typ == nil {
				continue
			}
			path := []byte(normalizePkgPath([]byte(e.pkg.Pkg.Path)))
			_ = path
			tail := moxierun.ConcatN([][]byte{moxierun.Lit("named:"), []byte(path), moxierun.Lit("."), []byte(name)})
			_ = tail
			if _, exists := e.pendTypeDescs.get(tail); !exists {
				e.pendTypeDescs.set(tail, types.Typ[types.Invalid].Type())
			}
			tailPtr := moxierun.Concat(moxierun.Lit("pointer:"), []byte(tail))
			_ = tailPtr
			if _, exists := e.pendTypeDescs.get(tailPtr); !exists {
				e.pendTypeDescs.set(tailPtr, types.Typ[types.Invalid].Type())
			}
		}
	}

	if cctx.universe != nil && cctx.universe.Scope != nil {
		for _, name := range cctx.universe.Scope.Names() {
			_ = name
			tn := types.AsTypeName(cctx.universe.Scope.Lookup([]byte(name)))
			_ = tn
			isTN := tn != nil
			_ = isTN
			if !isTN || tn.Typ == nil {
				continue
			}
			b := types.AsBasic(types.SafeUnderlying(tn.Typ))
			_ = b
			isBasic := b != nil
			_ = isBasic
			if !isBasic || b == nil {
				continue
			}
			tail := moxierun.Concat(moxierun.Lit("basic:"), []byte(basicTypeDescName(b.Kind)))
			_ = tail
			if _, exists := e.pendTypeDescs.get(tail); !exists {
				e.pendTypeDescs.set(tail, types.Typ[types.Invalid].Type())
			}
			ptail := moxierun.Concat(moxierun.Lit("pointer:"), []byte(tail))
			_ = ptail
			if _, exists := e.pendTypeDescs.get(ptail); !exists {
				e.pendTypeDescs.set(ptail, types.Typ[types.Invalid].Type())
			}
		}
	}
	if !buildTagTrue(moxierun.Lit("moxie.stringer")) {
		e.emitBasicIdentities()
	}
	e.globalTypes = newStrStrGrow(runtime.RootArena())
	e.globalDeclTypes = newStrStrGrow(runtime.RootArena())
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    M1 header done rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))
	e.flush()
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    M2 flush done rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))

	for _, member := range e.members {
		_ = member
		if f := (*SSAFunction)(memberFunc(member)); f != nil && e.pkg.HasBody([]byte(f.name)) {
			defSym := []byte(e.funcSymbol(f))
			_ = defSym
			if int32(len(defSym)) > 0 && defSym[0] == '@' {
				defSym = []byte(defSym[1:])
			}
			growStrings(&e.definedSyms, []byte(defSym))
		}
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    M4 syms done rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))
	emitAllFunctions(e, compileArena)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    M5 functions done rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB strpush="), []byte(mxutil.SimpleItoa(e.strPushCount)), moxierun.Lit(" strstale="), []byte(mxutil.SimpleItoa(e.strStaleCount)), moxierun.Lit(" strconst="), []byte(mxutil.SimpleItoa(int32(int32(len(e.strConst)) + int32(len(e.pendStrConsts))))), moxierun.Lit("\n")}))

	e.segs = make([][]byte, 0, 256)
	for _, member := range e.members {
		_ = member
		if m := (*SSAGlobal)(memberGlobal(member)); m != nil {
			if !moxierun.BytesEqual([]byte(m.name), moxierun.Lit("_")) {
				e.emitGlobal(m)
			}
		}
	}
	e.flush()
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    M3 globals done rss="), []byte(mxutil.SimpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))

	e.segs = make([][]byte, 0, 256)

	e.mergeAccumulators()
	e.emitLibMain()
	for __moxie_i, sc := range e.strConst {
		_ = __moxie_i
		_ = sc
		var i int32 = int32(__moxie_i)
		_ = i
		if int32(len(sc)) > 4096 {

			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  STRDANGLING idx="), []byte(mxutil.SimpleItoa(i)), moxierun.Lit(" len="), []byte(mxutil.SimpleItoa(int32(int32(len(sc))))), moxierun.Lit("\n")}))
		}
		e.w([]byte(e.strConstGlobal(i)))

		e.w(moxierun.Lit(" = private global ["))
		e.w([]byte(irItoa(int32(len(sc)))))
		e.w(moxierun.Lit(" x i8] c\""))
		e.w([]byte(irEscapeString([]byte(sc))))
		e.w(moxierun.Lit("\"\n"))
	}
	if int32(len(e.arrConsts)) > 0 {
		e.w(moxierun.Lit("\ndeclare void @llvm.memcpy.p0.p0.i64(ptr, ptr, i64, i1)\n"))
		for __moxie_i, ac := range e.arrConsts {
			_ = __moxie_i
			_ = ac
			var i int32 = int32(__moxie_i)
			_ = i
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@.arr."), []byte(irItoa(i)), moxierun.Lit(" = private constant "), []byte(ac), moxierun.Lit("\n")}))
		}
	}
	e.emitKeepIfaceUsed()
	if e.extDecls.len() > 0 {
		e.w(moxierun.Lit("\n"))
		var edKeys [][]byte
		_ = edKeys
		for i := int32(0); i < int32(int32(len(e.extDecls.used))); i++ {
			if e.extDecls.used[i] != 0 {
				growStrings(&edKeys, []byte(e.extDecls.keys[i]))
			}
		}
		for i := int32(1); i < int32(len(edKeys)); i++ {
			for j := int32(i); j > 0 && moxierun.BytesLess([]byte(edKeys[j]), []byte(edKeys[j-1])); j-- {
				edKeys[j], edKeys[j-1] = edKeys[j-1], edKeys[j]
			}
		}
		for _, k := range edKeys {
			_ = k
			decl := []byte(e.extDecls.get([]byte(k)))
			_ = decl
			if int32(len(decl)) == 0 {
				continue
			}
			if e.isPkgFuncDefined([]byte(k)) {
				continue
			}
			e.w(moxierun.Lit("declare "))
			e.w([]byte(decl))

			if cctx.wasmImportMap.len() > 0 {
				sym := []byte(k)
				_ = sym
				if int32(len(sym)) > 0 && sym[0] == '@' {
					sym = []byte(sym[1:])
				}
				if int32(len(sym)) >= 2 && sym[0] == '"' && sym[int32(len(sym))-1] == '"' {
					sym = []byte(sym[1 : int32(len(sym))-1])
				}
				if si := cctx.wasmImportMap.slotOf([]byte(sym)); si >= 0 {
					wi := cctx.wasmImportMap.vals[si]
					_ = wi
					e.wasmAttrID++
					aid := e.wasmAttrID
					_ = aid
					e.w(moxierun.Concat(moxierun.Lit(" #"), []byte(simpleItoa(aid))))
					growStrLists(&e.wasmAttrs, [][]byte{[]byte(simpleItoa(aid)), []byte(wi[0]), []byte(wi[1])})
				}
			}
			e.w(moxierun.Lit("\n"))
		}
	}
	if e.extGlobals.len() > 0 {
		e.w(moxierun.Lit("\n"))
		var egKeys [][]byte
		_ = egKeys
		for gi := int32(0); gi < int32(int32(len(e.extGlobals.used))); gi++ {
			if e.extGlobals.used[gi] == 0 {
				continue
			}
			name := []byte(e.extGlobals.keys[gi])
			_ = name
			growStrings(&egKeys, []byte(name))
		}
		for i := int32(1); i < int32(len(egKeys)); i++ {
			for j := int32(i); j > 0 && moxierun.BytesLess([]byte(egKeys[j]), []byte(egKeys[j-1])); j-- {
				egKeys[j], egKeys[j-1] = egKeys[j-1], egKeys[j]
			}
		}
		for _, name := range egKeys {
			_ = name
			e.w([]byte(name))
			e.w(moxierun.Lit(" = "))
			e.w([]byte(e.tlsExternalPrefix()))
			e.w([]byte(e.extGlobals.get([]byte(name))))
			e.w(moxierun.Lit("\n"))
		}
	}
	e.emitTypeDescs()
	e.emitSpawnWrappers()
	e.emitWasmSpawnEntry()

	for _, wa := range e.wasmAttrs {
		_ = wa
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("attributes #"), []byte(wa[0]), moxierun.Lit(" = { \"wasm-import-module\"=\""), []byte(wa[1]), moxierun.Lit("\" \"wasm-import-name\"=\""), []byte(wa[2]), moxierun.Lit("\" }\n")}))
	}
	if e.outFile != nil {
		e.flushDedup()
		runtime.SovereignRegRestore()
		return moxierun.Lit("")
	}
	e.assembleSegs()
	if int32(len(e.accOut)) > 0 {
		var need int32 = int32(len(e.accOut)) + int32(len(e.buf))
		_ = need
		full := make([]byte, need)
		_ = full
		copy(full, e.accOut)
		if int32(len(e.buf)) > 0 {
			mxutil.CopyRange(full, int32(len(e.accOut)), e.buf, 0, int32(len(e.buf)))
		}
		e.buf = full
	}
	e.dedupBuf()
	result := e.buf
	_ = result
	e.buf = nil
	runtime.SovereignRegRestore()
	return []byte(result)
}

func (e *irEmitter) dedupBuf() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).dedupBuf called on nil"))
	}
	if int32(len(e.buf)) == 0 {
		return
	}
	seen := mxutil.StrTab{}
	_ = seen
	out := make(bytesBuf, 0, int32(len(e.buf)))
	_ = out
	ls := int32(0)
	_ = ls
	n := int32(int32(len(e.buf)))
	_ = n
	for ls < n {
		le := ls
		_ = le
		for le < n && e.buf[le] != '\n' {
			le++
		}
		if le < n {
			le++
		}
		line := moxierun.Reslice(e.buf, int32(ls), int32(le))
		_ = line
		isDeclare := int32(len(line)) > 8 && line[0] == 'd' && line[1] == 'e' && line[2] == 'c' && line[3] == 'l' && line[4] == 'a' && line[5] == 'r' && line[6] == 'e' && line[7] == ' '
		_ = isDeclare
		isDefine := int32(len(line)) > 7 && line[0] == 'd' && line[1] == 'e' && line[2] == 'f' && line[3] == 'i' && line[4] == 'n' && line[5] == 'e' && line[6] == ' '
		_ = isDefine
		isDesc := int32(len(line)) > 22 && line[0] == '@' && line[1] == '"' && line[2] == 'r' && line[3] == 'e' && line[4] == 'f' && line[5] == 'l' && line[6] == 'e' && line[7] == 'c' && line[8] == 't' && line[9] == '/' && line[10] == 't' && line[11] == 'y' && line[12] == 'p' && line[13] == 'e' && line[14] == 's' && line[15] == '.'
		_ = isDesc
		dup := false
		_ = dup
		lineName := []byte(line)
		_ = lineName
		if isDeclare || isDefine || isDesc {
			if isDesc {
				nameEnd := int32(0)
				_ = nameEnd
				for bi := int32(0); bi < int32(len(line)); bi++ {
					if line[bi] == ' ' {
						nameEnd = bi
						break
					}
				}
				if nameEnd > 0 {
					lineName = []byte(line[:nameEnd])
				}
			}

			if seen.Has([]byte(lineName)) {
				dup = true
			}
		}
		if dup {
			ls = le
			continue
		}
		if isDeclare || isDefine || isDesc {
			seen.Set([]byte(lineName), 1)
		}
		growBytesNBuf(&out, []byte(line))
		ls = le
	}
	e.buf = out
}

func copyStr(s []byte) (r []byte) {
	if int32(len(s)) == 0 {
		return moxierun.Lit("")
	}
	buf := make([]byte, int32(len(s)))
	_ = buf
	copy(buf, s)
	return []byte(buf)
}

func (e *irEmitter) strPoolBytes() (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).strPoolBytes called on nil"))
	}
	for _, s := range e.strConst {
		_ = s
		n += int32(len(s))
	}
	for _, s := range e.pendStrConsts {
		_ = s
		n += int32(len(s))
	}
	return n
}

func (e *irEmitter) mergeAccumulators() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).mergeAccumulators called on nil"))
	}
	for _, p := range e.pendExtDecls {
		_ = p
		e.extDecls.set([]byte(copyStr([]byte(p.k))), []byte(copyStr([]byte(p.v))))
	}
	e.pendExtDecls = nil
	for _, p := range e.pendExtGlobals {
		_ = p
		e.extGlobals.set([]byte(copyStr([]byte(p.k))), []byte(copyStr([]byte(p.v))))
	}
	e.pendExtGlobals = nil
	for _, s := range e.pendStrConsts {
		_ = s
		cs := []byte(copyStr([]byte(s)))
		_ = cs

		if !e.strMap.Has([]byte(cs)) {
			e.strMap.Set([]byte(cs), int32(len(e.strConst)))
		}
		growStrings(&e.strConst, []byte(cs))
	}
	e.pendStrConsts = nil
	for _, a := range e.pendArrConsts {
		_ = a
		growStrings(&e.arrConsts, []byte(copyStr([]byte(a))))
	}
	e.pendArrConsts = nil
	for _, it := range e.pendKeepIface {
		_ = it
		growTypes(&e.keepIfaceTypes, it)
	}
	e.pendKeepIface = nil
	for _, p := range e.pendTypeIDs {
		_ = p
		ck := []byte(copyStr([]byte(p.k)))
		_ = ck
		if !e.typeIDs.Has([]byte(ck)) {
			e.typeIDs.Set([]byte(ck), p.v)
		}
	}
	e.pendTypeIDs = nil
	for _, p := range e.pendGlobalDeclTypes {
		_ = p
		e.globalDeclTypes.set([]byte(copyStr([]byte(p.k))), []byte(copyStr([]byte(p.v))))
	}
	e.pendGlobalDeclTypes = nil
	for _, wa := range e.pendWasmAttrs {
		_ = wa
		growStrLists(&e.wasmAttrs, [][]byte{[]byte(copyStr([]byte(wa[0]))), []byte(copyStr([]byte(wa[1]))), []byte(copyStr([]byte(wa[2])))})
	}
	e.pendWasmAttrs = nil
	for _, s := range e.pendSpawnWrappers {
		_ = s
		growStrings(&e.spawnWrapperTexts, []byte(copyStr([]byte(s))))
	}
	e.pendSpawnWrappers = nil
}

func buildMembers(e *irEmitter) {
	e.members = nil
	keys := sortedMemberKeys(e)
	_ = keys
	n := int32(0)
	_ = n
	for _, k := range keys {
		_ = k
		if !e.pkg.Members.isNone([]byte(k)) {
			n++
		}
	}
	e.members = make([]SSAMember, n)
	j := int32(0)
	_ = j
	for _, k := range keys {
		_ = k
		var m SSAMember
		_ = m
		if mi6 := e.pkg.Members.slotOf([]byte(k)); mi6 >= 0 {
			m = e.pkg.Members.vals[mi6]
		}
		if !memberIsNone(m) {
			e.members[j] = m
			j++
		}
	}
}

func sortedMemberKeys(e *irEmitter) (keys [][]byte) {
	keys = make([][]byte, e.pkg.Members.n)
	n := int32(0)
	_ = n
	for mi5 := int32(0); mi5 < e.pkg.Members.n; mi5++ {
		k := []byte(e.pkg.Members.keys[mi5])
		_ = k
		keys[n] = k
		n++
	}

	types.SortStrings(keys)
	return keys
}

func (e *irEmitter) emitGlobal(g *SSAGlobal) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitGlobal called on nil"))
	}
	name := []byte(e.globalName(g))
	_ = name

	if int32(len(cctx.externGlobals)) > 0 {
		if _, ok := pairGet(cctx.externGlobals, []byte(g.name)); ok {

			e.w([]byte(name))
			e.w(moxierun.Lit(" = external global "))
			e.w([]byte(e.resolveGlobalDeclType(g)))
			e.w(moxierun.Lit("\n"))
			return
		}
	}
	if ld := cctx.linkDataVars.get([]byte(g.name)); ld != nil {
		e.emitLinkDataGlobal(g, []byte(name), ld)
		return
	}
	if ei := cctx.embedVars.get([]byte(g.name)); ei != nil {
		e.emitEmbedGlobal(g, []byte(name), ei)
		return
	}
	typ := []byte(e.resolveGlobalDeclType(g))
	_ = typ
	e.w([]byte(name))
	e.w(moxierun.Lit(" = hidden "))
	e.w([]byte(e.tlsPrefix()))
	e.w([]byte(typ))
	e.w(moxierun.Lit(" zeroinitializer\n"))
}

func (e *irEmitter) emitLinkDataGlobal(g *SSAGlobal, name []byte, ld *linkDataInfo) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitLinkDataGlobal called on nil"))
	}

	gt := g.typ
	_ = gt
	if p := types.AsPointer(types.SafeUnderlying(gt)); p != nil && (p.Base != nil) {
		gt = p.Base
	}
	elemSize := int32(0)
	_ = elemSize
	if sl := types.AsSlice(types.SafeUnderlying(gt)); sl != nil && (sl.Elem != nil) {
		elemSize = typeDescSize(sl.Elem)
	}
	if elemSize != 1 || ld.length <= 0 {
		addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("linkdata: "), []byte(g.name), moxierun.Lit(" must be a slice of one-byte elements with a positive length")}))
		e.w(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit(" = hidden "), []byte(e.tlsPrefix()), []byte(e.sliceType()), moxierun.Lit(" zeroinitializer\n")}))
		return
	}
	blobName := []byte(irQuoteName([]byte(ld.target)))
	_ = blobName
	e.w(moxierun.ConcatN([][]byte{[]byte(blobName), moxierun.Lit(" = extern_weak global ["), []byte(irItoa(ld.length)), moxierun.Lit(" x i8], align 1\n")}))

	ipt := []byte(e.intptrType())
	_ = ipt
	e.w(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit(" = hidden "), []byte(e.tlsPrefix()), moxierun.Lit("{ptr, "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit("} {ptr "), []byte(blobName), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(irItoa(ld.length)), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" -1}\n")}))
}

func (e *irEmitter) emitEmbedGlobal(g *SSAGlobal, name []byte, ei *embedInfo) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitEmbedGlobal called on nil"))
	}
	data, ok := mxutil.ReadFile([]byte(ei.path))
	_ = data
	_ = ok
	if !ok {

		addCompileError(moxierun.Concat(moxierun.Lit("embed: file not found: "), []byte(ei.path)))
		e.w(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit(" = hidden "), []byte(e.tlsPrefix()), []byte(e.sliceType()), moxierun.Lit(" zeroinitializer\n")}))
		return
	}
	elemSize := e.embedElemSize([]byte(ei.elemType))
	_ = elemSize
	if elemSize <= 0 {
		addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("embed: unknown element type: "), []byte(ei.elemType), moxierun.Lit(" for "), []byte(ei.path)}))
		e.w(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit(" = hidden "), []byte(e.tlsPrefix()), []byte(e.sliceType()), moxierun.Lit(" zeroinitializer\n")}))
		return
	}
	count := int32(int32(len(data))) / elemSize
	_ = count

	constName := moxierun.Concat([]byte(name), moxierun.Lit(".data"))
	_ = constName
	if int32(len(name)) > 0 && name[int32(len(name))-1] == '"' {
		constName = moxierun.Concat([]byte(name[:int32(len(name))-1]), moxierun.Lit(".data\""))
	}
	e.w(moxierun.ConcatN([][]byte{[]byte(constName), moxierun.Lit(" = private constant ["), []byte(irItoa(int32(int32(len(data))))), moxierun.Lit(" x i8] c\"")}))
	hexDigit := moxierun.Lit("0123456789ABCDEF")
	_ = hexDigit
	hexBuf := make([]byte, int32(int32(len(data)))*3)
	_ = hexBuf
	for i := int32(0); i < int32(int32(len(data))); i++ {
		b := data[i]
		_ = b
		hexBuf[i*3] = '\\'
		hexBuf[i*3+1] = hexDigit[b>>4]
		hexBuf[i*3+2] = hexDigit[b&0x0f]
	}
	e.w(hexBuf)
	e.w(moxierun.Lit("\"\n"))
	ipt := []byte(e.intptrType())
	_ = ipt
	e.w(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit(" = hidden "), []byte(e.tlsPrefix()), moxierun.Lit("{ptr, "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit("} {ptr "), []byte(constName), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(irItoa(count)), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(irItoa(count)), moxierun.Lit("}\n")}))
}

func (e *irEmitter) embedElemSize(elemType []byte) (sz int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).embedElemSize called on nil"))
	}
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]Range16")) {
		return 6
	}
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]Range32")) {
		return 12
	}
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]CaseRange")) {
		return 20
	}
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]foldPair")) {
		return 8
	}
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]uint8")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]byte")) {
		return 1
	}
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]uint16")) {
		return 2
	}
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]uint32")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]int32")) {
		return 4
	}
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]uint64")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("[]int64")) {
		return 8
	}
	return 0
}

func (e *irEmitter) globalName(g *SSAGlobal) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).globalName called on nil"))
	}
	if int32(len(cctx.externGlobals)) > 0 {
		if tgt, ok := pairGet(cctx.externGlobals, []byte(g.name)); ok {
			if irNeedsQuote([]byte(tgt)) {
				return []byte(irQuoteName([]byte(tgt)))
			}
			return []byte(moxierun.Concat(moxierun.Lit("@"), []byte(tgt)))
		}
	}
	pkg := []byte(e.pkg.Pkg.Path)
	_ = pkg
	if g.pkg != nil {
		pkg = []byte(g.pkg.Pkg.Path)
	}
	return []byte(irGlobalSymbol([]byte(pkg), []byte(g.name)))
}

func (e *irEmitter) isPkgFuncDefined(name []byte) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).isPkgFuncDefined called on nil"))
	}

	for di := int32(0); di < int32(len(e.definedSyms)); di++ {
		ds := []byte(e.definedSyms[di])
		_ = ds
		if int32(len(ds)) == int32(len(name)) {
			match := true
			_ = match
			for bi := int32(0); bi < int32(len(ds)); bi++ {
				if ds[bi] != name[bi] {
					match = false
					break
				}
			}
			if match {
				return true
			}
		}
	}
	return false
}

func (e *irEmitter) funcSymbol(f *SSAFunction) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).funcSymbol called on nil"))
	}
	if f == nil {
		return moxierun.Lit("@__mxc_nil_func")
	}
	if int32(len(f.externalSymbol)) != 0 {
		sym := []byte(f.externalSymbol)
		_ = sym
		if irNeedsQuote([]byte(sym)) {
			return []byte(irQuoteName([]byte(sym)))
		}
		return []byte(moxierun.Concat(moxierun.Lit("@"), []byte(sym)))
	}
	if int32(len(cctx.linknameMap)) > 0 {
		if target, ok := pairGet(cctx.linknameMap, []byte(f.name)); ok {
			if irNeedsQuote([]byte(target)) {
				return []byte(irQuoteName([]byte(target)))
			}
			return []byte(moxierun.Concat(moxierun.Lit("@"), []byte(target)))
		}
	}
	pkg := []byte(e.pkg.Pkg.Path)
	_ = pkg
	if f.Pkg != nil {
		pkg = []byte(f.Pkg.Pkg.Path)
	}
	return []byte(irGlobalSymbol([]byte(pkg), []byte(f.name)))
}

func (e *irEmitter) isPkgFunc(f *SSAFunction) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).isPkgFunc called on nil"))
	}
	if f == nil {
		return false
	}
	if f.Pkg == e.pkg {
		return true
	}
	if f.parent != nil {
		return e.isPkgFunc(f.parent)
	}
	return false
}

func emitAnonFuncsOf(e *irEmitter, f *SSAFunction) {
	for _, af := range f.AnonFuncs {
		_ = af
		emitFunctionOf(e, af)
		emitAnonFuncsOf(e, af)
		af.Blocks = nil
		af.Locals = nil
		af.Params = nil
		af.FreeVars = nil
		af.NamedResults = nil
	}
	f.AnonFuncs = nil
}

func (e *irEmitter) emitLibMain() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitLibMain called on nil"))
	}
	pkgPath := []byte(e.pkg.Pkg.Path)
	_ = pkgPath
	if moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("main")) || moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("command-line-arguments")) {
		return
	}
	hasMain := false
	_ = hasMain
	if fn := (*SSAFunction)(e.pkg.Members.funcOf(moxierun.Lit("main"))); fn != nil && int32(len(fn.externalSymbol)) == 0 {
		hasMain = true
	}
	if hasMain {
		return
	}
	sym := []byte(irGlobalSymbol([]byte(pkgPath), moxierun.Lit("main")))
	_ = sym
	e.w(moxierun.Lit("\ndefine void "))
	e.w([]byte(sym))
	e.w(moxierun.Lit("(ptr %_ctx) {\nbb.entry:\n  ret void\n}\n"))
}

var bigAggregateElems = int64(512)

func typeBigArray(t types.Type, depth int32) (ok bool) {
	if t == nil || depth > 3 {
		return false
	}
	if u := types.AsArray(types.SafeUnderlying(t)); u != nil {
		if u.Len >= bigAggregateElems {
			return true
		}
		return typeBigArray(u.Elem, depth+1)
	}
	return false
}

func fnCarriesBigAggregate(f *SSAFunction) (ok bool) {
	if f.Signature != nil {
		if r := f.Signature.Results; r != nil {
			for i := int32(0); i < r.Len(); i++ {
				if typeBigArray(r.At(i).Typ, 0) {
					return true
				}
			}
		}
		if p := f.Signature.Params; p != nil {
			for i := int32(0); i < p.Len(); i++ {
				if typeBigArray(p.At(i).Typ, 0) {
					return true
				}
			}
		}
	}
	for _, a := range f.Locals {
		_ = a
		if typeBigArray(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(a)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}(), 0) {
			return true
		}
	}
	return false
}

func tailCallSite(f *SSAFunction, b *SSABasicBlock) (c *SSACall, ok bool) {
	n := int32(int32(len(b.Instrs)))
	_ = n
	if n < 2 {
		return nil, false
	}
	ret := (*SSAReturn)(asReturn(b.Instrs[n-1]))
	_ = ret
	if ret == nil || int32(len(ret.Results)) == 0 {
		return nil, false
	}
	j := n - 2
	_ = j
	for j >= 0 && (*SSAStore)(asStore(b.Instrs[j])) != nil {
		j--
	}
	if j < 0 {
		return nil, false
	}
	call := (*SSACall)(asCall(b.Instrs[j]))
	_ = call
	if call == nil || asSSAFunction(call.Call.Value) != unsafe.Pointer(f) {
		return nil, false
	}
	callV := ssaMake(unsafe.Pointer(call))
	_ = callV
	for k := j + 1; k < n-1; k++ {
		st := (*SSAStore)(asStore(b.Instrs[k]))
		_ = st
		if st == nil || st.Val.p != callV.p {
			return nil, false
		}
	}

	for _, r := range ret.Results {
		_ = r
		if r.p == callV.p {
			return call, true
		}
		for k := j + 1; k < n-1; k++ {
			st := (*SSAStore)(asStore(b.Instrs[k]))
			_ = st
			if st != nil && st.Addr.p == r.p {
				return call, true
			}
		}
	}
	return nil, false
}

func selfTailCalls(f *SSAFunction) (ok bool) {
	n := int32(int32(len(f.Params)))
	_ = n
	found := false
	_ = found
	for _, b := range f.Blocks {
		_ = b
		c, isSite := tailCallSite(f, b)
		_ = c
		_ = isSite
		if !isSite {
			continue
		}
		if int32(int32(len(c.Call.Args))) != n {
			return false
		}
		found = true
	}
	return found
}

func emitFunctionOf(e *irEmitter, f *SSAFunction) {
	e.w(moxierun.ConcatN([][]byte{moxierun.Lit("; [emit] "), []byte(f.name), moxierun.Lit("\n")}))
	sym := []byte(e.funcSymbol(f))
	_ = sym
	if int32(len(sym)) > 5 && (mxutil.HasPrefix([]byte(sym), moxierun.Lit("@llvm.")) || mxutil.HasPrefix([]byte(sym), moxierun.Lit("@\"llvm."))) {
		e.emitFuncDecl(f)
		return
	}
	if int32(len(f.Blocks)) == 0 {

		if int32(len(cctx.linknameMap)) > 0 {
			if target, ok := pairGet(cctx.linknameMap, []byte(f.name)); ok {
				pkg := []byte(e.pkg.Pkg.Path)
				_ = pkg
				if f.Pkg != nil {
					pkg = []byte(f.Pkg.Pkg.Path)
				}
				pkgDot := moxierun.Concat([]byte(pkg), moxierun.Lit("."))
				_ = pkgDot
				origSym := []byte(irGlobalSymbol([]byte(pkg), []byte(f.name)))
				_ = origSym
				tgtSym := []byte(sym)
				_ = tgtSym
				if !mxutil.HasPrefix([]byte(target), pkgDot) {
					e.emitFuncDecl(f)
					if !moxierun.BytesEqual([]byte(origSym), []byte(tgtSym)) {
						e.emitLinknameForwarder(f, []byte(origSym), []byte(tgtSym))
					}
					return
				}
				if moxierun.BytesEqual([]byte(origSym), []byte(tgtSym)) {

					e.emitFuncDecl(f)
					return
				}

				return
			}
		}
		e.emitFuncDecl(f)
		return
	}
	e.curFunc = f
	markIndexAccesses(f)
	e.arenaActive = false
	e.arenaBorrowed = false

	e.stableReg = false
	e.sovereignGroupReg = moxierun.Lit("")
	e.parentArenaReg = moxierun.Lit("")
	e.initArenaNum = 0
	markReturnEscapes(f)
	e.nextReg = 0
	e.deferList = nil
	e.deferID = 0
	e.deferFrame = moxierun.Lit("")
	e.deferLanding = moxierun.Lit("")
	e.deferCheckpointOn = false
	e.valName.clear()
	e.nameUsed = mxutil.StrTab{}
	e.allocTypes.clear()
	e.regTypes = newStrStrGrow(runtime.RootArena())
	e.blockExitLabel.clear()
	e.typeCache.clear()
	e.tailOn = false
	np := int32(int32(len(f.Params)))
	_ = np
	e.tailArgNames = moxierun.Resize(make([][]byte, np), np)
	e.tailLabel = moxierun.Lit("bb.loop")
	if selfTailCalls(f) {
		e.tailOn = true
	}
	usedNames := mxutil.StrTab{}
	_ = usedNames
	for __moxie_i, p := range f.Params {
		_ = __moxie_i
		_ = p
		var i int32 = int32(__moxie_i)
		_ = i
		pname := []byte(func() []byte {
			__moxie_recv := (ssaMake(unsafe.Pointer(p)))
			_ = __moxie_recv
			return __moxie_recv.SSAName()
		}())
		_ = pname
		if int32(len(pname)) == 0 {
			pname = moxierun.Concat(moxierun.Lit("p"), []byte(irItoa(i)))
		}
		if cnt, ok := usedNames.Get([]byte(pname)); ok {
			pname = moxierun.ConcatN([][]byte{[]byte(pname), moxierun.Lit("."), []byte(irItoa(cnt))})
		}
		nk := []byte(func() []byte {
			__moxie_recv := (ssaMake(unsafe.Pointer(p)))
			_ = __moxie_recv
			return __moxie_recv.SSAName()
		}())
		_ = nk
		nc, _ := usedNames.Get([]byte(nk))
		_ = nc
		usedNames.Set([]byte(nk), nc+1)
		if e.tailOn {

			e.tailArgNames[i] = moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pname), moxierun.Lit(".arg")})
			e.valName.set(ssaMake(unsafe.Pointer(p)), moxierun.Concat(moxierun.Lit("%"), []byte(pname)))
			e.nameUsed.Set(moxierun.Concat(moxierun.Lit("%"), []byte(pname)), 1)
		} else {
			e.valName.set(ssaMake(unsafe.Pointer(p)), moxierun.Concat(moxierun.Lit("%"), []byte(pname)))
			e.nameUsed.Set(moxierun.Concat(moxierun.Lit("%"), []byte(pname)), 1)
		}
	}
	e.w(moxierun.Lit("\ndefine "))

	if f.parent != nil || int32(len(f.externalSymbol)) == 0 {
		e.w(moxierun.Lit("hidden "))
	}
	retType := []byte(e.funcRetType(f))
	_ = retType
	useSret := needsSret([]byte(retType))
	_ = useSret
	e.sretType = moxierun.Lit("")
	if useSret {
		e.w(moxierun.Lit("void "))
		e.sretType = []byte(retType)
	} else {
		e.w([]byte(retType))
		e.w(moxierun.Lit(" "))
	}
	e.w([]byte(e.funcSymbol(f)))
	e.w(moxierun.Lit("("))
	var nParam int32 = 0
	_ = nParam
	if useSret {
		e.w(moxierun.Lit("ptr sret("))
		e.w([]byte(retType))
		e.w(moxierun.Lit(") %retval"))
		nParam++
	}
	isExport := int32(len(f.externalSymbol)) != 0
	_ = isExport
	for __moxie_i, p := range f.Params {
		_ = __moxie_i
		_ = p
		var i int32 = int32(__moxie_i)
		_ = i
		if nParam > 0 {
			e.w(moxierun.Lit(", "))
		}
		pt := []byte(e.llvmType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(p)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()))
		_ = pt
		if moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) {
			pt = moxierun.Lit("ptr")
		}
		e.w([]byte(pt))
		e.w(moxierun.Lit(" "))
		if e.tailOn {
			e.w([]byte(e.tailArgNames[i]))
		} else {
			e.w([]byte(e.regName(ssaMake(unsafe.Pointer(p)))))
		}
		nParam++
	}
	if !isExport {
		if nParam > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w(moxierun.Lit("ptr %_ctx"))
	}
	e.w(moxierun.Lit(")"))

	if fnCarriesBigAggregate(f) {
		e.w(moxierun.Lit(" noinline optnone"))
	}
	e.w(moxierun.Lit(" {\n"))
	fnBodyStart := int32(int32(len(e.segs)))
	_ = fnBodyStart
	if cctx.blkDiagOn {
		cctx.blkDiagT0 = runtime.NowNano()
		for zk := int32(0); zk < int32(int32(len(cctx.instrNano))); zk++ {
			cctx.instrNano[zk] = 0
			cctx.instrCount[zk] = 0
		}
	}

	e.allocBlock.Clear()
	e.allocBlocks = nil
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if n := (*SSANext)(asNext(instr)); n != nil {
				if ri := (*SSARange)(asSSARange(n.Iter)); ri != nil {
					if arr := types.AsArray(types.SafeUnderlying((ri.X).SSAType())); arr != nil {
						elemType := []byte(e.llvmType(arr.Elem))
						_ = elemType
						e.allocTypes.set(ssaMake(unsafe.Pointer(n)), moxierun.ConcatN([][]byte{moxierun.Lit("{i1, i32, "), []byte(elemType), moxierun.Lit("}")}))
					} else if sl := types.AsSlice(types.SafeUnderlying((ri.X).SSAType())); sl != nil {
						elemType := []byte(e.llvmType(sl.Elem))
						_ = elemType
						e.allocTypes.set(ssaMake(unsafe.Pointer(n)), moxierun.ConcatN([][]byte{moxierun.Lit("{i1, i32, "), []byte(elemType), moxierun.Lit("}")}))
					}
				}
			}
			if c := (*SSACall)(asCall(instr)); c != nil {
				if b2 := (*SSABuiltin)(asSSABuiltin(c.Call.Value)); b2 != nil && (b2 != nil && moxierun.BytesEqual([]byte(func() []byte {
					__moxie_recv := (ssaMake(unsafe.Pointer(b2)))
					_ = __moxie_recv
					return __moxie_recv.SSAName()
				}()), moxierun.Lit("recover"))) {
					e.allocTypes.set(ssaMake(unsafe.Pointer(c)), []byte(e.ifaceType()))
				}
			}
			if a := (*SSAAlloc)(asAlloc(instr)); a != nil {
				slot, isNew := e.allocBlock.Slot(ssaMake(unsafe.Pointer(a)), int32(int32(len(e.allocBlocks))))
				_ = slot
				_ = isNew
				if isNew {
					growI32s(&e.allocBlocks, b.Index)
				} else {
					e.allocBlocks[slot] = b.Index
				}
			}
		}
	}
	hoistAllocs := ssaTab{}
	_ = hoistAllocs
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			e.instrOperands(instr)
			for _, ref := range e.operandBuf {
				_ = ref
				if sl, ok := e.allocBlock.Get(ref); ok {
					if ab := e.allocBlocks[sl]; ab != 0 && ab != b.Index {
						hoistAllocs.Add(ref)
					}
				}
			}
		}
	}
	e.hoisted = hoistAllocs

	hoisted := ssaTab{}
	_ = hoisted
	for _, hb := range f.Blocks {
		_ = hb
		for _, hinstr := range hb.Instrs {
			_ = hinstr
			if a := (*SSAAlloc)(asAlloc(hinstr)); a != nil && hoistAllocs.Has(ssaMake(unsafe.Pointer(a))) && !a.Heap {
				hoisted.Add(ssaMake(unsafe.Pointer(a)))
			}
		}
	}
	e.hoisted = hoisted
	e.missingStores.Clear()
	e.missingVals = nil

	traceFn := []byte(getenv(moxierun.Lit("MX_EMIT_TRACE")))
	_ = traceFn
	tr := int32(len(traceFn)) != 0 && moxierun.BytesEqual([]byte(traceFn), []byte(f.name))
	_ = tr
	if tr {
		n := int32(0)
		_ = n
		for _, tb := range f.Blocks {
			_ = tb
			for _, ti := range tb.Instrs {
				_ = ti
				e.instrOperands(ti)
				for __moxie_i, to := range e.operandBuf {
					_ = __moxie_i
					_ = to
					var j int32 = int32(__moxie_i)
					_ = j
					if ssaIsNil(to) {
						continue
					}
					mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("TRO i="), []byte(mxutil.SimpleItoa(n)), moxierun.Lit(" op="), []byte(mxutil.SimpleItoa(j)), moxierun.Lit(" k="), []byte(ssaValTag(to)), moxierun.Lit("\n")}))
				}
				n++
			}
		}
	}

	resvN := int32(0)
	_ = resvN
	for _, b := range f.Blocks {
		_ = b
		resvN += int32(int32(len(b.Instrs)))
	}
	e.storedTo.Clear()
	e.storedTo.Reserve(resvN + 1)
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if s := (*SSAStore)(asStore(instr)); s != nil && !ssaIsNil(s.Addr) {
				if tr {
					mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("TRS "), []byte((s.Addr).SSAName()), moxierun.Lit("\n")}))
				}
				e.storedTo.Set([]byte((s.Addr).SSAName()), 1)
			}
		}
	}
	e.usedAs.Clear()
	e.usedAs.Reserve(resvN*2 + 1)
	instrNo := int32(0)
	_ = instrNo
	e.mulByBase = newStrsTab(runtime.CurrentArena())
	e.faByBase = ptrsByStr{}
	e.devByAddr = ptrsByStr{}
	e.ldByName = ptrsByStr{}
	e.retLoadIdx = mxutil.StrTab{}
	e.calls = []*SSACall{}
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			e.instrOperands(instr)
			for __moxie_i, ref := range e.operandBuf {
				_ = __moxie_i
				_ = ref
				var j int32 = int32(__moxie_i)
				_ = j
				if !ssaIsNil(ref) {
					if tr {
						mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("TRU i="), []byte(mxutil.SimpleItoa(instrNo)), moxierun.Lit(" op="), []byte(mxutil.SimpleItoa(j)), moxierun.Lit(" k="), []byte(ssaValTag(ref)), moxierun.Lit(" n="), []byte((ref).SSAName()), moxierun.Lit("\n")}))
					}
					e.usedAs.Set([]byte((ref).SSAName()), 1)
				}
			}
			instrNo++
			switch instr.kind {
			case instrFieldAddr:
				i := (*SSAFieldAddr)(asFieldAddr(instr))
				if !ssaIsNil(i.X) {
					e.faByBase.append([]byte((i.X).SSAName()), unsafe.Pointer(i))
				}
			case instrUnOp:
				i := (*SSAUnOp)(asUnOp(instr))
				if i.Op == OpMul && !ssaIsNil(i.X) {
					e.mulByBase.append([]byte((i.X).SSAName()), []byte(func() []byte {
						__moxie_recv := (ssaMake(unsafe.Pointer(i)))
						_ = __moxie_recv
						return __moxie_recv.SSAName()
					}()))
				}
				e.ldByName.append([]byte(func() []byte {
					__moxie_recv := (ssaMake(unsafe.Pointer(i)))
					_ = __moxie_recv
					return __moxie_recv.SSAName()
				}()), unsafe.Pointer(i))
			case instrStore:
				i := (*SSAStore)(asStore(instr))
				if !ssaIsNil(i.Addr) {
					e.devByAddr.append([]byte((i.Addr).SSAName()), unsafe.Pointer(i))
				}
			case instrReturn:

				i := (*SSAReturn)(asReturn(instr))
				if i != nil {
					for __moxie_i, rv := range i.Results {
						_ = __moxie_i
						_ = rv
						var ri int32 = int32(__moxie_i)
						_ = ri
						if uop := (*SSAUnOp)(asSSAUnOp(rv)); uop != nil && (uop != nil && uop.Op == OpMul && !ssaIsNil(uop.X)) {
							k := []byte((uop.X).SSAName())
							_ = k
							if !e.retLoadIdx.Has([]byte(k)) {
								e.retLoadIdx.Set([]byte(k), int32(ri))
							}
						}
					}
				}
			case instrCall:
				if c := (*SSACall)(asCall(instr)); c != nil {
					growSSACalls(&e.calls, c)
				}
			}
		}
	}
	for _, b := range f.Blocks {
		_ = b
		for i := int32(0); i+1 < int32(len(b.Instrs)); i++ {
			load := (*SSAUnOp)(asUnOp(b.Instrs[i]))
			_ = load
			if load == nil || load.Op != OpMul {
				continue
			}
			alloc := (*SSAAlloc)(asAlloc(b.Instrs[i+1]))
			_ = alloc
			if alloc == nil {
				continue
			}
			if !e.usedAs.Has([]byte(func() []byte {
				__moxie_recv := (ssaMake(unsafe.Pointer(load)))
				_ = __moxie_recv
				return __moxie_recv.SSAName()
			}())) && !e.storedTo.Has([]byte(func() []byte {
				__moxie_recv := (ssaMake(unsafe.Pointer(alloc)))
				_ = __moxie_recv
				return __moxie_recv.SSAName()
			}())) && hoistAllocs.Has(ssaMake(unsafe.Pointer(alloc))) {
				srcAlloc := (*SSAAlloc)(asSSAAlloc(load.X))
				_ = srcAlloc
				isSrcAlloc := srcAlloc != nil
				_ = isSrcAlloc
				if !isSrcAlloc {
					continue
				}
				srcType := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(srcAlloc)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = srcType
				if p := types.AsPointer(types.SafeUnderlying(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(srcAlloc)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}())); p != nil && (p.Base != nil) {
					srcType = []byte(e.llvmType(p.Base))
				}
				if int32(len(srcType)) > 0 && srcType[0] == '[' {
					slot, isNew := e.missingStores.Slot(ssaMake(unsafe.Pointer(load)), int32(int32(len(e.missingVals))))
					_ = slot
					_ = isNew
					if isNew {
						growValues(&e.missingVals, ssaMake(unsafe.Pointer(alloc)))
					} else {
						e.missingVals[slot] = ssaMake(unsafe.Pointer(alloc))
					}
					e.allocTypes.set(ssaMake(unsafe.Pointer(alloc)), []byte(srcType))
				}
			}
		}
	}

	hoistN := int32(0)
	_ = hoistN
	for _, hb := range f.Blocks {
		_ = hb
		for _, hinstr := range hb.Instrs {
			_ = hinstr
			if a := (*SSAAlloc)(asAlloc(hinstr)); a != nil && hoisted.Has(ssaMake(unsafe.Pointer(a))) {
				hoistN++
			}
		}
	}
	hoistList := make([]*SSAAlloc, hoistN)
	_ = hoistList
	hoistI := int32(0)
	_ = hoistI

	for _, hb := range f.Blocks {
		_ = hb
		for _, hinstr := range hb.Instrs {
			_ = hinstr
			if a := (*SSAAlloc)(asAlloc(hinstr)); a != nil && hoisted.Has(ssaMake(unsafe.Pointer(a))) {
				hoistList[hoistI] = a
				hoistI++
			}
		}
	}
	for i := int32(1); i < int32(len(hoistList)); i++ {
		for j := int32(i); j > 0 && moxierun.BytesLess([]byte(func() []byte {
			__moxie_recv := (ssaMake(unsafe.Pointer(hoistList[j])))
			_ = __moxie_recv
			return __moxie_recv.SSAName()
		}()), []byte(func() []byte {
			__moxie_recv := (ssaMake(unsafe.Pointer(hoistList[j-1])))
			_ = __moxie_recv
			return __moxie_recv.SSAName()
		}())); j-- {
			hoistList[j], hoistList[j-1] = hoistList[j-1], hoistList[j]
		}
	}

	deferN := int32(0)
	_ = deferN
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if (*SSADefer)(asDefer(instr)) != nil {
				deferN++
			}
		}
	}
	e.deferList = make([]*SSADefer, deferN)
	deferI := int32(0)
	_ = deferI
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if d := (*SSADefer)(asDefer(instr)); d != nil {
				e.deferList[deferI] = d
				deferI++
			}
		}
	}
	for _, b := range f.Blocks {
		_ = b
		if b.Index == 0 {
			e.w(moxierun.Lit("bb.entry:\n"))
			e.currentEmitBlock = b
			for _, a := range hoistList {
				_ = a
				e.emitAlloc(a)
			}
			if int32(len(e.deferList)) > 0 {
				e.w(moxierun.Lit("  %deferPtr = alloca ptr\n"))
				e.w(moxierun.Lit("  store ptr null, ptr %deferPtr\n"))
				e.emitDeferFrameSetup()
			}
			if int32(len(e.curFunc.FreeVars)) > 0 {
				e.emitFreeVarUnpack(e.curFunc)
			}
			e.emitNilReceiverCheck()
			e.emitArenaPrologue()
			e.deferCheckpointOn = int32(len(e.deferFrame)) != 0
			if e.tailOn {

				e.w(moxierun.Lit("  br label %"))
				e.w([]byte(e.tailLabel))
				e.w(moxierun.Lit("\n"))
				e.w([]byte(e.tailLabel))
				e.w(moxierun.Lit(":\n"))
				e.blockExitLabel.set(0, moxierun.Concat(moxierun.Lit("%"), []byte(e.tailLabel)))
				for __moxie_i, p := range f.Params {
					_ = __moxie_i
					_ = p
					var i int32 = int32(__moxie_i)
					_ = i
					pv := ssaMake(unsafe.Pointer(p))
					_ = pv
					e.w(moxierun.Lit("  "))
					e.w([]byte(e.regName(pv)))
					e.w(moxierun.Lit(" = phi "))
					e.w([]byte(e.llvmType(pv.SSAType())))
					e.w(moxierun.Lit(" [ "))
					e.w([]byte(e.tailArgNames[i]))
					e.w(moxierun.Lit(", %bb.entry ]"))
					for _, sb := range f.Blocks {
						_ = sb
						c, isSite := tailCallSite(f, sb)
						_ = c
						_ = isSite
						if !isSite {
							continue
						}
						from := moxierun.Concat(moxierun.Lit("bb."), []byte(irItoa(sb.Index)))
						_ = from
						if sb.Index == 0 {
							from = []byte(e.tailLabel)
						}
						e.w(moxierun.Lit(", [ "))
						e.w([]byte(e.regName(c.Call.Args[i])))
						e.w(moxierun.Lit(", %"))
						e.w(from)
						e.w(moxierun.Lit(" ]"))
					}
					e.w(moxierun.Lit("\n"))
				}
			}
			for _, instr := range b.Instrs {
				_ = instr
				e.emitInstr(instr)
			}
			e.deferCheckpointOn = false
			e.flushPhiTruncs()
		} else {
			emitBlockOf(e, b)
		}

		e.emitBlk++
		if e.emitBlk%64 == 0 {
			tD0 := runtime.NowNano()
			_ = tD0
			runtime.SovDrainCompactions(8)
			tD1 := runtime.NowNano()
			_ = tD1
			if cctx.blkDiagOn {
				cctx.blkDiagNano += tD1 - tD0
				cctx.blkDiagN++
			}
		}
		if cctx.blkDiagOn && b.Index > 0 {
			top := moxierun.Lit("")
			_ = top
			for kt := int32(0); kt < int32(int32(len(cctx.instrNano))); kt++ {
				if cctx.instrNano[kt] > 20000000 {
					top = moxierun.ConcatN([][]byte{[]byte(top), moxierun.Lit(" k"), []byte(mxutil.SimpleItoa(kt)), moxierun.Lit("="), []byte(mxutil.SimpleItoa64(cctx.instrNano[kt] / 1000000)), moxierun.Lit("ms/"), []byte(mxutil.SimpleItoa(cctx.instrCount[kt]))})
				}
			}
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    DR el="), []byte(mxutil.SimpleItoa64((runtime.NowNano() - cctx.blkDiagT0) / 1000000)), moxierun.Lit("ms blk="), []byte(mxutil.SimpleItoa(b.Index)), moxierun.Lit(" of="), []byte(mxutil.SimpleItoa(int32(int32(len(f.Blocks))))), moxierun.Lit(" fn="), []byte(f.name), moxierun.Lit(" drains="), []byte(mxutil.SimpleItoa(cctx.blkDiagN)), moxierun.Lit(" drainMs="), []byte(mxutil.SimpleItoa64(cctx.blkDiagNano / 1000000)), moxierun.Lit(" nilX="), []byte(mxutil.SimpleItoa(cctx.binopNilX)), moxierun.Lit(" recMs="), []byte(mxutil.SimpleItoa64(cctx.binopRecNano / 1000000)), moxierun.Lit(" instr"), []byte(top), moxierun.Lit("\n")}))
		}
	}
	e.hoisted.Clear()
	e.hoistAllocaText(fnBodyStart)
	if int32(len(e.deferFrame)) != 0 && e.curFunc.Recover != nil {

		e.deferCheckpointOn = false
		e.w([]byte(e.deferLanding))
		e.w(moxierun.Lit(":\n"))
		e.emitRunDefers()
		e.w(moxierun.Lit("  br label "))
		e.w([]byte(e.blockLabel(e.curFunc.Recover)))
		e.w(moxierun.Lit("\n"))
	}
	e.w(moxierun.Lit("}\n"))

	if int32(len(getenv(moxierun.Lit("MOXIE_EMIT_USED")))) != 0 {
		nins := int32(0)
		_ = nins
		for _, b := range f.Blocks {
			_ = b
			if b != nil {
				nins += int32(int32(len(b.Instrs)))
			}
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EMITUSED fn="), []byte(f.name), moxierun.Lit(" used="), []byte(mxutil.SimpleItoa(int32(runtime.ArenaUsed(runtime.CurrentArena()) >> 10))), moxierun.Lit("KB instrs="), []byte(mxutil.SimpleItoa(nins)), moxierun.Lit("\n")}))
	}
}

func (e *irEmitter) emitFuncDecl(f *SSAFunction) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitFuncDecl called on nil"))
	}
	e.site = moxierun.Lit("emitFuncDecl")
	e.site = moxierun.Lit("emitFuncDecl")
	sym := []byte(e.funcSymbol(f))
	_ = sym
	bareKey := []byte(sym)
	_ = bareKey
	if int32(len(bareKey)) > 0 && bareKey[0] == '@' {
		bareKey = []byte(bareKey[1:])
	}
	if e.extDecls.has([]byte(bareKey)) {
		return
	}
	for _, p := range e.pendExtDecls {
		_ = p
		if moxierun.BytesEqual([]byte(p.k), []byte(bareKey)) {
			return
		}
	}
	retType := []byte(e.funcRetType(f))
	_ = retType
	useSret := needsSret([]byte(retType))
	_ = useSret
	decl := moxierun.Lit("")
	_ = decl
	if useSret {
		decl = moxierun.Lit("void ")
	} else {
		decl = moxierun.Concat([]byte(retType), moxierun.Lit(" "))
	}
	decl = moxierun.ConcatN([][]byte{[]byte(decl), []byte(sym), moxierun.Lit("(")})
	var n int32 = 0
	_ = n
	if useSret {
		decl = moxierun.Concat([]byte(decl), moxierun.Lit("ptr"))
		n++
	}
	isIntrinsic := mxutil.HasPrefix([]byte(sym), moxierun.Lit("@llvm.")) || mxutil.HasPrefix([]byte(sym), moxierun.Lit("@\"llvm."))
	_ = isIntrinsic
	hasRecv := f.Signature != nil && f.Signature.Recv != nil
	_ = hasRecv
	if hasRecv {
		if n > 0 {
			decl = moxierun.Concat([]byte(decl), moxierun.Lit(", "))
		}
		decl = moxierun.Concat([]byte(decl), moxierun.Lit("ptr"))
		n++
	}
	if f.Signature != nil && f.Signature.Params != nil {
		for i := int32(0); i < f.Signature.Params.Len(); i++ {
			if n > 0 {
				decl = moxierun.Concat([]byte(decl), moxierun.Lit(", "))
			}
			pt := []byte(e.llvmType(f.Signature.Params.At(i).Typ))
			_ = pt
			if int32(len(pt)) == 0 || moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) {
				pt = moxierun.Lit("ptr")
			}
			decl = moxierun.Concat([]byte(decl), []byte(pt))
			n++
		}
	}

	if !isIntrinsic && !e.externDropsCtx(f) {
		if n > 0 {
			decl = moxierun.Concat([]byte(decl), moxierun.Lit(", "))
		}
		decl = moxierun.Concat([]byte(decl), moxierun.Lit("ptr"))
	}
	decl = moxierun.Concat([]byte(decl), moxierun.Lit(")"))
	bareKey = []byte(sym)
	if int32(len(bareKey)) > 0 && bareKey[0] == '@' {
		bareKey = []byte(bareKey[1:])
	}
	e.appendEmitKV(emitKV{[]byte(bareKey), decl})
}

func (e *irEmitter) emitLinknameForwarder(f *SSAFunction, origSym []byte, tgtSym []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitLinknameForwarder called on nil"))
	}
	retType := []byte(e.funcRetType(f))
	_ = retType
	useSret := needsSret([]byte(retType))
	_ = useSret

	var paramTypes strlist
	_ = paramTypes
	var paramArgs strlist
	_ = paramArgs
	idx := int32(0)
	_ = idx
	if useSret {
		pn := moxierun.Lit("%sret")
		_ = pn
		paramTypes.add(moxierun.Concat(moxierun.Lit("ptr "), []byte(pn)))
		paramArgs.add(moxierun.Concat(moxierun.Lit("ptr "), []byte(pn)))
		idx++
	}
	hasRecv := f.Signature != nil && f.Signature.Recv != nil
	_ = hasRecv
	if hasRecv {
		pn := moxierun.Concat(moxierun.Lit("%p"), []byte(irItoa(idx)))
		_ = pn
		paramTypes.add(moxierun.Concat(moxierun.Lit("ptr "), []byte(pn)))
		paramArgs.add(moxierun.Concat(moxierun.Lit("ptr "), []byte(pn)))
		idx++
	}
	if f.Signature != nil && f.Signature.Params != nil {
		for i := int32(0); i < f.Signature.Params.Len(); i++ {
			pt := []byte(e.llvmType(f.Signature.Params.At(i).Typ))
			_ = pt
			if int32(len(pt)) == 0 || moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) {
				pt = moxierun.Lit("ptr")
			}
			pn := moxierun.Concat(moxierun.Lit("%p"), []byte(irItoa(idx)))
			_ = pn
			paramTypes.add(moxierun.ConcatN([][]byte{[]byte(pt), moxierun.Lit(" "), []byte(pn)}))
			paramArgs.add(moxierun.ConcatN([][]byte{[]byte(pt), moxierun.Lit(" "), []byte(pn)}))
			idx++
		}
	}

	ctxPN := moxierun.Concat(moxierun.Lit("%p"), []byte(irItoa(idx)))
	_ = ctxPN
	paramTypes.add(moxierun.Concat(moxierun.Lit("ptr "), []byte(ctxPN)))
	paramArgs.add(moxierun.Concat(moxierun.Lit("ptr "), []byte(ctxPN)))

	e.w(moxierun.Lit("\ndefine "))
	if useSret {
		e.w(moxierun.Lit("void "))
	} else {
		e.w([]byte(retType))
		e.w(moxierun.Lit(" "))
	}
	e.w([]byte(origSym))
	e.w(moxierun.Lit("("))
	for __moxie_i, pt := range paramTypes {
		_ = __moxie_i
		_ = pt
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w([]byte(pt))
	}
	e.w(moxierun.Lit(") {\n"))
	if useSret || moxierun.BytesEqual([]byte(retType), moxierun.Lit("void")) {
		e.w(moxierun.Lit("  call void "))
		e.w([]byte(tgtSym))
		e.w(moxierun.Lit("("))
		for __moxie_i, pa := range paramArgs {
			_ = __moxie_i
			_ = pa
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w([]byte(pa))
		}
		e.w(moxierun.Lit(")\n  ret void\n"))
	} else {
		e.w(moxierun.Lit("  %fwd = call "))
		e.w([]byte(retType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(tgtSym))
		e.w(moxierun.Lit("("))
		for __moxie_i, pa := range paramArgs {
			_ = __moxie_i
			_ = pa
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w([]byte(pa))
		}
		e.w(moxierun.Lit(")\n  ret "))
		e.w([]byte(retType))
		e.w(moxierun.Lit(" %fwd\n"))
	}
	e.w(moxierun.Lit("}\n"))
}

func (e *irEmitter) emitCoverHitLine(line int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitCoverHitLine called on nil"))
	}
	if bst == nil || !bst.cover {
		return
	}
	if e.curFunc == nil || e.curFunc.Pkg == nil || e.curFunc.Pkg.Pkg == nil {
		return
	}
	if !coverPkg([]byte(e.curFunc.Pkg.Pkg.Path)) {
		return
	}
	file, srcLine := concatLineToFile(line)
	_ = file
	_ = srcLine
	file = []byte(coverReportFile([]byte(e.curFunc.Pkg.Pkg.Path), []byte(coverModPrefix()), []byte(file)))
	siteName := moxierun.ConcatN([][]byte{[]byte(e.funcRelName()), moxierun.Lit("@"), []byte(file), moxierun.Lit(":"), []byte(irItoa(srcLine))})
	_ = siteName
	id := addCoverSite(siteName)
	_ = id
	if id < 0 {
		return
	}
	e.w(moxierun.Lit("  call void @runtime.coverHit(i32 "))
	e.w([]byte(irItoa(id)))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.coverHit"), moxierun.Lit("void"), moxierun.Lit("i32"))
}

func emitBlockOf(e *irEmitter, b *SSABasicBlock) {

	label := moxierun.Concat(moxierun.Lit("bb."), []byte(irItoa(b.Index)))
	_ = label
	if b.Index == 0 {
		label = moxierun.Lit("bb.entry")
	}
	e.w(label)
	e.w(moxierun.Lit(":\n"))
	e.blockExitLabel.set(b.Index, moxierun.Concat(moxierun.Lit("%"), []byte(label)))
	e.currentEmitBlock = b
	if b.Index == 0 && int32(len(e.curFunc.FreeVars)) > 0 {
		e.emitFreeVarUnpack(e.curFunc)
	}
	e.blockDead = false
	e.deferCheckpointOn = int32(len(e.deferFrame)) != 0 && (e.curFunc.Recover == nil || b != e.curFunc.Recover)
	phiFlushed := false
	_ = phiFlushed

	nInstr := int32(0)
	_ = nInstr
	for _, instr := range b.Instrs {
		_ = instr
		if e.blockDead {
			break
		}
		nInstr++
		if int32(len(b.Instrs)) > 1500 && nInstr%1000 == 0 {
			cnts, byts := runtime.AllocHistogram()
			_ = cnts
			_ = byts
			_ = cnts
			hs := moxierun.Lit("")
			_ = hs
			for bi := int32(12); bi < int32(21) && bi < int32(int32(len(byts))); bi++ {
				hs = moxierun.ConcatN([][]byte{[]byte(hs), moxierun.Lit(" "), []byte(mxutil.SimpleItoa(bi)), moxierun.Lit(":"), []byte(mxutil.SimpleItoa(int32(byts[bi] >> 20)))})
			}
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    BLOCKSTEP fn="), []byte(e.funcRelName()), moxierun.Lit(" n="), []byte(mxutil.SimpleItoa(nInstr)), moxierun.Lit(" scratch="), []byte(mxutil.SimpleItoa(int32(runtime.ArenaUsed(runtime.CurrentArena()) >> 20))), moxierun.Lit("MB hist"), []byte(hs), moxierun.Lit("\n")}))
		}
		if !phiFlushed {
			if (*SSAPhi)(asPhi(instr)) == nil {
				phiFlushed = true
				e.flushPhiTruncs()
			}
		}
		e.emitInstr(instr)
		if e.missingStores.Len() > 0 {

			if v := (*SSAUnOp)(asUnOp(instr)); v != nil {
				if sl3, ok3 := e.missingStores.Get(ssaMake(unsafe.Pointer(v))); ok3 {
					dst := e.missingVals[sl3]
					_ = dst
					loadReg := []byte(e.regName(ssaMake(unsafe.Pointer(v))))
					_ = loadReg
					dstReg := []byte(e.regName(dst))
					_ = dstReg
					arrType, _ := e.allocTypes.get(dst)
					_ = arrType
					e.w(moxierun.Lit("  store "))
					e.w([]byte(arrType))
					e.w(moxierun.Lit(" "))
					e.w([]byte(loadReg))
					e.w(moxierun.Lit(", ptr "))
					e.w([]byte(dstReg))
					e.w(moxierun.Lit("\n"))
				}
			}
		}
	}
	e.deferCheckpointOn = false
	e.flushPhiTruncs()
	hasTerminator := e.blockDead
	_ = hasTerminator
	if !hasTerminator {
		if n := int32(int32(len(b.Instrs))); n > 0 {
			switch b.Instrs[n-1].kind {
			case instrJump:
				hasTerminator = true
			case instrIf:
				hasTerminator = true
			case instrReturn:
				hasTerminator = true
			}
		}
	}
	if !hasTerminator {
		e.w(moxierun.Lit("  unreachable\n"))
	}
}

func (e *irEmitter) blockLabel(b *SSABasicBlock) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).blockLabel called on nil"))
	}
	if b.Index == 0 {
		return moxierun.Lit("%bb.entry")
	}
	return []byte(moxierun.Concat(moxierun.Lit("%bb."), []byte(irItoa(b.Index))))
}

func (e *irEmitter) emitInstr(instr SSAInstruction) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitInstr called on nil"))
	}
	e.site = moxierun.Lit("emitInstr")
	e.curKind = instr.kind
	if cctx.blkDiagOn {
		t0 := runtime.NowNano()
		_ = t0
		e.emitInstrBody(instr)
		cctx.instrNano[int32(instr.kind)] += runtime.NowNano() - t0
		cctx.instrCount[int32(instr.kind)]++
		return
	}
	e.emitInstrBody(instr)
}

func (e *irEmitter) emitInstrBody(instr SSAInstruction) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitInstrBody called on nil"))
	}
	switch instr.kind {
	case instrAlloc:
		i := (*SSAAlloc)(asAlloc(instr))
		if e.hoisted.Has(ssaMake(unsafe.Pointer(i))) {
			break
		}
		e.emitAlloc(i)
		e.bindSpawnClosed(i)
	case instrCoverHit:
		i := (*SSACoverHit)(asCoverHit(instr))
		e.emitCoverHitLine(i.Line)
	case instrStore:
		i := (*SSAStore)(asStore(instr))
		e.emitStore(i)
	case instrBinOp:
		i := (*SSABinOp)(asBinOp(instr))
		if !i.absorbed {
			e.emitBinOp(i)
		}
	case instrUnOp:
		i := (*SSAUnOp)(asUnOp(instr))
		e.emitUnOp(i)
	case instrCall:
		i := (*SSACall)(asCall(instr))
		if e.tailOn && e.currentEmitBlock != nil {
			if c, isSite := tailCallSite(e.curFunc, e.currentEmitBlock); isSite && c == i {
				e.w(moxierun.Lit("  br label %"))
				e.w([]byte(e.tailLabel))
				e.w(moxierun.Lit("\n"))
				e.blockDead = true
				return
			}
		}
		e.emitCall(i)
	case instrPhi:
		i := (*SSAPhi)(asPhi(instr))
		e.emitPhi(i)
	case instrReturn:
		i := (*SSAReturn)(asReturn(instr))
		e.emitReturn(i)
	case instrJump:
		i := (*SSAJump)(asJump(instr))
		e.emitJump(i)
	case instrIf:
		i := (*SSAIf)(asIf(instr))
		e.emitIf(i)
	case instrConvert:
		i := (*SSAConvert)(asConvert(instr))
		e.emitConvert(i)
	case instrChangeType:
		i := (*SSAChangeType)(asChangeType(instr))
		e.emitChangeType(i)
	case instrTypeDesc:
		i := (*SSATypeDesc)(asTypeDesc(instr))
		e.emitTypeDescAddr(i)
	case instrFieldAddr:
		i := (*SSAFieldAddr)(asFieldAddr(instr))
		e.emitFieldAddr(i)
	case instrIndexAddr:
		i := (*SSAIndexAddr)(asIndexAddr(instr))
		e.emitIndexAddr(i)
	case instrExtract:
		i := (*SSAExtract)(asExtract(instr))
		e.emitExtract(i)
	case instrMakeSlice:
		i := (*SSAMakeSlice)(asMakeSlice(instr))
		e.emitMakeSlice(i)
	case instrConstMemCpy:
		i := (*SSAConstMemCpy)(asConstMemCpy(instr))
		e.emitConstMemCpy(i)
	case instrSlice:
		i := (*SSASlice)(asSlice(instr))
		e.emitSliceOp(i)
	case instrMakeInterface:
		i := (*SSAMakeInterface)(asMakeInterface(instr))
		e.emitMakeInterface(i)
	case instrInvoke:
		i := (*SSAInvoke)(asInvoke(instr))
		e.emitInvoke(i)
	case instrTypeAssert:
		i := (*SSATypeAssert)(asTypeAssert(instr))
		e.emitTypeAssert(i)
	case instrMakeMap:
		i := (*SSAMakeMap)(asMakeMap(instr))
		e.emitMakeMap(i)
	case instrMapUpdate:
		i := (*SSAMapUpdate)(asMapUpdate(instr))
		e.emitMapUpdate(i)
	case instrLookup:
		i := (*SSALookup)(asLookup(instr))
		e.emitLookup(i)
	case instrMakeClosure:
		i := (*SSAMakeClosure)(asMakeClosure(instr))
		e.emitMakeClosure(i)
	case instrPanic:
		i := (*SSAPanic)(asPanic(instr))
		e.emitPanic(i)
	case instrRunDefers:
		i := (*SSARunDefers)(asRunDefers(instr))
		_ = i
		e.emitRunDefers()
	case instrDefer:
		i := (*SSADefer)(asDefer(instr))
		e.emitDefer(i)
	case instrSend:
		i := (*SSASend)(asSend(instr))
		e.emitChanSend(i)
	case instrSelect:
		i := (*SSASelect)(asSelect(instr))
		e.emitSelect(i)
	case instrRootLoad:
		i := (*SSARootLoad)(asRootLoad(instr))
		e.emitRootLoad(i)
	case instrRange:
		i := (*SSARange)(asRange(instr))
		e.emitRange(i)
	case instrNext:
		i := (*SSANext)(asNext(instr))
		e.emitNext(i)
	case instrMakeChan:
		i := (*SSAMakeChan)(asMakeChan(instr))
		e.emitMakeChan(i)
	case instrMakeEdge:
		i := (*SSAMakeEdge)(asMakeEdge(instr))
		e.emitMakeEdge(i)
	}
}

func (e *irEmitter) emitStore(s *SSAStore) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitStore called on nil"))
	}
	if ssaIsNil(s.Val) || ssaIsNil(s.Addr) {
		e.w(moxierun.Lit("  ; store with nil val/addr\n"))
		return
	}
	valType := []byte(e.llvmType((s.Val).SSAType()))
	_ = valType
	val := []byte(e.operand(s.Val))
	_ = val
	if load := (*SSAUnOp)(asSSAUnOp(s.Val)); load != nil && (load != nil && load.Op == OpMul) {
		if g := (*SSAGlobal)(asSSAGlobal(load.X)); g != nil {
			valType = []byte(e.resolveGlobalDeclType(g))
		}
	}
	isStoreAlloc := (*SSAAlloc)(asSSAAlloc(s.Val)) != nil
	_ = isStoreAlloc
	isStoreIA := (*SSAIndexAddr)(asSSAIndexAddr(s.Val)) != nil
	_ = isStoreIA
	if !isStoreAlloc && !isStoreIA {
		if at, ok := e.allocTypes.get(s.Val); ok && !moxierun.BytesEqual([]byte(at), []byte(valType)) {
			bothScalar := int32(len(valType)) > 0 && valType[0] == 'i' && int32(len(at)) > 0 && at[0] == 'i'
			_ = bothScalar
			if !bothScalar {
				valType = []byte(at)
				if moxierun.BytesEqual([]byte(val), moxierun.Lit("null")) && !moxierun.BytesEqual([]byte(valType), moxierun.Lit("ptr")) {
					val = moxierun.Lit("zeroinitializer")
				}
			} else if irParseIntWidth([]byte(at)) > irParseIntWidth([]byte(valType)) {
				valType = []byte(at)
			}
		}
	}
	if int32(len(valType)) > 0 && (valType[0] == '[' || valType[0] == '{') {
		if addrAt, ok := e.allocTypes.get(s.Addr); ok && !moxierun.BytesEqual([]byte(addrAt), []byte(valType)) {
			if int32(len(valType)) >= int32(len(addrAt)) || (valType[0] == '[' && addrAt[0] == '{') {
				e.allocTypes.set(s.Addr, []byte(valType))
			}
		}
	}
	if moxierun.BytesEqual([]byte(valType), moxierun.Lit("void")) {
		if at, ok := e.allocTypes.get(s.Addr); ok && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) {
			valType = []byte(at)
			if moxierun.BytesEqual([]byte(val), moxierun.Lit("null")) && !moxierun.BytesEqual([]byte(valType), moxierun.Lit("ptr")) {
				val = moxierun.Lit("zeroinitializer")
			}
		}
	} else if moxierun.BytesEqual([]byte(valType), moxierun.Lit("ptr")) {
		if uop := (*SSAUnOp)(asSSAUnOp(s.Val)); uop != nil && (uop != nil && uop.Op == OpMul) {
			if at, ok2 := e.allocTypes.get(s.Addr); ok2 && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) {
				valType = []byte(at)
				if moxierun.BytesEqual([]byte(val), moxierun.Lit("null")) && !moxierun.BytesEqual([]byte(valType), moxierun.Lit("ptr")) {
					val = moxierun.Lit("zeroinitializer")
				}
			}
		}
	}
	if moxierun.BytesEqual([]byte(valType), moxierun.Lit("void")) {
		if (*SSAFreeVar)(asSSAFreeVar(s.Addr)) != nil {
			valType = []byte(e.llvmType((s.Addr).SSAType()))
		} else if p := types.AsPointer(types.SafeUnderlying((s.Addr).SSAType())); p != nil {
			valType = []byte(e.llvmType(p.Base))
		}
		if moxierun.BytesEqual([]byte(valType), moxierun.Lit("void")) {
			valType = moxierun.Lit("ptr")
		}
		if moxierun.BytesEqual([]byte(val), moxierun.Lit("null")) && !moxierun.BytesEqual([]byte(valType), moxierun.Lit("ptr")) {
			val = moxierun.Lit("zeroinitializer")
		}
	}
	addr := []byte(e.operand(s.Addr))
	_ = addr
	if at, ok := e.allocTypes.get(s.Addr); ok && (moxierun.BytesEqual([]byte(at), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(at), moxierun.Lit("float"))) && int32(len(valType)) > 0 && valType[0] == 'i' {
		if isConstOperand([]byte(val)) {
			val = []byte(ensureFloatLit([]byte(val)))
		} else {
			e.nextReg++
			conv := moxierun.Concat(moxierun.Lit("%si2f"), []byte(irItoa(e.nextReg)))
			_ = conv
			e.w(moxierun.Lit("  "))
			e.w(conv)
			e.w(moxierun.Lit(" = sitofp "))
			e.w([]byte(valType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(" to "))
			e.w([]byte(at))
			e.w(moxierun.Lit("\n"))
			val = conv
		}
		valType = []byte(at)
	}
	if at, ok2 := e.allocTypes.get(s.Addr); ok2 && int32(len(at)) > 0 && at[0] == '{' && int32(len(valType)) > 0 && valType[0] == 'i' {
		if moxierun.BytesEqual([]byte(val), moxierun.Lit("0")) || moxierun.BytesEqual([]byte(val), moxierun.Lit("zeroinitializer")) {
			val = moxierun.Lit("zeroinitializer")
			valType = []byte(at)
		}
	}
	if at, ok2 := e.allocTypes.get(s.Addr); ok2 && int32(len(at)) > 0 && at[0] == 'i' && int32(len(valType)) > 0 && valType[0] == '{' {
		valType = []byte(at)
		val = moxierun.Lit("zeroinitializer")
	}
	if p := types.AsPointer(types.SafeUnderlying((s.Addr).SSAType())); p != nil {
		elemT := []byte(e.llvmType(p.Base))
		_ = elemT
		if int32(len(elemT)) > 1 && elemT[0] == 'i' && int32(len(valType)) > 1 && valType[0] == 'i' && !moxierun.BytesEqual([]byte(elemT), []byte(valType)) {
			vw := irParseIntWidth([]byte(valType))
			_ = vw
			ew := irParseIntWidth([]byte(elemT))
			_ = ew
			if ew > 0 && vw > ew {
				e.nextReg++
				trunc := moxierun.Concat(moxierun.Lit("%tr"), []byte(irItoa(e.nextReg)))
				_ = trunc
				e.w(moxierun.Lit("  "))
				e.w(trunc)
				e.w(moxierun.Lit(" = trunc "))
				e.w([]byte(valType))
				e.w(moxierun.Lit(" "))
				e.w([]byte(val))
				e.w(moxierun.Lit(" to "))
				e.w([]byte(elemT))
				e.w(moxierun.Lit("\n"))
				val = trunc
				valType = []byte(elemT)
			} else if ew > 0 && vw > 0 && vw < ew {
				if c := (*SSAConst)(asSSAConst(s.Val)); c != nil {
					if ci := types.AsConstInt(c.val); ci != nil {
						val = []byte(irItoa64(ci.V))
						valType = []byte(elemT)
					} else {
						valType = []byte(elemT)
					}
				} else {
					e.nextReg++
					ext := moxierun.Concat(moxierun.Lit("%se"), []byte(irItoa(e.nextReg)))
					_ = ext

					extOp := moxierun.Lit("sext")
					_ = extOp
					if b := types.AsBasic(types.SafeUnderlying((s.Val).SSAType())); b != nil && (b.Info&types.IsUnsigned != 0) {
						extOp = moxierun.Lit("zext")
					}
					e.w(moxierun.Lit("  "))
					e.w(ext)
					e.w(moxierun.Lit(" = "))
					e.w(extOp)
					e.w(moxierun.Lit(" "))
					e.w([]byte(valType))
					e.w(moxierun.Lit("  "))
					e.w([]byte(val))
					e.w(moxierun.Lit(" to "))
					e.w([]byte(elemT))
					e.w(moxierun.Lit("\n"))
					val = ext
					valType = []byte(elemT)
				}
			}
		}
	}

	if moxierun.BytesEqual([]byte(val), moxierun.Lit("zeroinitializer")) && int32(len(valType)) > 0 && (valType[0] == '{' || valType[0] == '[') {
		e.emitZeroInit([]byte(addr), []byte(valType))
		return
	}
	e.w(moxierun.Lit("  store "))
	e.w([]byte(valType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(addr))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitPhi(p *SSAPhi) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitPhi called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(p))))
	_ = reg
	typ := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(p)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = typ
	blk := e.currentEmitBlock
	_ = blk
	if blk == nil {
		return
	}

	ops := make([][]byte, int32(len(p.Edges)), int32(len(p.Edges)))
	_ = ops
	widen := false
	_ = widen
	if moxierun.BytesEqual([]byte(typ), moxierun.Lit("i1")) {
		for __moxie_i, edge := range p.Edges {
			_ = __moxie_i
			_ = edge
			var i int32 = int32(__moxie_i)
			_ = i
			ops[i] = e.operand(edge)
			if !widen && int32(len(ops[i])) > 0 && ops[i][0] == '%' {
				if rt, ok := e.regTypes.get2([]byte(ops[i])); ok && moxierun.BytesEqual([]byte(rt), moxierun.Lit("i32")) {
					widen = true
				}
			}
		}
	}
	if !widen {

		for __moxie_i, edge := range p.Edges {
			_ = __moxie_i
			_ = edge
			var i int32 = int32(__moxie_i)
			_ = i
			if int32(len(ops[i])) == 0 {
				ops[i] = e.operand(edge)
			}
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = phi "))
		e.w([]byte(typ))
		e.w(moxierun.Lit(" "))
		for __moxie_i, op := range ops {
			_ = __moxie_i
			_ = op
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w(moxierun.Lit("["))
			e.w([]byte(op))
			e.w(moxierun.Lit(", "))
			e.emitPhiPred(blk, i)
			e.w(moxierun.Lit("]"))
		}
		e.w(moxierun.Lit("\n"))
		return
	}

	rawReg := []byte(e.nextReg2(moxierun.Lit("phw")))
	_ = rawReg
	e.w(moxierun.Lit("  "))
	e.w([]byte(rawReg))
	e.w(moxierun.Lit(" = phi i32 "))
	for __moxie_i, op := range ops {
		_ = __moxie_i
		_ = op
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w(moxierun.Lit("["))
		if moxierun.BytesEqual([]byte(op), moxierun.Lit("false")) {
			op = moxierun.Lit("0")
		}
		if moxierun.BytesEqual([]byte(op), moxierun.Lit("true")) {
			op = moxierun.Lit("1")
		}
		e.w([]byte(op))
		e.w(moxierun.Lit(", "))
		e.emitPhiPred(blk, i)
		e.w(moxierun.Lit("]"))
	}
	e.w(moxierun.Lit("\n"))
	growPhiTruncs(&e.pendingPhiTruncs, phiTrunc{[]byte(rawReg), []byte(reg), moxierun.Lit("i32"), moxierun.Lit("i1")})
}

func (e *irEmitter) emitPhiPred(blk *SSABasicBlock, i int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitPhiPred called on nil"))
	}
	if i < int32(len(blk.Preds)) {
		pred := blk.Preds[i]
		_ = pred
		if pred != nil {
			if exitLbl, ok := e.blockExitLabel.get(pred.Index); ok {
				e.w([]byte(exitLbl))
			} else {
				e.w([]byte(e.blockLabel(pred)))
			}
			return
		}
	}
	e.w(moxierun.Lit("%unknown"))
}

func (e *irEmitter) flushPhiTruncs() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).flushPhiTruncs called on nil"))
	}
	for _, pt := range e.pendingPhiTruncs {
		_ = pt
		e.w(moxierun.Lit("  "))
		e.w([]byte(pt.dstReg))
		e.w(moxierun.Lit(" = trunc "))
		e.w([]byte(pt.from))
		e.w(moxierun.Lit(" "))
		e.w([]byte(pt.rawReg))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(pt.to))
		e.w(moxierun.Lit("\n"))
	}
	e.pendingPhiTruncs = moxierun.Resize(e.pendingPhiTruncs, 0)
}

func (e *irEmitter) returnOperand(res SSAValue, expectType []byte) (val []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).returnOperand called on nil"))
	}
	e.site = moxierun.Lit("returnOperand")
	if res.SSAType() == nil {

		fatal(moxierun.ConcatN([][]byte{moxierun.Lit("return operand has no type in "), []byte(e.curFunc.name), moxierun.Lit(" (pkg "), []byte(cctx.curPkgPath), moxierun.Lit(", value kind "), []byte(simpleItoa(ssaKind(res))), moxierun.Lit(", name "), []byte(ssaNameOf(res)), moxierun.Lit(")")}))
	}
	typ := []byte(e.llvmType((res).SSAType()))
	_ = typ
	val = []byte(e.operand(res))
	if moxierun.BytesEqual([]byte(typ), moxierun.Lit("void")) {
		typ = []byte(expectType)
	}
	if moxierun.BytesEqual([]byte(expectType), moxierun.Lit("void")) {
		expectType = []byte(typ)
	}
	if moxierun.BytesEqual([]byte(val), moxierun.Lit("null")) && !moxierun.BytesEqual([]byte(expectType), moxierun.Lit("ptr")) {
		return moxierun.Lit("zeroinitializer")
	}
	val = []byte(e.coerceInt([]byte(val), []byte(typ), []byte(expectType), e.isUnsignedType((res).SSAType())))
	if !moxierun.BytesEqual([]byte(typ), []byte(expectType)) && !moxierun.BytesEqual([]byte(val), moxierun.Lit("zeroinitializer")) {
		if moxierun.BytesEqual([]byte(expectType), moxierun.Lit("ptr")) && e.intBits([]byte(typ)) > 0 {
			e.nextReg++
			rc := moxierun.Concat(moxierun.Lit("%rc"), []byte(irItoa(e.nextReg)))
			_ = rc
			e.w(moxierun.Lit("  "))
			e.w(rc)
			e.w(moxierun.Lit(" = inttoptr "))
			e.w([]byte(typ))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(" to ptr\n"))
			return []byte(rc)
		}
		if moxierun.BytesEqual([]byte(typ), moxierun.Lit("ptr")) && e.intBits([]byte(expectType)) > 0 {
			e.nextReg++
			rc := moxierun.Concat(moxierun.Lit("%rc"), []byte(irItoa(e.nextReg)))
			_ = rc
			e.w(moxierun.Lit("  "))
			e.w(rc)
			e.w(moxierun.Lit(" = ptrtoint ptr "))
			e.w([]byte(val))
			e.w(moxierun.Lit(" to "))
			e.w([]byte(expectType))
			e.w(moxierun.Lit("\n"))
			return []byte(rc)
		}
		if !(e.intBits([]byte(typ)) > 0 && e.intBits([]byte(expectType)) > 0) {
			return moxierun.Lit("zeroinitializer")
		}
	}
	return []byte(val)
}

func (e *irEmitter) bindSpawnClosed(a *SSAAlloc) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).bindSpawnClosed called on nil"))
	}
	f := e.curFunc
	_ = f
	if f == nil || !isSpawnTargetSig(f.Signature) || int32(len(f.NamedResults)) == 0 {
		return
	}
	if f.NamedResults[0] != a {
		return
	}
	reg := []byte(e.nextReg2(moxierun.Lit("brk")))
	_ = reg
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = call ptr @runtime.ClosedBreakerChan(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.ClosedBreakerChan"), moxierun.Lit("ptr"), moxierun.Lit(""))
	as := []byte(e.nextReg2(moxierun.Lit("brk")))
	_ = as
	e.w(moxierun.Lit("  "))
	e.w([]byte(as))
	e.w(moxierun.Lit(" = call ptr @runtime.AssertBreaker(ptr "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.AssertBreaker"), moxierun.Lit("ptr"), moxierun.Lit("ptr"))
	e.w(moxierun.Lit("  store ptr "))
	e.w([]byte(as))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(e.regName(ssaMake(unsafe.Pointer(a)))))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitReturn(r *SSAReturn) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitReturn called on nil"))
	}
	e.site = moxierun.Lit("emitReturn")
	isRecoverBlock := e.curFunc.Recover != nil && e.currentEmitBlock == e.curFunc.Recover
	_ = isRecoverBlock

	e.deferCheckpointOn = false

	savedIntoResults := false
	_ = savedIntoResults
	if int32(len(e.curFunc.NamedResults)) > 0 && !isRecoverBlock && int32(len(r.Results)) == int32(len(e.curFunc.NamedResults)) {
		for __moxie_i, res := range r.Results {
			_ = __moxie_i
			_ = res
			var i int32 = int32(__moxie_i)
			_ = i
			nr := e.curFunc.NamedResults[i]
			_ = nr
			nrt := []byte(e.namedResultType(nr))
			_ = nrt
			val := []byte(e.returnOperand(res, []byte(nrt)))
			_ = val
			e.w(moxierun.Lit("  store "))
			e.w([]byte(nrt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(e.regName(ssaMake(unsafe.Pointer(nr)))))
			e.w(moxierun.Lit("\n"))
		}
		savedIntoResults = true
	}
	if int32(len(e.deferList)) > 0 && !isRecoverBlock {
		e.emitRunDefers()
	}
	if int32(len(e.deferFrame)) != 0 {
		e.w(moxierun.Lit("  call void @runtime.destroyDeferFrame(ptr "))
		e.w([]byte(e.deferFrame))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.destroyDeferFrame"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	}
	if e.initArenaNum != 0 {

		e.w(moxierun.Lit("  call void @runtime.InitArenaRestore(ptr %init_arena"))
		e.w([]byte(irItoa(e.initArenaNum)))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.InitArenaRestore"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	}
	frt := []byte(e.funcRetType(e.curFunc))
	_ = frt
	if int32(len(r.Results)) == 0 || savedIntoResults {
		rt := []byte(e.funcRetType(e.curFunc))
		_ = rt
		if moxierun.BytesEqual([]byte(rt), moxierun.Lit("void")) {

			e.emitRetWithCodec(moxierun.Lit("void"), moxierun.Lit(""))
		} else if int32(len(e.curFunc.NamedResults)) > 0 && !isRecoverBlock {
			if int32(len(e.curFunc.NamedResults)) == 1 {
				nr := e.curFunc.NamedResults[0]
				_ = nr
				nrt := []byte(e.namedResultType(nr))
				_ = nrt
				e.nextReg++
				tmp := moxierun.Concat(moxierun.Lit("%nr"), []byte(irItoa(e.nextReg)))
				_ = tmp
				e.w(moxierun.Lit("  "))
				e.w(tmp)
				e.w(moxierun.Lit(" = load "))
				e.w([]byte(nrt))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(e.regName(ssaMake(unsafe.Pointer(nr)))))
				e.w(moxierun.Lit("\n"))
				if int32(len(e.sretType)) != 0 {
					e.w(moxierun.Lit("  store "))
					e.w([]byte(nrt))
					e.w(moxierun.Lit(" "))
					e.w(tmp)
					e.w(moxierun.Lit(", ptr %retval\n"))
					e.w(moxierun.Lit("  ret void\n"))
				} else {
					e.emitRetWithCodec([]byte(nrt), tmp)
				}
			} else {
				aggRT := []byte(rt)
				_ = aggRT
				e.nextReg++
				agg := moxierun.Concat(moxierun.Lit("%nr"), []byte(irItoa(e.nextReg)))
				_ = agg
				e.w(moxierun.Lit("  "))
				e.w(agg)
				e.w(moxierun.Lit(" = alloca "))
				e.w([]byte(aggRT))
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w([]byte(aggRT))
				e.w(moxierun.Lit(" zeroinitializer, ptr "))
				e.w(agg)
				e.w(moxierun.Lit("\n"))
				for __moxie_i, nr := range e.curFunc.NamedResults {
					_ = __moxie_i
					_ = nr
					var i int32 = int32(__moxie_i)
					_ = i
					nrt := []byte(e.namedResultType(nr))
					_ = nrt
					e.nextReg++
					tmp := moxierun.Concat(moxierun.Lit("%nr"), []byte(irItoa(e.nextReg)))
					_ = tmp
					e.w(moxierun.Lit("  "))
					e.w(tmp)
					e.w(moxierun.Lit(" = load "))
					e.w([]byte(nrt))
					e.w(moxierun.Lit(", ptr "))
					e.w([]byte(e.regName(ssaMake(unsafe.Pointer(nr)))))
					e.w(moxierun.Lit("\n"))
					e.nextReg++
					gep := moxierun.Concat(moxierun.Lit("%nr"), []byte(irItoa(e.nextReg)))
					_ = gep
					e.w(moxierun.Lit("  "))
					e.w(gep)
					e.w(moxierun.Lit(" = getelementptr "))
					e.w([]byte(aggRT))
					e.w(moxierun.Lit(", ptr "))
					e.w(agg)
					e.w(moxierun.Lit(", i32 0, i32 "))
					e.w([]byte(irItoa(i)))
					e.w(moxierun.Lit("\n"))
					e.w(moxierun.Lit("  store "))
					e.w([]byte(nrt))
					e.w(moxierun.Lit(" "))
					e.w(tmp)
					e.w(moxierun.Lit(", ptr "))
					e.w(gep)
					e.w(moxierun.Lit("\n"))
				}
				e.nextReg++
				rv := moxierun.Concat(moxierun.Lit("%nr"), []byte(irItoa(e.nextReg)))
				_ = rv
				e.w(moxierun.Lit("  "))
				e.w(rv)
				e.w(moxierun.Lit(" = load "))
				e.w([]byte(aggRT))
				e.w(moxierun.Lit(", ptr "))
				e.w(agg)
				e.w(moxierun.Lit("\n"))
				if int32(len(e.sretType)) != 0 {
					e.w(moxierun.Lit("  store "))
					e.w([]byte(aggRT))
					e.w(moxierun.Lit(" "))
					e.w(rv)
					e.w(moxierun.Lit(", ptr %retval\n"))
					e.w(moxierun.Lit("  ret void\n"))
				} else {
					e.emitRetWithCodec([]byte(aggRT), rv)
				}
			}
		} else {

			e.emitArenaExit()
			if int32(len(e.sretType)) != 0 {
				e.w(moxierun.Lit("  store "))
				e.w([]byte(rt))
				e.w(moxierun.Lit(" zeroinitializer, ptr %retval\n"))
				e.w(moxierun.Lit("  ret void\n"))
			} else {
				e.w(moxierun.Lit("  ret "))
				e.w([]byte(rt))
				e.w(moxierun.Lit(" zeroinitializer\n"))
			}
		}
		return
	}
	sig := e.curFunc.Signature
	_ = sig
	if int32(len(r.Results)) == 1 {
		if rv0 := r.Results[0]; rv0.SSAType() == nil {

			fatal(moxierun.ConcatN([][]byte{moxierun.Lit("return value has no type in "), []byte(e.curFunc.name), moxierun.Lit(" (pkg "), []byte(cctx.curPkgPath), moxierun.Lit(", value kind "), []byte(simpleItoa(ssaKind(rv0))), moxierun.Lit(", name "), []byte(ssaNameOf(rv0)), moxierun.Lit(", results declared "), []byte(simpleItoa(int32(e.curFunc.Signature.Results.Len()))), moxierun.Lit(")")}))
		}
		e.site = moxierun.Lit("return:A-typ")
		typ := []byte(e.llvmType((r.Results[0]).SSAType()))
		_ = typ
		e.site = moxierun.Lit("return:B-operand")
		val := []byte(e.operand(r.Results[0]))
		_ = val
		expectType := []byte(typ)
		_ = expectType
		if sig != nil && sig.Results != nil && sig.Results.Len() == 1 {
			e.site = moxierun.Lit("return:C-expect")
			expectType = []byte(e.llvmType(sig.Results.At(0).Typ))
		}
		e.site = moxierun.Lit("return:D-frt")
		if moxierun.BytesEqual([]byte(typ), moxierun.Lit("void")) {
			typ = []byte(frt)
		}
		if moxierun.BytesEqual([]byte(expectType), moxierun.Lit("void")) {
			expectType = []byte(frt)
		}
		if moxierun.BytesEqual([]byte(val), moxierun.Lit("null")) && !moxierun.BytesEqual([]byte(expectType), moxierun.Lit("ptr")) {
			val = moxierun.Lit("zeroinitializer")
		} else {
			val = []byte(e.coerceInt([]byte(val), []byte(typ), []byte(expectType), e.isUnsignedType((r.Results[0]).SSAType())))
		}
		if !moxierun.BytesEqual([]byte(typ), []byte(expectType)) && !moxierun.BytesEqual([]byte(val), moxierun.Lit("zeroinitializer")) {
			if moxierun.BytesEqual([]byte(expectType), moxierun.Lit("ptr")) && e.intBits([]byte(typ)) > 0 {
				e.nextReg++
				rc := moxierun.Concat(moxierun.Lit("%rc"), []byte(irItoa(e.nextReg)))
				_ = rc
				e.w(moxierun.Lit("  "))
				e.w(rc)
				e.w(moxierun.Lit(" = inttoptr "))
				e.w([]byte(typ))
				e.w(moxierun.Lit(" "))
				e.w([]byte(val))
				e.w(moxierun.Lit(" to ptr\n"))
				val = rc
				typ = moxierun.Lit("ptr")
			} else if moxierun.BytesEqual([]byte(typ), moxierun.Lit("ptr")) && e.intBits([]byte(expectType)) > 0 {
				e.nextReg++
				rc := moxierun.Concat(moxierun.Lit("%rc"), []byte(irItoa(e.nextReg)))
				_ = rc
				e.w(moxierun.Lit("  "))
				e.w(rc)
				e.w(moxierun.Lit(" = ptrtoint ptr "))
				e.w([]byte(val))
				e.w(moxierun.Lit(" to "))
				e.w([]byte(expectType))
				e.w(moxierun.Lit("\n"))
				val = rc
				typ = []byte(expectType)
			}

			if !moxierun.BytesEqual([]byte(typ), []byte(expectType)) && !(e.intBits([]byte(typ)) > 0 && e.intBits([]byte(expectType)) > 0) {
				val = moxierun.Lit("zeroinitializer")
			}
		}
		if int32(len(e.sretType)) != 0 {
			e.w(moxierun.Lit("  store "))
			e.w([]byte(expectType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr %retval\n"))
			e.w(moxierun.Lit("  ret void\n"))
		} else {
			e.emitRetWithCodec([]byte(expectType), []byte(val))
		}
		return
	}
	var expectTypes strlist
	_ = expectTypes
	if sig != nil && sig.Results != nil {
		for i := int32(0); i < sig.Results.Len(); i++ {
			expectTypes.add([]byte(e.resolveResultType(sig.Results.At(i).Typ)))
		}
	}
	rtSegs := strlist{moxierun.Lit("{")}
	_ = rtSegs
	for i := int32(0); i < int32(len(r.Results)); i++ {
		res := r.Results[i]
		_ = res
		if i > 0 {
			rtSegs.add(moxierun.Lit(", "))
		}
		if i < int32(len(expectTypes)) {
			rtSegs.add([]byte(expectTypes[i]))
		} else {
			rtSegs.add([]byte(e.llvmType((res).SSAType())))
		}
	}
	rtSegs.add(moxierun.Lit("}"))
	retType := []byte(joinStrs(rtSegs))
	_ = retType
	prev := moxierun.Lit("undef")
	_ = prev
	for i := int32(0); i < int32(len(r.Results)); i++ {
		res := r.Results[i]
		_ = res
		valType := []byte(e.llvmType((res).SSAType()))
		_ = valType
		valOp := []byte(e.operand(res))
		_ = valOp
		elemType := []byte(valType)
		_ = elemType
		if i < int32(len(expectTypes)) {
			elemType = []byte(expectTypes[i])
			if !moxierun.BytesEqual([]byte(valType), []byte(elemType)) && int32(len(valType)) > 0 && valType[0] == '{' {
				e.nextReg++
				ex := moxierun.Concat(moxierun.Lit("%rv"), []byte(irItoa(e.nextReg)))
				_ = ex
				e.w(moxierun.Lit("  "))
				e.w(ex)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(valType))
				e.w(moxierun.Lit(" "))
				e.w([]byte(valOp))
				e.w(moxierun.Lit(", 0\n"))
				valOp = ex
				valType = []byte(elemType)
			}
			if moxierun.BytesEqual([]byte(valType), moxierun.Lit("ptr")) && int32(len(elemType)) > 0 && elemType[0] == '{' {
				e.nextReg++
				ld := moxierun.Concat(moxierun.Lit("%rv"), []byte(irItoa(e.nextReg)))
				_ = ld
				e.w(moxierun.Lit("  "))
				e.w(ld)
				e.w(moxierun.Lit(" = load "))
				e.w([]byte(elemType))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(valOp))
				e.w(moxierun.Lit("\n"))
				valOp = ld
				valType = []byte(elemType)
			}
			if moxierun.BytesEqual([]byte(valOp), moxierun.Lit("null")) && !moxierun.BytesEqual([]byte(elemType), moxierun.Lit("ptr")) {
				valOp = moxierun.Lit("zeroinitializer")
			} else if (moxierun.BytesEqual([]byte(elemType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("float"))) && isConstOperand([]byte(valOp)) {
				valOp = []byte(ensureFloatLit([]byte(valOp)))
			} else if (moxierun.BytesEqual([]byte(elemType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("float"))) && e.intBits([]byte(valType)) > 0 {
				valOp = []byte(e.intToFloat([]byte(valOp), []byte(valType), []byte(elemType)))
			} else {
				valOp = []byte(e.coerceInt([]byte(valOp), []byte(valType), []byte(elemType), e.isUnsignedType((res).SSAType())))
			}
			if moxierun.BytesEqual([]byte(valType), moxierun.Lit("double")) && moxierun.BytesEqual([]byte(elemType), moxierun.Lit("float")) {
				e.nextReg++
				rc := moxierun.Concat(moxierun.Lit("%rc"), []byte(irItoa(e.nextReg)))
				_ = rc
				e.w(moxierun.Lit("  "))
				e.w(rc)
				e.w(moxierun.Lit(" = fptrunc double "))
				e.w([]byte(valOp))
				e.w(moxierun.Lit(" to float\n"))
				valOp = rc
			} else if moxierun.BytesEqual([]byte(valType), moxierun.Lit("float")) && moxierun.BytesEqual([]byte(elemType), moxierun.Lit("double")) {
				e.nextReg++
				rc := moxierun.Concat(moxierun.Lit("%rc"), []byte(irItoa(e.nextReg)))
				_ = rc
				e.w(moxierun.Lit("  "))
				e.w(rc)
				e.w(moxierun.Lit(" = fpext float "))
				e.w([]byte(valOp))
				e.w(moxierun.Lit(" to double\n"))
				valOp = rc
			}
		}
		e.nextReg++
		cur := moxierun.Concat(moxierun.Lit("%rv"), []byte(irItoa(e.nextReg)))
		_ = cur
		e.w(moxierun.Lit("  "))
		e.w(cur)
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(retType))
		e.w(moxierun.Lit(" "))
		e.w(prev)
		e.w(moxierun.Lit(", "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(valOp))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		prev = cur
	}
	if int32(len(e.sretType)) != 0 {
		e.w(moxierun.Lit("  store "))
		e.w([]byte(retType))
		e.w(moxierun.Lit(" "))
		e.w(prev)
		e.w(moxierun.Lit(", ptr %retval\n"))
		e.w(moxierun.Lit("  ret void\n"))
	} else {
		e.emitRetWithCodec([]byte(retType), prev)
	}
}

func (e *irEmitter) emitJump(j *SSAJump) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitJump called on nil"))
	}
	blk := e.currentEmitBlock
	_ = blk
	if blk == nil {
		return
	}
	if int32(len(blk.Succs)) > 0 {
		target := blk.Succs[0]
		_ = target
		e.w(moxierun.Lit("  br label "))
		e.w([]byte(e.blockLabel(target)))
		e.w(moxierun.Lit("\n"))
	}
}

func (e *irEmitter) emitIf(i *SSAIf) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitIf called on nil"))
	}
	blk := e.currentEmitBlock
	_ = blk
	if ssaIsNil(i.Cond) {
		if int32(len(blk.Succs)) >= 2 {
			e.w(moxierun.Lit("  br label "))
			e.w([]byte(e.blockLabel(blk.Succs[1])))
			e.w(moxierun.Lit("\n"))
		} else {
			e.w(moxierun.Lit("  unreachable\n"))
		}
		return
	}
	cond := []byte(e.operand(i.Cond))
	_ = cond
	condType := []byte(e.llvmType((i.Cond).SSAType()))
	_ = condType
	if at, ok := e.allocTypes.get(i.Cond); ok {
		condType = []byte(at)
	}
	if bop := (*SSABinOp)(asSSABinOp(i.Cond)); bop != nil && (bop != nil && isComparisonOp(bop.Op)) {
		condType = moxierun.Lit("i1")
	}
	if !moxierun.BytesEqual([]byte(condType), moxierun.Lit("i1")) && int32(len(condType)) != 0 && !moxierun.BytesEqual([]byte(condType), moxierun.Lit("void")) {
		e.nextReg++
		truncReg := moxierun.Concat(moxierun.Lit("%ift"), []byte(irItoa(e.nextReg)))
		_ = truncReg
		if moxierun.BytesEqual([]byte(condType), moxierun.Lit("ptr")) {
			e.w(moxierun.Lit("  "))
			e.w(truncReg)
			e.w(moxierun.Lit(" = icmp ne ptr "))
			e.w([]byte(cond))
			e.w(moxierun.Lit(", null\n"))
		} else if moxierun.BytesEqual([]byte(condType), moxierun.Lit("{ptr, ptr}")) {

			e.nextReg++
			extReg := moxierun.Concat(moxierun.Lit("%ife"), []byte(irItoa(e.nextReg)))
			_ = extReg
			e.w(moxierun.Lit("  "))
			e.w(extReg)
			e.w(moxierun.Lit(" = extractvalue {ptr, ptr} "))
			e.w([]byte(cond))
			e.w(moxierun.Lit(", 1\n"))
			e.w(moxierun.Lit("  "))
			e.w(truncReg)
			e.w(moxierun.Lit(" = icmp ne ptr "))
			e.w(extReg)
			e.w(moxierun.Lit(", null\n"))
		} else if int32(len(condType)) > 0 && condType[0] == '{' {
			curType := []byte(condType)
			_ = curType
			curVal := []byte(cond)
			_ = curVal
			for int32(len(curType)) > 0 && curType[0] == '{' {
				e.nextReg++
				extReg := moxierun.Concat(moxierun.Lit("%ife"), []byte(irItoa(e.nextReg)))
				_ = extReg
				e.w(moxierun.Lit("  "))
				e.w(extReg)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(curType))
				e.w(moxierun.Lit(" "))
				e.w([]byte(curVal))
				e.w(moxierun.Lit(", 0\n"))
				curType = []byte(e.structField0Type([]byte(curType)))
				curVal = extReg
			}
			e.w(moxierun.Lit("  "))
			e.w(truncReg)
			e.w(moxierun.Lit(" = icmp ne ptr "))
			e.w([]byte(curVal))
			e.w(moxierun.Lit(", null\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w(truncReg)
			e.w(moxierun.Lit(" = trunc "))
			e.w([]byte(condType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(cond))
			e.w(moxierun.Lit(" to i1\n"))
		}
		cond = truncReg
	}
	if int32(len(blk.Succs)) >= 2 {
		e.w(moxierun.Lit("  br i1 "))
		e.w([]byte(cond))
		e.w(moxierun.Lit(", label "))
		e.w([]byte(e.blockLabel(blk.Succs[0])))
		e.w(moxierun.Lit(", label "))
		e.w([]byte(e.blockLabel(blk.Succs[1])))
		e.w(moxierun.Lit("\n"))
	}
}

func isRuneSlice(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	sl := types.AsSlice(types.SafeUnderlying(t))
	_ = sl
	isSl := sl != nil
	_ = isSl
	if !isSl {
		return false
	}
	b := types.AsBasic(types.SafeUnderlying(sl.Elem))
	_ = b
	isB := b != nil
	_ = isB
	return isB && b.Kind == types.Int32 && b.Info&types.IsInteger != 0
}

func (e *irEmitter) emitConvert(c *SSAConvert) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitConvert called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(c))))
	_ = reg
	srcType := []byte(e.llvmType((c.X).SSAType()))
	_ = srcType
	dstType := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(c)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = dstType
	val := []byte(e.operand(c.X))
	_ = val
	if !moxierun.BytesEqual([]byte(srcType), moxierun.Lit("ptr")) {
		resolved := []byte(e.resolvedType(c.X, []byte(srcType)))
		_ = resolved
		if !moxierun.BytesEqual([]byte(resolved), []byte(srcType)) {
			srcType = []byte(resolved)
		}
	}
	if moxierun.BytesEqual([]byte(srcType), moxierun.Lit("void")) || (c.X).SSAType() == nil {
		if moxierun.BytesEqual([]byte(dstType), moxierun.Lit("ptr")) {
			e.valName.set(ssaMake(unsafe.Pointer(c)), moxierun.Lit("null"))
		} else {
			e.valName.set(ssaMake(unsafe.Pointer(c)), moxierun.Lit("zeroinitializer"))
		}
		return
	}

	if isRuneSlice((c.X).SSAType()) && e.isStringLike(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(c)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()) {
		e.declareRuntime(moxierun.Lit("runtime.stringFromRunes"), []byte(e.sliceType()), []byte(e.sliceType()))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = call "))
		e.w([]byte(e.sliceType()))
		e.w(moxierun.Lit(" @runtime.stringFromRunes("))
		e.w([]byte(srcType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.setRegType(ssaMake(unsafe.Pointer(c)), []byte(reg), []byte(e.sliceType()))
		return
	}
	if e.isStringLike((c.X).SSAType()) && isRuneSlice(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(c)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()) {
		e.declareRuntime(moxierun.Lit("runtime.stringToRunes"), []byte(e.sliceType()), []byte(e.sliceType()))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = call "))
		e.w([]byte(e.sliceType()))
		e.w(moxierun.Lit(" @runtime.stringToRunes("))
		e.w([]byte(srcType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.setRegType(ssaMake(unsafe.Pointer(c)), []byte(reg), []byte(e.sliceType()))
		return
	}
	if moxierun.BytesEqual([]byte(srcType), []byte(dstType)) {
		e.valName.set(ssaMake(unsafe.Pointer(c)), []byte(val))
		e.allocTypes.set(ssaMake(unsafe.Pointer(c)), []byte(srcType))
		return
	}

	if k := (*SSAConst)(asSSAConst(c.X)); k != nil {
		if ci := types.AsConstInt(k.val); ci != nil {
			sb := e.intBits([]byte(srcType))
			_ = sb
			db := e.intBits([]byte(dstType))
			_ = db
			if sb > 0 && db > 0 {
				v := ci.V
				_ = v
				if db < 64 {
					v = v & ((int64(1) << uint32(db)) - 1)
				}
				e.valName.set(ssaMake(unsafe.Pointer(c)), []byte(irItoa64(v)))
				return
			}
		}
	}
	if moxierun.BytesEqual([]byte(dstType), []byte(e.ifaceType())) {
		dstIsIface := types.AsTCInterface(types.SafeUnderlying(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())) != nil
		_ = dstIsIface
		if dstIsIface {
			var valPtr []byte
			_ = valPtr
			if moxierun.BytesEqual([]byte(srcType), moxierun.Lit("ptr")) {
				valPtr = []byte(val)
			} else if e.isScalarType([]byte(srcType)) {
				ipt := []byte(e.intptrType())
				_ = ipt
				srcBits := e.intBits([]byte(srcType))
				_ = srcBits
				dstBits := e.intBits([]byte(ipt))
				_ = dstBits
				if srcBits > dstBits {

					sz := []byte(e.nextReg2(moxierun.Lit("cv")))
					_ = sz
					e.w(moxierun.Lit("  "))
					e.w([]byte(sz))
					e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
					e.w([]byte(srcType))
					e.w(moxierun.Lit(", ptr null, i32 1) to "))
					e.w([]byte(ipt))
					e.w(moxierun.Lit("\n"))
					valPtr = []byte(e.nextReg2(moxierun.Lit("cv")))
					e.w(moxierun.Lit("  "))
					e.w([]byte(valPtr))
					e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
					e.w([]byte(ipt))
					e.w(moxierun.Lit(" "))
					e.w([]byte(sz))
					e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
					e.w(moxierun.Lit("  store "))
					e.w([]byte(srcType))
					e.w(moxierun.Lit(" "))
					e.w([]byte(val))
					e.w(moxierun.Lit(", ptr "))
					e.w([]byte(valPtr))
					e.w(moxierun.Lit("\n"))
					e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
				} else {
					ext := []byte(e.nextReg2(moxierun.Lit("cv")))
					_ = ext
					if srcBits == dstBits {
						ext = []byte(val)
					} else {
						e.w(moxierun.Lit("  "))
						e.w([]byte(ext))
						e.w(moxierun.Lit(" = zext "))
						e.w([]byte(srcType))
						e.w(moxierun.Lit(" "))
						e.w([]byte(val))
						e.w(moxierun.Lit(" to "))
						e.w([]byte(ipt))
						e.w(moxierun.Lit("\n"))
					}
					valPtr = []byte(e.nextReg2(moxierun.Lit("cv")))
					e.w(moxierun.Lit("  "))
					e.w([]byte(valPtr))
					e.w(moxierun.Lit(" = inttoptr "))
					e.w([]byte(ipt))
					e.w(moxierun.Lit(" "))
					e.w([]byte(ext))
					e.w(moxierun.Lit(" to ptr\n"))
				}
			} else {
				ipt := []byte(e.intptrType())
				_ = ipt
				sz := []byte(e.nextReg2(moxierun.Lit("cv")))
				_ = sz
				e.w(moxierun.Lit("  "))
				e.w([]byte(sz))
				e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
				e.w([]byte(srcType))
				e.w(moxierun.Lit(", ptr null, i32 1) to "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit("\n"))
				valPtr = []byte(e.nextReg2(moxierun.Lit("cv")))
				e.w(moxierun.Lit("  "))
				e.w([]byte(valPtr))
				e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(sz))
				e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
				e.w(moxierun.Lit("  store "))
				e.w([]byte(srcType))
				e.w(moxierun.Lit(" "))
				e.w([]byte(val))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(valPtr))
				e.w(moxierun.Lit("\n"))
				e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
			}
			typeid := []byte(e.typeIDHash((c.X).SSAType()))
			_ = typeid
			t1 := []byte(e.nextReg2(moxierun.Lit("cv")))
			_ = t1
			e.w(moxierun.Lit("  "))
			e.w([]byte(t1))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" undef, "), []byte(e.intptrType()), moxierun.Lit(" ")}))
			e.w([]byte(typeid))
			e.w(moxierun.Lit(", 0\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
			e.w([]byte(t1))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit(", 1\n"))
			return
		}
	}
	srcIsInt := false
	_ = srcIsInt
	if b := types.AsBasic(types.SafeUnderlying((c.X).SSAType())); b != nil {
		srcIsInt = b.Info&types.IsInteger != 0
	}
	if !srcIsInt && int32(len(srcType)) > 0 && srcType[0] == 'i' {
		srcIsInt = true
	}
	if e.isStringLike(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(c)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()) && srcIsInt {
		if k := (*SSAConst)(asSSAConst(c.X)); k != nil {
			rv := int64(0)
			_ = rv
			if ci := types.AsConstInt(k.val); ci != nil {
				rv = ci.V
			}
			s := []byte(runeToUTF8(rune(rv)))
			_ = s
			idx := e.addStringConst([]byte(s))
			_ = idx
			ipt := []byte(e.intptrType())
			_ = ipt
			slen := []byte(irItoa64(int64(int32(len(s)))))
			_ = slen
			e.valName.set(ssaMake(unsafe.Pointer(c)), moxierun.ConcatN([][]byte{moxierun.Lit("{ ptr "), []byte(e.strConstGlobal(idx)), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(slen), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(slen), moxierun.Lit(" }")}))
			return
		}
		e.declareRuntime(moxierun.Lit("runtime.stringFromUnicode"), []byte(e.sliceType()), moxierun.Lit("i32"))
		srcVal := []byte(val)
		_ = srcVal
		if !moxierun.BytesEqual([]byte(srcType), moxierun.Lit("i32")) {
			e.nextReg++
			srcVal = moxierun.Concat(moxierun.Lit("%cv"), []byte(irItoa(e.nextReg)))
			if e.typeBits((c.X).SSAType()) < 32 {
				e.w(moxierun.Lit("  "))
				e.w([]byte(srcVal))
				e.w(moxierun.Lit(" = sext "))
				e.w([]byte(srcType))
				e.w(moxierun.Lit(" "))
				e.w([]byte(val))
				e.w(moxierun.Lit(" to i32\n"))
			} else if e.typeBits((c.X).SSAType()) > 32 {
				e.w(moxierun.Lit("  "))
				e.w([]byte(srcVal))
				e.w(moxierun.Lit(" = trunc "))
				e.w([]byte(srcType))
				e.w(moxierun.Lit(" "))
				e.w([]byte(val))
				e.w(moxierun.Lit(" to i32\n"))
			}
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = call "))
		e.w([]byte(e.sliceType()))
		e.w(moxierun.Lit(" @runtime.stringFromUnicode(i32 "))
		e.w([]byte(srcVal))
		e.w(moxierun.Lit(", ptr null)\n"))
		return
	}
	srcIsSlice := false
	_ = srcIsSlice
	if types.AsSlice(types.SafeUnderlying((c.X).SSAType())) != nil {
		srcIsSlice = true
	} else if e.isStringLike((c.X).SSAType()) {
		srcIsSlice = true
	} else if moxierun.BytesEqual([]byte(srcType), []byte(e.sliceType())) {
		srcIsSlice = true
	}
	if srcIsSlice {
		if types.AsArray(types.SafeUnderlying(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())) != nil {
			dp := []byte(e.nextReg2(moxierun.Lit("cv")))
			_ = dp
			e.w(moxierun.Lit("  "))
			e.w([]byte(dp))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(srcType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", 0\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(dstType))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(dp))
			e.w(moxierun.Lit("\n"))
			return
		}
	}
	op := []byte(e.conversionOp((c.X).SSAType(), func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(c)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = op

	if moxierun.BytesEqual([]byte(op), moxierun.Lit("sitofp")) && constIntUnsigned(c.X) {
		op = moxierun.Lit("uitofp")
	}
	srcBitsLLVM := e.intBits([]byte(srcType))
	_ = srcBitsLLVM
	dstBitsLLVM := e.intBits([]byte(dstType))
	_ = dstBitsLLVM
	if (moxierun.BytesEqual([]byte(op), moxierun.Lit("sext")) || moxierun.BytesEqual([]byte(op), moxierun.Lit("zext"))) && srcBitsLLVM > 0 && dstBitsLLVM > 0 && srcBitsLLVM > dstBitsLLVM {
		op = moxierun.Lit("trunc")
	} else if moxierun.BytesEqual([]byte(op), moxierun.Lit("trunc")) && srcBitsLLVM > 0 && dstBitsLLVM > 0 && srcBitsLLVM < dstBitsLLVM {
		op = moxierun.Lit("sext")
	}
	srcIsFloat := moxierun.BytesEqual([]byte(srcType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(srcType), moxierun.Lit("float"))
	_ = srcIsFloat
	dstIsFloat := moxierun.BytesEqual([]byte(dstType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(dstType), moxierun.Lit("float"))
	_ = dstIsFloat
	if moxierun.BytesEqual([]byte(op), moxierun.Lit("trunc")) && srcIsFloat && !dstIsFloat {
		op = moxierun.Lit("fptosi")
	} else if moxierun.BytesEqual([]byte(op), moxierun.Lit("trunc")) && !srcIsFloat && dstIsFloat {
		op = moxierun.Lit("sitofp")
	} else if (moxierun.BytesEqual([]byte(op), moxierun.Lit("sext")) || moxierun.BytesEqual([]byte(op), moxierun.Lit("zext"))) && !srcIsFloat && dstIsFloat {
		op = moxierun.Lit("sitofp")
	} else if (moxierun.BytesEqual([]byte(op), moxierun.Lit("sext")) || moxierun.BytesEqual([]byte(op), moxierun.Lit("zext"))) && srcIsFloat && !dstIsFloat {
		op = moxierun.Lit("fptosi")
	} else if moxierun.BytesEqual([]byte(op), moxierun.Lit("bitcast")) && srcIsFloat != dstIsFloat {
		if srcIsFloat {
			op = moxierun.Lit("fptosi")
		} else {
			op = moxierun.Lit("sitofp")
		}
	} else if (moxierun.BytesEqual([]byte(op), moxierun.Lit("sext")) || moxierun.BytesEqual([]byte(op), moxierun.Lit("zext")) || moxierun.BytesEqual([]byte(op), moxierun.Lit("trunc"))) && srcIsFloat && dstIsFloat {
		if e.intBits([]byte(srcType)) < e.intBits([]byte(dstType)) {
			op = moxierun.Lit("fpext")
		} else {
			op = moxierun.Lit("fptrunc")
		}
	}
	if moxierun.BytesEqual([]byte(op), moxierun.Lit("ptrtoint")) && e.intBits([]byte(dstType)) == 0 {
		if moxierun.BytesEqual([]byte(dstType), []byte(e.ifaceType())) {
			typeid := []byte(e.typeIDHash((c.X).SSAType()))
			_ = typeid
			t1 := []byte(e.nextReg2(moxierun.Lit("cv")))
			_ = t1
			e.w(moxierun.Lit("  "))
			e.w([]byte(t1))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" undef, "), []byte(e.intptrType()), moxierun.Lit(" ")}))
			e.w([]byte(typeid))
			e.w(moxierun.Lit(", 0\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
			e.w([]byte(t1))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", 1\n"))
		} else {
			e.valName.set(ssaMake(unsafe.Pointer(c)), moxierun.Lit("zeroinitializer"))
		}
		return
	}
	if moxierun.BytesEqual([]byte(op), moxierun.Lit("inttoptr")) && e.intBits([]byte(srcType)) == 0 {
		if moxierun.BytesEqual([]byte(srcType), []byte(e.ifaceType())) {
			e.nextReg++
			r := moxierun.Concat(moxierun.Lit("%cv"), []byte(irItoa(e.nextReg)))
			_ = r
			e.w(moxierun.Lit("  "))
			e.w(r)
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(srcType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", 1\n"))
			e.valName.set(ssaMake(unsafe.Pointer(c)), r)
		} else {
			e.valName.set(ssaMake(unsafe.Pointer(c)), moxierun.Lit("null"))
		}
		return
	}
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = "))
	e.w([]byte(op))
	e.w(moxierun.Lit(" "))
	e.w([]byte(srcType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(dstType))
	e.w(moxierun.Lit("\n"))
	if e.intBits([]byte(dstType)) > 0 || moxierun.BytesEqual([]byte(dstType), moxierun.Lit("ptr")) {
		e.setRegType(ssaMake(unsafe.Pointer(c)), []byte(reg), []byte(dstType))
	}
}

func (e *irEmitter) emitChangeType(c *SSAChangeType) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitChangeType called on nil"))
	}
	srcType := []byte(e.llvmType((c.X).SSAType()))
	_ = srcType
	dstType := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(c)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = dstType
	if at, ok := e.allocTypes.get(c.X); ok && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) {
		srcType = []byte(at)
	}
	if moxierun.BytesEqual([]byte(srcType), []byte(dstType)) || (moxierun.BytesEqual([]byte(srcType), moxierun.Lit("ptr")) && moxierun.BytesEqual([]byte(dstType), moxierun.Lit("ptr"))) {
		e.valName.set(ssaMake(unsafe.Pointer(c)), []byte(e.operand(c.X)))
		return
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(c))))
	_ = reg
	val := []byte(e.operand(c.X))
	_ = val
	e.nextReg++
	tmp := moxierun.Concat(moxierun.Lit("%ct"), []byte(irItoa(e.nextReg)))
	_ = tmp
	e.w(moxierun.Lit("  "))
	e.w(tmp)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(dstType))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(srcType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(", ptr "))
	e.w(tmp)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(dstType))
	e.w(moxierun.Lit(", ptr "))
	e.w(tmp)
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitTypeDescAddr(td *SSATypeDesc) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitTypeDescAddr called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(td))))
	_ = reg
	if td.t == nil {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = ptr null\n"))
		return
	}
	if types.AsTCInterface(td.t) == nil {
		e.collectTypeDesc(td.t)
	}
	tn := []byte(e.reflectTypeName(td.t))
	_ = tn
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = bitcast ptr "))
	e.w([]byte(irQuoteName([]byte(tn))))
	e.w(moxierun.Lit(" to ptr\n"))
}

func (e *irEmitter) resolveFieldAddrBase(f *SSAFieldAddr) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).resolveFieldAddrBase called on nil"))
	}
	baseType := []byte(e.llvmType((f.X).SSAType()))
	_ = baseType
	if p := types.AsPointer(types.SafeUnderlying((f.X).SSAType())); p != nil && (p.Base != nil) {
		elem := p.Base
		_ = elem
		if p2 := types.AsPointer(types.SafeUnderlying(elem)); p2 != nil && (p2.Base != nil) {
			baseType = []byte(e.llvmType(p2.Base))
		} else {
			baseType = []byte(e.llvmType(elem))
		}
	}
	if at, ok := e.allocTypes.get(f.X); ok && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) {
		baseType = []byte(at)
	}
	return []byte(baseType)
}

func (e *irEmitter) failNilOperandEmit(what []byte, node SSAValue) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).failNilOperandEmit called on nil"))
	}
	m := moxierun.Lit("?")
	_ = m
	if e.curFunc != nil {
		m = []byte(e.curFunc.name)
	}
	n := moxierun.Lit("?")
	_ = n
	if !ssaIsNil(node) {
		n = []byte((node).SSAName())
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("EMIT nil operand: member="), []byte(m), moxierun.Lit(" node="), []byte(n), moxierun.Lit(" site="), []byte(what), moxierun.Lit("\n")}))
	moxierun.Fatal(moxierun.ConcatN([][]byte{moxierun.Lit("nil SSA operand in "), []byte(m), moxierun.Lit(" at "), []byte(what)}))
}

func (e *irEmitter) emitFieldAddr(f *SSAFieldAddr) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitFieldAddr called on nil"))
	}

	if ssaIsNil(f.X) {
		e.failNilOperandEmit(moxierun.Lit("fieldaddr.X"), ssaMake(unsafe.Pointer(f)))
	}
	if uop := (*SSAUnOp)(asSSAUnOp(f.X)); uop != nil && (uop != nil && uop != nil && ssaIsNil(uop.X)) {
		e.failNilOperandEmit(moxierun.Lit("fieldaddr.X.unop.X"), ssaMake(unsafe.Pointer(f)))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(f))))
	_ = reg
	baseType := []byte(e.resolveFieldAddrBase(f))
	_ = baseType
	base := []byte(e.operand(f.X))
	_ = base
	if uop := (*SSAUnOp)(asSSAUnOp(f.X)); uop != nil {
		isFreeVar := (*SSAFreeVar)(asSSAFreeVar(uop.X)) != nil
		_ = isFreeVar
		addrType := []byte(e.llvmType((uop.X).SSAType()))
		_ = addrType
		useSource := false
		_ = useSource
		if p := types.AsPointer(types.SafeUnderlying((uop.X).SSAType())); p != nil && (p.Base != nil) {
			elem := p.Base
			_ = elem
			if types.AsPointer(types.SafeUnderlying(elem)) != nil {

			} else {
				baseType = []byte(e.llvmType(elem))
				useSource = true
			}
		}
		if useSource && !isFreeVar && moxierun.BytesEqual([]byte(addrType), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(baseType), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(baseType), moxierun.Lit("void")) {
			base = []byte(e.operand(uop.X))
		}
	}
	if moxierun.BytesEqual([]byte(baseType), moxierun.Lit("ptr")) || moxierun.BytesEqual([]byte(baseType), moxierun.Lit("void")) {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = getelementptr inbounds i8, ptr "))
		e.w([]byte(base))
		e.w(moxierun.Lit(", i32 0\n"))
		return
	}
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w([]byte(baseType))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(base))
	e.w(moxierun.Lit(", i32 0, i32 "))
	e.w([]byte(irItoa(f.Field)))
	e.w(moxierun.Lit("\n"))
}

func markAddressAccess(v SSAValue) {
	if a := (*SSAIndexAddr)(asSSAIndexAddr(v)); a != nil {
		a.accessed = true
		markAddressAccess(a.X)
		return
	}
	if a := (*SSAFieldAddr)(asSSAFieldAddr(v)); a != nil {
		markAddressAccess(a.X)
	}
}

func markIndexAccesses(f *SSAFunction) {
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			switch instr.kind {
			case instrUnOp:
				in := (*SSAUnOp)(asUnOp(instr))
				if in.Op == OpMul {
					markAddressAccess(in.X)
				}
			case instrStore:
				in := (*SSAStore)(asStore(instr))
				markAddressAccess(in.Addr)
			}
		}
	}
}

func llvmIntWidth(t []byte) (w int32) {
	if int32(len(t)) < 2 || t[0] != 'i' {
		return 0
	}
	for i := int32(1); i < int32(len(t)); i++ {
		c := t[i]
		_ = c
		if c < '0' || c > '9' {
			return 0
		}
		w = w*10 + int32(c-'0')
	}
	return w
}

func (e *irEmitter) emitIndexBoundsCheck(index []byte, idxLLVM []byte, lenReg []byte, lenConst int64, idxGo types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitIndexBoundsCheck called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	pw := llvmIntWidth([]byte(ipt))
	_ = pw
	w := llvmIntWidth([]byte(idxLLVM))
	_ = w
	if w == 0 {
		w = pw
	}
	cmpIdx := []byte(index)
	_ = cmpIdx
	if w < pw {
		ext := moxierun.Lit("sext")
		_ = ext
		if b := types.AsBasic(types.SafeUnderlying(idxGo)); b != nil && (b.Info&types.IsUnsigned != 0) {
			ext = moxierun.Lit("zext")
		}
		cmpIdx = []byte(e.nextReg2(moxierun.Lit("lb")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(cmpIdx))
		e.w(moxierun.Lit(" = "))
		e.w(ext)
		e.w(moxierun.Lit(" "))
		e.w([]byte(idxLLVM))
		e.w(moxierun.Lit(" "))
		e.w([]byte(index))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		w = pw
	}
	cmpType := moxierun.Concat(moxierun.Lit("i"), []byte(irItoa(w)))
	_ = cmpType
	var lenOperand []byte
	_ = lenOperand
	if int32(len(lenReg)) != 0 {
		if w > pw {

			wide := []byte(e.nextReg2(moxierun.Lit("lb")))
			_ = wide
			e.w(moxierun.Lit("  "))
			e.w([]byte(wide))
			e.w(moxierun.Lit(" = zext "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(lenReg))
			e.w(moxierun.Lit(" to "))
			e.w(cmpType)
			e.w(moxierun.Lit("\n"))
			lenOperand = moxierun.ConcatN([][]byte{[]byte(cmpType), moxierun.Lit(" "), []byte(wide)})
		} else {
			lenOperand = moxierun.ConcatN([][]byte{[]byte(cmpType), moxierun.Lit(" "), []byte(lenReg)})
		}
	} else {
		lenOperand = moxierun.ConcatN([][]byte{[]byte(cmpType), moxierun.Lit(" "), []byte(irItoa64(lenConst))})
	}

	check := moxierun.Lit("runtime.lookupCheck")
	_ = check
	if w > pw {
		check = moxierun.Lit("runtime.lookupCheck64")
	}
	e.w(moxierun.Lit("  call void @"))
	e.w(check)
	e.w(moxierun.Lit("("))
	e.w(cmpType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(cmpIdx))
	e.w(moxierun.Lit(", "))
	e.w([]byte(lenOperand))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(check, moxierun.Lit("void"), moxierun.ConcatN([][]byte{[]byte(cmpType), moxierun.Lit(", "), []byte(cmpType)}))
}

func (e *irEmitter) emitIndexAddr(idx *SSAIndexAddr) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitIndexAddr called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(idx))))
	_ = reg
	elemType := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(idx)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = elemType
	if p := types.AsPointer(types.SafeUnderlying(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(idx)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}())); p != nil {
		elemType = []byte(e.llvmType(p.Base))
	}
	if idx.byteStep {

		elemType = moxierun.Lit("i8")
	}
	base := []byte(e.operand(idx.X))
	_ = base
	index := []byte(e.operand(idx.Index))
	_ = index
	baseType := []byte(e.llvmType((idx.X).SSAType()))
	_ = baseType
	resolvedBase := []byte(e.resolvedType(idx.X, []byte(baseType)))
	_ = resolvedBase
	isSlice := types.AsSlice(types.SafeUnderlying((idx.X).SSAType())) != nil
	_ = isSlice
	if !isSlice {
		if b := types.AsBasic(types.SafeUnderlying((idx.X).SSAType())); b != nil && (b.Info&types.IsString != 0) {
			isSlice = true
		}
	}
	if at, ok4 := e.allocTypes.get(idx.X); ok4 && int32(len(at)) > 0 && at[0] == '[' {
		isSlice = false
	} else if !isSlice && (moxierun.BytesEqual([]byte(baseType), []byte(e.sliceType())) || moxierun.BytesEqual([]byte(resolvedBase), []byte(e.sliceType()))) {
		isSlice = true
	}

	if !isSlice && !idx.byteStep {
		if p := types.AsPointer(types.SafeUnderlying((idx.X).SSAType())); p != nil && (p.Base != nil) {
			under := types.SafeUnderlying(p.Base)
			_ = under
			var elemGo types.Type
			_ = elemGo
			header := false
			_ = header
			if sl := types.AsSlice(under); sl != nil {
				elemGo = sl.Elem
				header = true
			} else if arrU := types.AsArray(under); arrU != nil {

				at2 := []byte(e.llvmType(arrU.Type()))
				_ = at2
				if int32(len(at2)) == 0 || at2[0] != '[' {
					elemGo = arrU.Elem
					header = true
				}
			}
			if header {
				e.nextReg++
				hdr := moxierun.Concat(moxierun.Lit("%slh"), []byte(irItoa(e.nextReg)))
				_ = hdr
				e.w(moxierun.Lit("  "))
				e.w(hdr)
				e.w(moxierun.Lit(" = load "))
				e.w([]byte(e.sliceType()))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(base))
				e.w(moxierun.Lit("\n"))
				base = hdr
				isSlice = true
				if elemGo != nil {
					elemType = []byte(e.llvmType(elemGo))
					if b := types.AsBasic(types.SafeUnderlying(elemGo)); b != nil && (b.Info&types.IsString != 0) {
						elemType = []byte(e.sliceType())
					}
					if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("void")) || int32(len(elemType)) == 0 {
						elemType = []byte(e.sliceType())
					}
				} else {
					elemType = moxierun.Lit("i8")
				}
			}
		}
	}
	if isSlice && (moxierun.BytesEqual([]byte(elemType), moxierun.Lit("void")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i8")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("ptr"))) {
		baseU := types.SafeUnderlying((idx.X).SSAType())
		_ = baseU
		if sl := types.AsSlice(baseU); sl != nil && (sl.Elem != nil) {
			elemType = []byte(e.llvmType(sl.Elem))
			if b := types.AsBasic(types.SafeUnderlying(sl.Elem)); b != nil && (b.Info&types.IsString != 0) {
				elemType = []byte(e.sliceType())
			}
			if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("void")) || int32(len(elemType)) == 0 {
				elemType = []byte(e.sliceType())
			}
		} else if b := types.AsBasic(baseU); b != nil && (b.Info&types.IsString != 0) {
			elemType = moxierun.Lit("i8")
		}
		if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("void")) {
			elemType = moxierun.Lit("i8")
		}
	}
	idxType := []byte(e.resolvedType(idx.Index, []byte(e.llvmType((idx.Index).SSAType()))))
	_ = idxType

	if moxierun.BytesEqual([]byte(idxType), moxierun.Lit("i8")) || moxierun.BytesEqual([]byte(idxType), moxierun.Lit("i16")) {
		ext := moxierun.Lit("sext")
		_ = ext
		if b := types.AsBasic(types.SafeUnderlying((idx.Index).SSAType())); b != nil && (b.Info&types.IsUnsigned != 0) {
			ext = moxierun.Lit("zext")
		}
		e.nextReg++
		widened := moxierun.Concat(moxierun.Lit("%ixw"), []byte(irItoa(e.nextReg)))
		_ = widened
		e.w(moxierun.Lit("  "))
		e.w(widened)
		e.w(moxierun.Lit(" = "))
		e.w(ext)
		e.w(moxierun.Lit(" "))
		e.w([]byte(idxType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(index))
		e.w(moxierun.Lit(" to i32\n"))
		index = widened
		idxType = moxierun.Lit("i32")
	}
	if isSlice {
		e.nextReg++
		dataPtr := moxierun.Concat(moxierun.Lit("%sp"), []byte(irItoa(e.nextReg)))
		_ = dataPtr
		e.w(moxierun.Lit("  "))
		e.w(dataPtr)
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(e.sliceType()))
		e.w(moxierun.Lit(" "))
		e.w([]byte(base))
		e.w(moxierun.Lit(", 0\n"))
		if idx.accessed {
			lenReg := []byte(e.nextReg2(moxierun.Lit("lb")))
			_ = lenReg
			e.w(moxierun.Lit("  "))
			e.w([]byte(lenReg))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(e.sliceType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(base))
			e.w(moxierun.Lit(", 1\n"))
			e.emitIndexBoundsCheck([]byte(index), []byte(idxType), []byte(lenReg), 0, (idx.Index).SSAType())
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(", ptr "))
		e.w(dataPtr)
		e.w(moxierun.Lit(", "))
		e.w([]byte(idxType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(index))
		e.w(moxierun.Lit("\n"))
		if !moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i8")) {
			e.allocTypes.set(ssaMake(unsafe.Pointer(idx)), []byte(elemType))
		}
		return
	}

	if !isSlice && !idx.byteStep {
		if p := types.AsPointer(types.SafeUnderlying((idx.X).SSAType())); p != nil && (p.Base != nil) {
			if types.AsArray(types.SafeUnderlying(p.Base)) != nil {
				arrT := []byte(e.llvmType(p.Base))
				_ = arrT
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = getelementptr inbounds "))
				e.w([]byte(arrT))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(base))
				e.w(moxierun.Lit(", i32 0, "))
				e.w([]byte(idxType))
				e.w(moxierun.Lit(" "))
				e.w([]byte(index))
				e.w(moxierun.Lit("\n"))
				aet := []byte(e.arrayElemType([]byte(arrT)))
				_ = aet
				if int32(len(aet)) != 0 {
					e.setRegType(ssaMake(unsafe.Pointer(idx)), []byte(reg), []byte(aet))
				}
				return
			}
		}
	}
	arr := types.AsArray(types.SafeUnderlying((idx.X).SSAType()))
	_ = arr
	isArray := arr != nil
	_ = isArray
	if !isArray {
		if at, ok4 := e.allocTypes.get(idx.X); ok4 && int32(len(at)) > 0 && at[0] == '[' {
			isArray = true
		}
	}
	if !isArray {
		if alloc := (*SSAAlloc)(asSSAAlloc(idx.X)); alloc != nil {
			if p := types.AsPointer(types.SafeUnderlying(func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(alloc)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}())); p != nil && (p.Base != nil) {
				if ar := types.AsArray(types.SafeUnderlying(p.Base)); ar != nil && (ar.Len > 0) {
					isArray = true
					arrT := []byte(e.llvmType(p.Base))
					_ = arrT
					if int32(len(arrT)) > 0 && arrT[0] == '[' {
						e.allocTypes.set(ssaMake(unsafe.Pointer(alloc)), []byte(arrT))
					}
				}
			}
		}
	}
	if !isArray {
		if load := (*SSAUnOp)(asSSAUnOp(idx.X)); load != nil && (load != nil && load.Op == OpMul) {
			if at, ok5 := e.allocTypes.get(load.X); ok5 && int32(len(at)) > 0 && at[0] == '[' {
				isArray = true
				e.allocTypes.set(idx.X, []byte(at))
				allocBase := []byte(e.operand(load.X))
				_ = allocBase
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = getelementptr inbounds "))
				e.w([]byte(at))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(allocBase))
				e.w(moxierun.Lit(", i32 0, "))
				e.w([]byte(e.llvmType((idx.Index).SSAType())))
				e.w(moxierun.Lit(" "))
				e.w([]byte(index))
				e.w(moxierun.Lit("\n"))
				aet := []byte(e.arrayElemType([]byte(at)))
				_ = aet
				if int32(len(aet)) != 0 {
					e.setRegType(ssaMake(unsafe.Pointer(idx)), []byte(reg), []byte(aet))
				}
				return
			}
		}
	}
	if isArray {
		arrType := []byte(e.llvmType((idx.X).SSAType()))
		_ = arrType
		if at, ok4 := e.allocTypes.get(idx.X); ok4 && int32(len(at)) > 0 && at[0] == '[' {
			arrType = []byte(at)
		}
		if moxierun.BytesEqual([]byte(arrType), moxierun.Lit("ptr")) || moxierun.BytesEqual([]byte(arrType), moxierun.Lit("void")) {
			if p := types.AsPointer(types.SafeUnderlying((idx.X).SSAType())); p != nil && (p.Base != nil) {
				arrType = []byte(e.llvmType(p.Base))
			}
		}
		isGlobal := (*SSAGlobal)(asSSAGlobal(idx.X)) != nil
		_ = isGlobal
		isAlloc := (*SSAAlloc)(asSSAAlloc(idx.X)) != nil
		_ = isAlloc
		isFieldAddr := (*SSAFieldAddr)(asSSAFieldAddr(idx.X)) != nil
		_ = isFieldAddr
		if isGlobal || isAlloc || isFieldAddr {
			_ = arr
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = getelementptr inbounds "))
			e.w([]byte(arrType))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(base))
			e.w(moxierun.Lit(", i32 0, "))
			e.w([]byte(idxType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(index))
			e.w(moxierun.Lit("\n"))
			return
		}
		if load := (*SSAUnOp)(asSSAUnOp(idx.X)); load != nil && (load != nil && load.Op == OpMul) {
			srcAlloc := (*SSAAlloc)(asSSAAlloc(load.X)) != nil
			_ = srcAlloc
			srcGlobal := (*SSAGlobal)(asSSAGlobal(load.X)) != nil
			_ = srcGlobal
			srcField := (*SSAFieldAddr)(asSSAFieldAddr(load.X)) != nil
			_ = srcField

			srcIndex := (*SSAIndexAddr)(asSSAIndexAddr(load.X)) != nil
			_ = srcIndex
			if srcAlloc || srcGlobal || srcField || srcIndex {

				allocBase := []byte(e.operand(load.X))
				_ = allocBase
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = getelementptr inbounds "))
				e.w([]byte(arrType))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(allocBase))
				e.w(moxierun.Lit(", i32 0, "))
				e.w([]byte(idxType))
				e.w(moxierun.Lit(" "))
				e.w([]byte(index))
				e.w(moxierun.Lit("\n"))
				aet0 := []byte(e.arrayElemType([]byte(arrType)))
				_ = aet0
				if int32(len(aet0)) != 0 {
					e.setRegType(ssaMake(unsafe.Pointer(idx)), []byte(reg), []byte(aet0))
				}
				return
			}
		}
		e.nextReg++
		arrPtr := moxierun.Concat(moxierun.Lit("%ai"), []byte(irItoa(e.nextReg)))
		_ = arrPtr
		e.w(moxierun.Lit("  "))
		e.w(arrPtr)
		e.w(moxierun.Lit(" = alloca "))
		e.w([]byte(arrType))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  store "))
		e.w([]byte(arrType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(base))
		e.w(moxierun.Lit(", ptr "))
		e.w(arrPtr)
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(arrType))
		e.w(moxierun.Lit(", ptr "))
		e.w(arrPtr)
		e.w(moxierun.Lit(", i32 0, "))
		e.w([]byte(idxType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(index))
		e.w(moxierun.Lit("\n"))
		aet := []byte(e.arrayElemType([]byte(arrType)))
		_ = aet
		if int32(len(aet)) != 0 {
			e.setRegType(ssaMake(unsafe.Pointer(idx)), []byte(reg), []byte(aet))
		}
		return
	}
	if int32(len(elemType)) > 0 && elemType[0] == '[' {
		aet := []byte(e.arrayElemType([]byte(elemType)))
		_ = aet
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(base))
		e.w(moxierun.Lit(", i32 0, "))
		e.w([]byte(idxType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(index))
		e.w(moxierun.Lit("\n"))
		e.setRegType(ssaMake(unsafe.Pointer(idx)), []byte(reg), []byte(aet))
		return
	}
	e.w(moxierun.Lit("  "))
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("void")) || int32(len(elemType)) == 0 {
		elemType = moxierun.Lit("i8")
	}
	baseLLT := []byte(e.llvmType((idx.X).SSAType()))
	_ = baseLLT
	if !moxierun.BytesEqual([]byte(baseLLT), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(baseLLT), moxierun.Lit("void")) && int32(len(baseLLT)) > 0 && (baseLLT[0] == 'i' || moxierun.BytesEqual([]byte(baseLLT), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(baseLLT), moxierun.Lit("double"))) {
		e.nextReg++
		casted := moxierun.Concat(moxierun.Lit("%itp"), []byte(irItoa(e.nextReg)))
		_ = casted
		e.w(moxierun.Lit("  "))
		e.w(casted)
		e.w(moxierun.Lit(" = inttoptr "))
		e.w([]byte(baseLLT))
		e.w(moxierun.Lit(" "))
		e.w([]byte(base))
		e.w(moxierun.Lit(" to ptr\n"))
		base = casted
	}
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(base))
	e.w(moxierun.Lit(", "))
	e.w([]byte(idxType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(index))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitExtract(ex *SSAExtract) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitExtract called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(ex))))
	_ = reg
	tupType := []byte(e.llvmType((ex.Tuple).SSAType()))
	_ = tupType
	if at, ok := e.allocTypes.get(ex.Tuple); ok {
		tupType = []byte(at)
	}
	if n := (*SSANext)(asSSANext(ex.Tuple)); n != nil {
		rangeInstr := (*SSARange)(asSSARange(n.Iter))
		_ = rangeInstr
		if mt := types.AsTCMap(types.SafeUnderlying((rangeInstr.X).SSAType())); mt != nil {
			tupType = moxierun.ConcatN([][]byte{moxierun.Lit("{i1, "), []byte(e.llvmType(mt.Key)), moxierun.Lit(", "), []byte(e.llvmType(mt.Elem)), moxierun.Lit("}")})
		} else if arr := types.AsArray(types.SafeUnderlying((rangeInstr.X).SSAType())); arr != nil {
			tupType = moxierun.ConcatN([][]byte{moxierun.Lit("{i1, i32, "), []byte(e.llvmType(arr.Elem)), moxierun.Lit("}")})
		} else if p := types.AsPointer(types.SafeUnderlying((rangeInstr.X).SSAType())); p != nil {
			if ar := types.AsArray(types.SafeUnderlying(p.Base)); ar != nil {
				tupType = moxierun.ConcatN([][]byte{moxierun.Lit("{i1, i32, "), []byte(e.llvmType(ar.Elem)), moxierun.Lit("}")})
			}
		} else if bt := types.AsBasic(types.SafeUnderlying((rangeInstr.X).SSAType())); bt != nil && (bt.Info&types.IsInteger != 0) {

			tupType = moxierun.ConcatN([][]byte{moxierun.Lit("{i1, "), []byte(e.llvmType(bt.Type())), moxierun.Lit(", i8}")})
		} else {
			et := moxierun.Lit("i32")
			_ = et
			if sl := types.AsSlice(types.SafeUnderlying((rangeInstr.X).SSAType())); sl != nil {
				et = []byte(e.llvmType(sl.Elem))
			}
			tupType = moxierun.ConcatN([][]byte{moxierun.Lit("{i1, i32, "), []byte(et), moxierun.Lit("}")})
		}
	}
	val := []byte(e.operand(ex.Tuple))
	_ = val

	extractedType := []byte(extractTupleField([]byte(tupType), ex.Index))
	_ = extractedType
	if int32(len(extractedType)) != 0 {
		ssaType := []byte(e.llvmType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(ex)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()))
		_ = ssaType
		if !moxierun.BytesEqual([]byte(extractedType), []byte(ssaType)) {
			e.allocTypes.set(ssaMake(unsafe.Pointer(ex)), []byte(extractedType))
		}
	}
	if moxierun.BytesEqual([]byte(tupType), moxierun.Lit("ptr")) || moxierun.BytesEqual([]byte(tupType), moxierun.Lit("void")) {
		elemType := []byte(e.llvmType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(ex)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()))
		_ = elemType
		if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("void")) {
			elemType = moxierun.Lit("ptr")
		}
		e.nextReg++
		castReg := moxierun.Concat(moxierun.Lit("%ev"), []byte(irItoa(e.nextReg)))
		_ = castReg
		e.w(moxierun.Lit("  "))
		e.w(castReg)
		e.w(moxierun.Lit(" = getelementptr inbounds i8, ptr "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", i32 0\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(", ptr "))
		e.w(castReg)
		e.w(moxierun.Lit("\n"))
		e.allocTypes.set(ssaMake(unsafe.Pointer(ex)), []byte(elemType))
		return
	}
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(tupType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(", "))
	e.w([]byte(irItoa(ex.Index)))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) sextToIpt(val SSAValue, op []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).sextToIpt called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	if ssaIsNil(val) {
		return []byte(op)
	}
	valType := []byte(e.llvmType((val).SSAType()))
	_ = valType
	if moxierun.BytesEqual([]byte(valType), []byte(ipt)) {
		return []byte(op)
	}
	e.nextReg++
	ext := moxierun.Concat(moxierun.Lit("%sx"), []byte(irItoa(e.nextReg)))
	_ = ext
	srcBits := e.intBits([]byte(valType))
	_ = srcBits
	dstBits := e.intBits([]byte(ipt))
	_ = dstBits
	if srcBits > dstBits {
		e.w(moxierun.Lit("  "))
		e.w(ext)
		e.w(moxierun.Lit(" = trunc "))
		e.w([]byte(valType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(op))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		return []byte(ext)
	}
	extOp := moxierun.Lit("sext")
	_ = extOp
	if b := types.AsBasic(types.SafeUnderlying((val).SSAType())); b != nil && (b.Info&types.IsUnsigned != 0) {
		extOp = moxierun.Lit("zext")
	}
	e.w(moxierun.Lit("  "))
	e.w(ext)
	e.w(moxierun.Lit(" = "))
	e.w(extOp)
	e.w(moxierun.Lit(" "))
	e.w([]byte(valType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(op))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	return []byte(ext)
}

func (e *irEmitter) emitConstMemCpy(m *SSAConstMemCpy) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitConstMemCpy called on nil"))
	}

	idx := int32(int32(len(e.arrConsts)) + int32(len(e.pendArrConsts)))
	_ = idx
	growStrings(&e.pendArrConsts, []byte(m.ConstText))
	gname := moxierun.Concat(moxierun.Lit("@.arr."), []byte(irItoa(idx)))
	_ = gname
	e.w(moxierun.ConcatN([][]byte{moxierun.Lit("  call void @llvm.memcpy.p0.p0.i64(ptr "), []byte(e.operand(m.Dst)), moxierun.Lit(", ptr "), []byte(gname), moxierun.Lit(", i64 "), []byte(irItoa64(m.Bytes)), moxierun.Lit(", i1 false)\n")}))
}

func (e *irEmitter) emitMakeSlice(m *SSAMakeSlice) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitMakeSlice called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(m))))
	_ = reg
	ipt := []byte(e.intptrType())
	_ = ipt
	sty := []byte(e.sliceType())
	_ = sty
	lenOp := []byte(e.sextToIpt(m.Len, []byte(e.operand(m.Len))))
	_ = lenOp
	capOp := []byte(lenOp)
	_ = capOp
	if !ssaIsNil(m.Cap) {
		capOp = []byte(e.sextToIpt(m.Cap, []byte(e.operand(m.Cap))))
	}
	var dataPtr []byte
	_ = dataPtr
	if !ssaIsNil(m.Data) {
		dataPtr = []byte(e.operand(m.Data))
	} else {
		elemType := moxierun.Lit("i8")
		_ = elemType
		if sl := types.AsSlice(types.SafeUnderlying(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(m)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())); sl != nil {
			elemType = []byte(e.llvmType(sl.Elem))
		} else if b := types.AsBasic(types.SafeUnderlying(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(m)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())); b != nil && (b.Info&types.IsString != 0) {
			elemType = moxierun.Lit("i8")
		}
		e.nextReg++
		elemSz := moxierun.Concat(moxierun.Lit("%ms"), []byte(irItoa(e.nextReg)))
		_ = elemSz
		e.w(moxierun.Lit("  "))
		e.w(elemSz)
		e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
		e.w(elemType)
		e.w(moxierun.Lit(", ptr null, i32 1) to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		e.nextReg++
		allocSz := moxierun.Concat(moxierun.Lit("%ms"), []byte(irItoa(e.nextReg)))
		_ = allocSz
		e.w(moxierun.Lit("  "))
		e.w(allocSz)
		e.w(moxierun.Lit(" = mul "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w(elemSz)
		e.w(moxierun.Lit(", "))
		e.w([]byte(capOp))
		e.w(moxierun.Lit("\n"))
		e.nextReg++
		dataPtr = moxierun.Concat(moxierun.Lit("%ms"), []byte(irItoa(e.nextReg)))
		e.w(moxierun.Lit("  "))
		e.w([]byte(dataPtr))
		e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w(allocSz)
		e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
		e.emitLogAlloc(allocSz)
	}
	e.nextReg++
	s1 := moxierun.Concat(moxierun.Lit("%ms"), []byte(irItoa(e.nextReg)))
	_ = s1
	e.w(moxierun.Lit("  "))
	e.w(s1)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" undef, ptr "))
	e.w([]byte(dataPtr))
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	s2 := moxierun.Concat(moxierun.Lit("%ms"), []byte(irItoa(e.nextReg)))
	_ = s2
	e.w(moxierun.Lit("  "))
	e.w(s2)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w(s1)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(lenOp))
	e.w(moxierun.Lit(", 1\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w(s2)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(capOp))
	e.w(moxierun.Lit(", 2\n"))
}

func (e *irEmitter) emitSliceOp(s *SSASlice) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSliceOp called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(s))))
	_ = reg
	ipt := []byte(e.intptrType())
	_ = ipt
	sty := []byte(e.sliceType())
	_ = sty
	src := []byte(e.operand(s.X))
	_ = src
	var oldPtr, oldLen, oldCap []byte
	_ = oldPtr
	_ = oldLen
	_ = oldCap
	srcType := types.SafeUnderlying((s.X).SSAType())
	_ = srcType
	if p := types.AsPointer(srcType); p != nil && (p.Base != nil) {
		if arr := types.AsArray(types.SafeUnderlying(p.Base)); arr != nil {
			oldPtr = []byte(src)
			oldLen = []byte(irItoa64(arr.Len))
			oldCap = []byte(irItoa64(arr.Len))
		}
	}
	if int32(len(oldPtr)) == 0 {
		if arr := types.AsArray(srcType); arr != nil {

			arrType := []byte(e.llvmType((s.X).SSAType()))
			_ = arrType
			e.nextReg++
			sz := moxierun.Concat(moxierun.Lit("%sl"), []byte(irItoa(e.nextReg)))
			_ = sz
			e.w(moxierun.Lit("  "))
			e.w(sz)
			e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
			e.w([]byte(arrType))
			e.w(moxierun.Lit(", ptr null, i32 1) to "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit("\n"))
			e.nextReg++
			tmp := moxierun.Concat(moxierun.Lit("%sl"), []byte(irItoa(e.nextReg)))
			_ = tmp
			e.w(moxierun.Lit("  "))
			e.w(tmp)
			e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w(sz)
			e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
			e.w(moxierun.Lit("  store "))
			e.w([]byte(arrType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", ptr "))
			e.w(tmp)
			e.w(moxierun.Lit("\n"))
			oldPtr = tmp
			oldLen = []byte(irItoa64(arr.Len))
			oldCap = []byte(irItoa64(arr.Len))
		} else {

			e.nextReg++
			oldPtr = moxierun.Concat(moxierun.Lit("%sl"), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(oldPtr))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 0\n"))
			e.nextReg++
			oldLen = moxierun.Concat(moxierun.Lit("%sl"), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(oldLen))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 1\n"))
			e.nextReg++
			oldCap = moxierun.Concat(moxierun.Lit("%"), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(oldCap))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 2\n"))
		}
	}
	low := moxierun.Lit("0")
	_ = low
	if !ssaIsNil(s.Low) {
		low = []byte(e.sliceIdxToIpt(s.Low, []byte(ipt)))
	}
	high := []byte(oldLen)
	_ = high
	if !ssaIsNil(s.High) {
		high = []byte(e.sliceIdxToIpt(s.High, []byte(ipt)))
	}
	if !ssaIsNil(s.Max) {
		_ = e.sliceIdxToIpt(s.Max, []byte(ipt))
	}
	elemType := moxierun.Lit("i8")
	_ = elemType
	if sl := types.AsSlice(types.SafeUnderlying((s.X).SSAType())); sl != nil {
		elemType = []byte(e.llvmType(sl.Elem))
		if moxierun.BytesEqual(elemType, moxierun.Lit("void")) {
			elemType = moxierun.Lit("i8")
		}
	} else if ar := types.AsArray(types.SafeUnderlying((s.X).SSAType())); ar != nil {
		elemType = []byte(e.llvmType(ar.Elem))
		if moxierun.BytesEqual(elemType, moxierun.Lit("void")) {
			elemType = moxierun.Lit("i8")
		}
	} else if p := types.AsPointer(types.SafeUnderlying((s.X).SSAType())); p != nil && (p.Base != nil) {
		if ar2 := types.AsArray(types.SafeUnderlying(p.Base)); ar2 != nil {
			elemType = []byte(e.llvmType(ar2.Elem))
			if moxierun.BytesEqual(elemType, moxierun.Lit("void")) {
				elemType = moxierun.Lit("i8")
			}
		}
	}

	lowC := []byte(e.uminIpt([]byte(ipt), low, []byte(oldLen)))
	_ = lowC
	lowC = []byte(e.uminIpt([]byte(ipt), []byte(lowC), []byte(high)))
	newLen := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = newLen
	e.w(moxierun.Lit("  "))
	e.w([]byte(newLen))
	e.w(moxierun.Lit(" = sub "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(high))
	e.w(moxierun.Lit(", "))
	e.w([]byte(lowC))
	e.w(moxierun.Lit("\n"))
	elemSz := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = elemSz
	e.w(moxierun.Lit("  "))
	e.w([]byte(elemSz))
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w(elemType)
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	srcOff := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = srcOff
	e.w(moxierun.Lit("  "))
	e.w([]byte(srcOff))
	e.w(moxierun.Lit(" = mul "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(lowC))
	e.w(moxierun.Lit(", "))
	e.w([]byte(elemSz))
	e.w(moxierun.Lit("\n"))
	srcPtr := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = srcPtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(srcPtr))
	e.w(moxierun.Lit(" = getelementptr inbounds i8, ptr "))
	e.w([]byte(oldPtr))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(srcOff))
	e.w(moxierun.Lit("\n"))
	basePtr := []byte(srcPtr)
	_ = basePtr
	byteLen := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = byteLen
	e.w(moxierun.Lit("  "))
	e.w([]byte(byteLen))
	e.w(moxierun.Lit(" = mul "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(elemSz))
	e.w(moxierun.Lit(", "))
	e.w([]byte(newLen))
	e.w(moxierun.Lit("\n"))
	buf := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = buf
	e.w(moxierun.Lit("  "))
	e.w([]byte(buf))
	e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(byteLen))
	e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
	e.w(moxierun.Lit("  call "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" @runtime.sliceCopy(ptr "))
	e.w([]byte(buf))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(srcPtr))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newLen))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newLen))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(elemSz))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.sliceCopy"), []byte(ipt), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, ptr, "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt)}))
	isZero := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = isZero
	e.w(moxierun.Lit("  "))
	e.w([]byte(isZero))
	e.w(moxierun.Lit(" = icmp eq "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newLen))
	e.w(moxierun.Lit(", 0\n"))
	basePtr = []byte(e.nextReg2(moxierun.Lit("sl")))
	e.w(moxierun.Lit("  "))
	e.w([]byte(basePtr))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(isZero))
	e.w(moxierun.Lit(", ptr null, ptr "))
	e.w([]byte(buf))
	e.w(moxierun.Lit("\n"))
	newCap := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = newCap
	e.w(moxierun.Lit("  "))
	e.w([]byte(newCap))
	e.w(moxierun.Lit(" = add "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newLen))
	e.w(moxierun.Lit(", 0\n"))
	s1 := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = s1
	e.w(moxierun.Lit("  "))
	e.w([]byte(s1))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" undef, ptr "))
	e.w([]byte(basePtr))
	e.w(moxierun.Lit(", 0\n"))
	s2 := []byte(e.nextReg2(moxierun.Lit("sl")))
	_ = s2
	e.w(moxierun.Lit("  "))
	e.w([]byte(s2))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(s1))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newLen))
	e.w(moxierun.Lit(", 1\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(s2))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newCap))
	e.w(moxierun.Lit(", 2\n"))
}

func (e *irEmitter) uminIpt(ipt []byte, a []byte, b []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).uminIpt called on nil"))
	}
	lt := []byte(e.nextReg2(moxierun.Lit("mn")))
	_ = lt
	e.w(moxierun.Lit("  "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(" = icmp ult "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(a))
	e.w(moxierun.Lit(", "))
	e.w([]byte(b))
	e.w(moxierun.Lit("\n"))
	s = []byte(e.nextReg2(moxierun.Lit("mn")))
	e.w(moxierun.Lit("  "))
	e.w([]byte(s))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(a))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(b))
	e.w(moxierun.Lit("\n"))
	return
}

func (e *irEmitter) sliceIdxToIpt(val SSAValue, ipt []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).sliceIdxToIpt called on nil"))
	}
	operandStr := []byte(e.operand(val))
	_ = operandStr
	valType := []byte(e.llvmType((val).SSAType()))
	_ = valType
	if moxierun.BytesEqual([]byte(valType), []byte(ipt)) {
		return []byte(operandStr)
	}
	if moxierun.BytesEqual([]byte(valType), moxierun.Lit("void")) || int32(len(valType)) == 0 {
		return moxierun.Lit("0")
	}
	e.nextReg++
	ext := moxierun.Concat(moxierun.Lit("%sl"), []byte(irItoa(e.nextReg)))
	_ = ext
	srcBits := e.intBits([]byte(valType))
	_ = srcBits
	dstBits := e.intBits([]byte(ipt))
	_ = dstBits
	if srcBits > dstBits {
		e.w(moxierun.Lit("  "))
		e.w(ext)
		e.w(moxierun.Lit(" = trunc "))
		e.w([]byte(valType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(operandStr))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		return []byte(ext)
	}
	op := moxierun.Lit("sext")
	_ = op
	if b := types.AsBasic(types.SafeUnderlying((val).SSAType())); b != nil && (b.Info&types.IsUnsigned != 0) {
		op = moxierun.Lit("zext")
	}
	e.w(moxierun.Lit("  "))
	e.w(ext)
	e.w(moxierun.Lit(" = "))
	e.w(op)
	e.w(moxierun.Lit(" "))
	e.w([]byte(valType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(operandStr))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	return []byte(ext)
}

func (e *irEmitter) emitPanic(p *SSAPanic) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitPanic called on nil"))
	}
	ity := []byte(e.sliceType())
	_ = ity
	arg := moxierun.Lit("zeroinitializer")
	_ = arg
	if !ssaIsNil(p.X) && (p.X).SSAType() != nil {
		arg = []byte(e.operand(p.X))
		if int32(len(arg)) == 0 {
			arg = moxierun.Lit("zeroinitializer")
		}
	}
	e.w(moxierun.ConcatN([][]byte{moxierun.Lit("  call void @runtime._panic("), []byte(ity), moxierun.Lit(" ")}))
	e.w(arg)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime._panic"), moxierun.Lit("void"), []byte(ity))
	e.w(moxierun.Lit("  unreachable\n"))
}

func (e *irEmitter) operandNoSideEffect(v SSAValue) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).operandNoSideEffect called on nil"))
	}
	if ssaIsNil(v) {
		return moxierun.Lit("zeroinitializer")
	}
	if c := (*SSAConst)(asSSAConst(v)); c != nil {
		return []byte(e.constOperand(c))
	}
	if n, ok := e.valName.get(v); ok {
		return []byte(n)
	}
	return moxierun.Lit("")
}

func (e *irEmitter) operand(v SSAValue) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).operand called on nil"))
	}
	e.site = moxierun.Lit("operand")
	if ssaIsNil(v) {
		return moxierun.Lit("zeroinitializer")
	}
	if c := (*SSAConst)(asSSAConst(v)); c != nil {
		return []byte(e.constOperand(c))
	}
	if b := (*SSABuiltin)(asSSABuiltin(v)); b != nil {
		return []byte(moxierun.Concat(moxierun.Lit("@runtime."), []byte(func() []byte {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAName()
		}())))
	}
	if f := (*SSAFunction)(asSSAFunction(v)); f != nil {
		if !e.isPkgFunc(f) {

			e.declareExternalFunc(f)
		}
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("{ ptr null, ptr "), []byte(e.funcSymbol(f)), moxierun.Lit(" }")}))
	}
	if g := (*SSAGlobal)(asSSAGlobal(v)); g != nil {
		e.declareExternalGlobal(g)
		return []byte(e.globalName(g))
	}
	return []byte(e.regName(v))
}

func (e *irEmitter) constOperand(c *SSAConst) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).constOperand called on nil"))
	}
	if c.val == nil {
		if c.typ == nil {
			return moxierun.Lit("null")
		}
		typ := []byte(e.llvmType(c.typ))
		_ = typ
		if moxierun.BytesEqual([]byte(typ), moxierun.Lit("ptr")) {
			return moxierun.Lit("null")
		}
		if moxierun.BytesEqual([]byte(typ), moxierun.Lit("i1")) {
			return moxierun.Lit("false")
		}
		return moxierun.Lit("zeroinitializer")
	}
	b := underlyingBasic(c.typ)
	_ = b
	if b != nil {
		switch b.Kind {
		case types.Bool, types.UntypedBool:
			if cb := types.AsConstBool(c.val); cb != nil {
				if cb.V {
					return moxierun.Lit("true")
				}
				return moxierun.Lit("false")
			}
			sv := []byte(types.ConstText(c.val))
			if moxierun.BytesEqual([]byte(sv), moxierun.Lit("true")) {
				return moxierun.Lit("true")
			}
			return moxierun.Lit("false")
		case types.Int8, types.Int16, types.Int32, types.Int64, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.UntypedInt, types.UntypedRune:
			if ci := types.AsConstInt(c.val); ci != nil {
				v := ci.V
				_ = v
				switch b.Kind {
				case types.Int8:
					v = int64(int8(v))
				case types.Uint8:
					v = int64(uint8(v))
				case types.Int16:
					v = int64(int16(v))
				case types.Uint16:
					v = int64(uint16(v))
				case types.Int32:
					v = int64(int32(v))
				case types.Uint32:
					v = int64(uint32(v))
				case types.UntypedInt, types.UntypedRune:

					if v < -2147483648 || v > 4294967295 || ci.Unsigned {
						e.allocTypes.set(ssaMake(unsafe.Pointer(c)), moxierun.Lit("i64"))
					}
				}
				return []byte(irItoa64(v))
			}
			if cf := types.AsConstFloat(c.val); cf != nil {
				return []byte(irItoa64(int64(cf.V)))
			}
			if cs := types.AsConstStr(c.val); cs != nil {
				if int32(len(cs.S)) == 0 {
					return moxierun.Lit("zeroinitializer")
				}
				e.allocTypes.set(ssaMake(unsafe.Pointer(c)), []byte(e.sliceType()))
				return []byte(e.stringConstOperand(c, []byte(cs.S)))
			}
			return []byte(types.ConstText(c.val))
		case types.Float32:
			if cf := types.AsConstFloat(c.val); cf != nil {
				if int32(len(cf.Lit)) != 0 {
					return []byte(types.NormalizeLLVMFloat([]byte(cf.Lit)))
				}
				bits := mxutil.Float64bits(float64(float32(cf.V)))
				_ = bits
				return []byte(moxierun.Concat(moxierun.Lit("0x"), []byte(irHex64(bits))))
			}
			return moxierun.Lit("0.0")
		case types.Float64, types.UntypedFloat:
			if cf := types.AsConstFloat(c.val); cf != nil {
				if int32(len(cf.Lit)) != 0 {
					return []byte(types.NormalizeLLVMFloat([]byte(cf.Lit)))
				}
				bits := mxutil.Float64bits(cf.V)
				_ = bits
				return []byte(moxierun.Concat(moxierun.Lit("0x"), []byte(irHex64(bits))))
			}
			return moxierun.Lit("0.0")
		case types.TCString, types.UntypedString:
			if cs := types.AsConstStr(c.val); cs != nil {
				if int32(len(cs.S)) == 0 {
					return moxierun.Lit("zeroinitializer")
				}
				return []byte(e.stringConstOperand(c, []byte(cs.S)))
			}
			return moxierun.Lit("zeroinitializer")
		}
	}
	if c.typ == nil {
		return []byte(types.ConstText(c.val))
	}
	return moxierun.Lit("zeroinitializer")
}

func (e *irEmitter) instrOperands(instr SSAInstruction) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).instrOperands called on nil"))
	}

	e.operandBuf = moxierun.Resize(e.operandBuf, 0)
	switch instr.kind {
	case instrStore:
		i := (*SSAStore)(asStore(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Addr, i.Val)
	case instrConstMemCpy:
		i := (*SSAConstMemCpy)(asConstMemCpy(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Dst)
	case instrUnOp:
		i := (*SSAUnOp)(asUnOp(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X)
	case instrBinOp:
		i := (*SSABinOp)(asBinOp(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X, i.Y)
	case instrCall:
		i := (*SSACall)(asCall(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Call.Value)
		for _, a := range i.Call.Args {
			_ = a
			e.operandBuf = moxierun.Put(e.operandBuf, a)
		}
	case instrFieldAddr:
		i := (*SSAFieldAddr)(asFieldAddr(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X)
	case instrIndexAddr:
		i := (*SSAIndexAddr)(asIndexAddr(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X, i.Index)
	case instrExtract:
		i := (*SSAExtract)(asExtract(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Tuple)
	case instrPhi:
		i := (*SSAPhi)(asPhi(instr))

		for _, ed := range i.Edges {
			_ = ed
			e.operandBuf = moxierun.Put(e.operandBuf, ed)
		}
	case instrReturn:
		i := (*SSAReturn)(asReturn(instr))
		for _, r := range i.Results {
			_ = r
			e.operandBuf = moxierun.Put(e.operandBuf, r)
		}
	case instrIf:
		i := (*SSAIf)(asIf(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Cond)
	case instrConvert:
		i := (*SSAConvert)(asConvert(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X)
	case instrChangeType:
		i := (*SSAChangeType)(asChangeType(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X)
	case instrMakeInterface:
		i := (*SSAMakeInterface)(asMakeInterface(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X)
	case instrTypeAssert:
		i := (*SSATypeAssert)(asTypeAssert(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X)
	case instrSlice:
		i := (*SSASlice)(asSlice(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X)
		if !ssaIsNil(i.Low) {
			e.operandBuf = moxierun.Put(e.operandBuf, i.Low)
		}
		if !ssaIsNil(i.High) {
			e.operandBuf = moxierun.Put(e.operandBuf, i.High)
		}
		if !ssaIsNil(i.Max) {
			e.operandBuf = moxierun.Put(e.operandBuf, i.Max)
		}
	case instrMapUpdate:
		i := (*SSAMapUpdate)(asMapUpdate(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Map, i.Key, i.Value)
	case instrLookup:
		i := (*SSALookup)(asLookup(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X, i.Index)
	case instrRange:
		i := (*SSARange)(asRange(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.X)
	case instrNext:
		i := (*SSANext)(asNext(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Iter)
	case instrSend:
		i := (*SSASend)(asSend(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Chan, i.X)
	case instrMakeSlice:
		i := (*SSAMakeSlice)(asMakeSlice(instr))
		e.operandBuf = moxierun.Put(e.operandBuf, i.Len)
		if !ssaIsNil(i.Cap) {
			e.operandBuf = moxierun.Put(e.operandBuf, i.Cap)
		}
		if !ssaIsNil(i.Data) {
			e.operandBuf = moxierun.Put(e.operandBuf, i.Data)
		}
	}
}

//mxtogo:generated stringer
func (v emitKV) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v emitKVI) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v gtEnt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v gtTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v irEmitter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v phiTrunc) String() string {
	return string(moxierun.Render(v))
}
