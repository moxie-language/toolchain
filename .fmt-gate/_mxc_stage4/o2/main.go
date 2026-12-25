package main

import (
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime"
	"moxieout/time"
	"unsafe"

	"moxieout/moxielang.dev/pkg/mxcover"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
)

func rootStrTable(out *strStrGrow) { *out = newStrStrGrow(runtime.RootArena()) }

func rootStrMap(out *strStrGrow) {
	prev := runtime.CurrentArena()
	_ = prev
	runtime.SovereignSetArena(runtime.RootArena())
	if out.a == nil {
		*out = newStrStrGrow(runtime.RootArena())
	}
	runtime.SovereignRestoreArena(prev)
}

func rootFlagMap(out *pathIdx) {
	out.ents = unsafe.Slice((*pathIdxEnt)(runtime.ArenaAlloc(runtime.RootArena(), uintptr(pkgTabCap)*unsafe.Sizeof(pathIdxEnt{}))), pkgTabCap)
	out.n = 0
}

func rootArenaMap(out *arenaByStr) { out.reserve(1024) }

type pathIdxEnt struct {
	key []byte
	val int32
}

type pathIdx struct {
	ents []pathIdxEnt
	n    int32
}

func (t *pathIdx) set(k []byte, v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pathIdx).set called on nil"))
	}
	lo := int32(0)
	_ = lo
	hi := t.n
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].key), []byte(k)) {
		t.ents[lo].val = v
		return
	}
	if t.n >= int32(int32(len(t.ents))) {
		moxierun.Fatal(moxierun.Lit("pathIdx: declared capacity exceeded"))
	}
	for i := t.n; i > lo; i-- {
		t.ents[i] = t.ents[i-1]
	}
	t.ents[lo] = pathIdxEnt{[]byte(k), v}
	t.n++
}

func (t *pathIdx) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pathIdx).len called on nil"))
	}
	return t.n
}

func (t *pathIdx) get(k []byte) (v int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pathIdx).get called on nil"))
	}
	lo := int32(0)
	_ = lo
	hi := t.n
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].key), []byte(k)) {
		return t.ents[lo].val, true
	}
	return 0, false
}

var pkgTabCap = int32(2048)

type pkgEnt struct {
	key []byte
	pkg *pkgInfo
}

type pkgTab struct {
	ents []pkgEnt
	n    int32
}

func (t *pkgTab) set(k []byte, p *pkgInfo) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pkgTab).set called on nil"))
	}
	lo := int32(0)
	_ = lo
	hi := t.n
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].key), []byte(k)) {
		t.ents[lo].pkg = p
		return
	}

	if t.n >= int32(int32(len(t.ents))) {
		moxierun.Fatal(moxierun.Lit("pkgTab: declared capacity exceeded"))
	}
	for i := t.n; i > lo; i-- {
		t.ents[i] = t.ents[i-1]
	}
	t.ents[lo] = pkgEnt{[]byte(k), p}
	t.n++
}

func (t *pkgTab) find(k []byte) (p *pkgInfo) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pkgTab).find called on nil"))
	}
	lo := int32(0)
	_ = lo
	hi := t.n
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].key), []byte(k)) {
		return t.ents[lo].pkg
	}
	return nil
}

func (t *pkgTab) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pkgTab).len called on nil"))
	}
	return t.n
}

func rootPkgMap(out *pkgTab, n int32) {
	out.ents = unsafe.Slice((*pkgEnt)(runtime.ArenaAlloc(runtime.RootArena(), uintptr(n)*unsafe.Sizeof(pkgEnt{}))), n)
	out.n = 0
}

func keepStrs(ss [][]byte) (out [][]byte) {
	if int32(len(ss)) == 0 {
		return nil
	}
	prev := runtime.CurrentArena()
	_ = prev
	runtime.SovereignSetArena(runtime.RootArena())
	out = make(strlist, int32(len(ss)))
	copy(out, ss)
	runtime.SovereignRestoreArena(prev)
	return out
}

func keepStrInto(dst *[]byte, s []byte) {
	if int32(len(s)) == 0 {
		*dst = moxierun.Lit("")
		return
	}
	prev := runtime.CurrentArena()
	_ = prev
	runtime.SovereignSetArena(runtime.RootArena())
	cp := make([]byte, int32(len(s)))
	_ = cp
	copy(cp, s)
	*dst = cp
	runtime.SovereignRestoreArena(prev)
}

func keepStr(s []byte) (out []byte) {
	if int32(len(s)) == 0 {
		return moxierun.Lit("")
	}
	prev := runtime.CurrentArena()
	_ = prev
	runtime.SovereignSetArena(runtime.RootArena())
	cp := make([]byte, int32(len(s)))
	_ = cp
	copy(cp, s)
	out = cp
	runtime.SovereignRestoreArena(prev)
	return []byte(out)
}

type buildState struct {
	selfHash           []byte
	selfBinary         []byte
	buildID            []byte
	globalModPrefix    []byte
	globalModDir       []byte
	manifestPins       strStrGrow
	manifestDir        []byte
	manifestCommits    strStrFix
	rootModPrefix      []byte
	targetPkgPath      []byte
	buildJobs          int32
	jobsExplicit       bool
	tlsFailed          bool
	quietDiscover      bool
	builtinOnly        [][]byte
	pkgKeyMemo         strStrGrow
	pkgByPath          pkgTab
	pkgHashBusy        pathIdx
	pkgExportKeyMemo   strStrGrow
	pkgExportBusy      pathIdx
	clangVer           []byte
	clangVerSet        bool
	forceRebuild       bool
	bcTwin             strStrGrow
	linkSetKey         []byte
	llSubDir           []byte
	pkgDispFingerprint strStrGrow
	tlsProbeVar        int32
	noMainArena        bool
	noSov              bool
	noSovNotes         bool
	extraTags          [][]byte
	reportCaptures     bool
	allowCaptures      bool
	printCommands      bool
	keepWork           bool
	emptyPkg           []byte
	cover              bool
	testSrcPkgPath     []byte
	scratchDirs        [][]byte
	codegen            []byte
}

var bst *buildState

func initBuildState() {
	if bst == nil {

		prev := runtime.CurrentArena()
		_ = prev
		runtime.SovereignSetArena(runtime.RootArena())
		bst = &buildState{}
		runtime.SovereignRestoreArena(prev)
	}
}

//export mxc_run

//export mxc_run_async

//export mxc_fork

//export mxc_wait_any

//export mxc_ring_create

//export mxc_ring_destroy

//export mxc_ring_close

//export mxc_ring_closed

//export mxc_ring_send

//export mxc_ring_peek_len

//export mxc_ring_recv

//export mxc_ring_wait

//export mxc_ring_wait_space

//export mxc_spawn_thread

//export mxc_thread_alive

//export mxc_thread_join

//export mxc_usleep

//export mxc_spawn_worker

//export mxc_detect_tls

//export mxc_nproc

//export mxc_free_mem

var workerMemBudget = int64(1536 * 1024 * 1024)

func adaptiveJobs() (n int32) {

	if v := []byte(getenv(moxierun.Lit("MOXIE_JOBS"))); int32(len(v)) != 0 {
		n = parseJobsEnv([]byte(v))
		if n > 0 {
			return n
		}
	}
	nproc := cNproc()
	_ = nproc
	if nproc < 1 {
		nproc = 1
	}
	jobs := nproc - 1
	_ = jobs
	if jobs < 1 {
		jobs = 1
	}
	mem := cFreeMem()
	_ = mem
	if mem > 0 {
		memJobs := int32((mem / 2) / workerMemBudget)
		_ = memJobs
		if memJobs < 1 {
			memJobs = 1
		}
		if memJobs < jobs {
			jobs = memJobs
		}
	}
	return jobs
}

func parseJobsEnv(v []byte) (n int32) {
	for i := int32(0); i < int32(int32(len(v))); i++ {
		c := v[i]
		_ = c
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int32(c-'0')
		if n > 64 {
			n = 64
		}
	}
	if n < 1 {
		return 0
	}
	return n
}

var llcMemBudget = int64(768 << 20)

func objectJobs(n int32) (k int32) {

	if v := []byte(getenv(moxierun.Lit("MOXIE_JOBS"))); int32(len(v)) != 0 {
		if j := parseJobsEnv([]byte(v)); j > 0 {
			return j
		}
	}
	k = cNproc() - 1
	if k < 1 {
		k = 1
	}
	if mem := cFreeMem(); mem > 0 {
		memJobs := int32(mem / llcMemBudget)
		_ = memJobs
		if memJobs < 1 {
			memJobs = 1
		}
		if memJobs < k {
			k = memJobs
		}
	}
	if bst.jobsExplicit && bst.buildJobs < k {
		k = bst.buildJobs
	}
	if n > 0 && n < k {
		k = n
	}
	return
}

//export mxc_tls_probe_write
func tlsProbeWrite() {

	if bst != nil {
		bst.tlsProbeVar = 1
	}
}

//export mxc_tls_probe_read
func tlsProbeRead() (n int32) { return bst.tlsProbeVar }

func writeFile(path []byte, data []byte, mode uint32) {
	mxutil.WriteFile([]byte(path), data, mode)
}

func mkdirAll(path []byte, mode uint32) { mxutil.MkdirAll([]byte(path), mode) }

func fatal(msg []byte) {
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: "), []byte(msg), moxierun.Lit("\n")}))
	exitNow(1)
}

var optBcBudget = int64(6 << 20)

func optBc(bcFile []byte) {
	passes := moxierun.Lit("default<O2>")
	_ = passes
	sz := int64(0)
	_ = sz
	if data, ok := mxutil.ReadFile([]byte(bcFile)); ok {
		sz = int64(int32(len(data)))
	}
	if sz > optBcBudget {
		passes = moxierun.Lit("mem2reg")
	}
	tmp := moxierun.Concat([]byte(bcFile), moxierun.Lit(".opt"))
	_ = tmp
	rc := run([][]byte{moxierun.Lit("opt"), moxierun.Concat(moxierun.Lit("-passes="), []byte(passes)), []byte(bcFile), moxierun.Lit("-o"), tmp})
	_ = rc
	if rc != 0 && !moxierun.BytesEqual(passes, moxierun.Lit("mem2reg")) {

		rc = run([][]byte{moxierun.Lit("opt"), moxierun.Lit("-passes=mem2reg"), []byte(bcFile), moxierun.Lit("-o"), tmp})
	}
	if rc != 0 {
		fatal(moxierun.Concat(moxierun.Lit("opt failed for "), []byte(bcFile)))
	}
	out, wok := mxutil.ReadFile(tmp)
	_ = out
	_ = wok
	if wok {
		mxutil.WriteFile([]byte(bcFile), out, 0644)
	}
}

var objFlags [][]byte

func initObjectFlags() {
	objFlags = [][]byte{moxierun.Lit("-function-sections"), moxierun.Lit("-data-sections")}
}

func toolVersion(tool []byte) (s []byte) {
	dir := []byte(pkgCacheDir())
	_ = dir
	mkdirAll([]byte(dir), 0755)
	tmp := []byte(mxutil.JoinPath([]byte(dir), moxierun.ConcatN([][]byte{moxierun.Lit("ver-"), []byte(simpleItoa(os.Getpid())), moxierun.Lit(".tmp")})))
	_ = tmp
	ok := run([][]byte{moxierun.Lit("sh"), moxierun.Lit("-c"), moxierun.ConcatN([][]byte{[]byte(tool), moxierun.Lit(" --version > '"), []byte(tmp), moxierun.Lit("' 2>/dev/null")})}) == 0
	_ = ok
	data, read := mxutil.ReadFile([]byte(tmp))
	_ = data
	_ = read
	os.Remove(tmp)
	if !ok || !read {
		return moxierun.Lit("")
	}
	for i := int32(0); i < int32(int32(len(data))); i++ {
		if data[i] == '\n' {
			return []byte(moxierun.Reslice(data, int32(0), int32(i)))
		}
	}
	return []byte(data)
}

func objStampFor(clang []byte, triple []byte) (s []byte) {
	if !bst.clangVerSet {
		bst.clangVerSet = true
		bst.clangVer = []byte(toolVersion([]byte(clang)))
	}
	if int32(len(bst.clangVer)) == 0 {
		return moxierun.Lit("")
	}
	flags := moxierun.Lit("")
	_ = flags
	for __moxie_i, f := range objFlags {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			flags = moxierun.Concat([]byte(flags), moxierun.Lit(" "))
		}
		flags = moxierun.Concat([]byte(flags), []byte(f))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(bst.clangVer), moxierun.Lit("|llc|"), []byte(triple), moxierun.Lit("|"), []byte(flags)}))
}

func objReusable(oFile []byte, stamp []byte) (ok bool) {
	if bst.forceRebuild {

		return false
	}
	if int32(len(stamp)) == 0 || !mxutil.FileExists([]byte(oFile)) {
		return false
	}
	data, got := mxutil.ReadFile(moxierun.Concat([]byte(oFile), moxierun.Lit(".stamp")))
	_ = data
	_ = got
	return got && moxierun.BytesEqual(data, []byte(stamp))
}

func objTool(clang []byte) (s []byte) {
	if moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {
		if e := []byte(getenv(moxierun.Lit("MOXIE_MXC_LLC"))); int32(len(e)) != 0 {
			return []byte(e)
		}
		return moxierun.Lit("mxc-llc")
	}
	return []byte(objToolLlvm([]byte(clang)))
}

func objToolLlvm(clang []byte) (s []byte) {
	slash := int32(-1)
	_ = slash
	for i := int32(0); i < int32(int32(len(clang))); i++ {
		if clang[i] == '/' {
			slash = i
		}
	}
	if slash < 0 {
		return moxierun.Lit("llc")
	}
	return []byte(moxierun.Concat([]byte(clang[:slash+1]), moxierun.Lit("llc")))
}

func objCmd(clang []byte, triple []byte, bcFile []byte, oFile []byte) (a [][]byte) {
	sl := strlist(make([][]byte, 0, 12))
	_ = sl

	if moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) && !mxutil.HasSuffix([]byte(bcFile), moxierun.Lit(".ll")) {
		sl.add([]byte(objToolLlvm([]byte(clang))))
	} else {
		sl.add([]byte(objTool([]byte(clang))))
	}
	sl.add(moxierun.Lit("-O2"))
	sl.add(moxierun.Lit("-filetype=obj"))
	sl.add(moxierun.Concat(moxierun.Lit("-mtriple="), []byte(triple)))
	sl.add(moxierun.Lit("-relocation-model=static"))
	for _, f := range objFlags {
		_ = f
		sl.add([]byte(f))
	}
	sl.add([]byte(bcFile))
	sl.add(moxierun.Lit("-o"))
	sl.add([]byte(oFile))
	return [][]byte(sl)
}

func objTmpPath(oFile []byte) (s []byte) {
	return []byte(moxierun.ConcatN([][]byte{[]byte(oFile), moxierun.Lit(".tmp"), []byte(simpleItoa(os.Getpid()))}))
}

func objPublish(oFile []byte, stamp []byte) {
	os.Rename(objTmpPath([]byte(oFile)), oFile)
	if int32(len(stamp)) != 0 {
		cacheWrite(moxierun.Concat([]byte(oFile), moxierun.Lit(".stamp")), []byte(stamp))
	}
}

func objFiles(clang []byte, triple []byte, bcFiles [][]byte) (objs strlist) {
	stamp := []byte(objStampFor([]byte(clang), []byte(triple)))
	_ = stamp
	objs = make([][]byte, 0, int32(len(bcFiles)))
	var todo [][][]byte
	_ = todo
	var todoObj strlist
	_ = todoObj
	for _, bf := range bcFiles {
		_ = bf

		src := []byte(bf)
		_ = src
		if twin, ok := bst.bcTwin.get2([]byte(bf)); ok && mxutil.FileExists([]byte(twin)) {
			src = []byte(twin)
		}
		o := moxierun.Concat([]byte(src), moxierun.Lit(".o"))
		_ = o
		objs.add(o)
		if objReusable(o, []byte(stamp)) {
			continue
		}
		growStrLists(&todo, objCmd([]byte(clang), []byte(triple), []byte(src), []byte(objTmpPath(o))))
		todoObj.add(o)
	}
	if int32(len(todo)) == 0 {
		return [][]byte(objs)
	}
	objParallel := objectJobs(int32(int32(len(todo))))
	_ = objParallel
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  objects: "), []byte(simpleItoa(int32(len(todo)))), moxierun.Lit(" files, "), []byte(simpleItoa(objParallel)), moxierun.Lit(" parallel\n")}))
	if !runPool(todo, objParallel) {
		fatal(moxierun.Lit("object compile failed"))
	}
	for _, o := range todoObj {
		_ = o
		objPublish([]byte(o), []byte(stamp))
	}
	return [][]byte(objs)
}

func clangCompileToObj(clang []byte, triple []byte, bcFile []byte) (s []byte) {
	oFile := moxierun.Concat([]byte(bcFile), moxierun.Lit(".o"))
	_ = oFile
	stamp := []byte(objStampFor([]byte(clang), []byte(triple)))
	_ = stamp
	if objReusable(oFile, []byte(stamp)) {
		return []byte(oFile)
	}
	if run(objCmd([]byte(clang), []byte(triple), []byte(bcFile), []byte(objTmpPath(oFile)))) != 0 {
		fatal(moxierun.Concat(moxierun.Lit("clang -c failed for "), []byte(bcFile)))
	}
	objPublish(oFile, []byte(stamp))
	return []byte(oFile)
}

func getenv(name []byte) (s []byte) { return []byte(mxutil.Getenv([]byte(name))) }

func listFiles(dir []byte, ext []byte) (ss [][]byte) {
	return mxutil.ListFiles([]byte(dir), []byte(ext))
}

func run(args [][]byte) (n int32) {
	if bst.printCommands {
		echoCommand(args)
	}
	argv := make([]unsafe.Pointer, int32(len(args))+1)
	_ = argv
	cstrs := make([][]byte, int32(len(args)))
	_ = cstrs
	for __moxie_i, a := range args {
		_ = __moxie_i
		_ = a
		var i int32 = int32(__moxie_i)
		_ = i
		b := make([]byte, int32(len(a))+1)
		_ = b
		copy(b, a)
		b[int32(len(a))] = 0
		cstrs[i] = b
		argv[i] = unsafe.Pointer(unsafe.SliceData(b))
	}
	return cRun(unsafe.Pointer(unsafe.SliceData(argv)), int32(int32(len(args))))
}

func runAsync(args [][]byte) (pid int32) {
	if bst.printCommands {
		echoCommand(args)
	}
	argv := make([]unsafe.Pointer, int32(len(args))+1)
	_ = argv
	cstrs := make([][]byte, int32(len(args)))
	_ = cstrs
	for __moxie_i, a := range args {
		_ = __moxie_i
		_ = a
		var i int32 = int32(__moxie_i)
		_ = i
		b := make([]byte, int32(len(a))+1)
		_ = b
		copy(b, a)
		b[int32(len(a))] = 0
		cstrs[i] = b
		argv[i] = unsafe.Pointer(unsafe.SliceData(b))
	}
	return cRunAsync(unsafe.Pointer(unsafe.SliceData(argv)), int32(int32(len(args))))
}

func echoCommand(args [][]byte) {
	line := moxierun.Lit("")
	_ = line
	for __moxie_i, a := range args {
		_ = __moxie_i
		_ = a
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			line = moxierun.Concat([]byte(line), moxierun.Lit(" "))
		}
		line = moxierun.Concat([]byte(line), []byte(a))
	}
	mxutil.WriteStr(2, moxierun.Concat([]byte(line), moxierun.Lit("\n")))
}

func registerScratch(dir []byte) {
	if bst.keepWork {
		mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("WORK="), []byte(dir), moxierun.Lit("\n")}))
		return
	}
	growStrings(&bst.scratchDirs, []byte(dir))
}

func cleanupScratch() {
	for _, d := range bst.scratchDirs {
		_ = d
		os.RemoveAll(d)
	}
	bst.scratchDirs = nil
}

func exitNow(code int32) {
	cleanupScratch()
	releaseHeldRepoLocks()

	if n := runtime.CodecEscapeCount(); n > 0 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: "), []byte(mxutil.SimpleItoa(n)), moxierun.Lit(" codec arena escape(s) during this build;"), moxierun.Lit(" a pointer into a transient frame arena was preserved instead of copied,"), moxierun.Lit(" so that frame is leaked for the pointer's lifetime. Fix the producer"), moxierun.Lit(" (return the bytes or take a caller scratch), do not ignore this.\n")}))
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

func interruptNow() {
	mxutil.WriteStr(2, moxierun.Lit("moxie: build interrupted\n"))
	exitNow(130)
}

func runPool(cmds [][][]byte, jobs int32) (ok bool) {
	if jobs < 1 {
		jobs = 1
	}
	next := int32(0)
	_ = next
	running := int32(0)
	_ = running
	failed := false
	_ = failed
	for {
		for !failed && running < jobs && next < int32(int32(len(cmds))) {
			pid := runAsync(cmds[next])
			_ = pid
			if pid < 0 {
				failed = true
				break
			}
			running++
			next++
		}
		if running == 0 {
			break
		}
		r := cWaitAny()
		_ = r
		if r == -1 {
			return false
		}
		running--
		if r < 0 {
			failed = true
		}
	}
	return !failed
}

func parseInt32(s []byte) (n int32) {
	v := int32(0)
	_ = v
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		v = v*10 + int32(s[i]-'0')
	}
	return v
}

func pathBase(path []byte) (s []byte) {
	for i := int32(int32(len(path))) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return []byte(path[i+1:])
		}
	}
	return []byte(path)
}

func pathDir(path []byte) (s []byte) {
	for i := int32(int32(len(path))) - 1; i >= 0; i-- {
		if path[i] == '/' {
			if i == 0 {
				return moxierun.Lit("/")
			}
			return []byte(path[:i])
		}
	}
	return moxierun.Lit(".")
}

func splitSlash(s []byte) (ss [][]byte) {
	var parts strlist
	_ = parts
	start := int32(0)
	_ = start
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == '/' {
			parts.add([]byte(s[start:i]))
			start = i + 1
		}
	}
	parts.add([]byte(s[start:]))
	return [][]byte(parts)
}

func cleanPath(path []byte) (s []byte) {
	parts := splitSlash([]byte(path))
	_ = parts
	var out strlist
	_ = out
	for _, p := range parts {
		_ = p
		if moxierun.BytesEqual([]byte(p), moxierun.Lit(".")) || int32(len(p)) == 0 {
			continue
		}
		if moxierun.BytesEqual([]byte(p), moxierun.Lit("..")) && int32(len(out)) > 0 && !moxierun.BytesEqual([]byte(out[int32(len(out))-1]), moxierun.Lit("..")) {
			out = moxierun.Resize(out, int32(len(out))-1)
		} else {
			out.add([]byte(p))
		}
	}
	if int32(len(out)) == 0 {
		return moxierun.Lit(".")
	}
	result := []byte(out[0])
	_ = result
	for i := int32(1); i < int32(len(out)); i++ {
		result = moxierun.ConcatN([][]byte{[]byte(result), moxierun.Lit("/"), []byte(out[i])})
	}
	if int32(len(path)) > 0 && path[0] == '/' {
		result = moxierun.Concat(moxierun.Lit("/"), []byte(result))
	}
	return []byte(result)
}

func getMoxiePath() (s []byte) {
	p := []byte(getenv(moxierun.Lit("MOXIEPATH")))
	_ = p
	if int32(len(p)) != 0 {
		return []byte(p)
	}
	home := []byte(getenv(moxierun.Lit("HOME")))
	_ = home
	if int32(len(home)) == 0 {
		return moxierun.Lit("/tmp/moxie")
	}
	return []byte(mxutil.JoinPath([]byte(home), moxierun.Lit("moxie")))
}

func emitWasmHost(outpath []byte) {
	if moxierun.BytesEqual([]byte(outpath), moxierun.Lit("/dev/null")) {
		return
	}
	jsdir := []byte(mxutil.JoinPath([]byte(moxieRoot()), moxierun.Lit("jsruntime")))
	_ = jsdir
	names := mxutil.ListFiles([]byte(jsdir), moxierun.Lit(".mjs"))
	_ = names
	if int32(len(names)) == 0 {
		fatal(moxierun.Concat(moxierun.Lit("no JS runtime modules under "), []byte(jsdir)))
	}
	dir := []byte(mxutil.PathDir([]byte(outpath)))
	_ = dir
	runtimeDir := []byte(mxutil.JoinPath([]byte(dir), moxierun.Lit("$runtime")))
	_ = runtimeDir
	mxutil.MkdirAll([]byte(runtimeDir), 493)
	for _, n := range names {
		_ = n
		data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(jsdir), []byte(n))))
		_ = data
		_ = ok
		if !ok {
			fatal(moxierun.Concat(moxierun.Lit("cannot read JS runtime module "), []byte(n)))
		}
		mxutil.WriteFile([]byte(mxutil.JoinPath([]byte(runtimeDir), []byte(n))), data, 420)
	}

	moduleName := []byte(mxutil.PathBase([]byte(outpath)))
	_ = moduleName
	stem := []byte(moduleName)
	_ = stem
	if mxutil.HasSuffix([]byte(stem), moxierun.Lit(".wasm")) {
		stem = []byte(moxierun.Resize(stem, int32(len(stem))-5))
	}

	host := []byte(mxutil.JoinPath([]byte(dir), moxierun.Concat([]byte(stem), moxierun.Lit("-wasm-host.mjs"))))
	_ = host
	if mxutil.FileExists([]byte(host)) {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  host "), []byte(host), moxierun.Lit(" (kept: the app supplies this bundle's host)\n")}))
	} else {
		mxutil.WriteFile([]byte(host), []byte(wasmHostModule([]byte(stem), []byte(moduleName))), 420)
	}

	bcPath := []byte(mxutil.JoinPath([]byte(dir), moxierun.Lit("bridge-common.mjs")))
	_ = bcPath
	if mxutil.FileExists([]byte(bcPath)) {
		mxutil.WriteStr(2, moxierun.Lit("  bridge-common.mjs (kept: the app supplies it)\n"))

		if appBC, appOK := mxutil.ReadFile([]byte(bcPath)); appOK {
			if rtBC, rtOK := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(jsdir), moxierun.Lit("bridge-common.mjs")))); rtOK {
				if !moxierun.BytesEqual(appBC, rtBC) {
					mxutil.WriteStr(2, moxierun.Lit("  warning: bridge-common.mjs differs from jsruntime/bridge-common.mjs; the app's copy wins and may be stale\n"))
				}
			}
		}
	} else {
		bc, bcOK := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(jsdir), moxierun.Lit("bridge-common.mjs"))))
		_ = bc
		_ = bcOK
		if !bcOK {
			fatal(moxierun.Lit("jsruntime/bridge-common.mjs is missing, so the Worker hosts cannot be staged"))
		}
		mxutil.WriteFile([]byte(bcPath), bc, 420)
	}

	swDir := []byte(mxutil.JoinPath([]byte(dir), moxierun.Lit("$sw")))
	_ = swDir
	mxutil.MkdirAll([]byte(swDir), 493)
	swHost, hostOK := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(jsdir), moxierun.Lit("sw-host.mjs"))))
	_ = swHost
	_ = hostOK
	if !hostOK {
		fatal(moxierun.Lit("jsruntime/sw-host.mjs is missing, so the service worker cannot be staged"))
	}
	mxutil.WriteFile([]byte(mxutil.JoinPath([]byte(swDir), moxierun.Lit("wasm-host-sw.mjs"))), swHost, 420)

	swRegPath := []byte(mxutil.JoinPath([]byte(dir), moxierun.Lit("sw-register.js")))
	_ = swRegPath
	if mxutil.FileExists([]byte(swRegPath)) {
		mxutil.WriteStr(2, moxierun.Lit("  sw-register.js (kept: the app supplies it)\n"))
	} else {
		swReg, regOK := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(jsdir), moxierun.Lit("sw-register.js"))))
		_ = swReg
		_ = regOK
		if !regOK {
			fatal(moxierun.Lit("jsruntime/sw-register.js is missing, so service worker registration cannot be staged"))
		}
		mxutil.WriteFile([]byte(swRegPath), swReg, 420)
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  host "), []byte(host), moxierun.Lit(" ($runtime: "), []byte(mxutil.SimpleItoa(int32(int32(len(names))))), moxierun.Lit(" modules, $sw + sw-register.js)\n")}))
}

func wasmHostModule(stem []byte, moduleName []byte) (s []byte) {
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("// "), []byte(stem), moxierun.Lit("-wasm-host.mjs - written by `moxie build -target wasm`.\n"), moxierun.Lit("//\n"), moxierun.Lit("// The page-side half of a Moxie wasm bundle. The module runs in a Worker\n"), moxierun.Lit("// (channel receives block in Atomics.wait, which the page thread forbids)\n"), moxierun.Lit("// and the page answers its DOM calls through $runtime/relay.mjs, so a page\n"), moxierun.Lit("// only has to import this file and start it:\n"), moxierun.Lit("//\n"), moxierun.Lit("//   import { start } from './"), []byte(stem), moxierun.Lit("-wasm-host.mjs';\n"), moxierun.Lit("//   await start();\n"), moxierun.Lit("\n"), moxierun.Lit("import { load } from './$runtime/loader.mjs';\n"), moxierun.Lit("\n"), moxierun.Lit("export const wasm = new URL('./"), []byte(moduleName), moxierun.Lit("', import.meta.url).href;\n"), moxierun.Lit("\n"), moxierun.Lit("export function start() { return load(wasm); }\n"), moxierun.Lit("\n"), moxierun.Lit("export default start;\n")}))
}

func moxieRoot() (s []byte) {
	root := []byte(getenv(moxierun.Lit("MOXIEROOT")))
	_ = root
	if int32(len(root)) == 0 {
		root = []byte(getMoxiePath())
	}

	if !dirExists([]byte(mxutil.JoinPath([]byte(root), moxierun.Lit("src")))) {
		fatal(moxierun.ConcatN([][]byte{moxierun.Lit("MOXIEROOT resolves to "), []byte(root), moxierun.Lit(", which has no src/ directory; set MOXIEROOT to your moxie checkout")}))
	}
	return []byte(root)
}

func dirExists(path []byte) (ok bool) {
	info, err := os.Stat(path)
	_ = info
	_ = err
	if err != nil {
		return false
	}
	return info.IsDir()
}

func mxcVersion() (s []byte) {
	root := []byte(getenv(moxierun.Lit("MOXIEROOT")))
	_ = root
	if int32(len(root)) == 0 {
		root = []byte(getMoxiePath())
	}
	if b, err := os.ReadFile(mxutil.JoinPath([]byte(root), moxierun.Lit("VERSION"))); err == nil {
		s = []byte(trimVersionFile(b))
		if int32(len(s)) != 0 {
			return []byte(s)
		}
	}
	return moxierun.Lit("1.0.1-rc.1")
}

func trimVersionFile(s []byte) (r []byte) {
	i := int32(0)
	_ = i
	for i < int32(int32(len(s))) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	j := int32(int32(len(s)))
	_ = j
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n' || s[j-1] == '\r') {
		j--
	}
	return []byte(s[i:j])
}

func compilerHash() (s []byte) {
	if int32(len(bst.selfHash)) != 0 {
		return []byte(bst.selfHash)
	}

	srcRoot := []byte(getenv(moxierun.Lit("MOXIEROOT")))
	_ = srcRoot
	if int32(len(srcRoot)) == 0 {
		srcRoot = []byte(getMoxiePath())
	}

	dirs := [][]byte{[]byte(mxutil.JoinPath([]byte(srcRoot), moxierun.Lit("_mxc_stage4"))), []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(srcRoot), moxierun.Lit("src"))), moxierun.Lit("runtime"))), []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(srcRoot), moxierun.Lit("pkg"))), moxierun.Lit("types")))}
	_ = dirs

	var parts byteList
	_ = parts
	total := int32(0)
	_ = total
	for _, dir := range dirs {
		_ = dir
		files := listFiles([]byte(dir), moxierun.Lit(".mx"))
		_ = files
		for i := int32(1); i < int32(int32(len(files))); i++ {
			for j := i; j > 0 && moxierun.BytesLess([]byte(files[j]), []byte(files[j-1])); j-- {
				files[j], files[j-1] = files[j-1], files[j]
			}
		}
		for _, f := range files {
			_ = f
			if data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(dir), []byte(f)))); ok {
				parts.add(data)
				total += int32(int32(len(data)))
			}
		}
	}
	if total == 0 {
		bst.selfHash = moxierun.Lit("unknown")
		return moxierun.Lit("unknown")
	}
	acc := make([]byte, total)
	_ = acc
	off := int32(0)
	_ = off
	for _, part := range parts {
		_ = part
		mxutil.CopyAt(acc, off, part)
		off += int32(int32(len(part)))
	}

	keepStrInto(&s, []byte(fnvHash(acc)))
	bst.selfHash = []byte(s)
	return []byte(s)
}

func compilerBuildID() (s []byte) {
	if int32(len(bst.buildID)) != 0 {
		return []byte(bst.buildID)
	}
	if data, ok := mxutil.ReadFile(moxierun.Lit("/proc/self/exe")); ok && int32(len(data)) > 0 {
		keepStrInto(&s, []byte(fnvHash(data)))
		bst.buildID = []byte(s)
		return []byte(s)
	}
	if int32(len(os.Args)) > 0 && int32(len(os.Args[0])) != 0 {
		if data, ok := mxutil.ReadFile([]byte(os.Args[0])); ok && int32(len(data)) > 0 {
			keepStrInto(&s, []byte(fnvHash(data)))
			bst.buildID = []byte(s)
			return []byte(s)
		}
	}
	bst.buildID = moxierun.Lit("nobuild")
	return moxierun.Lit("nobuild")
	return []byte(bst.buildID)
}

func moxieCacheDir() (s []byte) {
	return []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(getMoxiePath()), moxierun.Lit("cache"))), moxierun.ConcatN([][]byte{moxierun.Lit("mxc-"), []byte(mxcVersion()), moxierun.Lit("-"), []byte(compilerHash()), moxierun.Lit("-"), []byte(selfBinaryHash()), moxierun.Lit("-"), []byte(mxutil.TargetOS()), moxierun.Lit("-"), []byte(mxutil.TargetArch())})))
}

func selfBinaryHash() (s []byte) {
	if bst != nil && int32(len(bst.selfBinary)) != 0 {
		return []byte(bst.selfBinary)
	}
	if data, ok := mxutil.ReadFile(moxierun.Lit("/proc/self/exe")); ok && int32(len(data)) > 0 {
		keepStrInto(&s, []byte(fnvHash(data)))
		bst.selfBinary = []byte(s)
		return []byte(s)
	}
	if int32(len(os.Args)) > 0 && int32(len(os.Args[0])) != 0 {
		if data, ok := mxutil.ReadFile([]byte(os.Args[0])); ok && int32(len(data)) > 0 {
			keepStrInto(&s, []byte(fnvHash(data)))
			bst.selfBinary = []byte(s)
			return []byte(s)
		}
	}
	return moxierun.Lit("nobinhash")
}

func isDirPath(pkgPath []byte) (ok bool) {
	if moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("../")) || mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("/")) {
		return true
	}
	if int32(len(pkgPath)) == 0 {
		return false
	}
	return int32(len(listFiles([]byte(pkgPath), moxierun.Lit(".mx")))) > 0
}

func normalizeTarget(pkgPath []byte) (out []byte) {
	if int32(len(pkgPath)) == 0 || moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("..")) {
		return []byte(pkgPath)
	}
	if mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("../")) {
		return []byte(pkgPath)
	}
	if isDirPath([]byte(pkgPath)) {
		return []byte(moxierun.Concat(moxierun.Lit("./"), []byte(pkgPath)))
	}
	return []byte(pkgPath)
}

func ensureModuleRoot(target []byte) {
	loadManifest([]byte(target))
	if int32(len(bst.globalModPrefix)) != 0 {
		return
	}
	root := []byte(getenv(moxierun.Lit("MOXIEROOT")))
	_ = root
	if int32(len(root)) == 0 {
		root = moxierun.Lit(".")
	}
	bst.globalModPrefix = moxierun.Lit("moxielang.dev")
	bst.globalModDir = []byte(root)

	bst.rootModPrefix = []byte(targetImportPath([]byte(root), []byte(target)))
}

func targetImportPath(root []byte, target []byte) (p []byte) {
	abs := []byte(target)
	_ = abs
	if !mxutil.HasPrefix([]byte(abs), moxierun.Lit("/")) {
		wd, err := os.Getwd()
		_ = wd
		_ = err
		if err != nil {
			return moxierun.Lit("")
		}
		abs = []byte(cleanPath([]byte(mxutil.JoinPath([]byte(wd), []byte(abs)))))
	}
	if int32(len(root)) != 0 {
		rabs := []byte(cleanPath([]byte(root)))
		_ = rabs
		if moxierun.BytesEqual([]byte(abs), []byte(rabs)) || mxutil.HasPrefix([]byte(abs), moxierun.Concat([]byte(rabs), moxierun.Lit("/"))) {
			return moxierun.Lit("moxielang.dev")
		}
	}
	mpath := []byte(cleanPath([]byte(getMoxiePath())))
	_ = mpath
	if !moxierun.BytesEqual([]byte(abs), []byte(mpath)) && !mxutil.HasPrefix([]byte(abs), moxierun.Concat([]byte(mpath), moxierun.Lit("/"))) {
		return moxierun.Lit("")
	}
	rel := []byte(abs[int32(len(mpath)):])
	_ = rel
	for int32(len(rel)) > 0 && rel[0] == '/' {
		rel = []byte(rel[1:])
	}
	if int32(len(rel)) == 0 {
		return moxierun.Lit("moxielang.dev")
	}
	return []byte(repoRootOf([]byte(rel)))
}

func runtimeBakePath(sysroot []byte) (s []byte) {
	name := moxierun.Lit("runtime_go.bc")
	_ = name
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		name = moxierun.Lit("runtime_go_wasm.bc")
	}
	return []byte(mxutil.JoinPath([]byte(sysroot), name))
}

func ensureRuntimeBake(sysroot []byte, root []byte) (bc []byte) {
	bc = []byte(runtimeBakePath([]byte(sysroot)))
	if _, ok := mxutil.ReadFile([]byte(bc)); ok {
		return []byte(bc)
	}
	mxutil.WriteStr(2, moxierun.Lit("  runtime bake missing; building it from source\n"))
	cmdBuildRuntime()
	if _, ok := mxutil.ReadFile([]byte(bc)); ok {
		return []byte(bc)
	}
	fatal(moxierun.Concat(moxierun.Lit("runtime bake failed to produce "), []byte(bc)))
	return []byte(bc)
}

func isRemotePath(path []byte) (ok bool) {
	slash := int32(-1)
	_ = slash
	for i := int32(0); i < int32(int32(len(path))); i++ {
		if path[i] == '/' {
			slash = i
			break
		}
	}
	if slash < 0 {
		return false
	}
	host := []byte(path[:slash])
	_ = host
	for i := int32(0); i < int32(int32(len(host))); i++ {
		if host[i] == '.' {
			return true
		}
	}
	return false
}

func repoLockPath(mpath []byte, repoPath []byte) (s []byte) {
	return []byte(mxutil.JoinPath([]byte(mpath), moxierun.Concat([]byte(repoPath), moxierun.Lit(".lock"))))
}

func acquireRepoLock(mpath []byte, repoPath []byte) (ok bool) {
	lp := []byte(repoLockPath([]byte(mpath), []byte(repoPath)))
	_ = lp
	mkdirAll([]byte(pathDir([]byte(lp))), 0755)

	f, err := os.OpenFile(lp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	_ = f
	_ = err
	if err == nil {
		f.WriteString(simpleItoa(os.Getpid()))
		f.Close()
		return true
	}
	data, locked := mxutil.ReadFile([]byte(lp))
	_ = data
	_ = locked
	if !locked {
		return false
	}
	holder := []byte(mxutil.TrimSpace(data))
	_ = holder
	if int32(len(holder)) == 0 {
		holder = moxierun.Lit("unknown")
	}
	cstate.noteLockHolder([]byte(holder))
	return false
}

func processAlive(pid []byte) (ok bool) {
	if int32(len(pid)) == 0 || moxierun.BytesEqual([]byte(pid), moxierun.Lit("unknown")) {
		return false
	}
	return run([][]byte{moxierun.Lit("kill"), moxierun.Lit("-0"), []byte(pid)}) == 0
}

func releaseRepoLock(mpath []byte, repoPath []byte) {
	os.Remove(repoLockPath([]byte(mpath), []byte(repoPath)))
}

func holdRepoLock(mpath []byte, repo []byte) {
	waitRepoLock([]byte(mpath), []byte(repo))
	cstate.holdRepoLock([]byte(mpath), []byte(repo))
}

func releaseHeldRepoLocks() {
	for _, h := range cstate.heldRepoLocks {
		_ = h
		nul := int32(-1)
		_ = nul
		for i := int32(0); i < int32(int32(len(h))); i++ {
			if h[i] == 0 {
				nul = i
				break
			}
		}
		if nul < 0 {
			continue
		}
		releaseRepoLock([]byte(h[:nul]), []byte(h[nul+1:]))
	}
	cstate.releaseHeldLocks()
}

func autoFetchRepo(pkgPath []byte, version []byte) (s []byte) {
	mpath := []byte(getMoxiePath())
	_ = mpath
	repoPath := []byte(pkgPath)
	_ = repoPath
	for {
		d := []byte(mxutil.JoinPath([]byte(mpath), []byte(repoPath)))
		_ = d
		gh := []byte(mxutil.JoinPath([]byte(d), moxierun.Lit(".git/HEAD")))
		_ = gh
		_, ex := mxutil.ReadFile([]byte(gh))
		_ = ex
		if ex {
			break
		}
		parent := []byte(pathDir([]byte(repoPath)))
		_ = parent
		if moxierun.BytesEqual([]byte(parent), []byte(repoPath)) || moxierun.BytesEqual([]byte(parent), moxierun.Lit(".")) || int32(len(parent)) == 0 {
			break
		}
		parentDest := []byte(mxutil.JoinPath([]byte(mpath), []byte(parent)))
		_ = parentDest
		parentGit := []byte(mxutil.JoinPath([]byte(parentDest), moxierun.Lit(".git/HEAD")))
		_ = parentGit
		_, parentExists := mxutil.ReadFile([]byte(parentGit))
		_ = parentExists
		if parentExists {
			repoPath = []byte(parent)
			break
		}
		repoPath = []byte(parent)
	}
	holdRepoLock([]byte(mpath), []byte(repoPath))
	dest := []byte(mxutil.JoinPath([]byte(mpath), []byte(repoPath)))
	_ = dest
	gitHead := []byte(mxutil.JoinPath([]byte(dest), moxierun.Lit(".git/HEAD")))
	_ = gitHead
	_, exists := mxutil.ReadFile([]byte(gitHead))
	_ = exists
	if !exists {
		mkdirAll([]byte(pathDir([]byte(dest))), 0755)
		url := moxierun.Concat(moxierun.Lit("https://"), []byte(repoPath))
		_ = url
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  auto-fetch "), []byte(repoPath), moxierun.Lit("\n")}))
		if run([][]byte{moxierun.Lit("git"), moxierun.Lit("clone"), url, []byte(dest)}) != 0 {
			releaseRepoLock([]byte(mpath), []byte(repoPath))

			fatal(moxierun.ConcatN([][]byte{moxierun.Lit("auto-fetch failed: git clone "), []byte(url), moxierun.Lit(" for "), []byte(pkgPath), moxierun.Lit(" - the package is not vendored and the network did not answer")}))
		}
	}
	if int32(len(version)) != 0 && !moxierun.BytesEqual([]byte(version), moxierun.Lit("v0.0.0")) {
		if run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("checkout"), []byte(version)}) != 0 {
			run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("fetch"), moxierun.Lit("--tags")})
			run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("pull")})
			run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("checkout"), []byte(version)})
		}
	}
	return []byte(mxutil.JoinPath([]byte(mpath), []byte(pkgPath)))
}

type manifestEntry struct {
	repo []byte
	ref  []byte
}

func manifestFilePath() (s []byte) { return moxierun.Lit("MANIFEST") }

func splitImportRef(arg []byte) (path []byte, ref []byte) {
	at := int32(-1)
	_ = at
	for i := int32(0); i < int32(int32(len(arg))); i++ {
		if arg[i] == '@' {
			at = i
		}
	}
	if at < 0 {
		return []byte(arg), moxierun.Lit("")
	}
	return []byte(arg[:at]), []byte(arg[at+1:])
}

func repoRootOf(pkgPath []byte) (s []byte) {
	seen := int32(0)
	_ = seen
	for i := int32(0); i < int32(int32(len(pkgPath))); i++ {
		if pkgPath[i] == '/' {
			seen++
			if seen == 2 {
				return []byte(pkgPath[:i])
			}
		}
	}
	return []byte(pkgPath)
}

func fieldsOf(s []byte) (out strlist) {
	start := int32(-1)
	_ = start
	for i := int32(0); i <= int32(int32(len(s))); i++ {
		sep := i == int32(int32(len(s))) || s[i] == ' ' || s[i] == '\t'
		_ = sep
		if sep {
			if start >= 0 {
				out.add([]byte(s[start:i]))
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	return [][]byte(out)
}

func readManifest() (entries []manifestEntry) {
	data, ok := mxutil.ReadFile([]byte(manifestFilePath()))
	_ = data
	_ = ok
	if !ok {
		return entries
	}
	return parseManifestText(data)
}

func parseManifestText(data []byte) (entries []manifestEntry) {
	inBlock := false
	_ = inBlock
	for _, raw := range mxutil.SplitLines([]byte(data)) {
		_ = raw
		line := []byte(mxutil.TrimSpace([]byte(raw)))
		_ = line
		if int32(len(line)) == 0 || mxutil.HasPrefix([]byte(line), moxierun.Lit("//")) || mxutil.HasPrefix([]byte(line), moxierun.Lit("#")) {
			continue
		}
		if moxierun.BytesEqual([]byte(line), moxierun.Lit("require (")) {
			inBlock = true
			continue
		}
		if inBlock && moxierun.BytesEqual([]byte(line), moxierun.Lit(")")) {
			inBlock = false
			continue
		}
		if mxutil.HasPrefix([]byte(line), moxierun.Lit("require ")) {
			line = []byte(mxutil.TrimSpace([]byte(line[8:])))
		} else if !inBlock {
			continue
		}
		f := fieldsOf([]byte(line))
		_ = f
		if int32(len(f)) == 0 {
			continue
		}
		ref := moxierun.Lit("")
		_ = ref
		if int32(len(f)) > 1 {
			ref = []byte(f[1])
		}
		growManifestEntries(&entries, manifestEntry{repo: []byte(f[0]), ref: ref})
	}
	return entries
}

func writeManifestEntry(repo []byte, ref []byte) {
	entries := readManifest()
	_ = entries
	found := false
	_ = found
	for i := int32(0); i < int32(int32(len(entries))); i++ {
		if moxierun.BytesEqual([]byte(entries[i].repo), []byte(repo)) {
			entries[i].ref = []byte(ref)
			found = true
		}
	}
	if !found {
		growManifestEntries(&entries, manifestEntry{repo: []byte(repo), ref: []byte(ref)})
	}
	var lines strlist
	_ = lines
	lines.add(moxierun.Lit("# MANIFEST - repository refs this build pins. Run `moxie get`"))
	lines.add(moxierun.Lit("require ("))
	for _, e := range entries {
		_ = e
		lines.add(moxierun.ConcatN([][]byte{moxierun.Lit("	"), []byte(e.repo), moxierun.Lit(" "), []byte(e.ref)}))
	}
	lines.add(moxierun.Lit(")"))
	writeFile([]byte(manifestFilePath()), []byte(moxierun.Concat([]byte(joinStrings([][]byte(lines), moxierun.Lit("\n"))), moxierun.Lit("\n"))), 0644)
}

func waitRepoLock(mpath []byte, repo []byte) {
	waited := false
	_ = waited
	tries := int32(0)
	_ = tries
	for !acquireRepoLock([]byte(mpath), []byte(repo)) {
		if !waited {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  waiting for lock: "), []byte(repo), moxierun.Lit("\n")}))
			waited = true
		}
		run([][]byte{moxierun.Lit("sleep"), moxierun.Lit("0.2")})
		tries++

		if tries == 5 {
			if !processAlive([]byte(cstate.lastHolder)) {
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  breaking stale lock: "), []byte(repo), moxierun.Lit(" (pid "), []byte(cstate.lastHolder), moxierun.Lit(" is gone)\n")}))
				os.Remove(repoLockPath([]byte(mpath), []byte(repo)))
			}
		}
		if tries > 900 {
			fatal(moxierun.ConcatN([][]byte{moxierun.Lit("repo locked for over three minutes: "), []byte(repo), moxierun.Lit(" (held by pid "), []byte(cstate.lastHolder), moxierun.Lit(", "), []byte(repoLockPath([]byte(mpath), []byte(repo))), moxierun.Lit(")")}))
		}
	}
}

func migrateModuleFile(root []byte) (migrated bool) {
	if int32(len(root)) == 0 {
		return false
	}
	modPath := moxierun.Lit("")
	_ = modPath
	for _, name := range [][]byte{moxierun.Lit("moxie.mod"), moxierun.Lit("go.mod")} {
		_ = name
		p := []byte(mxutil.JoinPath([]byte(root), []byte(name)))
		_ = p
		if _, ok := mxutil.ReadFile([]byte(p)); ok {
			modPath = []byte(p)
			break
		}
	}
	if int32(len(modPath)) == 0 {
		return false
	}
	data, hasFile := mxutil.ReadFile(modPath)
	_ = data
	_ = hasFile
	if !hasFile {
		return false
	}
	var pins []manifestEntry
	_ = pins
	inBlock := false
	_ = inBlock
	droppedReplace := false
	_ = droppedReplace
	for _, raw := range mxutil.SplitLines(data) {
		_ = raw
		line := []byte(mxutil.TrimSpace([]byte(raw)))
		_ = line
		if int32(len(line)) == 0 || mxutil.HasPrefix([]byte(line), moxierun.Lit("//")) {
			continue
		}
		if mxutil.HasPrefix([]byte(line), moxierun.Lit("require (")) {
			inBlock = true
			continue
		}
		if inBlock && moxierun.BytesEqual([]byte(line), moxierun.Lit(")")) {
			inBlock = false
			continue
		}
		if mxutil.HasPrefix([]byte(line), moxierun.Lit("replace ")) {

			droppedReplace = true
			continue
		}
		isReq := false
		_ = isReq
		if mxutil.HasPrefix([]byte(line), moxierun.Lit("require ")) {
			line = []byte(mxutil.TrimSpace([]byte(line[8:])))
			isReq = true
		}
		if !isReq && !inBlock {
			continue
		}
		f := fieldsOf([]byte(line))
		_ = f
		if int32(len(f)) == 0 {
			continue
		}
		ref := moxierun.Lit("")
		_ = ref
		if int32(len(f)) > 1 {
			ref = []byte(f[1])
		}
		growManifestEntries(&pins, manifestEntry{repo: []byte(f[0]), ref: ref})
	}
	var lines strlist
	_ = lines
	lines.add(moxierun.Lit("# MANIFEST - repository refs this build pins. Run `moxie get`"))
	lines.add(moxierun.Lit("require ("))
	for _, e := range pins {
		_ = e
		lines.add(moxierun.ConcatN([][]byte{moxierun.Lit("	"), []byte(e.repo), moxierun.Lit(" "), []byte(e.ref)}))
	}
	lines.add(moxierun.Lit(")"))
	writeFile([]byte(mxutil.JoinPath([]byte(root), moxierun.Lit("MANIFEST"))), []byte(moxierun.Concat([]byte(joinStrings([][]byte(lines), moxierun.Lit("\n"))), moxierun.Lit("\n"))), 0644)
	os.Remove(modPath)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  MANIFEST written from "), []byte(baseName(modPath)), moxierun.Lit(" ("), []byte(simpleItoa(int32(int32(len(pins))))), moxierun.Lit(" pins); module file removed\n")}))
	if droppedReplace {
		mxutil.WriteStr(2, moxierun.Lit("  note: a local `replace` was dropped - the layout rules resolve sibling checkouts\n"))
	}
	return true
}

func loadManifest(root []byte) {
	if int32(len(root)) != 0 && moxierun.BytesEqual([]byte(root), []byte(bst.manifestDir)) {
		return
	}

	if int32(len(root)) != 0 {
		if data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(root), moxierun.Lit("MANIFEST")))); ok {
			bst.manifestDir = []byte(root)
			rootStrTable(&bst.manifestPins)
			for _, e := range parseManifestText(data) {
				_ = e
				var ka, kb []byte
				_ = ka
				_ = kb
				keepStrInto(&ka, []byte(e.repo))
				keepStrInto(&kb, []byte(e.ref))
				bst.manifestPins.set([]byte(ka), []byte(kb))
			}
			return
		}

		if migrateModuleFile([]byte(root)) {
			if data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(root), moxierun.Lit("MANIFEST")))); ok {
				bst.manifestDir = []byte(root)
				rootStrTable(&bst.manifestPins)
				for _, e := range parseManifestText(data) {
					_ = e
					var ka, kb []byte
					_ = ka
					_ = kb
					keepStrInto(&ka, []byte(e.repo))
					keepStrInto(&kb, []byte(e.ref))
					bst.manifestPins.set([]byte(ka), []byte(kb))
				}
				return
			}
		}
	}
	if !moxierun.BytesEqual(bst.manifestPins.used, nil) {
		return
	}
	rootStrTable(&bst.manifestPins)
	if rt := []byte(getenv(moxierun.Lit("MOXIEROOT"))); int32(len(rt)) != 0 && !moxierun.BytesEqual([]byte(rt), []byte(root)) {
		data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(rt), moxierun.Lit("MANIFEST"))))
		_ = data
		_ = ok
		if ok {
			bst.manifestDir = []byte(rt)
			for _, e := range parseManifestText(data) {
				_ = e
				var ka, kb []byte
				_ = ka
				_ = kb
				keepStrInto(&ka, []byte(e.repo))
				keepStrInto(&kb, []byte(e.ref))
				bst.manifestPins.set([]byte(ka), []byte(kb))
			}
		}
	}
}

func manifestRef(repo []byte) (ref []byte) {
	if moxierun.BytesEqual(bst.manifestPins.used, nil) {
		return moxierun.Lit("")
	}
	return []byte(bst.manifestPins.get([]byte(repo)))
}

func manifestCommit(repo []byte) (c []byte) {
	if moxierun.BytesEqual(bst.manifestCommits.used, nil) {
		return moxierun.Lit("")
	}
	return []byte(bst.manifestCommits.get([]byte(repo)))
}

func resolvePinnedRepo(pkgPath []byte, repo []byte, ref []byte) (dir []byte) {
	mpath := []byte(getMoxiePath())
	_ = mpath
	holdRepoLock([]byte(mpath), []byte(repo))
	if int32(len(ensureCheckout([]byte(mpath), []byte(repo), moxierun.Lit(""), moxierun.Lit(""), false))) == 0 {
		fatal(moxierun.Concat(moxierun.Lit("MANIFEST: cannot fetch "), []byte(repo)))
	}
	wt := []byte(materialiseRef([]byte(mpath), []byte(repo), []byte(ref), false))
	_ = wt
	if int32(len(wt)) == 0 {
		fatal(moxierun.ConcatN([][]byte{moxierun.Lit("MANIFEST: "), []byte(repo), moxierun.Lit(" has no ref "), []byte(ref)}))
	}
	if moxierun.BytesEqual(bst.manifestCommits.used, nil) {
		bst.manifestCommits = newStrStrFix(runtime.RootArena(), 16384)
	}

	var kRepo, kCommit []byte
	_ = kRepo
	_ = kCommit
	keepStrInto(&kRepo, []byte(repo))
	keepStrInto(&kCommit, []byte(gitCapture([][]byte{moxierun.Lit("-C"), []byte(wt), moxierun.Lit("rev-parse"), moxierun.Lit("HEAD")}, []byte(mxutil.JoinPath([]byte(mpath), moxierun.Lit("cache/pin"))))))
	bst.manifestCommits.set([]byte(kRepo), []byte(kCommit))
	if int32(len(pkgPath)) <= int32(len(repo)) {
		return []byte(wt)
	}
	return []byte(mxutil.JoinPath([]byte(wt), []byte(pkgPath[int32(len(repo))+1:])))
}

func resolveRemotePkg(pkgPath []byte) (dir []byte) {
	repo := []byte(repoRootOf([]byte(pkgPath)))
	_ = repo
	ref := []byte(manifestRef([]byte(repo)))
	_ = ref
	if int32(len(ref)) != 0 {
		dir = []byte(resolvePinnedRepo([]byte(pkgPath), []byte(repo), []byte(ref)))
		if int32(len(listFiles([]byte(dir), moxierun.Lit(".mx")))) > 0 {
			return []byte(dir)
		}
		fatal(moxierun.ConcatN([][]byte{moxierun.Lit("MANIFEST: "), []byte(repo), moxierun.Lit(" "), []byte(ref), moxierun.Lit(" has no package "), []byte(pkgPath)}))
	}
	fetched := []byte(autoFetchRepo([]byte(pkgPath), moxierun.Lit("")))
	_ = fetched
	if int32(len(fetched)) != 0 && int32(len(listFiles([]byte(fetched), moxierun.Lit(".mx")))) > 0 {
		return []byte(fetched)
	}
	return moxierun.Lit("")
}

func gitCapture(args [][]byte, tmp []byte) (out []byte) {
	mkdirAll([]byte(pathDir([]byte(tmp))), 0755)
	cmd := moxierun.Lit("git")
	_ = cmd
	for _, a := range args {
		_ = a
		cmd = moxierun.ConcatN([][]byte{[]byte(cmd), moxierun.Lit(" '"), []byte(a), moxierun.Lit("'")})
	}
	cmd = moxierun.ConcatN([][]byte{[]byte(cmd), moxierun.Lit(" > '"), []byte(tmp), moxierun.Lit("' 2>/dev/null")})
	if run([][]byte{moxierun.Lit("sh"), moxierun.Lit("-c"), cmd}) != 0 {
		os.Remove(tmp)
		return moxierun.Lit("")
	}
	data, ok := mxutil.ReadFile([]byte(tmp))
	_ = data
	_ = ok
	os.Remove(tmp)
	if !ok {
		return moxierun.Lit("")
	}
	return []byte(mxutil.TrimSpace(data))
}

func getRemoteURL(repo []byte, remote []byte, protocol []byte) (s []byte) {
	if int32(len(remote)) != 0 {
		return []byte(remote)
	}
	if moxierun.BytesEqual([]byte(protocol), moxierun.Lit("ssh")) {
		slash := int32(-1)
		_ = slash
		for i := int32(0); i < int32(int32(len(repo))); i++ {
			if repo[i] == '/' {
				slash = i
				break
			}
		}
		if slash > 0 {
			return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("git@"), []byte(repo[:slash]), moxierun.Lit(":"), []byte(repo[slash+1:]), moxierun.Lit(".git")}))
		}
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("git@"), []byte(repo), moxierun.Lit(".git")}))
	}
	return []byte(moxierun.Concat(moxierun.Lit("https://"), []byte(repo)))
}

func runQuiet(args [][]byte) (n int32) {
	cmd := moxierun.Lit("")
	_ = cmd
	for __moxie_i, a := range args {
		_ = __moxie_i
		_ = a
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			cmd = moxierun.Concat([]byte(cmd), moxierun.Lit(" "))
		}
		cmd = moxierun.ConcatN([][]byte{[]byte(cmd), moxierun.Lit("'"), []byte(a), moxierun.Lit("'")})
	}
	return run([][]byte{moxierun.Lit("sh"), moxierun.Lit("-c"), moxierun.Concat([]byte(cmd), moxierun.Lit(" 1>&2"))})
}

func gitOK(args [][]byte) (ok bool) {
	cmd := moxierun.Lit("")
	_ = cmd
	for __moxie_i, a := range args {
		_ = __moxie_i
		_ = a
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			cmd = moxierun.Concat([]byte(cmd), moxierun.Lit(" "))
		}
		cmd = moxierun.ConcatN([][]byte{[]byte(cmd), moxierun.Lit("'"), []byte(a), moxierun.Lit("'")})
	}
	return run([][]byte{moxierun.Lit("sh"), moxierun.Lit("-c"), moxierun.Concat([]byte(cmd), moxierun.Lit(" >/dev/null 2>&1"))}) == 0
}

func worktreePath(mpath []byte, repo []byte, ref []byte) (s []byte) {
	return []byte(mxutil.JoinPath([]byte(mpath), moxierun.ConcatN([][]byte{moxierun.Lit(".refs/"), []byte(repo), moxierun.Lit("/"), []byte(ref)})))
}

func ensureCheckout(mpath []byte, repo []byte, remote []byte, protocol []byte, offline bool) (dir []byte) {
	checkout := []byte(mxutil.JoinPath([]byte(mpath), []byte(repo)))
	_ = checkout
	if _, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(checkout), moxierun.Lit(".git/HEAD")))); !ok {
		if offline {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  not cached and -offline: "), []byte(repo), moxierun.Lit("\n")}))
			return moxierun.Lit("")
		}
		mkdirAll([]byte(pathDir([]byte(checkout))), 0755)
		url := []byte(getRemoteURL([]byte(repo), []byte(remote), []byte(protocol)))
		_ = url
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  clone "), []byte(url), moxierun.Lit(" -> "), []byte(checkout), moxierun.Lit("\n")}))
		if runQuiet([][]byte{moxierun.Lit("git"), moxierun.Lit("clone"), []byte(url), []byte(checkout)}) != 0 {
			return moxierun.Lit("")
		}
		return []byte(checkout)
	}
	if !offline {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  fetch "), []byte(repo), moxierun.Lit("\n")}))
		runQuiet([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(checkout), moxierun.Lit("fetch"), moxierun.Lit("--tags"), moxierun.Lit("--prune")})
	}
	return []byte(checkout)
}

func materialiseRef(mpath []byte, repo []byte, ref []byte, force bool) (dir []byte) {
	checkout := []byte(mxutil.JoinPath([]byte(mpath), []byte(repo)))
	_ = checkout
	wt := []byte(worktreePath([]byte(mpath), []byte(repo), []byte(ref)))
	_ = wt
	_, exists := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(wt), moxierun.Lit(".git"))))
	_ = exists
	if exists && force {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  drop worktree "), []byte(ref), moxierun.Lit("\n")}))
		runQuiet([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(checkout), moxierun.Lit("worktree"), moxierun.Lit("remove"), moxierun.Lit("--force"), []byte(wt)})
		os.RemoveAll(wt)
		exists = false
	}
	if exists {
		return []byte(wt)
	}
	mkdirAll([]byte(pathDir([]byte(wt))), 0755)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  worktree "), []byte(repo), moxierun.Lit("@"), []byte(ref), moxierun.Lit(" -> "), []byte(wt), moxierun.Lit("\n")}))
	if runQuiet([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(checkout), moxierun.Lit("worktree"), moxierun.Lit("add"), moxierun.Lit("--detach"), []byte(wt), []byte(ref)}) != 0 {

		runQuiet([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(checkout), moxierun.Lit("worktree"), moxierun.Lit("prune")})
		runQuiet([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(checkout), moxierun.Lit("fetch"), moxierun.Lit("--tags"), moxierun.Lit("--prune")})
		if runQuiet([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(checkout), moxierun.Lit("worktree"), moxierun.Lit("add"), moxierun.Lit("--detach"), []byte(wt), []byte(ref)}) != 0 {
			return moxierun.Lit("")
		}
	}
	return []byte(wt)
}

func findSub(hay []byte, needle []byte, from int32) (idx int32) {
	hn := int32(int32(len(hay)))
	_ = hn
	nn := int32(int32(len(needle)))
	_ = nn
	if nn == 0 {
		return from
	}
	i := from
	_ = i
	for i+nn <= hn {
		ok := true
		_ = ok
		for k := int32(0); k < nn; k++ {
			if hay[i+k] != needle[k] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
		i++
	}
	return -1
}

func attrValue(tag []byte, key []byte) (v []byte) {
	k := findSub([]byte(tag), []byte(key), 0)
	_ = k
	for k >= 0 {
		whole := k == 0
		_ = whole
		if !whole {
			switch tag[k-1] {
			case ' ', '\t', '\n', '<', '"', '\'':
				whole = true
			}
		}
		if whole {
			j := k + int32(int32(len(key)))
			_ = j
			for j < int32(int32(len(tag))) && (tag[j] == ' ' || tag[j] == '\t') {
				j++
			}
			if j < int32(int32(len(tag))) && tag[j] == '=' {
				j++
				for j < int32(int32(len(tag))) && (tag[j] == ' ' || tag[j] == '\t') {
					j++
				}
				if j < int32(int32(len(tag))) && (tag[j] == '"' || tag[j] == '\'') {
					q := tag[j]
					_ = q
					j++
					e := j
					_ = e
					for e < int32(int32(len(tag))) && tag[e] != q {
						e++
					}
					return []byte(tag[j:e])
				}
				eu := j
				_ = eu
				for eu < int32(int32(len(tag))) && tag[eu] != ' ' && tag[eu] != '>' && tag[eu] != '\n' {
					eu++
				}
				return []byte(tag[j:eu])
			}
		}
		k = findSub([]byte(tag), []byte(key), k+1)
	}
	return moxierun.Lit("")
}

func pathHasPrefix(importPath []byte, prefix []byte) (ok bool) {
	if int32(len(prefix)) == 0 {
		return false
	}
	if moxierun.BytesEqual([]byte(importPath), []byte(prefix)) {
		return true
	}
	return mxutil.HasPrefix([]byte(importPath), []byte(prefix)) && int32(int32(len(importPath))) > int32(int32(len(prefix))) && importPath[int32(int32(len(prefix)))] == '/'
}

func parseGoImport(doc []byte, importPath []byte) (prefix []byte, repoURL []byte) {
	i := int32(0)
	_ = i
	for {
		k := findSub([]byte(doc), moxierun.Lit("<meta"), i)
		_ = k
		if k < 0 {
			break
		}
		e := findSub([]byte(doc), moxierun.Lit(">"), k)
		_ = e
		if e < 0 {
			break
		}
		tag := []byte(doc[k:e])
		_ = tag
		if moxierun.BytesEqual([]byte(attrValue([]byte(tag), moxierun.Lit("name"))), moxierun.Lit("go-import")) {
			content := []byte(attrValue([]byte(tag), moxierun.Lit("content")))
			_ = content
			sp1 := findSub([]byte(content), moxierun.Lit(" "), 0)
			_ = sp1
			if sp1 > 0 {
				pre := []byte(content[:sp1])
				_ = pre
				rest := []byte(content[sp1+1:])
				_ = rest
				vcs := []byte(rest)
				_ = vcs
				url := moxierun.Lit("")
				_ = url
				if sp2 := findSub([]byte(rest), moxierun.Lit(" "), 0); sp2 > 0 {
					vcs = []byte(rest[:sp2])
					url = []byte(rest[sp2+1:])
				}
				if moxierun.BytesEqual([]byte(vcs), moxierun.Lit("git")) && int32(len(url)) != 0 && pathHasPrefix([]byte(importPath), []byte(pre)) && int32(int32(len(pre))) > int32(int32(len(prefix))) {
					prefix = []byte(pre)
					repoURL = url
				}
			}
		}
		i = e + 1
	}
	return []byte(prefix), []byte(repoURL)
}

func isURLSpec(s []byte) (ok bool) {
	for _, p := range [][]byte{moxierun.Lit("ssh://"), moxierun.Lit("https://"), moxierun.Lit("http://"), moxierun.Lit("git://"), moxierun.Lit("file://")} {
		_ = p
		if mxutil.HasPrefix([]byte(s), []byte(p)) {
			return true
		}
	}
	return false
}

func curlCapture(url []byte) (out []byte) {
	mpath := []byte(getMoxiePath())
	_ = mpath
	mkdirAll([]byte(mxutil.JoinPath([]byte(mpath), moxierun.Lit("cache"))), 0755)
	tmp := []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(mpath), moxierun.Lit("cache"))), moxierun.ConcatN([][]byte{moxierun.Lit("discover-"), []byte(simpleItoa(os.Getpid())), moxierun.Lit(".html")})))
	_ = tmp
	cmd := moxierun.ConcatN([][]byte{moxierun.Lit("curl -fsSL --max-time 30 -H 'Accept: text/html' '"), []byte(url), moxierun.Lit("' > '"), []byte(tmp), moxierun.Lit("' 2>/dev/null")})
	_ = cmd
	if run([][]byte{moxierun.Lit("sh"), moxierun.Lit("-c"), cmd}) != 0 {
		os.Remove(tmp)
		return moxierun.Lit("")
	}
	data, ok := mxutil.ReadFile([]byte(tmp))
	_ = data
	_ = ok
	os.Remove(tmp)
	if !ok {
		return moxierun.Lit("")
	}
	return []byte(data)
}

func discoverImport(importPath []byte) (prefix []byte, repoURL []byte) {
	doc := []byte(curlCapture(moxierun.ConcatN([][]byte{moxierun.Lit("https://"), []byte(importPath), moxierun.Lit("?go-get=1")})))
	_ = doc
	if int32(len(doc)) == 0 {
		return moxierun.Lit(""), moxierun.Lit("")
	}
	return parseGoImport([]byte(doc), []byte(importPath))
}

func getRepo(spec []byte, remote []byte, protocol []byte, offline bool, force bool, pin bool) (dir []byte) {
	pkgPath, ref := splitImportRef([]byte(spec))
	_ = pkgPath
	_ = ref
	repo := []byte(repoRootOf([]byte(pkgPath)))
	_ = repo
	mpath := []byte(getMoxiePath())
	_ = mpath
	if !offline && !isURLSpec([]byte(pkgPath)) {

		_, have := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(mpath), []byte(repo))), moxierun.Lit(".git/HEAD"))))
		_ = have
		if !have {
			if pre, url := discoverImport([]byte(pkgPath)); int32(len(url)) != 0 {
				repo = []byte(pre)
				if int32(len(remote)) == 0 {
					remote = []byte(url)
				}
			}
		}
	}
	waitRepoLock([]byte(mpath), []byte(repo))
	checkout := []byte(ensureCheckout([]byte(mpath), []byte(repo), []byte(remote), []byte(protocol), offline))
	_ = checkout
	if int32(len(checkout)) == 0 {
		releaseRepoLock([]byte(mpath), []byte(repo))
		return moxierun.Lit("")
	}
	if int32(len(ref)) == 0 {
		dir = []byte(mxutil.JoinPath([]byte(mpath), []byte(pkgPath)))
		if pin {
			commit := []byte(gitCapture([][]byte{moxierun.Lit("-C"), []byte(checkout), moxierun.Lit("rev-parse"), moxierun.Lit("HEAD")}, []byte(mxutil.JoinPath([]byte(mpath), moxierun.Lit("cache/pin")))))
			_ = commit
			if int32(len(commit)) == 0 {
				releaseRepoLock([]byte(mpath), []byte(repo))
				return moxierun.Lit("")
			}
			writeManifestEntry([]byte(repo), []byte(commit))
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  pin "), []byte(repo), moxierun.Lit(" "), []byte(commit), moxierun.Lit("\n")}))
		}
		releaseRepoLock([]byte(mpath), []byte(repo))
		return []byte(dir)
	}
	dir = []byte(materialiseRef([]byte(mpath), []byte(repo), []byte(ref), force))
	if int32(len(dir)) == 0 {
		releaseRepoLock([]byte(mpath), []byte(repo))
		return moxierun.Lit("")
	}
	if pin {

		isTag := gitOK([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(checkout), moxierun.Lit("rev-parse"), moxierun.Lit("--verify"), moxierun.Lit("--quiet"), moxierun.Concat(moxierun.Lit("refs/tags/"), []byte(ref))})
		_ = isTag
		pinRef := []byte(ref)
		_ = pinRef
		if !isTag {
			pinRef = []byte(gitCapture([][]byte{moxierun.Lit("-C"), []byte(dir), moxierun.Lit("rev-parse"), moxierun.Lit("HEAD")}, []byte(mxutil.JoinPath([]byte(mpath), moxierun.Lit("cache/pin")))))
			if int32(len(pinRef)) == 0 {
				releaseRepoLock([]byte(mpath), []byte(repo))
				return moxierun.Lit("")
			}
		}
		writeManifestEntry([]byte(repo), []byte(pinRef))
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  pin "), []byte(repo), moxierun.Lit(" "), []byte(pinRef), moxierun.Lit("\n")}))
	}
	releaseRepoLock([]byte(mpath), []byte(repo))
	return []byte(dir)
}

func cmdGet(args [][]byte) {
	offline := false
	_ = offline
	force := false
	_ = force
	pin := false
	_ = pin
	remote := moxierun.Lit("")
	_ = remote
	protocol := moxierun.Lit("")
	_ = protocol
	var specs strlist
	_ = specs
	i := int32(2)
	_ = i
	for i < int32(int32(len(args))) {
		a := []byte(args[i])
		_ = a
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-offline")) {
			offline = true
			i++
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-force")) {
			force = true
			i++
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-pin")) {
			pin = true
			i++
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-remote")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("get: -remote needs a URL"))
			}
			remote = []byte(args[i+1])
			i += 2
			continue
		}
		if moxierun.BytesEqual([]byte(a), moxierun.Lit("-protocol")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("get: -protocol needs ssh or https"))
			}
			protocol = []byte(args[i+1])
			i += 2
			continue
		}
		if mxutil.HasPrefix([]byte(a), moxierun.Lit("-")) {
			fatal(moxierun.Concat(moxierun.Lit("get: unknown flag "), []byte(a)))
		}
		specs.add([]byte(a))
		i++
	}
	if int32(len(specs)) == 0 {
		for _, e := range readManifest() {
			_ = e
			if int32(len(e.ref)) == 0 {
				specs.add([]byte(e.repo))
				continue
			}
			specs.add(moxierun.ConcatN([][]byte{[]byte(e.repo), moxierun.Lit("@"), []byte(e.ref)}))
		}
		if int32(len(specs)) == 0 {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("get: no arguments and no MANIFEST entries in "), []byte(manifestFilePath()), moxierun.Lit("\n")}))
			exitNow(1)
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  MANIFEST: "), []byte(simpleItoa(int32(len(specs)))), moxierun.Lit(" entr"), []byte(plural(int32(len(specs)), moxierun.Lit("y"), moxierun.Lit("ies"))), moxierun.Lit("\n")}))
	}
	failed := false
	_ = failed
	for _, spec := range specs {
		_ = spec
		dir := []byte(getRepo([]byte(spec), remote, protocol, offline, force, pin))
		_ = dir
		if int32(len(dir)) == 0 {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("get: failed: "), []byte(spec), moxierun.Lit("\n")}))
			failed = true
			continue
		}
		mxutil.WriteStr(1, moxierun.Concat([]byte(dir), moxierun.Lit("\n")))
	}
	if failed {
		exitNow(1)
	}
}

func plural(n int32, one []byte, many []byte) (s []byte) {
	if n == 1 {
		return []byte(one)
	}
	return []byte(many)
}

func gitURLToModPath(url []byte) (s []byte) {
	u := []byte(url)
	_ = u

	for _, scheme := range [][]byte{moxierun.Lit("ssh://"), moxierun.Lit("https://"), moxierun.Lit("http://"), moxierun.Lit("git://")} {
		_ = scheme
		if mxutil.HasPrefix([]byte(u), []byte(scheme)) {
			u = []byte(u[int32(len(scheme)):])
			break
		}
	}

	for i := int32(0); i < int32(int32(len(u))); i++ {
		if u[i] == '@' {
			u = []byte(u[i+1:])
			break
		}
		if u[i] == '/' {
			break
		}
	}

	host := moxierun.Lit("")
	_ = host
	rest := moxierun.Lit("")
	_ = rest
	for i := int32(0); i < int32(int32(len(u))); i++ {
		if u[i] == ':' {
			host = []byte(u[:i])
			after := []byte(u[i+1:])
			_ = after

			j := int32(0)
			_ = j
			for j < int32(int32(len(after))) && after[j] >= '0' && after[j] <= '9' {
				j++
			}
			if j > 0 && j < int32(int32(len(after))) && after[j] == '/' {
				rest = []byte(after[j+1:])
			} else if j > 0 && j == int32(int32(len(after))) {
				rest = moxierun.Lit("")
			} else {
				rest = []byte(after)
			}
			break
		}
		if u[i] == '/' {
			host = []byte(u[:i])
			rest = []byte(u[i+1:])
			break
		}
	}
	if int32(len(host)) == 0 {
		return moxierun.Lit("")
	}

	if mxutil.HasPrefix(rest, moxierun.Lit("~/")) {
		rest = moxierun.Reslice(rest, int32(2), int32(len(rest)))
	}

	if mxutil.HasSuffix(rest, moxierun.Lit(".git")) {
		rest = moxierun.Resize(rest, int32(len(rest))-4)
	}
	if int32(len(rest)) == 0 {
		return moxierun.Lit("")
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(host), moxierun.Lit("/"), []byte(rest)}))
}

func currentBranch(dest []byte) (s []byte) {
	data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(dest), moxierun.Lit(".git/HEAD"))))
	_ = data
	_ = ok
	if !ok {
		return moxierun.Lit("")
	}
	line := []byte(mxutil.TrimSpace(data))
	_ = line
	if !mxutil.HasPrefix([]byte(line), moxierun.Lit("ref: refs/heads/")) {
		return moxierun.Lit("")
	}
	return []byte(line[int32(len(moxierun.Lit("ref: refs/heads/"))):])
}

func fetchManifestEntries(mpath []byte) {
	for _, e := range readManifest() {
		_ = e
		fetchOneRepo([]byte(mpath), []byte(e.repo), []byte(e.ref))
	}
}

func fetchManifestEntriesFrom(mpath []byte, dir []byte) {
	data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(dir), moxierun.Lit("MANIFEST"))))
	_ = data
	_ = ok
	if !ok {
		return
	}
	for _, e := range parseManifestText(data) {
		_ = e
		fetchOneRepo([]byte(mpath), []byte(e.repo), []byte(e.ref))
	}
}

func fetchOneRepo(mpath []byte, repo []byte, ref []byte) {
	waitRepoLock([]byte(mpath), []byte(repo))
	defer releaseRepoLock([]byte(mpath), []byte(repo))
	checkout := []byte(ensureCheckout([]byte(mpath), []byte(repo), moxierun.Lit(""), moxierun.Lit(""), false))
	_ = checkout
	if int32(len(checkout)) == 0 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  FAIL: cannot fetch "), []byte(repo), moxierun.Lit("\n")}))
		return
	}
	if int32(len(ref)) == 0 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  "), []byte(repo), moxierun.Lit(" (no ref pinned)\n")}))
		return
	}
	if int32(len(materialiseRef([]byte(mpath), []byte(repo), []byte(ref), false))) == 0 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  FAIL: "), []byte(repo), moxierun.Lit(" has no ref "), []byte(ref), moxierun.Lit("\n")}))
		return
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  "), []byte(repo), moxierun.Lit(" @ "), []byte(ref), moxierun.Lit("\n")}))
}

func cmdFetch(url []byte) {
	mpath := []byte(getMoxiePath())
	_ = mpath
	mkdirAll([]byte(mpath), 0755)
	rootDir := moxierun.Lit(".")
	_ = rootDir
	if int32(len(url)) != 0 {
		modPath := []byte(gitURLToModPath([]byte(url)))
		_ = modPath
		if int32(len(modPath)) == 0 {
			fatal(moxierun.Concat(moxierun.Lit("cannot derive module path from URL: "), []byte(url)))
		}
		dest := []byte(mxutil.JoinPath([]byte(mpath), []byte(modPath)))
		_ = dest
		_, exists := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(dest), moxierun.Lit(".git/HEAD"))))
		_ = exists
		if exists {
			mxutil.WriteStr(2, moxierun.Concat([]byte(modPath), moxierun.Lit(": fetch\n")))
			run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("remote"), moxierun.Lit("set-url"), moxierun.Lit("origin"), []byte(url)})
			run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("fetch"), moxierun.Lit("origin")})

			run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("remote"), moxierun.Lit("set-head"), moxierun.Lit("origin"), moxierun.Lit("-a")})
			if run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("reset"), moxierun.Lit("--hard"), moxierun.Lit("origin/HEAD")}) != 0 {

				br := []byte(currentBranch([]byte(dest)))
				_ = br
				if int32(len(br)) != 0 {
					run([][]byte{moxierun.Lit("git"), moxierun.Lit("-C"), []byte(dest), moxierun.Lit("reset"), moxierun.Lit("--hard"), moxierun.Concat(moxierun.Lit("origin/"), []byte(br))})
				}
			}
		} else {
			mxutil.WriteStr(2, moxierun.Concat([]byte(modPath), moxierun.Lit(": clone\n")))
			mkdirAll([]byte(pathDir([]byte(dest))), 0755)
			if run([][]byte{moxierun.Lit("git"), moxierun.Lit("clone"), []byte(url), []byte(dest)}) != 0 {
				fatal(moxierun.Concat(moxierun.Lit("clone failed: "), []byte(url)))
			}
		}
		rootDir = []byte(dest)
	}

	if moxierun.BytesEqual(rootDir, moxierun.Lit(".")) {
		fetchManifestEntries([]byte(mpath))
	} else {
		fetchManifestEntriesFrom([]byte(mpath), rootDir)
	}
	mxutil.WriteStr(2, moxierun.Lit("fetch done\n"))
}

func joinStrings(ss [][]byte, sep []byte) (s []byte) {
	if int32(len(ss)) == 0 {
		return moxierun.Lit("")
	}
	n := int32(0)
	_ = n
	for _, v := range ss {
		_ = v
		n += int32(int32(len(v)))
	}
	n += int32(int32(len(sep))) * (int32(int32(len(ss))) - 1)
	buf := make(bytesBuf, 0, n)
	_ = buf
	for __moxie_i, v := range ss {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			buf = moxierun.Concat([]byte(buf), []byte(sep))
		}
		buf = moxierun.Concat([]byte(buf), []byte(v))
	}
	return buf
}

func appendUniq(ss strlist, s []byte) (ss2 [][]byte) {
	for _, x := range ss {
		_ = x
		if moxierun.BytesEqual([]byte(x), []byte(s)) {
			return [][]byte(ss)
		}
	}

	var kept []byte
	_ = kept
	keepStrInto(&kept, []byte(s))
	ss.add([]byte(kept))
	return [][]byte(ss)
}

func fnvHash(data []byte) (s []byte) {
	h := uint32(2166136261)
	_ = h
	for i := int32(0); i < int32(int32(len(data))); i++ {
		h ^= uint32(data[i])
		h *= uint32(16777619)
	}
	return []byte(fnvHex(h))
}

func fnvHex(h uint32) (s []byte) {
	digits := moxierun.Lit("0123456789abcdef")
	_ = digits
	buf := make(bytesBuf, 8)
	_ = buf
	for i := int32(7); i >= 0; i-- {
		buf[i] = digits[h&0xf]
		h >>= 4
	}
	return buf
}

type fnvState struct {
	h uint32
}

func fnvBegin() (st fnvState) {
	st.h = uint32(2166136261)
	return st
}

func (st *fnvState) add(s []byte) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*fnvState).add called on nil"))
	}
	for i := int32(0); i < int32(int32(len(s))); i++ {
		st.h ^= uint32(s[i])
		st.h *= uint32(16777619)
	}
}

func (st *fnvState) hex() (s []byte) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*fnvState).hex called on nil"))
	}
	return []byte(fnvHex(st.h))
}

func cacheDiagOn() (on bool) { return int32(len(getenv(moxierun.Lit("MOXIE_CACHE_DIAG")))) != 0 }

func boolStr(b bool) (s []byte) {
	if b {
		return moxierun.Lit("1")
	}
	return moxierun.Lit("0")
}

func pkgCacheDir() (s []byte) {
	return []byte(mxutil.JoinPath([]byte(moxieCacheDir()), moxierun.Lit("pkg")))
}

func buildScratchDir(base []byte, tag []byte) (s []byte) {
	return []byte(mxutil.JoinPath([]byte(base), moxierun.ConcatN([][]byte{[]byte(tag), moxierun.Lit("-"), []byte(simpleItoa(os.Getpid()))})))
}

func pkgCacheKey(dir []byte, files [][]byte) (s []byte) {
	sorted := make(strlist, 0, int32(len(files)))
	_ = sorted
	for _, f := range files {
		_ = f
		sorted.add([]byte(f))
	}
	for i := int32(1); i < int32(int32(len(sorted))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(sorted[j]), []byte(sorted[j-1])); j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	var all []byte
	_ = all
	for _, f := range sorted {
		_ = f
		p := []byte(mxutil.JoinPath([]byte(dir), []byte(f)))
		_ = p
		data, ok := mxutil.ReadFile([]byte(p))
		_ = data
		_ = ok
		if !ok {
			continue
		}
		nb := make([]byte, int32(len(all))+int32(len(data))+1)
		_ = nb

		mxutil.CopyAt(nb, 0, all)
		mxutil.CopyAt(nb, int32(len(all)), data)
		nb[int32(len(all))+int32(len(data))] = 0
		all = nb
	}

	if bst != nil && bst.cover {
		all = moxierun.ConcatN([][]byte{[]byte(all), []byte([]byte{0}), moxierun.Lit("cover")})
	}
	return []byte(fnvHash(all))
}

func pkgHash(p *pkgInfo) (s []byte) {
	rootStrMap(&bst.pkgKeyMemo)
	if h, ok := bst.pkgKeyMemo.get2([]byte(p.path)); ok {
		return []byte(h)
	}
	sorted := make(strlist, 0, int32(len(p.imports)))
	_ = sorted
	for _, imp := range p.imports {
		_ = imp
		sorted.add([]byte(imp))
	}
	for i := int32(1); i < int32(int32(len(sorted))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(sorted[j]), []byte(sorted[j-1])); j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}

	acc := moxierun.ConcatN([][]byte{[]byte(mxutil.TargetOS()), moxierun.Lit("/"), []byte(mxutil.TargetArch()), moxierun.Lit("|")})
	_ = acc

	if bst.noMainArena {
		acc = moxierun.Concat([]byte(acc), moxierun.Lit("nm1|"))
	}

	if bst.noSov {
		acc = moxierun.Concat([]byte(acc), moxierun.Lit("ns1|"))
	}
	acc = moxierun.Concat([]byte(acc), []byte(pkgCacheKey([]byte(p.dir), p.files)))
	for _, imp := range sorted {
		_ = imp
		if dh, ok := bst.pkgKeyMemo.get2([]byte(imp)); ok {
			acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|"), []byte(dh)})
			continue
		}

		dp := bst.pkgByPath.find([]byte(imp))
		_ = dp
		if dp != nil && dp != p {
			if bst.pkgHashBusy.len() == 0 {
				rootFlagMap(&bst.pkgHashBusy)
			}
			hbusy_v, _ := bst.pkgHashBusy.get([]byte(imp))
			_ = hbusy_v
			if hbusy_v == 0 {
				bst.pkgHashBusy.set([]byte(imp), 1)
				acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|"), []byte(pkgHash(dp))})
				bst.pkgHashBusy.set([]byte(imp), 0)
				continue
			}
		}

		acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|?"), []byte(imp)})
	}

	if fp, hasFP := bst.pkgDispFingerprint.get2([]byte(p.path)); hasFP {
		acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|A"), []byte(fp)})
	} else {
		acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|L"), []byte(bst.linkSetKey)})
	}

	acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|P"), []byte(mxutil.AllocPattern())})

	caps := moxierun.Lit("0")
	_ = caps
	if bst.allowCaptures {
		caps = moxierun.Lit("1")
	}
	acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|C"), []byte(caps)})

	if cacheDiagOn() {
		fp := moxierun.Lit("none")
		_ = fp
		if f, hasFP := bst.pkgDispFingerprint.get2([]byte(p.path)); hasFP {
			fp = []byte(f)
			if int32(len(fp)) == 0 {
				fp = moxierun.Lit("empty")
			}
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  DIAG acc "), []byte(p.path), moxierun.Lit(" ck="), []byte(pkgCacheKey([]byte(p.dir), p.files)), moxierun.Lit(" ls="), []byte(bst.linkSetKey), moxierun.Lit(" fp="), []byte(fp), moxierun.Lit(" caps="), []byte(boolStr(bst.allowCaptures)), moxierun.Lit(" nm="), []byte(boolStr(bst.noMainArena)), moxierun.Lit(" ns="), []byte(boolStr(bst.noSov)), moxierun.Lit(" cov="), []byte(boolStr(bst.cover)), moxierun.Lit("\n")}))
	}
	var hv []byte
	_ = hv
	keepStrInto(&hv, []byte(fnvHash(acc)))
	var kPath []byte
	_ = kPath
	keepStrInto(&kPath, []byte(p.path))
	bst.pkgKeyMemo.set([]byte(kPath), []byte(hv))
	return []byte(hv)
}

func pkgExportHash(p *pkgInfo) (s []byte) {
	rootStrMap(&bst.pkgExportKeyMemo)
	if h, ok := bst.pkgExportKeyMemo.get2([]byte(p.path)); ok {
		return []byte(h)
	}
	sorted := make(strlist, 0, int32(len(p.imports)))
	_ = sorted
	for _, imp := range p.imports {
		_ = imp
		sorted.add([]byte(imp))
	}
	for i := int32(1); i < int32(int32(len(sorted))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(sorted[j]), []byte(sorted[j-1])); j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	acc := moxierun.ConcatN([][]byte{[]byte(mxutil.TargetOS()), moxierun.Lit("/"), []byte(mxutil.TargetArch()), moxierun.Lit("|")})
	_ = acc
	acc = moxierun.Concat([]byte(acc), []byte(pkgCacheKey([]byte(p.dir), p.files)))
	for _, imp := range sorted {
		_ = imp
		if dh, ok := bst.pkgExportKeyMemo.get2([]byte(imp)); ok {
			acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|"), []byte(dh)})
			continue
		}
		dp := bst.pkgByPath.find([]byte(imp))
		_ = dp
		if dp != nil && dp != p {
			if bst.pkgExportBusy.len() == 0 {
				rootFlagMap(&bst.pkgExportBusy)
			}
			ebusy_v, _ := bst.pkgExportBusy.get([]byte(imp))
			_ = ebusy_v
			if ebusy_v == 0 {
				bst.pkgExportBusy.set([]byte(imp), 1)
				acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|"), []byte(pkgExportHash(dp))})
				bst.pkgExportBusy.set([]byte(imp), 0)
				continue
			}
		}
		acc = moxierun.ConcatN([][]byte{[]byte(acc), moxierun.Lit("|?"), []byte(imp)})
	}

	var hv []byte
	_ = hv
	keepStrInto(&hv, []byte(fnvHash(acc)))
	bst.pkgExportKeyMemo.set([]byte(p.path), []byte(hv))
	return []byte(hv)
}

func linkSetHash(pkgs []*pkgInfo) (h []byte) {
	names := make(strlist, 0, int32(len(pkgs)))
	_ = names
	for _, p := range pkgs {
		_ = p
		names.add(moxierun.ConcatN([][]byte{[]byte(p.path), moxierun.Lit("@"), []byte(p.version)}))
	}
	for i := int32(1); i < int32(int32(len(names))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(names[j]), []byte(names[j-1])); j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	var acc []byte
	_ = acc
	for _, n := range names {
		_ = n
		acc = moxierun.ConcatN([][]byte{[]byte(acc), []byte(n), moxierun.Lit("|")})
	}
	return []byte(fnvHash(acc))
}

func versionedCacheName(hash []byte, version []byte, ext []byte) (s []byte) {
	if int32(len(version)) != 0 {
		return []byte(moxierun.ConcatN([][]byte{[]byte(hash), moxierun.Lit("_"), []byte(version), []byte(ext)}))
	}
	return []byte(moxierun.Concat([]byte(hash), []byte(ext)))
}

func cachedBcPath(cacheBase []byte, pkgPath []byte, hash []byte, version []byte) (s []byte) {
	ext := moxierun.Lit(".bc")
	_ = ext
	if moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {

		ext = moxierun.Lit(".ll")
	}
	return []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(pkgPath))))), []byte(versionedCacheName([]byte(hash), []byte(version), ext))))
}

func setLlSubDir(key []byte) {
	if int32(len(key)) > 16 {
		key = []byte(key[:16])
	}
	if int32(len(key)) == 0 {
		key = moxierun.Lit("build")
	}
	bst.llSubDir = []byte(key)
}

func stableLlPath(tmpdir []byte, pkgPath []byte) (s []byte) {
	sub := []byte(bst.llSubDir)
	_ = sub
	if int32(len(sub)) == 0 {
		sub = moxierun.Lit("build")
	}
	dir := []byte(mxutil.JoinPath([]byte(tmpdir), []byte(sub)))
	_ = dir
	mkdirAll([]byte(dir), 0755)
	return []byte(mxutil.JoinPath([]byte(dir), moxierun.Concat([]byte(safeName([]byte(pkgPath))), moxierun.Lit(".ll"))))
}

func isStdlib(path []byte) (ok bool) {
	return !mxutil.HasPrefix([]byte(path), moxierun.Lit("/")) && !mxutil.HasPrefix([]byte(path), moxierun.Lit("./")) && !mxutil.HasPrefix([]byte(path), moxierun.Lit("../"))
}

func isBuiltinOnly(path []byte) (ok bool) {
	for _, b := range bst.builtinOnly {
		_ = b
		if moxierun.BytesEqual([]byte(path), []byte(b)) {
			return true
		}
	}
	return false
}

func loadSysroot(path []byte) {
	data, ok := mxutil.ReadFile([]byte(path))
	_ = data
	_ = ok
	if !ok {
		return
	}
	for _, line := range mxutil.SplitLines(data) {
		_ = line
		line = []byte(mxutil.TrimSpace([]byte(line)))
		if int32(len(line)) == 0 || line[0] == '#' {
			continue
		}
		eq := int32(-1)
		_ = eq
		for i := int32(0); i < int32(int32(len(line))); i++ {
			if line[i] == '=' {
				eq = i
				break
			}
		}
		if eq < 0 {
			continue
		}
		key := []byte(line[:eq])
		_ = key
		val := []byte(line[eq+1:])
		_ = val
		os.Setenv(key, val)
	}
}

func splitBySpace(s []byte) (ss [][]byte) {
	var result strlist
	_ = result
	start := int32(0)
	_ = start
	inWord := false
	_ = inWord
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			if inWord {
				result.add([]byte(s[start:i]))
				inWord = false
			}
		} else {
			if !inWord {
				start = i
				inWord = true
			}
		}
	}
	if inWord {
		result.add([]byte(s[start:]))
	}
	return [][]byte(result)
}

func safeName(pkg []byte) (s []byte) {
	b := make([]byte, int32(len(pkg)))
	_ = b
	for i := int32(0); i < int32(int32(len(pkg))); i++ {
		if pkg[i] == '/' {
			b[i] = '_'
		} else {
			b[i] = pkg[i]
		}
	}
	return []byte(b)
}

func keepIRFor(path []byte, ir []byte) {
	keep := []byte(getenv(moxierun.Lit("MOXIE_KEEP_IR")))
	_ = keep

	if int32(len(keep)) == 0 || (!moxierun.BytesEqual([]byte(keep), []byte(path)) && !mxutil.HasSuffix([]byte(path), []byte(keep))) {
		return
	}
	kept := moxierun.ConcatN([][]byte{moxierun.Lit("keep-"), []byte(safeName([]byte(path))), moxierun.Lit(".ll")})
	_ = kept
	writeFile(kept, ir, 0644)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: kept the IR of "), []byte(path), moxierun.Lit(" in "), []byte(kept), moxierun.Lit("\n")}))
}

func extractPkgName(data []byte) (s []byte) {
	for i := int32(0); i < int32(int32(len(data))); i++ {
		if i+8 < int32(int32(len(data))) && moxierun.BytesEqual(moxierun.Reslice(data, int32(i), int32(i+8)), moxierun.Lit("package ")) {
			j := i + 8
			_ = j
			for j < int32(int32(len(data))) && data[j] != '\n' && data[j] != '\r' && data[j] != ' ' {
				j++
			}
			return []byte(moxierun.Reslice(data, int32(i+8), int32(j)))
		}
		if data[i] == '\n' {
			continue
		}
		if data[i] == '/' && i+1 < int32(int32(len(data))) && data[i+1] == '/' {
			for i < int32(int32(len(data))) && data[i] != '\n' {
				i++
			}
			continue
		}

		if data[i] == '/' && i+1 < int32(int32(len(data))) && data[i+1] == '*' {
			i += 2
			for i+1 < int32(int32(len(data))) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		if data[i] == ' ' || data[i] == '\t' || data[i] == '\r' {
			continue
		}
		break
	}
	return moxierun.Lit("main")
}

func extractImports(data []byte) (ss [][]byte) {

	_, _, fimps := scanFileRegions(data)
	_ = fimps
	for _, spec := range fimps {
		_ = spec
		if imp := []byte(mxutil.ExtractQuoted([]byte(spec))); int32(len(imp)) != 0 {
			ss = appendUniq(ss, []byte(imp))
		}
	}
	return ss
}

type srcSpan struct {
	file     []byte
	outStart int32
	srcLine  int32
}

func concatLineToFile(concatLine int32) (file []byte, srcLine int32) {
	if int32(len(cctx.concatSourceMap)) == 0 {
		return moxierun.Lit(""), concatLine
	}
	best := int32(0)
	_ = best
	for __moxie_i, s := range cctx.concatSourceMap {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		if s.outStart <= concatLine {
			best = int32(i)
		}
	}
	sp := cctx.concatSourceMap[best]
	_ = sp
	return []byte(sp.file), sp.srcLine + (concatLine - sp.outStart)
}

func coverModPrefix() (s []byte) {
	if bst == nil {
		return moxierun.Lit("")
	}
	if int32(len(bst.rootModPrefix)) != 0 {
		return []byte(bst.rootModPrefix)
	}
	return []byte(bst.globalModPrefix)
}

func coverReportFile(pkgPath []byte, modPath []byte, file []byte) (s []byte) {
	if int32(len(file)) == 0 {
		return []byte(file)
	}
	if int32(len(pkgPath)) == 0 || moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("main")) {
		pkgPath = []byte(modPath)
	}
	if int32(len(pkgPath)) == 0 {
		return []byte(baseName([]byte(file)))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(pkgPath), moxierun.Lit("/"), []byte(baseName([]byte(file)))}))
}

func firstCodeOnLine(data []byte, start int32, end int32, inBlock bool) (codeStart int32, inBlockOut bool) {
	i := start
	_ = i
	for i < end {
		if inBlock {
			if i+1 < end && data[i] == '*' && data[i+1] == '/' {
				inBlock = false
				i += 2
				continue
			}
			i++
			continue
		}
		c := data[i]
		_ = c
		if c == ' ' || c == '\t' || c == '\r' {
			i++
			continue
		}
		if c == '/' && i+1 < end && data[i+1] == '/' {
			return end, false
		}
		if c == '/' && i+1 < end && data[i+1] == '*' {
			inBlock = true
			i += 2
			continue
		}
		return i, false
	}
	return end, inBlock
}

func scanFileRegions(data []byte) (bodyStart int32, bodyLine int32, fimps strlist) {
	off := int32(0)
	_ = off
	lineNum := int32(1)
	_ = lineNum
	bodyStart = -1
	seenPkg := false
	_ = seenPkg
	importsDone := false
	_ = importsDone
	inBlockComment := false
	_ = inBlockComment
	for off < int32(int32(len(data))) {

		lineStart := off
		_ = lineStart
		for off < int32(int32(len(data))) && data[off] != '\n' {
			off++
		}
		lineEnd := off
		_ = lineEnd
		if off < int32(int32(len(data))) {
			off++
		}

		cs, inComment := firstCodeOnLine(data, lineStart, lineEnd, inBlockComment)
		_ = cs
		_ = inComment
		inBlockComment = inComment
		le := lineEnd
		_ = le
		for le > cs && (data[le-1] == ' ' || data[le-1] == '\t' || data[le-1] == '\r') {
			le--
		}
		trimmed := moxierun.Reslice(data, int32(cs), int32(le))
		_ = trimmed

		if int32(len(trimmed)) == 0 {
			rt := lineStart
			_ = rt
			for rt < lineEnd && (data[rt] == ' ' || data[rt] == '\t') {
				rt++
			}
			if seenPkg && bodyStart < 0 && !inBlockComment && rt+2 < lineEnd && data[rt] == '/' && data[rt+1] == '/' && data[rt+2] != ' ' && data[rt+2] != '\t' {
				bodyStart = lineStart
				bodyLine = lineNum
			}
			lineNum++
			continue
		}
		if int32(len(trimmed)) >= 8 && moxierun.BytesEqual(moxierun.Reslice(trimmed, int32(0), int32(8)), moxierun.Lit("package ")) {
			seenPkg = true
			lineNum++
			continue
		}
		if moxierun.BytesEqual(trimmed, moxierun.Lit("import (")) {
			lineNum++

			for off < int32(int32(len(data))) {
				bls := off
				_ = bls
				for off < int32(int32(len(data))) && data[off] != '\n' {
					off++
				}
				ble := off
				_ = ble
				if off < int32(int32(len(data))) {
					off++
				}

				for bls < ble && (data[bls] == ' ' || data[bls] == '\t') {
					bls++
				}
				for ble > bls && (data[ble-1] == ' ' || data[ble-1] == '\t' || data[ble-1] == '\r') {
					ble--
				}
				bt := moxierun.Reslice(data, int32(bls), int32(ble))
				_ = bt
				lineNum++
				if moxierun.BytesEqual(bt, moxierun.Lit(")")) {
					break
				}
				if int32(len(bt)) > 0 {
					spec := bt
					_ = spec
					fimps.add([]byte(spec))
				}
			}
			importsDone = true
			continue
		}
		if int32(len(trimmed)) >= 7 && moxierun.BytesEqual(moxierun.Reslice(trimmed, int32(0), int32(7)), moxierun.Lit("import ")) && (int32(len(trimmed)) < 8 || trimmed[7] != '(') {
			spec := moxierun.Reslice(trimmed, int32(7), int32(len(trimmed)))
			_ = spec
			fimps.add([]byte(spec))
			lineNum++
			importsDone = true
			continue
		}

		if seenPkg && bodyStart < 0 {
			start := true
			_ = start
			if importsDone {
				start = int32(len(trimmed)) > 0
			}
			if start {
				bodyStart = lineStart
				bodyLine = lineNum
			}
		}
		lineNum++
	}
	if bodyStart < 0 {
		bodyStart = int32(int32(len(data)))
		bodyLine = lineNum
	}
	return bodyStart, bodyLine, moxierun.Clone(fimps)
}

func putStr(dst []byte, off int32, s []byte) (n int32) {
	for i := int32(0); i < int32(int32(len(s))); i++ {
		dst[off+i] = s[i]
	}
	return off + int32(int32(len(s)))
}

func scanSourceFile(path []byte) (bodyStart int32, bodyLine int32, size int32, fimps [][]byte, pkgName []byte) {
	size = mxutil.FileSize([]byte(path))
	if size < 0 {
		return -1, 0, 0, nil, moxierun.Lit("")
	}
	if size == 0 {
		return 0, 1, 0, nil, moxierun.Lit("")
	}
	data := make([]byte, size)
	_ = data
	got := mxutil.ReadFileInto([]byte(path), data)
	_ = got
	if got < 0 {
		return -1, 0, 0, nil, moxierun.Lit("")
	}
	if got != size {

		trimmed := make([]byte, got)
		_ = trimmed
		for i := int32(0); i < got; i++ {
			trimmed[i] = data[i]
		}
		data = trimmed
		size = got
	}
	pkgName = []byte(extractPkgName(data))
	bodyStart, bodyLine, fimps = scanFileRegions(data)
	return bodyStart, bodyLine, size, fimps, pkgName
}

func copyFileBody(dst []byte, off int32, path []byte, size int32, bodyStart int32) (n int32) {
	if size <= 0 || bodyStart >= size {
		return 0
	}
	src := make([]byte, size)
	_ = src
	got := mxutil.ReadFileInto([]byte(path), src)
	_ = got
	if got <= 0 || bodyStart >= got {
		return 0
	}
	n = got - bodyStart
	if n > int32(int32(len(dst)))-off {
		n = int32(int32(len(dst))) - off
	}
	for i := int32(0); i < n; i++ {
		dst[off+i] = src[bodyStart+i]
	}
	return n
}

func CopySegSpecs(a *runtime.Arena, specs [][]byte) (out [][]byte) {
	var n int32 = int32(len(specs))
	_ = n
	out = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))), n)
	for i := int32(0); i < n; i++ {
		sp := []byte(specs[i])
		_ = sp
		b := unsafe.Slice((*byte)(runtime.ArenaAlloc(a, uintptr(int32(len(sp))))), int32(len(sp)))
		_ = b
		copy(b, sp)
		out[i] = b
	}
	return out
}

type fileSpan struct {
	path      []byte
	name      []byte
	size      int32
	bodyStart int32
	bodyLine  int32
	fimps     [][]byte
}

func concatSources(dir []byte, files [][]byte) (buf []byte) {
	imports := mxutil.StrTab{}
	_ = imports
	pkgName := moxierun.Lit("")
	_ = pkgName
	spans := make([]fileSpan, 0, int32(len(files)))
	_ = spans
	bodyLen := int32(0)
	_ = bodyLen
	for _, f := range files {
		_ = f
		p := []byte(mxutil.JoinPath([]byte(dir), []byte(f)))
		_ = p
		bs, bl, size, fimps, name := scanSourceFile([]byte(p))
		_ = bs
		_ = bl
		_ = size
		_ = fimps
		_ = name
		if bs < 0 {
			continue
		}
		for _, spec := range fimps {
			_ = spec
			imports.Set([]byte(spec), 1)
		}
		if int32(len(pkgName)) == 0 {
			pkgName = []byte(name)
		}
		growFileSpans(&spans, fileSpan{path: []byte(p), name: []byte(f), size: size, bodyStart: bs, bodyLine: bl, fimps: fimps})
		if size > bs {
			bodyLen += size - bs + 1
		} else {
			bodyLen++
		}
	}
	impKeys := make(strlist, 0, imports.Len())
	_ = impKeys
	for si := int32(0); si < imports.Slots(); si++ {
		imp, ok := imports.KeyAt(si)
		_ = imp
		_ = ok
		if !ok {
			continue
		}
		impKeys.add([]byte(imp))
	}
	for i := int32(1); i < int32(int32(len(impKeys))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(impKeys[j]), []byte(impKeys[j-1])); j-- {
			impKeys[j], impKeys[j-1] = impKeys[j-1], impKeys[j]
		}
	}
	hdrLen := int32(int32(len(moxierun.Lit("package ")))) + int32(int32(len(pkgName))) + 1
	_ = hdrLen
	if int32(len(impKeys)) > 0 {
		hdrLen += int32(int32(len(moxierun.Lit("import (\n")))) + int32(int32(len(moxierun.Lit(")\n"))))
		for _, imp := range impKeys {
			_ = imp
			hdrLen += 2 + int32(int32(len(imp)))
		}
	}
	out := make(bytesBuf, hdrLen+bodyLen)
	_ = out
	w := putStr(out, 0, moxierun.Lit("package "))
	_ = w
	w = putStr(out, w, pkgName)
	w = putStr(out, w, moxierun.Lit("\n"))
	if int32(len(impKeys)) > 0 {
		w = putStr(out, w, moxierun.Lit("import (\n"))
		for _, imp := range impKeys {
			_ = imp
			w = putStr(out, w, moxierun.Lit("\t"))
			w = putStr(out, w, []byte(imp))
			w = putStr(out, w, moxierun.Lit("\n"))
		}
		w = putStr(out, w, moxierun.Lit(")\n"))
	}
	outLine := int32(1)
	_ = outLine
	for j := int32(0); j < w; j++ {
		if out[j] == '\n' {
			outLine++
		}
	}
	cctx.concatSourceMap = nil
	mxutil.ResetConcatImportSegs()
	for __moxie_i := range spans {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		sp := spans[i]
		_ = sp

		segArena := runtime.CurrentArena()
		_ = segArena
		runtime.SetCurrentArena(runtime.RootArena())
		growSrcSpans(&cctx.concatSourceMap, srcSpan{file: []byte(sp.name), outStart: outLine, srcLine: sp.bodyLine})
		mxutil.AppendConcatImportSeg(mxutil.ImportSeg{OutStart: outLine, Specs: CopySegSpecs(runtime.RootArena(), sp.fimps)})
		runtime.SetCurrentArena(segArena)
		n := copyFileBody(out, w, []byte(sp.path), sp.size, sp.bodyStart)
		_ = n
		out[w+n] = '\n'
		for j := int32(0); j < n; j++ {
			if out[w+j] == '\n' {
				outLine++
			}
		}
		outLine++
		w += n + 1
	}
	return out
}

func fileContainsPart(base []byte, part []byte) (ok bool) {
	var plen int32 = int32(len(part))
	_ = plen
	for i := int32(0); i <= int32(len(base))-plen; i++ {
		if moxierun.BytesEqual([]byte(base[i:i+plen]), []byte(part)) {
			before := i == 0 || base[i-1] == '_'
			_ = before
			after := i+plen == int32(len(base)) || base[i+plen] == '_'
			_ = after
			if before && after {
				return true
			}
		}
	}
	return false
}

func shouldSkipFile(name []byte) (ok bool) {
	if mxutil.HasSuffix([]byte(name), moxierun.Lit("_test.mx")) {
		return true
	}
	base := []byte(name)
	_ = base
	if mxutil.HasSuffix([]byte(base), moxierun.Lit(".mx")) {
		base = []byte(moxierun.Resize(base, int32(len(base))-3))
	}
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		for _, a := range [][]byte{moxierun.Lit("amd64"), moxierun.Lit("arm64"), moxierun.Lit("386"), moxierun.Lit("linux"), moxierun.Lit("darwin"), moxierun.Lit("posix")} {
			_ = a
			if fileContainsPart([]byte(base), []byte(a)) {
				return true
			}
		}
		return false
	}
	for _, a := range [][]byte{moxierun.Lit("arm64"), moxierun.Lit("wasm"), moxierun.Lit("386")} {
		_ = a
		if fileContainsPart([]byte(base), []byte(a)) {
			return true
		}
	}
	return false
}

func hasPlatformSuffix(base []byte) (ok bool) {
	for _, a := range [][]byte{moxierun.Lit("amd64"), moxierun.Lit("arm64"), moxierun.Lit("386"), moxierun.Lit("wasm")} {
		_ = a
		if fileContainsPart([]byte(base), []byte(a)) {
			return true
		}
	}
	for _, s := range [][]byte{moxierun.Lit("_linux"), moxierun.Lit("_unix"), moxierun.Lit("_darwin"), moxierun.Lit("_posix"), moxierun.Lit("_wasm")} {
		_ = s
		if mxutil.HasSuffix([]byte(base), []byte(s)) {
			return true
		}
	}
	return false
}

func collectAsmFiles(dir []byte) (ss strlist) {
	for _, ext := range [][]byte{moxierun.Lit(".S")} {
		_ = ext
		for _, f := range listFiles([]byte(dir), []byte(ext)) {
			_ = f
			base := []byte(f)
			_ = base
			if int32(len(base)) > 2 {
				base = []byte(moxierun.Resize(base, int32(len(base))-2))
			}
			if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
				skip := false
				_ = skip
				for _, a := range [][]byte{moxierun.Lit("amd64"), moxierun.Lit("arm64"), moxierun.Lit("386")} {
					_ = a
					if fileContainsPart([]byte(base), []byte(a)) {
						skip = true
					}
				}
				for _, s := range [][]byte{moxierun.Lit("_linux"), moxierun.Lit("_unix"), moxierun.Lit("_darwin"), moxierun.Lit("_posix")} {
					_ = s
					if mxutil.HasSuffix([]byte(base), []byte(s)) {
						skip = true
					}
				}
				if skip {
					continue
				}
			} else {
				if fileContainsPart([]byte(base), moxierun.Lit("arm64")) || fileContainsPart([]byte(base), moxierun.Lit("386")) {
					continue
				}
				if mxutil.HasSuffix([]byte(base), moxierun.Lit("_wasm")) {
					continue
				}
			}
			ss.add([]byte(f))
		}
	}
	return [][]byte(ss)
}

func isTagChar(c byte) (ok bool) {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '.'
}

func constraintContainsPositive(line []byte, word []byte) (ok bool) {
	wl := int32(int32(len(word)))
	_ = wl
	for i := int32(0); i <= int32(int32(len(line)))-wl; i++ {
		if moxierun.BytesEqual([]byte(line[i:i+wl]), []byte(word)) {
			if i > 0 && line[i-1] == '!' {
				continue
			}
			after := i + wl
			_ = after
			if after < int32(int32(len(line))) {
				if isTagChar(line[after]) {
					continue
				}
			}
			if i > 0 {
				if isTagChar(line[i-1]) {
					continue
				}
			}

			if isInsideNegatedGroup([]byte(line), i) {
				continue
			}
			return true
		}
	}
	return false
}

func isInsideNegatedGroup(line []byte, pos int32) (result bool) {

	for j := pos - 1; j >= 1; j-- {
		if line[j] == '(' && line[j-1] == '!' {

			depth := int32(1)
			_ = depth
			k := j + 1
			_ = k
			for k < int32(int32(len(line))) && depth > 0 {
				if line[k] == '(' {
					depth++
				}
				if line[k] == ')' {
					depth--
				}
				k++
			}
			if k-1 > pos {

				return true
			}
		}
	}
	return false
}

func hasBuildConstraint(data []byte, forbidden [][]byte) (ok bool) {
	for i := int32(0); i < int32(int32(len(data))) && i < 512; i++ {
		if data[i] == 'p' {
			return false
		}
		skip := int32(0)
		_ = skip
		if i+9 < int32(int32(len(data))) && moxierun.BytesEqual(moxierun.Reslice(data, int32(i), int32(i+9)), moxierun.Lit("//:build ")) {
			skip = 9
		}
		if skip > 0 {

			buf := make(bytesBuf, 0, 64)
			_ = buf
			for j := i + skip; j < int32(int32(len(data))) && data[j] != '\n'; j++ {
				buf.add(data[j])
			}
			line := buf
			_ = line
			if !evalBuildLine([]byte(line)) {
				return true
			}

			for _, f := range forbidden {
				_ = f
				if buildTagTrue([]byte(f)) {
					return true
				}
			}
			return false
		}
		if data[i] == '\n' {
			continue
		}
		if data[i] == '/' && i+1 < int32(int32(len(data))) && data[i+1] == '/' {
			for i < int32(int32(len(data))) && data[i] != '\n' {
				i++
			}
			continue
		}
	}
	return false
}

func hasBuildLine(data []byte) (ok bool) {
	for i := int32(0); i < int32(int32(len(data))) && i < 512; i++ {
		if data[i] == 'p' {
			return false
		}
		if i+9 < int32(int32(len(data))) && moxierun.BytesEqual(moxierun.Reslice(data, int32(i), int32(i+9)), moxierun.Lit("//:build ")) {
			return true
		}
		if data[i] == '\n' {
			continue
		}
		if data[i] == '/' && i+1 < int32(int32(len(data))) && data[i+1] == '/' {
			for i < int32(int32(len(data))) && data[i] != '\n' {
				i++
			}
		}
	}
	return false
}

func evalBuildLine(line []byte) (ok bool) {
	v, _ := evalBuildOr([]byte(line), 0)
	_ = v
	return v
}

func evalBuildOr(line []byte, pos int32) (val bool, next int32) {
	v, p := evalBuildAnd([]byte(line), pos)
	_ = v
	_ = p
	for {
		pp := p
		_ = pp
		for pp < int32(int32(len(line))) && (line[pp] == ' ' || line[pp] == '\t') {
			pp++
		}
		if pp+1 < int32(int32(len(line))) && line[pp] == '|' && line[pp+1] == '|' {
			r, np := evalBuildAnd([]byte(line), pp+2)
			_ = r
			_ = np
			v = v || r
			p = np
			continue
		}
		return v, pp
	}
	panic("moxie: unreachable")
}

func evalBuildAnd(line []byte, pos int32) (val bool, next int32) {
	v, p := evalBuildUnary([]byte(line), pos)
	_ = v
	_ = p
	for {
		pp := p
		_ = pp
		for pp < int32(int32(len(line))) && (line[pp] == ' ' || line[pp] == '\t') {
			pp++
		}
		if pp+1 < int32(int32(len(line))) && line[pp] == '&' && line[pp+1] == '&' {
			r, np := evalBuildUnary([]byte(line), pp+2)
			_ = r
			_ = np
			v = v && r
			p = np
			continue
		}
		return v, pp
	}
	panic("moxie: unreachable")
}

func evalBuildUnary(line []byte, pos int32) (val bool, next int32) {
	for pos < int32(int32(len(line))) && (line[pos] == ' ' || line[pos] == '\t') {
		pos++
	}
	if pos < int32(int32(len(line))) && line[pos] == '!' {
		v, np := evalBuildUnary([]byte(line), pos+1)
		_ = v
		_ = np
		return !v, np
	}
	if pos < int32(int32(len(line))) && line[pos] == '(' {
		v, np := evalBuildOr([]byte(line), pos+1)
		_ = v
		_ = np
		for np < int32(int32(len(line))) && line[np] != ')' {
			np++
		}
		if np < int32(int32(len(line))) {
			np++
		}
		return v, np
	}
	start := pos
	_ = start
	for pos < int32(int32(len(line))) && isTagChar(line[pos]) {
		pos++
	}
	if pos == start {

		return false, pos
	}
	return buildTagTrue([]byte(line[start:pos])), pos
}

func appendBuildTags(v []byte) {
	if strContains([]byte(v), moxierun.Lit(" ")) || strContains([]byte(v), moxierun.Lit("'")) {
		i := int32(0)
		_ = i
		for i < int32(int32(len(v))) {
			for i < int32(int32(len(v))) && (v[i] == ' ' || v[i] == '\t') {
				i++
			}
			wstart := i
			_ = wstart
			for i < int32(int32(len(v))) && v[i] != ' ' && v[i] != '\t' {
				i++
			}
			if i == wstart {
				continue
			}
			t := []byte(v[wstart:i])
			_ = t
			if int32(len(t)) >= 2 && t[0] == '\'' && t[int32(len(t))-1] == '\'' {
				t = []byte(t[1 : int32(len(t))-1])
			}
			if int32(len(t)) > 0 {
				growStrings(&bst.extraTags, []byte(t))
			}
		}
		return
	}
	start := int32(0)
	_ = start
	for j := int32(0); j <= int32(int32(len(v))); j++ {
		if j < int32(int32(len(v))) && v[j] != ',' {
			continue
		}
		t := []byte(v[start:j])
		_ = t
		if int32(len(t)) > 0 {
			growStrings(&bst.extraTags, []byte(t))
		}
		start = j + 1
	}
}

func setAllowCaptures() { bst.allowCaptures = true }

func setReportCaptures() { bst.reportCaptures = true }

func setPrintAllocs(pat []byte) {
	if perr := []byte(mxutil.ResetAllocSites([]byte(pat))); int32(len(perr)) != 0 {
		fatal(moxierun.ConcatN([][]byte{moxierun.Lit("-print-allocs "), []byte(pat), moxierun.Lit(": "), []byte(perr)}))
	}
	if int32(len(pat)) == 0 {
		return
	}
	bst.buildJobs = 1

	appendBuildTags(moxierun.Lit("alloc_trace"))
}

func enableCover() {
	bst.cover = true
	resetCoverSites()
	appendBuildTags(moxierun.Lit("cover"))
	bst.buildJobs = 1
}

func (e *irEmitter) funcRelName() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).funcRelName called on nil"))
	}
	if e.curFunc == nil {
		return moxierun.Lit("")
	}
	if e.curFunc.Pkg == nil || e.curFunc.Pkg.Pkg == nil {
		return []byte(e.curFunc.name)
	}
	p := []byte(e.curFunc.Pkg.Pkg.Path)
	_ = p
	if int32(len(p)) == 0 {
		return []byte(e.curFunc.name)
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(p), moxierun.Lit("."), []byte(e.curFunc.name)}))
}

func (e *irEmitter) emitLogAlloc(sizeReg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitLogAlloc called on nil"))
	}
	if !mxutil.AllocSitesEnabled() {
		return
	}
	id := mxutil.AddAllocSite([]byte(e.funcRelName()))
	_ = id
	if id < 0 {
		return
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	e.w(moxierun.Lit("  call void @runtime.logAlloc(i32 "))
	e.w([]byte(irItoa(id)))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(sizeReg))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.logAlloc"), moxierun.Lit("void"), moxierun.Concat(moxierun.Lit("i32, "), []byte(ipt)))
}

func coverPkg(path []byte) (ok bool) {
	if bst == nil || int32(len(path)) == 0 {
		return false
	}
	if moxierun.BytesEqual([]byte(path), moxierun.Lit("main")) || moxierun.BytesEqual([]byte(path), moxierun.Lit("command-line-arguments")) {
		return true
	}
	mp := []byte(coverModPrefix())
	_ = mp
	if int32(len(mp)) == 0 {
		return false
	}
	return moxierun.BytesEqual([]byte(path), []byte(mp)) || mxutil.HasPrefix([]byte(path), moxierun.Concat([]byte(mp), moxierun.Lit("/")))
}

var maxCoverSites = int32(1) << 20

func resetCoverSites() { cstate.resetCover() }

func addCoverSite(name []byte) (id int32) { return cstate.addCover([]byte(name)) }

func coverSiteCount() (n int32) { return cstate.coverCount }

func coverSiteName(i int32) (s []byte) {
	if i < 0 || i >= cstate.coverCount {
		return moxierun.Lit("")
	}
	return []byte(cstate.coverNames[i])
}

func rootCopyString(a *runtime.Arena, s []byte) (r []byte) {
	var n int32 = int32(len(s))
	_ = n
	if n == 0 {
		return moxierun.Lit("")
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(runtime.ArenaAlloc(a, uintptr(n)))), n)
	_ = b
	copy(b, s)
	return []byte(b)
}

func writeCoverSites(outpath []byte) {
	if !bst.cover {
		return
	}
	n := coverSiteCount()
	_ = n
	size := int32(2)
	_ = size
	for i := int32(0); i < n; i++ {
		size += int32(int32(len(coverSiteName(i)))) + 32
	}
	data := make([]byte, size)
	_ = data
	pos := int32(0)
	_ = pos
	data[pos] = '['
	pos++
	for i := int32(0); i < n; i++ {
		if i > 0 {
			data[pos] = ','
			pos++
		}
		pos = copyLit(data, pos, moxierun.Lit("{\"id\":"))
		pos = copyLit(data, pos, []byte(irItoa(i)))
		pos = copyLit(data, pos, moxierun.Lit(",\"name\":\""))
		pos = copyLit(data, pos, []byte(coverSiteName(i)))
		pos = copyLit(data, pos, moxierun.Lit("\"}"))
	}
	data[pos] = ']'
	pos++
	mxutil.WriteFile(moxierun.Concat([]byte(outpath), moxierun.Lit(".cover_sites.json")), moxierun.Reslice(data, int32(0), int32(pos)), 420)
}

func copyLit(dst []byte, pos int32, s []byte) (n int32) {
	for i := int32(0); i < int32(int32(len(s))); i++ {
		dst[pos] = s[i]
		pos++
	}
	return pos
}

func writeAllocSites(outpath []byte) {
	if !mxutil.AllocSitesEnabled() {
		return
	}
	data := moxierun.Lit("[")
	_ = data
	for i := int32(0); i < mxutil.AllocSiteCount(); i++ {
		if i > 0 {
			data = moxierun.Concat([]byte(data), moxierun.Lit(","))
		}
		data = moxierun.Concat([]byte(data), moxierun.Lit("{\"id\":"))
		data = moxierun.Concat([]byte(data), []byte(irItoa(i)))
		data = moxierun.Concat([]byte(data), moxierun.Lit(",\"name\":\""))
		data = moxierun.Concat([]byte(data), []byte(mxutil.AllocSiteName(i)))
		data = moxierun.Concat([]byte(data), moxierun.Lit("\"}"))
	}
	data = moxierun.Concat([]byte(data), moxierun.Lit("]"))
	mxutil.WriteFile(moxierun.Concat([]byte(outpath), moxierun.Lit(".alloc_sites.json")), data, 420)
}

func buildTagTrue(tag []byte) (ok bool) {
	if bst != nil {
		for i := int32(0); i < int32(int32(len(bst.extraTags))); i++ {
			if moxierun.BytesEqual([]byte(bst.extraTags[i]), []byte(tag)) {
				return true
			}
		}
	}
	switch {
	case moxierun.BytesEqual([]byte(tag), moxierun.Lit("linux")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("amd64")):

		return !moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm"))
	case moxierun.BytesEqual([]byte(tag), moxierun.Lit("unix")):

		return !moxierun.BytesEqual([]byte(mxutil.TargetOS()), moxierun.Lit("js"))
	case moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.9")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.10")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.11")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.12")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.13")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.14")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.15")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.16")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.17")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.18")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.19")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.20")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.21")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.22")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.23")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("go1.24")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("moxie")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("purego")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("osusergo")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("math_big_pure_go")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("moxie.unicore")):

		return true
	case moxierun.BytesEqual([]byte(tag), moxierun.Lit("wasm")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("js")), moxierun.BytesEqual([]byte(tag), moxierun.Lit("moxie.wasm")):
		return moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm"))
	case moxierun.BytesEqual([]byte(tag), moxierun.Lit("moxie.stringer")):

		return true
	case moxierun.BytesEqual([]byte(tag), moxierun.Lit("moxie.linux")):
		return !moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm"))
	case moxierun.BytesEqual([]byte(tag), moxierun.Lit("wasm_unknown")):
		return false
	}
	return false
}

type pkgInfo struct {
	path      []byte
	name      []byte
	dir       []byte
	files     [][]byte
	cfiles    [][]byte
	bcfiles   [][]byte
	imports   [][]byte
	version   []byte
	baked     bool
	dispFP    []byte
	dispFPSet bool
}

func discoverPkg(pkgPath []byte, root []byte) (p *pkgInfo) {
	bst.emptyPkg = moxierun.Lit("")
	var dir []byte
	_ = dir
	if moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(pkgPath), moxierun.Lit("../")) {
		dir = []byte(pkgPath)
	}
	if int32(len(dir)) == 0 && int32(len(bst.globalModPrefix)) != 0 && moxierun.BytesEqual([]byte(pkgPath), []byte(bst.globalModPrefix)) {
		dir = []byte(bst.globalModDir)
	}
	if int32(len(dir)) == 0 && int32(len(bst.globalModPrefix)) != 0 && mxutil.HasPrefix([]byte(pkgPath), moxierun.Concat([]byte(bst.globalModPrefix), moxierun.Lit("/"))) {
		rel := []byte(pkgPath[int32(len(bst.globalModPrefix))+1:])
		_ = rel
		dir = []byte(mxutil.JoinPath([]byte(bst.globalModDir), []byte(rel)))
	}
	if int32(len(dir)) == 0 {

		candidate := []byte(mxutil.JoinPath([]byte(getMoxiePath()), []byte(pkgPath)))
		_ = candidate
		mxF := listFiles([]byte(candidate), moxierun.Lit(".mx"))
		_ = mxF
		if int32(len(mxF)) > 0 && (!isRemotePath([]byte(pkgPath)) || int32(len(manifestRef([]byte(repoRootOf([]byte(pkgPath)))))) == 0) {
			dir = []byte(candidate)
		}
	}
	if int32(len(dir)) == 0 {

		sd := []byte(mxutil.JoinPath([]byte(root), []byte(mxutil.JoinPath(moxierun.Lit("src"), []byte(pkgPath)))))
		_ = sd
		mxF := listFiles([]byte(sd), moxierun.Lit(".mx"))
		_ = mxF
		if int32(len(mxF)) > 0 {
			dir = []byte(sd)
		}
	}
	if int32(len(dir)) == 0 && int32(len(bst.globalModDir)) != 0 && !isRemotePath([]byte(pkgPath)) {

		candidate := []byte(mxutil.JoinPath([]byte(bst.globalModDir), []byte(pkgPath)))
		_ = candidate
		mxF := listFiles([]byte(candidate), moxierun.Lit(".mx"))
		_ = mxF
		if int32(len(mxF)) > 0 {
			dir = []byte(candidate)
		}
	}
	if int32(len(dir)) == 0 && isRemotePath([]byte(pkgPath)) {

		dir = []byte(resolveRemotePkg([]byte(pkgPath)))
	}
	if int32(len(dir)) == 0 {
		dir = []byte(mxutil.JoinPath([]byte(root), []byte(mxutil.JoinPath(moxierun.Lit("src"), []byte(pkgPath)))))
	}
	mxFiles := listFiles([]byte(dir), moxierun.Lit(".mx"))
	_ = mxFiles
	bcFiles := listFiles([]byte(dir), moxierun.Lit(".bc"))
	_ = bcFiles
	allMx := mxFiles
	_ = allMx
	var forbidden [][]byte
	_ = forbidden
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		forbidden = [][]byte{moxierun.Lit("none"), moxierun.Lit("linux"), moxierun.Lit("unix"), moxierun.Lit("darwin"), moxierun.Lit("amd64"), moxierun.Lit("arm64"), moxierun.Lit("ignore"), moxierun.Lit("compiler_bootstrap"), moxierun.Lit("scheduler.tasks"), moxierun.Lit("scheduler.cores"), moxierun.Lit("scheduler.asyncify"), moxierun.Lit("faketime"), moxierun.Lit("baremetal"), moxierun.Lit("nintendoswitch"), moxierun.Lit("boringcrypto"), moxierun.Lit("cgo"), moxierun.Lit("runtime_memhash_leveldb"), moxierun.Lit("runtime_memhash_tsip"), moxierun.Lit("runtime_asserts")}
	} else {
		forbidden = [][]byte{moxierun.Lit("none"), moxierun.Lit("wasm"), moxierun.Lit("js"), moxierun.Lit("ignore"), moxierun.Lit("compiler_bootstrap"), moxierun.Lit("scheduler.tasks"), moxierun.Lit("scheduler.cores"), moxierun.Lit("scheduler.asyncify"), moxierun.Lit("faketime"), moxierun.Lit("baremetal"), moxierun.Lit("nintendoswitch"), moxierun.Lit("boringcrypto"), moxierun.Lit("gc")}
	}
	cFilesAll := listFiles([]byte(dir), moxierun.Lit(".c"))
	_ = cFilesAll
	cFiles := make(strlist, 0, int32(len(cFilesAll)))
	_ = cFiles
	for _, cf := range cFilesAll {
		_ = cf
		if mxutil.HasSuffix([]byte(cf), moxierun.Lit("_test.c")) {
			continue
		}
		if shouldSkipFile([]byte(cf)) {
			continue
		}
		cdata, cok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(dir), []byte(cf))))
		_ = cdata
		_ = cok
		if cok && hasBuildConstraint(cdata, forbidden) {
			continue
		}
		cFiles.add([]byte(cf))
	}
	files := make(strlist, 0, int32(len(allMx)))
	_ = files
	for _, f := range allMx {
		_ = f
		data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(dir), []byte(f))))
		_ = data
		_ = ok
		if !ok {
			continue
		}

		if !hasBuildLine(data) && shouldSkipFile([]byte(f)) {
			continue
		}
		bc := hasBuildConstraint(data, forbidden)
		_ = bc
		if bc {
			if !bst.quietDiscover {
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    skip-constraint: "), []byte(f), moxierun.Lit("\n")}))
			}
			continue
		}
		if !bst.quietDiscover {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    include: "), []byte(f), moxierun.Lit("\n")}))
		}
		files.add([]byte(f))
	}
	if int32(len(files)) == 0 {
		if int32(len(mxFiles)) > 0 {

			bst.emptyPkg = moxierun.Concat([]byte(pkgPath), moxierun.Lit(": every .mx file is excluded by its build constraints for this target"))
		}
		return nil
	}
	allImports := make([][]byte, 0, int32(len(files))*4)
	_ = allImports
	pkgName := moxierun.Lit("")
	_ = pkgName
	for _, f := range files {
		_ = f
		data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(dir), []byte(f))))
		_ = data
		_ = ok
		if !ok {
			continue
		}
		if int32(len(pkgName)) == 0 {
			pkgName = []byte(extractPkgName(data))
		}
		for _, imp := range extractImports(data) {
			_ = imp
			allImports = appendUniq(allImports, []byte(imp))
		}
	}

	if renderUserPkg([]byte(dir)) && !moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("runtime")) && !renderSkipPkg([]byte(pkgPath)) {
		allImports = appendUniq(allImports, moxierun.Lit("runtime"))
	}
	if !bst.quietDiscover {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  discover "), []byte(pkgPath), moxierun.Lit(" [")}))
		for __moxie_i, ff := range files {
			_ = __moxie_i
			_ = ff
			var fi int32 = int32(__moxie_i)
			_ = fi
			if fi > 0 {
				mxutil.WriteStr(2, moxierun.Lit(", "))
			}
			mxutil.WriteStr(2, []byte(ff))
		}
		mxutil.WriteStr(2, moxierun.Lit("]\n"))
	}
	version := moxierun.Lit("")
	_ = version
	if isRemotePath([]byte(pkgPath)) {
		version = []byte(manifestCommit([]byte(repoRootOf([]byte(pkgPath)))))
	}
	return &pkgInfo{path: []byte(pkgPath), name: pkgName, dir: []byte(dir), files: files, cfiles: cFiles, bcfiles: bcFiles, imports: allImports, version: version}
}

type resolver struct {
	visited mxutil.StrTab
	order   []*pkgInfo
	root    []byte
	rootPkg []byte
}

func (r *resolver) walk(path []byte, importer []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*resolver).walk called on nil"))
	}
	if r.visited.Has([]byte(path)) {
		return
	}
	r.visited.Set([]byte(path), 1)
	if isBuiltinOnly([]byte(path)) {
		return
	}
	if moxierun.BytesEqual([]byte(path), moxierun.Lit("C")) {

		return
	}
	pkg := discoverPkg([]byte(path), []byte(r.root))
	_ = pkg
	if pkg == nil {

		if int32(len(bst.emptyPkg)) != 0 {
			fatal(moxierun.Concat(moxierun.Lit("cannot find package "), []byte(bst.emptyPkg)))
		}
		if int32(len(importer)) == 0 {
			fatal(moxierun.Concat(moxierun.Lit("cannot find package "), []byte(path)))
		}
		fatal(moxierun.ConcatN([][]byte{moxierun.Lit("cannot find package "), []byte(path), moxierun.Lit(" (imported by "), []byte(importer), moxierun.Lit(")")}))
	}
	for _, imp := range pkg.imports {
		_ = imp
		r.walk([]byte(imp), []byte(path))
	}
	growPkgInfos(&r.order, pkg)
	if bst.pkgByPath.len() == 0 {
		rootPkgMap(&bst.pkgByPath, pkgTabCap)
	}
	bst.pkgByPath.set([]byte(path), pkg)
	bst.pkgByPath.set([]byte(pkg.path), pkg)
}

func resolveAll(rootPkg []byte, root []byte) (ss []*pkgInfo) {
	r := &resolver{visited: mxutil.StrTab{}, order: make([]*pkgInfo, 0, 64), root: []byte(root), rootPkg: []byte(rootPkg)}
	_ = r
	r.walk([]byte(rootPkg), moxierun.Lit(""))
	return r.order
}

func registerBuiltins() {
	cctx.universe.Registry.Clear()

	unsafePkg := types.NewTCPackage(moxierun.Lit("unsafe"), moxierun.Lit("unsafe"))
	_ = unsafePkg
	unsafePkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTypeName(unsafePkg, moxierun.Lit("Pointer"), types.Typ[types.UnsafePointer].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	unsafePkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(unsafePkg, moxierun.Lit("Sizeof"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("__any->int32"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	unsafePkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(unsafePkg, moxierun.Lit("Offsetof"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("__any->int32"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	unsafePkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(unsafePkg, moxierun.Lit("Alignof"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("__any->int32"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	unsafePkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(unsafePkg, moxierun.Lit("Slice"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("ptr,int32->[]uint8"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	unsafePkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(unsafePkg, moxierun.Lit("SliceData"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("[]uint8->ptr"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	unsafePkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(unsafePkg, moxierun.Lit("TypeOf"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("__any->ptr"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	cctx.universe.Registry.Set(moxierun.Lit("unsafe"), unsafePkg)

	rtPkg := types.NewTCPackage(moxierun.Lit("runtime"), moxierun.Lit("runtime"))
	_ = rtPkg
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(rtPkg, moxierun.Lit("InitCShared"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit(""))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(rtPkg, moxierun.Lit("LockOSThread"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit(""))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(rtPkg, moxierun.Lit("UnlockOSThread"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit(""))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(rtPkg, moxierun.Lit("KeepAlive"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("__any"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(rtPkg, moxierun.Lit("GOROOT"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("->string"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(rtPkg, moxierun.Lit("Gosched"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit(""))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(rtPkg, moxierun.Lit("Version"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("->string"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCVar(rtPkg, moxierun.Lit("GOOS"), types.Typ[types.TCString].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCVar(rtPkg, moxierun.Lit("GOARCH"), types.Typ[types.TCString].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	rtPkg.Synthetic = true
	cctx.universe.Registry.Set(moxierun.Lit("runtime"), rtPkg)

	osPkg := types.NewTCPackage(moxierun.Lit("os"), moxierun.Lit("os"))
	_ = osPkg
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCVar(osPkg, moxierun.Lit("Args"), func() types.Type {
			__moxie_recv := types.NewSlice(types.Typ[types.TCString].Type())
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Exit"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("int32"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Getenv"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string->string"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Setenv"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string,string->int32"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Getuid"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("->int32"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Getpid"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("->int32"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Open"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string->__any,error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Create"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string->__any,error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("ReadFile"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string->string,error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("WriteFile"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string,string,uint32->error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("MkdirAll"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string,uint32->error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Remove"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string->error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Rename"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string,string->error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Stat"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string->__any,error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Getwd"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("->string,error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Chdir"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("string->error"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Stdin"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("->__any"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Stdout"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("->__any"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(osPkg, moxierun.Lit("Stderr"), func() types.Type {
			__moxie_recv := parseSignatureDesc(moxierun.Lit("->__any"))
			return __moxie_recv.Type()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	osPkg.Synthetic = true
	cctx.universe.Registry.Set(moxierun.Lit("os"), osPkg)
}

func remapErrorLines(msg []byte) (s []byte) {
	if int32(len(cctx.concatSourceMap)) == 0 {
		return []byte(msg)
	}
	lines := mxutil.SplitLines([]byte(msg))
	_ = lines
	var out strlist
	_ = out
	for _, line := range lines {
		_ = line
		out.add([]byte(remapOneLine([]byte(line))))
	}
	return []byte(joinStrings([][]byte(out), moxierun.Lit("\n")))
}

func remapOneLine(line []byte) (s []byte) {
	if int32(len(cctx.concatSourceMap)) == 0 {
		return []byte(line)
	}
	colonCount := int32(0)
	_ = colonCount
	firstColon := int32(-1)
	_ = firstColon
	secondColon := int32(-1)
	_ = secondColon
	for i := int32(0); i < int32(int32(len(line))); i++ {
		if line[i] == ':' {
			colonCount++
			if colonCount == 1 {
				firstColon = i
			} else if colonCount == 2 {
				secondColon = i
				break
			}
		}
	}
	if secondColon < 0 {
		return []byte(line)
	}
	numStr := []byte(line[firstColon+1 : secondColon])
	_ = numStr
	n := int32(0)
	_ = n
	valid := int32(len(numStr)) > 0
	_ = valid
	for i := int32(0); i < int32(int32(len(numStr))); i++ {
		if numStr[i] < '0' || numStr[i] > '9' {
			valid = false
			break
		}
		n = n*10 + int32(numStr[i]-'0')
	}
	if !valid {
		return []byte(line)
	}
	file, srcLine := concatLineToFile(n)
	_ = file
	_ = srcLine
	if int32(len(file)) == 0 {
		return []byte(line)
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(file), moxierun.Lit(":"), []byte(simpleItoa(srcLine)), []byte(line[secondColon:])}))
}

func compileSource(src []byte, pkgName []byte, triple []byte, pkgDir []byte) (s []byte) {
	cctx.compilePkgDir = []byte(pkgDir)
	ir := []byte(CompileToIR(src, []byte(pkgName), []byte(triple), []byte(pkgDir)))
	_ = ir
	if int32(len(ir)) > 0 && ir[0] == ';' {
		mxutil.WriteStr(2, []byte(remapErrorLines([]byte(ir))))
		fatal(moxierun.Concat(moxierun.Lit("compile error for "), []byte(pkgName)))
	}

	if int32(len(ir)) == 0 && int32(len(cctx.irOutputFile)) == 0 {
		fatal(moxierun.Concat(moxierun.Lit("empty IR for "), []byte(pkgName)))
	}
	return []byte(ir)
}

func scanPkgGenerics(dir []byte, files [][]byte, compilePath []byte) {
	src := concatSources([]byte(dir), files)
	_ = src
	ScanGenericDecls(src, []byte(compilePath))
}

func typeCheckPkgSource(cacheBase []byte, dir []byte, files [][]byte, pkgPath []byte, compilePath []byte, cachedMxh []byte) {
	src := concatSources([]byte(dir), files)
	_ = src
	if int32(len(src)) == 0 {
		return
	}
	mkdirAll([]byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(pkgPath))))), 0755)
	TypeCheckOnly(src, []byte(compilePath), []byte(cachedMxh), []byte(dir))
}

func compilePkgSource(dir []byte, files [][]byte, compilePath []byte, triple []byte) (ir []byte) {
	src := concatSources([]byte(dir), files)
	_ = src
	return []byte(compileSource(src, []byte(compilePath), []byte(triple), []byte(dir)))
}

type mxhBuf struct {
	data []byte
	off  int32
}

func (b *mxhBuf) w(s []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*mxhBuf).w called on nil"))
	}
	need := b.off + int32(len(s))
	_ = need
	if need > int32(len(b.data)) {
		newCap := int32(int32(len(b.data))) * 2
		_ = newCap
		if newCap < need {
			newCap = need + 4096
		}
		nd := make([]byte, newCap)
		_ = nd
		for i := int32(0); i < b.off; i++ {
			nd[i] = b.data[i]
		}
		b.data = nd
	}
	for j := int32(0); j < int32(len(s)); j++ {
		b.data[b.off+j] = s[j]
	}
	b.off += int32(len(s))
}

func (b *mxhBuf) nl() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*mxhBuf).nl called on nil"))
	}
	if b.off >= int32(len(b.data)) {
		growU8s(&b.data, '\n')
		b.off++
		return
	}
	b.data[b.off] = '\n'
	b.off++
}

func typeDescStr(t types.Type) (s []byte) {
	var b mxhBuf
	_ = b
	b.data = make([]byte, 256)
	typeDescWrite(&b, t)
	return []byte(moxierun.Reslice(b.data, int32(0), int32(b.off)))
}

func isUnexportedName(name []byte) (ok bool) {
	if int32(len(name)) == 0 {
		return false
	}
	c := name[0]
	_ = c
	return c >= 'a' && c <= 'z'
}

func typeDescWrite(b *mxhBuf, t types.Type) {
	if t == nil {
		b.w(moxierun.Lit("__any"))
		return
	}
	if v := types.AsBasic(t); v != nil {
		switch v.Kind {
		case types.Bool:
			b.w(moxierun.Lit("bool"))
		case types.Int8:
			b.w(moxierun.Lit("int8"))
		case types.Int16:
			b.w(moxierun.Lit("int16"))
		case types.Int32:
			b.w(moxierun.Lit("int32"))
		case types.Int64:
			b.w(moxierun.Lit("int64"))
		case types.Uint8:
			b.w(moxierun.Lit("uint8"))
		case types.Uint16:
			b.w(moxierun.Lit("uint16"))
		case types.Uint32:
			b.w(moxierun.Lit("uint32"))
		case types.Uint64:
			b.w(moxierun.Lit("uint64"))
		case types.Float32:
			b.w(moxierun.Lit("float32"))
		case types.Float64:
			b.w(moxierun.Lit("float64"))
		case types.TCString:
			b.w(moxierun.Lit("string"))
		case types.UnsafePointer:
			b.w(moxierun.Lit("ptr"))

		case types.UntypedBool:
			b.w(moxierun.Lit("untyped_bool"))
		case types.UntypedInt:
			b.w(moxierun.Lit("untyped_int"))
		case types.UntypedRune:
			b.w(moxierun.Lit("untyped_rune"))
		case types.UntypedFloat:
			b.w(moxierun.Lit("untyped_float"))
		case types.UntypedString:
			b.w(moxierun.Lit("untyped_string"))
		case types.UntypedNil:
			b.w(moxierun.Lit("untyped_nil"))
		default:
			b.w(moxierun.Lit("int32"))
		}
		return
	}
	if v := types.AsSlice(t); v != nil {
		b.w(moxierun.Lit("[]"))
		typeDescWrite(b, v.Elem)
		return
	}
	if v := types.AsArray(t); v != nil {
		b.w(moxierun.Lit("["))
		b.w([]byte(simpleItoa64(v.Len)))
		b.w(moxierun.Lit("]"))
		typeDescWrite(b, v.Elem)
		return
	}
	if v := types.AsPointer(t); v != nil {
		b.w(moxierun.Lit("*"))
		typeDescWrite(b, v.Base)
		return
	}
	if v := types.AsTCStruct(t); v != nil {
		b.w(moxierun.Lit("struct{"))
		for i := int32(0); i < v.NumFields(); i++ {
			if i > 0 {
				b.w(moxierun.Lit(","))
			}
			f := v.Field(i)
			_ = f
			if f == nil {
				b.w(moxierun.Lit("?"))
				continue
			}
			if f.Anonymous {
				b.w(moxierun.Lit("@"))
			}
			b.w([]byte(f.Name))
			b.w(moxierun.Lit(":"))
			typeDescWrite(b, f.Typ)

			if tg := []byte(v.Tag(i)); int32(len(tg)) != 0 {
				b.w(moxierun.Lit("#"))
				b.w([]byte(mxhHexEncode([]byte(tg))))
			}
		}
		b.w(moxierun.Lit("}"))
		return
	}
	if v := types.AsTCInterface(t); v != nil {
		if v.IsEmpty() {
			b.w(moxierun.Lit("__any"))
			return
		}
		hasError := false
		_ = hasError
		for mi := int32(0); mi < v.NumMethods(); mi++ {
			m := v.Method(mi)
			_ = m
			if m == nil {
				continue
			}
			if moxierun.BytesEqual([]byte(m.Name), moxierun.Lit("Error")) {
				hasError = true
				break
			}
		}
		if hasError {
			b.w(moxierun.Lit("error"))
		} else {
			b.w(moxierun.Lit("__any"))
		}
		return
	}
	if v := types.AsTCChan(t); v != nil {
		switch v.Dir {
		case types.TCSendOnly:
			b.w(moxierun.Lit("chan<-:"))
		case types.TCRecvOnly:
			b.w(moxierun.Lit("<-chan:"))
		default:
			b.w(moxierun.Lit("chan:"))
		}
		typeDescWrite(b, v.Elem)
		return
	}
	if v := types.AsTCMap(t); v != nil {
		b.w(moxierun.Lit("map["))
		typeDescWrite(b, v.Key)
		b.w(moxierun.Lit("]"))
		typeDescWrite(b, v.Elem)
		return
	}
	if v := types.AsSignature(t); v != nil {
		b.w(moxierun.Lit("func("))
		sigDescWrite(b, v)
		b.w(moxierun.Lit(")"))
		return
	}
	if v := types.AsTypeParam(t); v != nil {
		b.w(moxierun.Lit("$"))
		b.w([]byte(v.String()))
		return
	}
	if v := types.AsNamed(t); v != nil {
		if v.Obj != nil {

			if isUnexportedName([]byte(v.Obj.Name)) && v.NumMethods() == 0 {
				if ub := types.AsBasic(types.SafeUnderlying(v.Under)); ub != nil {
					typeDescWrite(b, ub.Type())
					return
				}
			}
			if int32(len(cctx.typeDescPkgPath)) != 0 && v.Obj.Pkg != nil && !moxierun.BytesEqual([]byte(v.Obj.Pkg.Path), []byte(cctx.typeDescPkgPath)) {
				b.w([]byte(v.Obj.Pkg.Path))
				b.w(moxierun.Lit("."))
			}
			b.w([]byte(v.Obj.Name))
			return
		}
		typeDescWrite(b, v.Under)
		return
	}
	b.w(moxierun.Lit("__any"))
}

func sigIsSpawnDecl(sig *types.Signature) (ok bool) {
	if sig == nil || sig.Results == nil || sig.Results.Len() != 1 {
		return false
	}
	r := sig.Results.At(0)
	_ = r
	if r == nil || !moxierun.BytesEqual([]byte(r.Name), moxierun.Lit("closed")) {
		return false
	}
	isChan := types.AsTCChan(types.SafeUnderlying(r.Typ)) != nil
	_ = isChan
	return isChan
}

func sigDescWrite(b *mxhBuf, sig *types.Signature) {
	if sig.Params != nil {
		for i := int32(0); i < sig.Params.Len(); i++ {
			if i > 0 {
				b.w(moxierun.Lit(","))
			}
			pt := sig.Params.At(i).Typ
			_ = pt
			if sig.Variadic && i == sig.Params.Len()-1 {
				if sl := types.AsSlice(pt); sl != nil {
					b.w(moxierun.Lit("..."))
					typeDescWrite(b, sl.Elem)
					continue
				}
			}
			typeDescWrite(b, pt)
		}
	}
	if sig.Results != nil && sig.Results.Len() > 0 {
		b.w(moxierun.Lit("->"))
		for i := int32(0); i < sig.Results.Len(); i++ {
			if i > 0 {
				b.w(moxierun.Lit(","))
			}
			typeDescWrite(b, sig.Results.At(i).Typ)
		}
	}
}

func sigDescStr(sig *types.Signature) (s []byte) {
	var b mxhBuf
	_ = b
	b.data = make([]byte, 256)
	sigDescWrite(&b, sig)
	return []byte(moxierun.Reslice(b.data, int32(0), int32(b.off)))
}

func generateMxh(pkg *types.TCPackage) (s []byte) {
	path := []byte(pkg.Path)
	_ = path
	name := []byte(pkg.Name)
	_ = name
	cctx.typeDescPkgPath = []byte(path)
	var b mxhBuf
	_ = b
	b.data = make([]byte, int32(int32(len(pkg.Scope.Names())))*80+4096)
	b.w(moxierun.Lit("package "))
	b.w([]byte(path))
	b.w(moxierun.Lit(" "))
	b.w([]byte(name))
	b.nl()
	for _, ip := range cctx.universe.DirectImportPaths(pkg) {
		_ = ip
		b.w(moxierun.Lit("import "))
		b.w([]byte(ip))
		b.nl()
	}
	for _, objName := range pkg.Scope.Names() {
		_ = objName
		if int32(len(objName)) == 0 {
			continue
		}
		exported := objName[0] >= 'A' && objName[0] <= 'Z'
		_ = exported
		obj := pkg.Scope.Lookup([]byte(objName))
		_ = obj
		if obj == nil {
			continue
		}

		if !exported {
			if types.AsTypeName(obj) == nil {
				continue
			}
		}
		if fn := types.AsTCFunc(obj); fn != nil {
			sig := fn.Signature()
			_ = sig
			if sig != nil {
				b.w(moxierun.Lit("func "))

				if sigIsSpawnDecl(sig) {
					b.w(moxierun.Lit("(closed) "))
				}
				b.w([]byte(objName))
				b.w(moxierun.Lit(" "))
				sigDescWrite(&b, sig)
				b.nl()
			}
		} else if vr := types.AsTCVar(obj); vr != nil {
			if vr == nil || vr.Typ == nil {
				continue
			}
			b.w(moxierun.Lit("var "))
			b.w([]byte(objName))
			b.w(moxierun.Lit(" "))
			typeDescWrite(&b, vr.Typ)
			b.nl()
		} else if cn := types.AsTCConst(obj); cn != nil {
			if cn == nil || cn.Typ == nil {
				continue
			}
			b.w(moxierun.Lit("const "))
			b.w([]byte(objName))
			b.w(moxierun.Lit(" "))
			typeDescWrite(&b, cn.Typ)
			b.w(moxierun.Lit(" "))
			if cn.Val != nil {

				if cf := types.AsConstFloat(cn.Val); cf != nil {
					b.w([]byte(cf.MxhText()))
				} else {
					b.w([]byte(types.ConstText(cn.Val)))
				}
			}
			b.nl()
		} else if tn2 := types.AsTypeName(obj); tn2 != nil {
			mxhWriteTypeName(&b, []byte(objName), tn2)
		}
	}

	for _, gn := range cctx.pkgGenerics {
		_ = gn
		b.w(moxierun.Lit("gfunc "))
		b.w([]byte(gn))
		b.nl()
	}
	return []byte(moxierun.Reslice(b.data, int32(0), int32(b.off)))
}

func mxhWriteTypeName(b *mxhBuf, objName []byte, v *types.TypeName) {
	if v == nil {
		return
	}
	typ := v.Typ
	_ = typ

	if named := types.AsNamed(typ); named != nil && (named.Obj != v) {
		b.w(moxierun.Lit("alias "))
		b.w([]byte(objName))
		b.w(moxierun.Lit(" "))
		typeDescWrite(b, named.Type())
		b.nl()
		return
	}
	if named := types.AsNamed(typ); named != nil {
		if ui := types.AsTCInterface(named.Under); ui != nil && (!ui.IsEmpty()) {
			complete := true
			_ = complete
			for mi := int32(0); mi < ui.NumMethods(); mi++ {
				if ui.Method(mi).Sig == nil {
					complete = false
					break
				}
			}
			if complete {
				b.w(moxierun.Lit("iface "))
				b.w([]byte(objName))
				mxhWriteTParams(b, named.TParams)
				b.w(moxierun.Lit(" "))
				mxhWriteIfaceMethods(b, ui)
				b.nl()
			}
		} else {
			b.w(moxierun.Lit("type "))
			b.w([]byte(objName))
			mxhWriteTParams(b, named.TParams)
			b.w(moxierun.Lit(" "))
			if named.Under != nil {
				typeDescWrite(b, named.Under)
			}
			b.nl()
			if int32(len(named.TParams)) == 0 {
				for _, m := range named.Methods {
					_ = m
					msig := m.Signature()
					_ = msig
					if msig != nil {
						ptrRecv := moxierun.Lit("0")
						_ = ptrRecv
						if m.PtrRecv {
							ptrRecv = moxierun.Lit("1")
						}
						b.w(moxierun.Lit("method "))
						b.w([]byte(objName))
						b.w(moxierun.Lit(" "))
						b.w([]byte(m.Name))
						b.w(moxierun.Lit(" "))
						sigDescWrite(b, msig)
						b.w(moxierun.Lit(" "))
						b.w(ptrRecv)
						b.nl()
					}
				}
			}
		}
	} else if iface := types.AsTCInterface(typ); iface != nil {
		complete := true
		_ = complete
		for mi := int32(0); mi < iface.NumMethods(); mi++ {
			if iface.Method(mi).Sig == nil {
				complete = false
				break
			}
		}
		if complete {
			b.w(moxierun.Lit("iface "))
			b.w([]byte(objName))
			b.w(moxierun.Lit(" "))
			mxhWriteIfaceMethods(b, iface)
			b.nl()
		}
	} else if typ != nil {

		b.w(moxierun.Lit("alias "))
		b.w([]byte(objName))
		b.w(moxierun.Lit(" "))
		typeDescWrite(b, typ)
		b.nl()
	}
}

func mxhWriteTParams(b *mxhBuf, tparams []*types.TypeParam) {
	if int32(len(tparams)) == 0 {
		return
	}
	b.w(moxierun.Lit("["))
	for __moxie_i, tp := range tparams {
		_ = __moxie_i
		_ = tp
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			b.w(moxierun.Lit(","))
		}
		b.w(moxierun.Lit("$"))
		b.w([]byte(tp.String()))
	}
	b.w(moxierun.Lit("]"))
}

func mxhWriteIfaceMethods(b *mxhBuf, ui *types.TCInterface) {
	for mi := int32(0); mi < ui.NumMethods(); mi++ {
		m := ui.Method(mi)
		_ = m
		if mi > 0 {
			b.w(moxierun.Lit(";"))
		}
		b.w([]byte(m.Name))
		b.w(moxierun.Lit("="))
		sigDescWrite(b, m.Sig)
	}
}

func parseMxhTParams(raw []byte) (name []byte, tparams []*types.TypeParam) {
	bracketIdx := int32(-1)
	_ = bracketIdx
	for i := int32(0); i < int32(int32(len(raw))); i++ {
		if raw[i] == '[' {
			bracketIdx = i
			break
		}
	}
	if bracketIdx < 0 {
		return []byte(raw), nil
	}
	name = []byte(raw[:bracketIdx])
	inner := []byte(raw[bracketIdx+1 : int32(int32(len(raw)))-1])
	_ = inner
	parts := splitCommaBalanced([]byte(inner))
	_ = parts
	for _, p := range parts {
		_ = p
		if int32(len(p)) > 1 && p[0] == '$' {
			tpn := []byte(p[1:])
			_ = tpn
			growTypeParams(&tparams, types.NewTypeParam(types.NewTypeName(nil, []byte(tpn), nil), nil))
		}
	}
	return []byte(name), moxierun.Clone(tparams)
}

func cacheWrite(path []byte, data []byte) {
	tmp := moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit(".tmp"), []byte(simpleItoa(os.Getpid()))})
	_ = tmp
	writeFile(tmp, data, 0644)
	os.Rename(tmp, path)
}

func mxhValid(path []byte) (ok bool) { return mxutil.FileSize([]byte(path)) > 0 }

func loadMxh(path []byte) (ok bool) {
	sz := mxutil.FileSize([]byte(path))
	_ = sz
	if sz <= 0 {
		return false
	}
	root := runtime.RootArena()
	_ = root
	p := runtime.ArenaAlloc(root, uintptr(sz))
	_ = p
	buf := unsafe.Slice((*byte)(p), sz)
	_ = buf
	n := mxutil.ReadFileInto([]byte(path), buf)
	_ = n
	if n <= 0 {
		return false
	}
	return loadMxhDataIn(moxierun.Resize(buf, n), root)
}

func mxhNextLine(d []byte, pos int32) (ls int32, le int32, next int32) {
	ls = pos
	i := pos
	_ = i
	for i < int32(int32(len(d))) && d[i] != '\n' {
		i++
	}
	le = i
	next = i
	if next < int32(int32(len(d))) {
		next++
	}
	return ls, le, next
}

func mxhNextWord(d []byte, from int32, limit int32) (ws int32, we int32) {
	i := from
	_ = i
	for i < limit && (d[i] == ' ' || d[i] == '\t') {
		i++
	}
	ws = i
	for i < limit && d[i] != ' ' && d[i] != '\t' {
		i++
	}
	we = i
	return ws, we
}

func mxhHasPrefix(d []byte, start int32, end int32, prefix []byte) (ok bool) {
	plen := int32(int32(len(prefix)))
	_ = plen
	if end-start < plen {
		return false
	}
	for i := int32(0); i < plen; i++ {
		if d[start+i] != prefix[i] {
			return false
		}
	}
	return true
}

func mxhEq(d []byte, start int32, end int32, s []byte) (eq bool) {
	if end-start != int32(int32(len(s))) {
		return false
	}
	for i := int32(0); i < end-start; i++ {
		if d[start+i] != s[i] {
			return false
		}
	}
	return true
}

func mxhParseIfaceMethods(d []byte, start int32, end int32) (methods []*types.IfaceMethod) {
	if start >= end {
		return nil
	}

	n := int32(1)
	_ = n
	for i := start; i < end; i++ {
		if d[i] == ';' {
			n++
		}
	}
	methods = make(ifaceMethodList, 0, n)
	seg := start
	_ = seg
	for i := start; i <= end; i++ {
		if i == end || d[i] == ';' {
			eqIdx := int32(-1)
			_ = eqIdx
			for k := seg; k < i; k++ {
				if d[k] == '=' {
					eqIdx = k
					break
				}
			}
			if eqIdx > seg {
				mname := []byte(d[seg:eqIdx])
				_ = mname
				msig := parseSignatureDesc([]byte(d[eqIdx+1 : i]))
				_ = msig
				growMethods(&methods, types.NewTCIfaceMethod([]byte(mname), msig))
			}
			seg = i + 1
		}
	}
	return methods
}

func mxhCountWords(d []byte, from int32, limit int32) (n int32) {
	i := from
	_ = i
	for i < limit {
		for i < limit && (d[i] == ' ' || d[i] == '\t') {
			i++
		}
		if i >= limit {
			break
		}
		n++
		for i < limit && d[i] != ' ' && d[i] != '\t' {
			i++
		}
	}
	return n
}

func mxhParseConstInt(s []byte) (c types.ConstVal) {
	neg := false
	_ = neg
	if int32(len(s)) > 0 && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = []byte(s[1:])
	}
	var u uint64
	_ = u
	for i := int32(0); i < int32(len(s)); i++ {
		ch := s[i]
		_ = ch
		if ch < '0' || ch > '9' {
			break
		}
		u = u*10 + uint64(ch-'0')
	}
	if neg {
		return func() types.ConstVal {
			__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: -int64(u)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	if u > 9223372036854775807 {
		return func() types.ConstVal {
			__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(u), Unsigned: true})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	return func() types.ConstVal {
		__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(u)})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()
}

func loadMxhData(data []byte) (ok bool) {
	return loadMxhDataIn(data, runtime.RootArena())
}

func loadMxhInto(data []byte) (ok bool) {
	key := []byte(mxhPkgKey(data))
	_ = key
	if int32(len(key)) == 0 {
		return loadMxhData(data)
	}
	return loadMxhDataIn(data, (*runtime.Arena)(unsafe.Pointer(graphArenaFor([]byte(key), int32(int32(len(data)))))))
}

func mxhPkgKey(data []byte) (key []byte) {
	n := int32(int32(len(data)))
	_ = n
	if n < 9 {
		return moxierun.Lit("")
	}
	if data[0] != 'p' || data[1] != 'a' || data[2] != 'c' || data[3] != 'k' || data[4] != 'a' || data[5] != 'g' || data[6] != 'e' || data[7] != ' ' {
		return moxierun.Lit("")
	}
	i := int32(8)
	_ = i
	for i < n && data[i] == ' ' {
		i++
	}
	start := i
	_ = start
	for i < n && data[i] != ' ' && data[i] != '\n' && data[i] != '\r' {
		i++
	}
	if i == start {
		return moxierun.Lit("")
	}
	return []byte(moxierun.Reslice(data, int32(start), int32(i)))
}

func graphArenaFor(key []byte, hint int32) (a uintptr) {

	_ = key
	_ = hint
	return uintptr(unsafe.Pointer(runtime.RootArena()))
}

func ensurePkgLoaded(key []byte, byPath *pkgTab, cacheBase []byte) {
	if int32(len(key)) == 0 || cctx.universe == nil || cctx.universe.Registry == nil {
		return
	}

	if existing := cctx.universe.Registry.Get([]byte(key)); existing != nil && !existing.Synthetic {
		return
	}
	pi := byPath.find([]byte(key))
	_ = pi
	if pi == nil {
		return
	}
	data, ok := mxutil.ReadFile([]byte(cachedMxhPath([]byte(cacheBase), pi)))
	_ = data
	_ = ok
	if !ok {
		return
	}
	if !loadMxhDataIn(data, (*runtime.Arena)(unsafe.Pointer(graphArenaFor([]byte(key), int32(int32(len(data))))))) {

		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  mxh-UNPARSEABLE "), []byte(key), moxierun.Lit(" len="), []byte(simpleItoa(int32(int32(len(data))))), moxierun.Lit("\n")}))
	}
}

func rootCopyStr(v []byte) (out []byte) {
	if int32(len(v)) == 0 {
		return moxierun.Lit("")
	}
	b := make([]byte, int32(len(v)))
	_ = b
	copy(b, v)
	return []byte(b)
}

func resetParseScope() { cctx.parseTypePkgScope = nil }

func regRestoreLive(name []byte, prev *types.TCPackage) {
	if prev != nil && cctx != nil && cctx.universe != nil {
		save := runtime.CurrentArena()
		_ = save
		runtime.SetCurrentArena(runtime.RootArena())
		key := []byte(rootCopyStr([]byte(name)))
		_ = key
		cctx.universe.Registry.Set([]byte(key), prev)
		if !moxierun.BytesEqual(cctx.mxhLoaded.used, nil) {
			cctx.mxhLoaded.add([]byte(key))
		}
		runtime.SetCurrentArena(save)
		return
	}
	cctx.universe.Registry.Del([]byte(name))
}

func regTrace(op []byte, path []byte, p *types.TCPackage) {
	want := []byte(getenv(moxierun.Lit("MOXIE_REGTRACE")))
	_ = want
	if int32(len(want)) == 0 || !moxierun.BytesEqual([]byte(want), []byte(path)) {
		return
	}
	ptr := int64(0)
	_ = ptr
	if p != nil {
		ptr = int64(uintptr(unsafe.Pointer(p)))
	}
	cur := int64(0)
	_ = cur
	if cctx != nil && cctx.universe != nil {
		if e := cctx.universe.Registry.Get([]byte(path)); e != nil {
			cur = int64(uintptr(unsafe.Pointer(e)))
		}
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("REGTRACE "), []byte(op), moxierun.Lit(" "), []byte(path), moxierun.Lit(" @"), []byte(mxutil.SimpleItoa64(ptr)), moxierun.Lit(" reg=@"), []byte(mxutil.SimpleItoa64(cur)), moxierun.Lit("\n")}))
}

func retainGraphsOnly(needed [][]byte) {

	if int32(len(getenv(moxierun.Lit("MOXIE_KEEP_GRAPHS")))) != 0 {
		return
	}

	return
}

func graphNeedsInit(pkgs []*pkgInfo) {
	if cctx.pkgNeeds.len() == 0 {
		computeGraphNeeds(pkgs)
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  gni pkgs="), []byte(simpleItoa(int32(int32(len(pkgs))))), moxierun.Lit(" needs="), []byte(simpleItoa(cctx.pkgNeeds.len())), moxierun.Lit(" bypath="), []byte(simpleItoa(int32(cctx.pkgByPath.len()))), moxierun.Lit(" lastuse="), []byte(simpleItoa(cctx.dispLastUse.Len())), moxierun.Lit(" arenas="), []byte(simpleItoa(cctx.dispTier2Arena.len())), moxierun.Lit("\n")}))
	retainGraphsOnly(nil)
	resetParseScope()
}

func loadMxhDataIn(data []byte, arena *runtime.Arena) (ok bool) {

	mxhSave := runtime.CurrentArena()
	_ = mxhSave
	runtime.SetCurrentArena(arena)
	defer runtime.SetCurrentArena(mxhSave)

	var d []byte
	_ = d
	if int32(len(data)) > 0 {
		cpy := make([]byte, int32(len(data)))
		_ = cpy
		copy(cpy, data)
		d = cpy
	}
	dlen := int32(int32(len(d)))
	_ = dlen
	if dlen == 0 {
		return false
	}

	ls, le, pos := mxhNextLine([]byte(d), 0)
	_ = ls
	_ = le
	_ = pos
	if !mxhHasPrefix([]byte(d), ls, le, moxierun.Lit("package ")) {
		return false
	}
	ws, we := mxhNextWord([]byte(d), ls+8, le)
	_ = ws
	_ = we
	if ws == we {
		return false
	}
	pkgPath := []byte(d[ws:we])
	_ = pkgPath

	if existing := cctx.universe.Registry.Get([]byte(pkgPath)); existing != nil && !existing.Synthetic {
		return true
	}
	if moxierun.BytesEqual(cctx.mxhLoaded.used, nil) {
		cctx.mxhLoaded = newStrSetGrow(runtime.CurrentArena())
	}
	ns, ne := mxhNextWord([]byte(d), we, le)
	_ = ns
	_ = ne
	if ns == ne {
		return false
	}
	pkgName := []byte(d[ns:ne])
	_ = pkgName
	pkg := types.NewTCPackage([]byte(pkgPath), []byte(pkgName))
	_ = pkg

	if cctx.mxhGenerics.a == nil {
		cctx.mxhGenerics = newSetByStr(runtime.RootArena())
	}
	if !cctx.mxhGenerics.hasRow([]byte(pkgPath)) {
		saveArena3 := runtime.CurrentArena()
		_ = saveArena3
		runtime.SetCurrentArena(runtime.RootArena())
		rootKey3 := []byte(rootCopyStr([]byte(pkgPath)))
		_ = rootKey3
		cctx.mxhGenerics.reset([]byte(rootKey3))
		runtime.SetCurrentArena(saveArena3)
	}
	{
		gpos := pos
		_ = gpos
		for gpos < dlen {
			gls, gle, gnext := mxhNextLine([]byte(d), gpos)
			_ = gls
			_ = gle
			_ = gnext
			gpos = gnext
			if mxhHasPrefix([]byte(d), gls, gle, moxierun.Lit("gfunc ")) {
				cctx.mxhGenerics.add([]byte(pkgPath), []byte(d[gls+6:gle]))
			}
		}
	}

	var dimps [][]byte
	_ = dimps
	scanPos := pos
	_ = scanPos
	for scanPos < dlen {
		ls2, le2, next2 := mxhNextLine([]byte(d), scanPos)
		_ = ls2
		_ = le2
		_ = next2
		if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("import ")) {
			growStrings(&dimps, []byte(d[ls2+7:le2]))
		}
		scanPos = next2
	}
	saveArena := runtime.CurrentArena()
	_ = saveArena
	runtime.SetCurrentArena(runtime.RootArena())
	rootKey := []byte(rootCopyStr([]byte(pkgPath)))
	_ = rootKey
	cctx.universe.DirectImports.Set([]byte(rootKey), dimps)
	runtime.SetCurrentArena(saveArena)
	oldScope := cctx.parseTypePkgScope
	_ = oldScope
	cctx.parseTypePkgScope = pkg.Scope

	scanPos = pos
	for scanPos < dlen {
		ls2, le2, next2 := mxhNextLine([]byte(d), scanPos)
		_ = ls2
		_ = le2
		_ = next2
		scanPos = next2
		if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("type ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+5, le2)
			_ = ws2
			_ = we2
			if ws2 < we2 {
				actualName, tparams := parseMxhTParams([]byte(d[ws2:we2]))
				_ = actualName
				_ = tparams
				tn := types.NewTypeName(pkg, []byte(actualName), nil)
				_ = tn
				named := types.NewNamed(tn, nil)
				_ = named
				named.TParams = tparams
				pkg.Scope.Insert(tn.Object())
			}
		} else if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("alias ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+6, le2)
			_ = ws2
			_ = we2
			if ws2 < we2 {
				actualName, tparams := parseMxhTParams([]byte(d[ws2:we2]))
				_ = actualName
				_ = tparams
				tn := types.NewTypeName(pkg, []byte(actualName), nil)
				_ = tn
				named := types.NewNamed(tn, nil)
				_ = named
				named.TParams = tparams
				pkg.Scope.Insert(tn.Object())
			}
		} else if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("iface ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+6, le2)
			_ = ws2
			_ = we2
			if ws2 < we2 {
				actualName, tparams := parseMxhTParams([]byte(d[ws2:we2]))
				_ = actualName
				_ = tparams
				placeholder := types.NewTCInterface(nil, nil)
				_ = placeholder
				placeholder.Complete()
				tn := types.NewTypeName(pkg, []byte(actualName), nil)
				_ = tn
				named := types.NewNamed(tn, placeholder.Type())
				_ = named
				named.TParams = tparams
				pkg.Scope.Insert(tn.Object())
			}
		}
	}

	scanPos = pos
	for scanPos < dlen {
		ls2, le2, next2 := mxhNextLine([]byte(d), scanPos)
		_ = ls2
		_ = le2
		_ = next2
		scanPos = next2
		if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("type ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+5, le2)
			_ = ws2
			_ = we2
			if ws2 >= we2 {
				continue
			}
			ts, te := mxhNextWord([]byte(d), we2, le2)
			_ = ts
			_ = te
			actualName, _ := parseMxhTParams([]byte(d[ws2:we2]))
			_ = actualName
			obj := pkg.Scope.Lookup([]byte(actualName))
			_ = obj
			if obj == nil {
				continue
			}
			tn := types.AsTypeName(obj)
			_ = tn
			istn := tn != nil
			_ = istn
			if !istn {
				continue
			}
			named := types.AsNamed(tn.Typ)
			_ = named
			isn := named != nil
			_ = isn
			if !isn {
				continue
			}
			if ts >= te {
				named.Under = func() types.Type {
					__moxie_recv := types.NewTCStruct(nil, nil)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			} else {
				named.Under = parseTypeDesc([]byte(d[ts:te]))
			}
		} else if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("alias ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+6, le2)
			_ = ws2
			_ = we2
			if ws2 >= we2 {
				continue
			}
			ts, te := mxhNextWord([]byte(d), we2, le2)
			_ = ts
			_ = te
			aliasName, _ := parseMxhTParams([]byte(d[ws2:we2]))
			_ = aliasName
			obj := pkg.Scope.Lookup([]byte(aliasName))
			_ = obj
			if obj == nil {
				continue
			}
			tn := types.AsTypeName(obj)
			_ = tn
			istn := tn != nil
			_ = istn
			if !istn {
				continue
			}

			if ts < te {
				tn.Typ = parseTypeDesc([]byte(d[ts:te]))
			}
		} else if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("iface ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+6, le2)
			_ = ws2
			_ = we2
			if ws2 >= we2 {
				continue
			}
			ifaceName, _ := parseMxhTParams([]byte(d[ws2:we2]))
			_ = ifaceName

			ms, me := mxhNextWord([]byte(d), we2, le2)
			_ = ms
			_ = me
			methods := mxhParseIfaceMethods([]byte(d), ms, me)
			_ = methods
			iface := types.NewTCInterface(methods, nil)
			_ = iface
			iface.Complete()
			obj := pkg.Scope.Lookup([]byte(ifaceName))
			_ = obj
			if obj == nil {
				continue
			}
			if tn := types.AsTypeName(obj); tn != nil {
				if named := types.AsNamed(tn.Typ); named != nil {
					named.Under = iface.Type()
				} else {
					tn.Typ = iface.Type()
				}
			}
		}
	}

	scanPos = pos
	for scanPos < dlen {
		ls2, le2, next2 := mxhNextLine([]byte(d), scanPos)
		_ = ls2
		_ = le2
		_ = next2
		scanPos = next2
		if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("func ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+5, le2)
			_ = ws2
			_ = we2
			if ws2 >= we2 {
				continue
			}

			mark := []byte(d[ws2:we2])
			_ = mark
			target := moxierun.BytesEqual([]byte(mark), moxierun.Lit("(closed)"))
			_ = target
			if target {
				ws2, we2 = mxhNextWord([]byte(d), we2, le2)
				if ws2 >= we2 {
					continue
				}
				mark = []byte(d[ws2:we2])
			}
			fname := []byte(mark)
			_ = fname
			ss, se := mxhNextWord([]byte(d), we2, le2)
			_ = ss
			_ = se
			if ss < se {
				sig := parseSignatureDesc([]byte(d[ss:se]))
				_ = sig
				sig.TargetDeclared = target
				pkg.Scope.Insert(func() types.Object {
					__moxie_recv := types.NewTCFunc(pkg, []byte(fname), sig.Type())
					_ = __moxie_recv
					return __moxie_recv.Object()
				}())
			} else {
				sig := parseSignatureDesc(moxierun.Lit(""))
				_ = sig
				sig.TargetDeclared = target
				pkg.Scope.Insert(func() types.Object {
					__moxie_recv := types.NewTCFunc(pkg, []byte(fname), sig.Type())
					_ = __moxie_recv
					return __moxie_recv.Object()
				}())
			}
		} else if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("var ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+4, le2)
			_ = ws2
			_ = we2
			if ws2 >= we2 {
				continue
			}
			vname := []byte(d[ws2:we2])
			_ = vname
			ts, te := mxhNextWord([]byte(d), we2, le2)
			_ = ts
			_ = te
			if ts < te {
				typ := parseTypeDesc([]byte(d[ts:te]))
				_ = typ
				pkg.Scope.Insert(func() types.Object {
					__moxie_recv := types.NewTCVar(pkg, []byte(vname), typ)
					_ = __moxie_recv
					return __moxie_recv.Object()
				}())
			}
		} else if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("const ")) {
			ws2, we2 := mxhNextWord([]byte(d), ls2+6, le2)
			_ = ws2
			_ = we2
			if ws2 >= we2 {
				continue
			}
			cname := []byte(d[ws2:we2])
			_ = cname
			ts, te := mxhNextWord([]byte(d), we2, le2)
			_ = ts
			_ = te
			if ts >= te {
				continue
			}
			typ := parseTypeDesc([]byte(d[ts:te]))
			_ = typ

			vs, ve := mxhNextWord([]byte(d), te, le2)
			_ = vs
			_ = ve
			var val types.ConstVal
			_ = val
			if vs < ve {

				valStart := vs
				_ = valStart
				valEnd := le2
				_ = valEnd

				for valEnd > valStart && (d[valEnd-1] == ' ' || d[valEnd-1] == '\t') {
					valEnd--
				}
				cval := []byte(d[valStart:valEnd])
				_ = cval
				isNum := true
				_ = isNum
				for ci := int32(0); ci < int32(int32(len(cval))); ci++ {
					ch := cval[ci]
					_ = ch
					if !((ch >= '0' && ch <= '9') || ch == '-' || ch == '+' || ch == 'x' || ch == 'X' || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') || ch == ' ') {
						isNum = false
						break
					}
				}

				b := types.AsBasic(types.SafeUnderlying(typ))
				_ = b
				isb := b != nil
				_ = isb
				if isb && (b.Kind == types.TCString || b.Kind == types.UntypedString) {
					val = func() types.ConstVal {
						__moxie_recv := (&types.ConstStr{Kind: types.ConstStrKind, S: []byte(cval)})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()
				} else if isb && (b.Kind == types.Float32 || b.Kind == types.Float64 || b.Kind == types.UntypedFloat) {

					ex := types.ExactFloatText([]byte(cval))
					_ = ex
					if ex != nil {
						val = func() types.ConstVal {
							__moxie_recv := (&types.ConstFloat{Kind: types.ConstFloatKind, V: ex.Float64(), Exact: ex})
							_ = __moxie_recv
							return __moxie_recv.Const()
						}()
					} else {
						val = func() types.ConstVal {
							__moxie_recv := (&types.ConstFloat{Kind: types.ConstFloatKind})
							_ = __moxie_recv
							return __moxie_recv.Const()
						}()
					}
				} else if isNum {
					val = mxhParseConstInt([]byte(cval))
				} else {
					val = func() types.ConstVal {
						__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: 0})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()
				}
			} else {
				val = func() types.ConstVal {
					__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: 0})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			pkg.Scope.Insert(func() types.Object {
				__moxie_recv := types.NewTCConst(pkg, []byte(cname), typ, val)
				_ = __moxie_recv
				return __moxie_recv.Object()
			}())
		} else if mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("method ")) {
			nwords := mxhCountWords([]byte(d), ls2+7, le2)
			_ = nwords
			if nwords < 3 {
				continue
			}
			w1s, w1e := mxhNextWord([]byte(d), ls2+7, le2)
			_ = w1s
			_ = w1e
			w2s, w2e := mxhNextWord([]byte(d), w1e, le2)
			_ = w2s
			_ = w2e
			w3s, w3e := mxhNextWord([]byte(d), w2e, le2)
			_ = w3s
			_ = w3e
			typeName := []byte(d[w1s:w1e])
			_ = typeName
			methodName := []byte(d[w2s:w2e])
			_ = methodName
			sigDesc := []byte(d[w3s:w3e])
			_ = sigDesc
			ptrRecv := false
			_ = ptrRecv
			if nwords >= 4 {
				w4s, w4e := mxhNextWord([]byte(d), w3e, le2)
				_ = w4s
				_ = w4e
				if mxhEq([]byte(d), w4s, w4e, moxierun.Lit("1")) {
					ptrRecv = true
				}
			}
			if nwords == 3 && (moxierun.BytesEqual([]byte(sigDesc), moxierun.Lit("0")) || moxierun.BytesEqual([]byte(sigDesc), moxierun.Lit("1"))) {
				ptrRecv = moxierun.BytesEqual([]byte(sigDesc), moxierun.Lit("1"))
				sigDesc = moxierun.Lit("")
			}
			obj := pkg.Scope.Lookup([]byte(typeName))
			_ = obj
			if obj == nil {
				continue
			}
			tn := types.AsTypeName(obj)
			_ = tn
			istn := tn != nil
			_ = istn
			if !istn {
				continue
			}
			named := types.AsNamed(tn.Typ)
			_ = named
			isn := named != nil
			_ = isn
			if !isn {
				continue
			}
			sig := parseSignatureDesc([]byte(sigDesc))
			_ = sig
			var recvType types.Type = named.Type()
			_ = recvType
			if ptrRecv {
				recvType = func() types.Type {
					__moxie_recv := types.NewPointer(named.Type())
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
			sig = types.NewSignature(types.NewTCVar(pkg, moxierun.Lit(""), recvType), sig.Params, sig.Results, sig.Variadic)
			fn := types.NewTCFunc(pkg, []byte(methodName), sig.Type())
			_ = fn
			fn.PtrRecv = ptrRecv
			named.AddMethod(fn)
		}
	}
	cctx.parseTypePkgScope = oldScope
	saveArena2 := runtime.CurrentArena()
	_ = saveArena2
	runtime.SetCurrentArena(runtime.RootArena())
	rootKey2 := []byte(rootCopyStr([]byte(pkgPath)))
	_ = rootKey2
	cctx.universe.Registry.Set([]byte(rootKey2), pkg)
	regTrace(moxierun.Lit("new-load"), []byte(pkgPath), pkg)
	runtime.SetCurrentArena(saveArena2)
	saveArena4 := runtime.CurrentArena()
	_ = saveArena4
	runtime.SetCurrentArena(runtime.RootArena())
	rootKey4 := []byte(rootCopyStr([]byte(pkgPath)))
	_ = rootKey4
	cctx.mxhLoaded.add([]byte(rootKey4))
	runtime.SetCurrentArena(saveArena4)
	return true
}

func cachedMxhPath(cacheBase []byte, p *pkgInfo) (s []byte) {
	return []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(p.path))))), []byte(versionedCacheName([]byte(pkgExportHash(p)), []byte(p.version), moxierun.Lit(".mxh")))))
}

func removeAll(path []byte) { os.RemoveAll(path) }

func walkStdlibPkgs(srcDir []byte, prefix []byte, out strlist) (result [][]byte) {
	entries := listFiles([]byte(srcDir), moxierun.Lit(""))
	_ = entries
	if entries == nil {
		return [][]byte(out)
	}
	mxFiles := listFiles([]byte(srcDir), moxierun.Lit(".mx"))
	_ = mxFiles
	if int32(len(mxFiles)) > 0 && int32(len(prefix)) != 0 {
		out.add([]byte(prefix))
	}
	for _, e := range entries {
		_ = e
		if e[0] == '.' || e[0] == '_' {
			continue
		}
		sub := []byte(mxutil.JoinPath([]byte(srcDir), []byte(e)))
		_ = sub
		subEntries := listFiles([]byte(sub), moxierun.Lit(""))
		_ = subEntries
		if subEntries != nil {
			var subPrefix []byte
			_ = subPrefix
			if int32(len(prefix)) == 0 {
				subPrefix = []byte(e)
			} else {
				subPrefix = moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("/"), []byte(e)})
			}
			out = walkStdlibPkgs([]byte(sub), []byte(subPrefix), out)
		}
	}
	return [][]byte(out)
}

func cmdCacheWarm() {
	root := []byte(moxieRoot())
	_ = root
	ensureModuleRoot([]byte(root))
	srcDir := []byte(mxutil.JoinPath([]byte(root), moxierun.Lit("src")))
	_ = srcDir
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("warming stdlib cache from "), []byte(srcDir), moxierun.Lit(" ...\n")}))
	pkgPaths := walkStdlibPkgs([]byte(srcDir), moxierun.Lit(""), nil)
	_ = pkgPaths
	if int32(len(pkgPaths)) == 0 {
		mxutil.WriteStr(2, moxierun.Lit("  no stdlib packages found\n"))
		return
	}
	triple := moxierun.Lit("x86_64-unknown-linux-musleabihf")
	_ = triple
	clang := moxierun.Lit("clang")
	_ = clang
	tmpdir := []byte(buildScratchDir(moxierun.Lit("./tmp"), moxierun.Lit("mxc-build")))
	_ = tmpdir
	mkdirAll([]byte(tmpdir), 0755)
	registerScratch([]byte(tmpdir))
	cacheBase := []byte(pkgCacheDir())
	_ = cacheBase
	registerBuiltins()
	compiled := int32(0)
	_ = compiled
	skipped := int32(0)
	_ = skipped
	failed := int32(0)
	_ = failed
	for _, pkgPath := range pkgPaths {
		_ = pkgPath
		if isBuiltinOnly([]byte(pkgPath)) {
			continue
		}
		pkg := discoverPkg([]byte(pkgPath), []byte(root))
		_ = pkg
		if pkg == nil {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  FAIL: "), []byte(pkgPath), moxierun.Lit(" (cannot find package)\n")}))
			failed++
			continue
		}
		hash := []byte(pkgHash(pkg))
		_ = hash
		cached := []byte(cachedBcPath([]byte(cacheBase), []byte(pkg.path), []byte(hash), []byte(pkg.version)))
		_ = cached
		cachedMxh := []byte(cachedMxhPath([]byte(cacheBase), pkg))
		_ = cachedMxh
		bcOk := mxutil.FileExists([]byte(cached))
		_ = bcOk
		mxhOk := mxhValid([]byte(cachedMxh))
		_ = mxhOk
		if bcOk && mxhOk {
			skipped++
			continue
		}
		compilePath := []byte(pkg.path)
		_ = compilePath
		if mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(pkg.name)
		}
		src := concatSources([]byte(pkg.dir), pkg.files)
		_ = src
		ir := []byte(compileSource(src, []byte(compilePath), triple, []byte(pkg.dir)))
		_ = ir
		llFile := []byte(stableLlPath([]byte(tmpdir), []byte(pkg.path)))
		_ = llFile
		writeFile([]byte(llFile), []byte(ir), 0644)
		keepIRFor([]byte(pkg.path), []byte(ir))
		bcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(pkg.path))), moxierun.Lit(".bc"))))
		_ = bcFile
		if moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {
			bcFile = []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(pkg.path))), moxierun.Lit(".ll"))))
			writeFile([]byte(bcFile), []byte(ir), 0644)
		} else {
			rc := run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), moxierun.Lit("-Wno-everything"), moxierun.Lit("-Xclang"), moxierun.Lit("-disable-O0-optnone"), []byte(llFile), moxierun.Lit("-o"), []byte(bcFile)})
			_ = rc
			if rc != 0 {
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  FAIL: "), []byte(pkg.path), moxierun.Lit("\n")}))
				failed++
				continue
			}
			optBc([]byte(bcFile))
		}
		cdir := []byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(pkg.path)))))
		_ = cdir
		mkdirAll([]byte(cdir), 0755)
		data, rok := mxutil.ReadFile([]byte(bcFile))
		_ = data
		_ = rok
		if rok {
			cacheWrite([]byte(cached), data)
		} else {

			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: no bitcode to cache for "), []byte(pkg.path), moxierun.Lit(": "), []byte(bcFile), moxierun.Lit("\n")}))
		}
		if int32(len(cctx.lastMxhData)) > 0 {
			cacheWrite([]byte(cachedMxh), []byte(cctx.lastMxhData))
			cctx.lastMxhData = moxierun.Lit("")
		}
		compiled++
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  "), []byte(pkg.path), moxierun.Lit("\n")}))
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("warm done: "), []byte(simpleItoa(compiled)), moxierun.Lit(" compiled, "), []byte(simpleItoa(skipped)), moxierun.Lit(" cached, "), []byte(simpleItoa(failed)), moxierun.Lit(" failed\n")}))
}

func printHelp() {
	mxutil.WriteStr(1, moxierun.Lit("usage: mxc <command> [arguments]\n\ncommands:\n"))
	mxutil.WriteStr(1, moxierun.Lit("  build:   compile packages and dependencies\n"))
	mxutil.WriteStr(1, moxierun.Lit("  run:     compile and run immediately\n"))
	mxutil.WriteStr(1, moxierun.Lit("  test:    test packages\n"))
	mxutil.WriteStr(1, moxierun.Lit("  clean:   empty the cache directory\n"))
	mxutil.WriteStr(1, moxierun.Lit("  targets: list all supported targets\n"))
	mxutil.WriteStr(1, moxierun.Lit("  info:    print target information\n"))
	mxutil.WriteStr(1, moxierun.Lit("  list:    list packages in the current module\n"))
	mxutil.WriteStr(1, moxierun.Lit("  header:  emit a .mxh protocol header for a package\n"))
	mxutil.WriteStr(1, moxierun.Lit("  install: fetch and cache a package\n"))
	mxutil.WriteStr(1, moxierun.Lit("  version: print version information\n"))
	mxutil.WriteStr(1, moxierun.Lit("  env:     print environment information\n"))
	mxutil.WriteStr(1, moxierun.Lit("  get:     fetch a repository and materialise a ref (see MANIFEST)\n"))
	mxutil.WriteStr(1, moxierun.Lit("  get:     clone and pin a repository in MANIFEST\n"))
	mxutil.WriteStr(1, moxierun.Lit("  cache:   manage the install cache (subcommands: list, clean, warm)\n"))
	mxutil.WriteStr(1, moxierun.Lit("  update:  rebuild cached packages\n"))
	mxutil.WriteStr(1, moxierun.Lit("  build-runtime: build the standalone runtime\n"))
	mxutil.WriteStr(1, moxierun.Lit("  help:    print this help text\n"))
}

func printEnv() {
	if int32(len(mxutil.TargetOS())) == 0 {
		mxutil.SetTarget(moxierun.Lit("linux"), moxierun.Lit("amd64"))
	}
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("GOOS=\""), []byte(mxutil.TargetOS()), moxierun.Lit("\"\n")}))
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("GOARCH=\""), []byte(mxutil.TargetArch()), moxierun.Lit("\"\n")}))
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("MOXIEROOT=\""), []byte(getenv(moxierun.Lit("MOXIEROOT"))), moxierun.Lit("\"\n")}))
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("MOXIEPATH=\""), []byte(getMoxiePath()), moxierun.Lit("\"\n")}))
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("CACHE=\""), []byte(moxieCacheDir()), moxierun.Lit("\"\n")}))
	entries := readManifest()
	_ = entries
	if int32(len(entries)) == 0 {
		mxutil.WriteStr(1, moxierun.Lit("MANIFEST=(none)\n"))
		return
	}
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("MANIFEST=\""), []byte(manifestFilePath()), moxierun.Lit("\"\n")}))
	for _, e := range entries {
		_ = e
		dir := []byte(mxutil.JoinPath([]byte(getMoxiePath()), []byte(e.repo)))
		_ = dir
		ref := []byte(gitCapture([][]byte{moxierun.Lit("-C"), []byte(dir), moxierun.Lit("rev-parse"), moxierun.Lit("--short"), moxierun.Lit("HEAD")}, []byte(mxutil.JoinPath([]byte(moxieCacheDir()), moxierun.Lit("env")))))
		_ = ref
		state := moxierun.Lit("no checkout")
		_ = state
		if int32(len(ref)) != 0 {
			state = []byte(ref)
		}
		if int32(len(e.ref)) != 0 {
			state = moxierun.ConcatN([][]byte{[]byte(e.ref), moxierun.Lit(" ("), []byte(state), moxierun.Lit(")")})
		}
		mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("  "), []byte(e.repo), moxierun.Lit(" "), []byte(state), moxierun.Lit(" -> "), []byte(dir), moxierun.Lit("\n")}))
	}
}

func printInfo() {
	if int32(len(mxutil.TargetOS())) == 0 {
		mxutil.SetTarget(moxierun.Lit("linux"), moxierun.Lit("amd64"))
	}
	triple := moxierun.Lit("x86_64-unknown-linux-musleabihf")
	_ = triple
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("arm64")) {
		triple = moxierun.Lit("aarch64-unknown-linux-musl")
	}
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		triple = moxierun.Lit("wasm32-unknown-wasi")
	}
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("LLVM triple:       "), []byte(triple), moxierun.Lit("\n")}))
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("GOOS:              "), []byte(mxutil.TargetOS()), moxierun.Lit("\n")}))
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("GOARCH:            "), []byte(mxutil.TargetArch()), moxierun.Lit("\n")}))
	mxutil.WriteStr(1, moxierun.Lit("build tags:        \n"))
	mxutil.WriteStr(1, moxierun.Lit("scheduler:         async\n"))
}

func baseName(p []byte) (b []byte) {
	for i := int32(int32(len(p)) - 1); i >= 0; i-- {
		if p[i] == '/' {
			return []byte(p[i+1 : int32(len(p))])
		}
	}
	return []byte(p)
}

func hasMxSuffix(name []byte) (ok bool) {
	var n int32 = int32(len(name))
	_ = n
	if n < 4 {
		return false
	}
	return name[n-3] == '.' && name[n-2] == 'm' && name[n-1] == 'x'
}

func listWalk(dir []byte, prefix []byte) {
	entries, err := os.ReadDir(dir)
	_ = entries
	_ = err
	if err != nil {
		return
	}
	hasMx := false
	_ = hasMx
	var subs strlist
	_ = subs
	for _, e := range entries {
		_ = e
		name := []byte(e.Name())
		_ = name
		if e.IsDir() {
			if moxierun.BytesEqual([]byte(name), moxierun.Lit("tmp")) || moxierun.BytesEqual([]byte(name), moxierun.Lit("tests")) || int32(len(name)) > 0 && name[0] == '.' {
				continue
			}
			subs.add([]byte(mxutil.JoinPath([]byte(dir), []byte(name))))
			continue
		}
		if hasMxSuffix([]byte(name)) {
			hasMx = true
		}
	}
	if hasMx {
		mxutil.WriteStr(1, moxierun.Concat([]byte(prefix), moxierun.Lit("\n")))
	}
	for _, sd := range subs {
		_ = sd
		base := []byte(baseName([]byte(sd)))
		_ = base
		np := []byte(base)
		_ = np
		if int32(len(prefix)) != 0 {
			np = moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("/"), []byte(base)})
		}
		listWalk([]byte(sd), []byte(np))
	}
}

func cmdList() {

	dir, err := os.Getwd()
	_ = dir
	_ = err
	if err != nil {
		fatal(moxierun.Lit("list: cannot determine the current directory"))
	}
	listWalk([]byte(dir), moxierun.Lit("."))
}

func printTargets() {
	targets := [][]byte{moxierun.Lit("darwin/amd64"), moxierun.Lit("darwin/arm64"), moxierun.Lit("js/wasm"), moxierun.Lit("linux/amd64"), moxierun.Lit("linux/arm64")}
	_ = targets
	for _, t := range targets {
		_ = t
		mxutil.WriteStr(1, moxierun.Concat([]byte(t), moxierun.Lit("\n")))
	}
}

func hex16(v uint64) (s []byte) {
	digits := moxierun.Lit("0123456789abcdef")
	_ = digits
	buf := make(bytesBuf, 0, 16)
	_ = buf
	for i := int32(0); i < 16; i++ {
		shift := uint64((15 - i) * 4)
		_ = shift
		buf.add(digits[(v>>shift)&0xf])
	}
	return buf
}

func tcTypeStr(t types.Type) (s []byte) {
	if t == nil {
		return moxierun.Lit("?")
	}
	if tt := types.AsBasic(types.SafeUnderlying(t)); tt != nil {
		return []byte(tt.Name)
	}
	if tt := types.AsSlice(types.SafeUnderlying(t)); tt != nil {
		return []byte(moxierun.Concat(moxierun.Lit("[]"), []byte(tcTypeStr(tt.Elem))))
	}
	if tt := types.AsArray(types.SafeUnderlying(t)); tt != nil {
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(simpleItoa(int32(tt.Len))), moxierun.Lit("]"), []byte(tcTypeStr(tt.Elem))}))
	}
	if tt := types.AsPointer(types.SafeUnderlying(t)); tt != nil {
		return []byte(moxierun.Concat(moxierun.Lit("*"), []byte(tcTypeStr(tt.Base))))
	}
	if tt := types.AsNamed(types.SafeUnderlying(t)); tt != nil {
		if tt.Obj != nil {
			return []byte(tt.Obj.Name)
		}
		return moxierun.Lit("?")
	}
	if tt := types.AsTCStruct(types.SafeUnderlying(t)); tt != nil {
		return moxierun.Lit("struct")
	}
	if tt := types.AsTCMap(types.SafeUnderlying(t)); tt != nil {
		return moxierun.Lit("map")
	}
	if tt := types.AsTCInterface(types.SafeUnderlying(t)); tt != nil {
		return moxierun.Lit("interface")
	}
	return moxierun.Lit("?")
}

func tcIsVarLen(t types.Type) (ok bool) {
	if types.AsSlice(types.SafeUnderlying(t)) != nil {
		return true
	}
	if types.AsTCMap(types.SafeUnderlying(t)) != nil {
		return true
	}
	return false
}

func tcHasCodecMethod(t types.Type) (ok bool) {
	hasEnc := false
	_ = hasEnc
	hasDec := false
	_ = hasDec
	if tt := types.AsNamed(t); tt != nil {
		for _, m := range tt.Methods {
			_ = m
			if moxierun.BytesEqual([]byte(m.Name), moxierun.Lit("EncodeTo")) {
				hasEnc = true
			}
			if moxierun.BytesEqual([]byte(m.Name), moxierun.Lit("DecodeFrom")) {
				hasDec = true
			}
		}
	}
	if tt := types.AsBasic(t); tt != nil {
		for _, m := range tt.Methods {
			_ = m
			if moxierun.BytesEqual([]byte(m.Name), moxierun.Lit("EncodeTo")) {
				hasEnc = true
			}
			if moxierun.BytesEqual([]byte(m.Name), moxierun.Lit("DecodeFrom")) {
				hasDec = true
			}
		}
	}
	return hasEnc && hasDec
}

func cmdHeader(pkgName []byte, outdir []byte) {
	if int32(len(pkgName)) == 0 {
		fatal(moxierun.Lit("header: package name required"))
	}
	ensureModuleRoot(moxierun.Lit("."))
	pkg := discoverPkg([]byte(pkgName), moxierun.Lit("."))
	_ = pkg
	if pkg == nil {
		fatal(moxierun.Concat(moxierun.Lit("header: package not found: "), []byte(pkgName)))
	}
	src := concatSources([]byte(pkg.dir), pkg.files)
	_ = src
	compilePath := []byte(pkg.path)
	_ = compilePath
	if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
		compilePath = []byte(pkg.name)
	}
	TypeCheckOnly(src, []byte(compilePath), moxierun.Lit(""), []byte(pkg.dir))
	tpkg := cctx.universe.Registry.Get([]byte(compilePath))
	_ = tpkg
	if tpkg == nil || tpkg.Scope == nil {
		fatal(moxierun.Concat(moxierun.Lit("header: typecheck failed for "), []byte(pkgName)))
	}
	body := moxierun.Lit("// wire: uint32-length-prefixed EncodeTo/DecodeFrom at cross-binary spawn boundaries\n")
	_ = body
	names := tpkg.Scope.Names()
	_ = names
	for i := int32(1); i < int32(int32(len(names))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(names[j]), []byte(names[j-1])); j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	for _, name := range names {
		_ = name
		obj := tpkg.Scope.Lookup([]byte(name))
		_ = obj
		tn := types.AsTypeName(obj)
		_ = tn
		ok := tn != nil
		_ = ok
		if !ok {
			continue
		}
		t := tn.Typ
		_ = t
		if t == nil {
			continue
		}
		if !tcHasCodecMethod(t) {
			continue
		}
		if types.AsTCInterface(types.SafeUnderlying(t)) != nil {
			continue
		}
		body = moxierun.ConcatN([][]byte{[]byte(body), moxierun.Lit("type "), []byte(name)})
		if st := types.AsTCStruct(types.SafeUnderlying(t)); st != nil {
			body = moxierun.Concat([]byte(body), moxierun.Lit(" struct {\n"))
			for _, f := range st.Fields {
				_ = f
				if !f.Exported() {
					continue
				}
				if tcIsVarLen(f.Typ) {
					fatal(moxierun.ConcatN([][]byte{moxierun.Lit("header: variable-length field "), []byte(name), moxierun.Lit("."), []byte(f.Name), moxierun.Lit(" cannot appear in .mxh struct layout")}))
				}
				body = moxierun.ConcatN([][]byte{[]byte(body), moxierun.Lit("\t"), []byte(f.Name), moxierun.Lit(" "), []byte(tcTypeStr(f.Typ)), moxierun.Lit("\n")})
			}
			body = moxierun.Concat([]byte(body), moxierun.Lit("}\n"))
		} else if !tcIsVarLen(t) {
			body = moxierun.ConcatN([][]byte{[]byte(body), moxierun.Lit(" "), []byte(tcTypeStr(t)), moxierun.Lit("\n")})
		} else {
			body = moxierun.Concat([]byte(body), moxierun.Lit(" opaque\n"))
		}

		body = moxierun.ConcatN([][]byte{[]byte(body), moxierun.Lit("func (*"), []byte(name), moxierun.Lit(") EncodeTo(w io.Writer) error\n")})
		body = moxierun.ConcatN([][]byte{[]byte(body), moxierun.Lit("func (*"), []byte(name), moxierun.Lit(") DecodeFrom(r io.Reader) error\n")})
	}
	headerLine := moxierun.Concat(moxierun.Lit("// mxh v1 "), []byte(hex16(fnv1a64(body))))
	_ = headerLine
	full := moxierun.ConcatN([][]byte{[]byte(headerLine), moxierun.Lit("\n"), []byte(body)})
	_ = full
	if moxierun.BytesEqual([]byte(outdir), moxierun.Lit("-")) {
		mxutil.WriteStr(1, full)
		return
	}
	mxutil.MkdirAll([]byte(outdir), 0755)
	outPath := []byte(mxutil.JoinPath([]byte(outdir), moxierun.Concat([]byte(baseName([]byte(pkg.dir))), moxierun.Lit(".mxh"))))
	_ = outPath
	mxutil.WriteFile([]byte(outPath), []byte(full), 0644)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("header: wrote "), []byte(outPath), moxierun.Lit("\n")}))
}

func cmdInstall(pkgName []byte) {
	ensureModuleRoot(moxierun.Lit("."))
	firstSeg := []byte(pkgName)
	_ = firstSeg
	for i := int32(0); i < int32(len(pkgName)); i++ {
		if pkgName[i] == '/' {
			firstSeg = []byte(pkgName[:i])
			break
		}
	}
	isRemote := false
	_ = isRemote
	for i := int32(0); i < int32(len(firstSeg)); i++ {
		if firstSeg[i] == '.' {
			isRemote = true
			break
		}
	}
	if isRemote && !mxutil.FileExists([]byte(pkgName)) {
		cmdFetch([]byte(pkgName))
	}
	pkg := discoverPkg([]byte(pkgName), moxierun.Lit("."))
	_ = pkg
	if pkg == nil {
		fatal(moxierun.Concat(moxierun.Lit("install: package not found: "), []byte(pkgName)))
	}
	compilePath := []byte(pkg.path)
	_ = compilePath
	if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
		compilePath = []byte(pkg.name)
	}
	src := concatSources([]byte(pkg.dir), pkg.files)
	_ = src
	TypeCheckOnly(src, []byte(compilePath), moxierun.Lit(""), []byte(pkg.dir))
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("install: "), []byte(compilePath), moxierun.Lit(" cached\n")}))
}

var cacheShelfLife = int64(2) * 60 * 60 * 1000 * 1000 * 1000

func pruneCacheGenerations() (removed int32) {
	root := []byte(mxutil.JoinPath([]byte(getMoxiePath()), moxierun.Lit("cache")))
	_ = root
	cur := []byte(moxieCacheDir())
	_ = cur
	entries, err := os.ReadDir(root)
	_ = entries
	_ = err
	if err != nil {
		return 0
	}
	now := time.Now()
	_ = now
	for _, e := range entries {
		_ = e
		if !e.IsDir() {
			continue
		}
		p := []byte(mxutil.JoinPath([]byte(root), []byte(e.Name())))
		_ = p
		if moxierun.BytesEqual([]byte(p), []byte(cur)) {
			continue
		}
		fi, ierr := e.Info()
		_ = fi
		_ = ierr
		if ierr != nil || fi == nil {
			continue
		}
		if now.Sub(fi.ModTime()) < time.Duration(cacheShelfLife) {
			continue
		}
		removeAll([]byte(p))
		removed++
	}
	return removed
}

func cacheClean() {
	base := []byte(pkgCacheDir())
	_ = base
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("cleaning cache: "), []byte(base), moxierun.Lit("\n")}))
	entries := listFiles([]byte(base), moxierun.Lit(""))
	_ = entries
	if entries == nil {
		mxutil.WriteStr(2, moxierun.Lit("  (empty)\n"))
	} else {
		for _, e := range entries {
			_ = e
			removeAll([]byte(mxutil.JoinPath([]byte(base), []byte(e))))
		}
		os.Remove(base)
	}
	n := pruneCacheGenerations()
	_ = n
	if n > 0 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  pruned "), []byte(simpleItoa(n)), moxierun.Lit(" stale generation(s)\n")}))
	}
	mxutil.WriteStr(2, moxierun.Lit("  done\n"))
}

func dispPkgKey(pkg *pkgInfo) (s []byte) {
	s = []byte(pkg.path)
	if moxierun.BytesEqual([]byte(s), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(s), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(s), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(s), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(s), moxierun.Lit("../")) {
		s = []byte(pkg.name)
	}
	return []byte(s)
}

func dispKey(pkg []byte, method []byte) (k []byte) {
	return []byte(moxierun.ConcatN([][]byte{[]byte(pkg), moxierun.Lit("|"), []byte(method)}))
}

func dispSplitKey(k []byte) (pkg []byte, method []byte, ok bool) {
	bar := int32(-1)
	_ = bar
	for i := int32(0); i < int32(len(k)); i++ {
		if k[i] == '|' {
			bar = int32(i)
			break
		}
	}
	if bar < 0 {
		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	return []byte(k[:bar]), []byte(k[bar+1:]), true
}

type dispProvider struct {
	method []byte
	pkgs   [][]byte
}

func copyGenericsToRoot(pkgPath []byte) {
	gens := cctx.mxhGenerics.setAt([]byte(pkgPath))
	_ = gens
	if gens == nil {
		return
	}
	save := runtime.CurrentArena()
	_ = save
	runtime.SetCurrentArena(runtime.RootArena())
	cctx.mxhGenerics.reset([]byte(pkgPath))
	for gi := int32(0); gi < gens.slots(); gi++ {
		if !gens.liveAt(gi) {
			continue
		}
		c := make([]byte, int32(len(gens.keyAt(gi))))
		_ = c
		copy(c, gens.keyAt(gi))
		cctx.mxhGenerics.add([]byte(pkgPath), c)
	}
	runtime.SetCurrentArena(save)
}

func dispIndexCheck(pkgs []*pkgInfo, cacheBase []byte, ifaceMethods *mxutil.StrTab, pkgMethods *mxutil.StrTab) {
	closure := newStrSet(runtime.CurrentArena(), 1024)
	_ = closure
	for _, pkg := range pkgs {
		_ = pkg
		closure.add([]byte(dispPkgKey(pkg)))
	}

	arena := runtime.ArenaNew(64 * 1024 * 1024)
	_ = arena
	loaded := int32(0)
	_ = loaded
	for _, pkg := range pkgs {
		_ = pkg
		if data, ok := mxutil.ReadFile([]byte(cachedMxhPath([]byte(cacheBase), pkg))); ok {
			if loadMxhDataIn(data, arena) {
				loaded++
			}
		}
	}
	regMethods := newSetByStr(runtime.CurrentArena())
	_ = regMethods
	for rsi := int32(0); rsi < cctx.universe.Registry.Slots(); rsi++ {
		path, okP := cctx.universe.Registry.KeyAt(rsi)
		_ = path
		_ = okP
		if !okP {
			continue
		}
		tpkg := cctx.universe.Registry.Get([]byte(path))
		_ = tpkg
		if !closure.has([]byte(path)) || tpkg == nil || tpkg.Scope == nil {
			continue
		}
		names := tpkg.Scope.Names()
		_ = names
		for ni := int32(0); ni < int32(int32(len(names))); ni++ {
			tn := types.AsTypeName(tpkg.Scope.Lookup([]byte(names[ni])))
			_ = tn
			ok := tn != nil
			_ = ok
			if !ok || tn.Typ == nil {
				continue
			}
			named := types.AsNamed(tn.Typ)
			_ = named
			ok2 := named != nil
			_ = ok2
			if !ok2 || int32(len(named.TParams)) > 0 {
				continue
			}
			for mi := int32(0); mi < named.NumMethods(); mi++ {
				mn := []byte(named.Method(mi).Name)
				_ = mn
				regMethods.add([]byte(mn), []byte(path))
			}
		}
	}
	okCount := int32(0)
	_ = okCount
	badCount := int32(0)
	_ = badCount
	for ii := int32(0); ii < ifaceMethods.Slots(); ii++ {
		name, nameOK := ifaceMethods.KeyAt(ii)
		_ = name
		_ = nameOK
		if !nameOK {
			continue
		}
		idx := newStrSet(runtime.CurrentArena(), 256)
		_ = idx
		for si := int32(0); si < pkgMethods.Slots(); si++ {
			k, kOK := pkgMethods.KeyAt(si)
			_ = k
			_ = kOK
			if !kOK {
				continue
			}
			path, method, split := dispSplitKey([]byte(k))
			_ = path
			_ = method
			_ = split
			if split && moxierun.BytesEqual([]byte(method), []byte(name)) {
				idx.add([]byte(path))
			}
		}
		reg := regMethods.setAt([]byte(name))
		_ = reg
		missing := int32(0)
		_ = missing
		extra := int32(0)
		_ = extra
		if reg != nil {
			for ri := int32(0); ri < reg.slots(); ri++ {
				if !reg.liveAt(ri) {
					continue
				}
				path := []byte(reg.keyAt(ri))
				_ = path
				if !idx.has([]byte(path)) {
					missing++
				}
			}
		}
		for si2 := int32(0); si2 < int32(int32(len(idx.keys))); si2++ {
			if idx.used[si2] == 0 {
				continue
			}
			path := []byte(idx.keys[si2])
			_ = path
			if reg == nil || !reg.has([]byte(path)) {
				extra++
			}
		}
		if missing == 0 && extra == 0 {
			okCount++
		} else {
			badCount++
			if badCount <= 6 {
				regN := int32(0)
				_ = regN
				if reg != nil {
					regN = reg.len()
				}
				mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("  mismatch "), []byte(name), moxierun.Lit(": reg="), []byte(simpleItoa(regN)), moxierun.Lit(" idx="), []byte(simpleItoa(idx.len())), moxierun.Lit(" missing="), []byte(simpleItoa(missing)), moxierun.Lit(" extra="), []byte(simpleItoa(extra)), moxierun.Lit("\n")}))
				shown := int32(0)
				_ = shown
				for si3 := int32(0); si3 < int32(int32(len(idx.keys))); si3++ {
					if idx.used[si3] == 0 {
						continue
					}
					path := []byte(idx.keys[si3])
					_ = path
					if (reg == nil || !reg.has([]byte(path))) && shown < 2 {
						mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("    index-only: "), []byte(path), moxierun.Lit("\n")}))
						shown++
					}
				}
			}
		}
	}
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("dispindex-check: ifaceMethods="), []byte(simpleItoa(ifaceMethods.Len())), moxierun.Lit(" match="), []byte(simpleItoa(okCount)), moxierun.Lit(" mismatch="), []byte(simpleItoa(badCount)), moxierun.Lit(" mxhLoaded="), []byte(simpleItoa(loaded)), moxierun.Lit("\n")}))

	for _, pkg := range pkgs {
		_ = pkg

		copyGenericsToRoot([]byte(dispPkgKey(pkg)))
		regTrace(moxierun.Lit("del-disp"), []byte(dispPkgKey(pkg)), nil)
		cctx.universe.Registry.Del([]byte(dispPkgKey(pkg)))
	}
	runtime.ArenaFree(arena)
}

func dispParseMethods(d []byte, key []byte, out *mxutil.StrTab) (n int32) {
	var generic strlist
	_ = generic
	pos := int32(0)
	_ = pos
	for pos < int32(int32(len(d))) {
		ls, le, next := mxhNextLine([]byte(d), pos)
		_ = ls
		_ = le
		_ = next
		pos = next
		if mxhHasPrefix([]byte(d), ls, le, moxierun.Lit("type ")) {
			ws, we := mxhNextWord([]byte(d), ls+5, le)
			_ = ws
			_ = we
			if ws != we && we < le && d[we] == '[' {
				generic.add([]byte(d[ws:we]))
			}
		}
	}
	pos = 0
	for pos < int32(int32(len(d))) {
		ls, le, next := mxhNextLine([]byte(d), pos)
		_ = ls
		_ = le
		_ = next
		pos = next
		if mxhHasPrefix([]byte(d), ls, le, moxierun.Lit("method ")) {
			ws, we := mxhNextWord([]byte(d), ls+7, le)
			_ = ws
			_ = we
			if ws == we {
				continue
			}
			if hasString(generic, []byte(d[ws:we])) {
				continue
			}
			ns, ne := mxhNextWord([]byte(d), we, le)
			_ = ns
			_ = ne
			if ns == ne {
				continue
			}
			out.Set([]byte(dispKey([]byte(key), []byte(d[ns:ne]))), 1)
			n = n + 1
		}
	}
	out.Set([]byte(key), n)
	return n
}

func dispParseIfaceMethods(d []byte, out *mxutil.StrTab) {
	pos := int32(0)
	_ = pos
	for pos < int32(int32(len(d))) {
		ls, le, next := mxhNextLine([]byte(d), pos)
		_ = ls
		_ = le
		_ = next
		pos = next
		if !mxhHasPrefix([]byte(d), ls, le, moxierun.Lit("iface ")) {
			continue
		}
		ws, we := mxhNextWord([]byte(d), ls+6, le)
		_ = ws
		_ = we
		if ws == we {
			continue
		}
		i := we
		_ = i
		for i < le {
			if d[i] == '=' {
				j := i - 1
				_ = j
				for j > ws && d[j-1] != ';' && d[j-1] != ' ' {
					j--
				}
				if j < i {
					out.Set([]byte(d[j:i]), 1)
				}
			}
			i++
		}
	}
}

func cmdDispIndex() {
	root := []byte(moxieRoot())
	_ = root
	pkgPath := moxierun.Lit(".")
	_ = pkgPath
	if int32(len(os.Args)) > 2 {
		pkgPath = []byte(normalizeTarget([]byte(os.Args[2])))
	}
	pkgs := resolveAll(pkgPath, []byte(root))
	_ = pkgs

	bst.linkSetKey = []byte(linkSetHash(pkgs))
	setLlSubDir([]byte(bst.linkSetKey))
	cacheBase := []byte(pkgCacheDir())
	_ = cacheBase
	ifaceMethods := mxutil.StrTab{}
	_ = ifaceMethods
	pkgMethods := mxutil.StrTab{}
	_ = pkgMethods
	scanned := int32(0)
	_ = scanned
	methodLines := int32(0)
	_ = methodLines
	for _, pkg := range pkgs {
		_ = pkg
		mxhPath := []byte(cachedMxhPath([]byte(cacheBase), pkg))
		_ = mxhPath
		data, ok := mxutil.ReadFile([]byte(mxhPath))
		_ = data
		_ = ok
		if !ok {
			continue
		}
		scanned++
		d := data
		_ = d
		methodLines += dispParseMethods([]byte(d), []byte(dispPkgKey(pkg)), &pkgMethods)
		dispParseIfaceMethods([]byte(d), &ifaceMethods)
	}

	methodPackages := mxutil.StrTab{}
	_ = methodPackages
	hitPkgs := mxutil.StrTab{}
	_ = hitPkgs
	for slot := int32(0); slot < pkgMethods.Slots(); slot++ {
		k, ok := pkgMethods.KeyAt(slot)
		_ = k
		_ = ok
		if !ok {
			continue
		}
		pkgKey, name, split := dispSplitKey([]byte(k))
		_ = pkgKey
		_ = name
		_ = split
		if !split {
			continue
		}
		cnt, _ := methodPackages.Get([]byte(name))
		_ = cnt
		methodPackages.Set([]byte(name), cnt+1)
		if ifaceMethods.Has([]byte(name)) {
			hitPkgs.Set([]byte(pkgKey), 1)
		}
	}
	relevant := hitPkgs.Len()
	_ = relevant
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("dispindex: packages="), []byte(simpleItoa(int32(len(pkgs)))), moxierun.Lit(" mxh="), []byte(simpleItoa(scanned)), moxierun.Lit(" methodLines="), []byte(simpleItoa(methodLines)), moxierun.Lit(" methods="), []byte(simpleItoa(methodPackages.Len())), moxierun.Lit(" ifaceMethods="), []byte(simpleItoa(ifaceMethods.Len())), moxierun.Lit(" dispatchRelevantPkgs="), []byte(simpleItoa(relevant)), moxierun.Lit("\n")}))
	for _, name := range [][]byte{moxierun.Lit("String"), moxierun.Lit("Error"), moxierun.Lit("EncodeTo"), moxierun.Lit("DecodeFrom"), moxierun.Lit("Read"), moxierun.Lit("Write")} {
		_ = name
		mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("  "), []byte(name), moxierun.Lit(": iface=")}))
		if ifaceMethods.Has([]byte(name)) {
			mxutil.WriteStr(1, moxierun.Lit("yes"))
		} else {
			mxutil.WriteStr(1, moxierun.Lit("no"))
		}
		pk, _ := methodPackages.Get([]byte(name))
		_ = pk
		mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit(" pkgs="), []byte(simpleItoa(pk)), moxierun.Lit("\n")}))
	}
	dispIndexCheck(pkgs, []byte(cacheBase), &ifaceMethods, &pkgMethods)

	peakLive := int32(0)
	_ = peakLive
	live := mxutil.StrTab{}
	_ = live
	lastUse := mxutil.StrTab{}
	_ = lastUse
	for __moxie_i, pkg := range pkgs {
		_ = __moxie_i
		_ = pkg
		var i int32 = int32(__moxie_i)
		_ = i
		for _, imp := range pkg.imports {
			_ = imp
			lastUse.Set([]byte(imp), int32(i))
		}
	}
	for __moxie_i, pkg := range pkgs {
		_ = __moxie_i
		_ = pkg
		var i int32 = int32(__moxie_i)
		_ = i
		key := []byte(dispPkgKey(pkg))
		_ = key
		if !tier1([]byte(key), &ifaceMethods, &pkgMethods) {
			live.Set([]byte(key), 1)
		}
		if live.Len() > peakLive {
			peakLive = live.Len()
		}

		for li := int32(0); li < live.Slots(); li++ {
			k, kOK := live.KeyAt(li)
			_ = k
			_ = kOK
			if !kOK {
				continue
			}
			done := true
			_ = done
			if l, ok := lastUse.Get([]byte(k)); ok {
				if l > int32(i) {
					done = false
				}
			} else {
				done = false
			}
			if done {
				live.Del([]byte(k))
			}
		}
	}
	tier1N := int32(0)
	_ = tier1N
	for _, pkg := range pkgs {
		_ = pkg
		if tier1([]byte(dispPkgKey(pkg)), &ifaceMethods, &pkgMethods) {
			tier1N++
		}
	}
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("dispindex-plan: tier1="), []byte(simpleItoa(tier1N)), moxierun.Lit(" tier2="), []byte(simpleItoa(int32(int32(len(pkgs))) - tier1N)), moxierun.Lit(" peakTier2Live="), []byte(simpleItoa(peakLive)), moxierun.Lit("\n")}))

	byPath := pkgTab{}
	_ = byPath
	byPath.ents = make([]pkgEnt, int32(int32(len(pkgs)))*2+8)
	for _, pkg := range pkgs {
		_ = pkg
		byPath.set([]byte(pkg.path), pkg)
		byPath.set([]byte(dispPkgKey(pkg)), pkg)
	}
	peakPerCompile := int32(0)
	_ = peakPerCompile
	for _, pkg := range pkgs {
		_ = pkg
		seen := mxutil.StrTab{}
		_ = seen
		out := mxutil.StrTab{}
		_ = out
		seen.Reserve(byPath.len() + 1)
		out.Reserve(byPath.len() + 1)
		dispTier2Closure(pkg, &byPath, &ifaceMethods, &pkgMethods, &seen, &out)
		if out.Len() > peakPerCompile {
			peakPerCompile = out.Len()
		}
	}
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("dispindex-plan2: peakPerCompileTier2="), []byte(simpleItoa(peakPerCompile)), moxierun.Lit("\n")}))
}

func dispTier2Closure(pkg *pkgInfo, byPath *pkgTab, ifaceMethods *mxutil.StrTab, pkgMethods *mxutil.StrTab, seen *mxutil.StrTab, out *mxutil.StrTab) {
	for _, imp := range pkg.imports {
		_ = imp
		p := byPath.find([]byte(imp))
		_ = p
		if p == nil {
			continue
		}
		key := []byte(dispPkgKey(p))
		_ = key
		if seen.Has([]byte(key)) {
			continue
		}
		seen.Set([]byte(key), 1)
		if !tier1([]byte(key), ifaceMethods, pkgMethods) {
			out.Set([]byte(key), 1)
		}
		dispTier2Closure(p, byPath, ifaceMethods, pkgMethods, seen, out)
	}
}

func tier1(key []byte, ifaceMethods *mxutil.StrTab, pkgMethods *mxutil.StrTab) (b bool) {
	for i := int32(0); i < ifaceMethods.Slots(); i++ {
		name, ok := ifaceMethods.KeyAt(i)
		_ = name
		_ = ok
		if !ok {
			continue
		}
		if pkgMethods.Has([]byte(dispKey([]byte(key), []byte(name)))) {
			return true
		}
	}
	return false
}

func cmdUpdate(rebuildAll bool) {
	cacheRoot := []byte(mxutil.JoinPath([]byte(getMoxiePath()), moxierun.Lit("cache")))
	_ = cacheRoot

	currentPrefix := moxierun.ConcatN([][]byte{moxierun.Lit("mxc-"), []byte(mxcVersion()), moxierun.Lit("-")})
	_ = currentPrefix
	entries := listFiles([]byte(cacheRoot), moxierun.Lit(""))
	_ = entries
	if entries == nil {
		mxutil.WriteStr(2, moxierun.Lit("cache is empty\n"))
		return
	}
	for _, e := range entries {
		_ = e
		if mxutil.HasPrefix([]byte(e), moxierun.Lit("mxc-")) && !mxutil.HasPrefix([]byte(e), currentPrefix) {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  remove old: "), []byte(e), moxierun.Lit("\n")}))
			fullPath := []byte(mxutil.JoinPath([]byte(cacheRoot), []byte(e)))
			_ = fullPath
			pkgEntries := listFiles([]byte(fullPath), moxierun.Lit(""))
			_ = pkgEntries
			if pkgEntries != nil {
				for _, pe := range pkgEntries {
					_ = pe
					removeAll([]byte(mxutil.JoinPath([]byte(fullPath), []byte(pe))))
				}
			}
			os.Remove(fullPath)
		}
	}
	if !rebuildAll {
		mxutil.WriteStr(2, moxierun.Lit("update done\n"))
		return
	}
	mxutil.WriteStr(2, moxierun.Lit("rebuilding all cached packages...\n"))
	root := []byte(moxieRoot())
	_ = root
	ensureModuleRoot([]byte(root))
	cacheBase := []byte(pkgCacheDir())
	_ = cacheBase
	pkgDirs := listFiles([]byte(cacheBase), moxierun.Lit(""))
	_ = pkgDirs
	if pkgDirs == nil {
		mxutil.WriteStr(2, moxierun.Lit("  no packages to rebuild\n"))
		return
	}
	triple := moxierun.Lit("x86_64-unknown-linux-musleabihf")
	_ = triple
	clang := moxierun.Lit("clang")
	_ = clang
	tmpdir := []byte(buildScratchDir(moxierun.Lit("./tmp"), moxierun.Lit("mxc-build")))
	_ = tmpdir
	mkdirAll([]byte(tmpdir), 0755)
	registerScratch([]byte(tmpdir))
	registerBuiltins()

	var pkgs pkgList
	_ = pkgs
	added := mxutil.StrTab{}
	_ = added
	for _, pkgDir := range pkgDirs {
		_ = pkgDir
		pkgPath := moxierun.Lit("")
		_ = pkgPath
		for i := int32(0); i < int32(len(pkgDir)); i++ {
			if pkgDir[i] == '_' {
				pkgPath = moxierun.Concat([]byte(pkgPath), moxierun.Lit("/"))
			} else {
				pkgPath = moxierun.Concat([]byte(pkgPath), []byte([]byte{pkgDir[i]}))
			}
		}
		if int32(len(pkgPath)) > 0 && pkgPath[0] == '/' {
			continue
		}
		for _, rp := range resolveAll(pkgPath, []byte(root)) {
			_ = rp
			if added.Has([]byte(rp.path)) {
				continue
			}
			added.Set([]byte(rp.path), 1)
			pkgs.add(rp)
		}
	}
	for _, pkg := range pkgs {
		_ = pkg
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  rebuild "), []byte(pkg.path), moxierun.Lit("\n")}))
		compilePath := []byte(pkg.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(pkg.name)
		}
		src := concatSources([]byte(pkg.dir), pkg.files)
		_ = src
		ir := []byte(compileSource(src, []byte(compilePath), triple, []byte(pkg.dir)))
		_ = ir
		llFile := []byte(stableLlPath([]byte(tmpdir), []byte(pkg.path)))
		_ = llFile
		writeFile([]byte(llFile), []byte(ir), 0644)
		keepIRFor([]byte(pkg.path), []byte(ir))
		bcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(pkg.path))), moxierun.Lit(".bc"))))
		_ = bcFile
		if moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {
			bcFile = []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(pkg.path))), moxierun.Lit(".ll"))))
			writeFile([]byte(bcFile), []byte(ir), 0644)
		} else {
			rc := run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), moxierun.Lit("-Wno-everything"), moxierun.Lit("-Xclang"), moxierun.Lit("-disable-O0-optnone"), []byte(llFile), moxierun.Lit("-o"), []byte(bcFile)})
			_ = rc
			if rc != 0 {
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    FAIL: clang for "), []byte(pkg.path), moxierun.Lit("\n")}))
				continue
			}
			optBc([]byte(bcFile))
		}
		hash := []byte(pkgHash(pkg))
		_ = hash
		cached := []byte(cachedBcPath([]byte(cacheBase), []byte(pkg.path), []byte(hash), []byte(pkg.version)))
		_ = cached
		cdir := []byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(pkg.path)))))
		_ = cdir
		mkdirAll([]byte(cdir), 0755)
		data, rok := mxutil.ReadFile([]byte(bcFile))
		_ = data
		_ = rok
		if rok {
			cacheWrite([]byte(cached), data)
		} else {

			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: no bitcode to cache for "), []byte(pkg.path), moxierun.Lit(": "), []byte(bcFile), moxierun.Lit("\n")}))
		}
		if int32(len(cctx.lastMxhData)) > 0 {
			cachedMxh := []byte(cachedMxhPath([]byte(cacheBase), pkg))
			_ = cachedMxh
			cacheWrite([]byte(cachedMxh), []byte(cctx.lastMxhData))
			cctx.lastMxhData = moxierun.Lit("")
		}
	}
	mxutil.WriteStr(2, moxierun.Lit("rebuild done\n"))
}

func scanTestFuncs(data []byte) (ss [][]byte) {
	var funcs strlist
	_ = funcs
	lines := mxutil.SplitLines(data)
	_ = lines
	for _, line := range lines {
		_ = line
		line = []byte(mxutil.TrimSpace([]byte(line)))
		if !mxutil.HasPrefix([]byte(line), moxierun.Lit("func Test")) {
			continue
		}
		paren := int32(-1)
		_ = paren
		for i := int32(5); i < int32(int32(len(line))); i++ {
			if line[i] == '(' {
				paren = i
				break
			}
		}
		if paren < 0 {
			continue
		}
		name := []byte(line[5:paren])
		_ = name
		if int32(len(name)) == 0 {
			continue
		}
		if name[0] < 'A' || name[0] > 'Z' {
			continue
		}
		rest := []byte(line[paren:])
		_ = rest
		if mxutil.HasPrefix([]byte(rest), moxierun.Lit("(t *testing.T)")) {
			funcs.add([]byte(name))
		}
	}
	return [][]byte(funcs)
}

func generateTestMain(pkgName []byte, testFuncs [][]byte) (buf []byte) {
	var out bytesBuf
	_ = out
	out = moxierun.Concat([]byte(out), []byte((moxierun.ConcatN([][]byte{moxierun.Lit("package "), []byte(pkgName), moxierun.Lit("\n\nimport \"testing\"\n\nfunc main() {\n\t// A test binary is a batch program: it checks the termination channel\n\t// at entry and then runs the suite to completion.\n\tselect {\n\tcase <-shutdown:\n\t\treturn\n\tdefault:\n\t}\n\ttests := []testing.InternalTest{\n")}))))
	for _, name := range testFuncs {
		_ = name
		out = moxierun.Concat([]byte(out), []byte((moxierun.ConcatN([][]byte{moxierun.Lit("\t\t{Name: \""), []byte(name), moxierun.Lit("\", F: "), []byte(name), moxierun.Lit("},\n")}))))
	}
	out = moxierun.Concat([]byte(out), moxierun.Lit("\t}\n\ttesting.Main(tests)\n}\n"))
	return out
}

func cmdTest(args [][]byte) {
	pkgPath := moxierun.Lit("")
	_ = pkgPath
	forceRebuild := false
	_ = forceRebuild
	i := int32(2)
	_ = i
	for i < int32(int32(len(args))) {
		if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-a")) {
			forceRebuild = true
			bst.forceRebuild = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-v")) {

			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-tags")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("flag needs an argument: -tags"))
			}
			appendBuildTags([]byte(args[i+1]))
			i += 2
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-no-main-arena")) {
			bst.noMainArena = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-no-sov")) {
			bst.noSov = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-no-sov-notes")) {
			bst.noSovNotes = true
			i++
		} else if mxutil.HasPrefix([]byte(args[i]), moxierun.Lit("-codegen=")) {
			cg := []byte(args[i][9:])
			_ = cg
			if moxierun.BytesEqual([]byte(cg), moxierun.Lit("mxc")) {

				fatal(moxierun.Lit("-codegen=mxc is disabled: the direct amd64 backend is paused"))
			}
			if !moxierun.BytesEqual([]byte(cg), moxierun.Lit("llvm")) {
				fatal(moxierun.ConcatN([][]byte{moxierun.Lit("-codegen must be llvm, not '"), []byte(cg), moxierun.Lit("'")}))
			}
			bst.codegen = []byte(cg)
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-print-allocs")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("flag needs an argument: -print-allocs"))
			}
			setPrintAllocs([]byte(args[i+1]))
			i += 2
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-cover")) {
			enableCover()
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-allow-closure-captures")) {
			setAllowCaptures()
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-report-closure-captures")) {
			setReportCaptures()
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-work")) {
			bst.keepWork = true
			i++
		} else if mxutil.HasPrefix([]byte(args[i]), moxierun.Lit("-")) && int32(len(pkgPath)) == 0 {
			fatal(moxierun.Concat(moxierun.Lit("flag provided but not defined: "), []byte(args[i])))
		} else {
			pkgPath = []byte(args[i])
			i++
		}
	}
	if int32(len(pkgPath)) == 0 {
		pkgPath = moxierun.Lit(".")
	}
	pkgPath = []byte(normalizeTarget(pkgPath))
	if mxutil.AllocSitesEnabled() || bst.cover {

		forceRebuild = true
		bst.forceRebuild = true
	}
	root := []byte(moxieRoot())
	_ = root
	triple := moxierun.Lit("x86_64-unknown-linux-musleabihf")
	_ = triple
	clang := moxierun.Lit("clang")
	_ = clang

	if isDirPath(pkgPath) {
		ensureModuleRoot(pkgPath)
	}
	registerBuiltins()
	var testPkgDir []byte
	_ = testPkgDir
	if moxierun.BytesEqual(pkgPath, moxierun.Lit(".")) || moxierun.BytesEqual(pkgPath, moxierun.Lit("..")) || mxutil.HasPrefix(pkgPath, moxierun.Lit("/")) || mxutil.HasPrefix(pkgPath, moxierun.Lit("./")) || mxutil.HasPrefix(pkgPath, moxierun.Lit("../")) {
		testPkgDir = pkgPath
	} else {
		testPkgDir = []byte(mxutil.JoinPath([]byte(root), []byte(mxutil.JoinPath(moxierun.Lit("src"), pkgPath))))
	}
	testFiles := listFiles([]byte(testPkgDir), moxierun.Lit("_test.mx"))
	_ = testFiles
	if int32(len(testFiles)) == 0 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("no test files found in "), []byte(testPkgDir), moxierun.Lit("\n")}))
		return
	}
	var allTestFuncs strlist
	_ = allTestFuncs
	for _, tf := range testFiles {
		_ = tf
		data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(testPkgDir), []byte(tf))))
		_ = data
		_ = ok
		if !ok {
			continue
		}
		funcs := scanTestFuncs(data)
		_ = funcs
		for _, fn := range funcs {
			_ = fn
			allTestFuncs.add([]byte(fn))
		}
	}
	if int32(len(allTestFuncs)) == 0 {
		mxutil.WriteStr(2, moxierun.Lit("no Test* functions found\n"))
		return
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("=== test: "), []byte(pkgPath), moxierun.Lit(" ===\n")}))
	for _, fn := range allTestFuncs {
		_ = fn
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  found "), []byte(fn), moxierun.Lit("\n")}))
	}
	pkgName := moxierun.Lit("")
	_ = pkgName
	for _, tf := range testFiles {
		_ = tf
		data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(testPkgDir), []byte(tf))))
		_ = data
		_ = ok
		if ok && int32(len(pkgName)) == 0 {
			pkgName = []byte(extractPkgName(data))
		}
	}
	if int32(len(pkgName)) == 0 {
		pkgName = moxierun.Lit("main")
	}
	tmpdir := []byte(buildScratchDir(moxierun.Lit("./tmp"), moxierun.Lit("mxc-testbuild")))
	_ = tmpdir
	mkdirAll([]byte(tmpdir), 0755)
	registerScratch([]byte(tmpdir))
	testMainSrc := generateTestMain(pkgName, [][]byte(allTestFuncs))
	_ = testMainSrc
	testMainFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("_testmain.mx")))
	_ = testMainFile
	writeFile([]byte(testMainFile), testMainSrc, 0644)
	pkg := discoverPkg(pkgPath, []byte(root))
	_ = pkg
	if pkg == nil {
		fatal(moxierun.Concat(moxierun.Lit("cannot find package "), []byte(pkgPath)))
	}
	for _, tf := range testFiles {
		_ = tf
		growStrings(&pkg.files, []byte(tf))
	}
	growStrings(&pkg.files, []byte(testMainFile))

	testPath := []byte(pkg.path)
	_ = testPath
	if moxierun.BytesEqual([]byte(testPath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(testPath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(testPath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(testPath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(testPath), moxierun.Lit("../")) {
		testPath = []byte(pkg.name)
	}
	bst.testSrcPkgPath = []byte(testPath)
	pkg.name = moxierun.Lit("main")
	if !hasImportStr(pkg.imports, moxierun.Lit("testing")) {
		growStrings(&pkg.imports, moxierun.Lit("testing"))
	}

	for _, tf := range testFiles {
		_ = tf
		data, dok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(testPkgDir), []byte(tf))))
		_ = data
		_ = dok
		if !dok {
			continue
		}
		for _, imp := range extractImports(data) {
			_ = imp
			if hasImportStr(pkg.imports, []byte(imp)) {
				continue
			}
			growStrings(&pkg.imports, []byte(imp))
		}
	}
	pkgs := resolveTestDeps(pkg, []byte(root))
	_ = pkgs
	cacheBase := []byte(pkgCacheDir())
	_ = cacheBase

	bst.linkSetKey = []byte(linkSetHash(pkgs))
	setLlSubDir([]byte(bst.linkSetKey))

	prepareDispatchIndex(pkgs, []byte(cacheBase), pkg)
	testMxh := moxierun.Lit("")
	_ = testMxh
	for _, dp := range pkgs {
		_ = dp
		compilePath := []byte(dp.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(dp.name)
		}
		if dp == pkg {
			compilePath = moxierun.Lit("main")
		}
		cachedMxh := []byte(cachedMxhPath([]byte(cacheBase), dp))
		_ = cachedMxh
		if mxhOk := mxhValid([]byte(cachedMxh)); mxhOk && !forceRebuild && dp != pkg {
			loadMxh([]byte(cachedMxh))
			src := concatSources([]byte(dp.dir), dp.files)
			_ = src
			ScanGenericDecls(src, []byte(compilePath))

			TypeCheckOnly(src, []byte(compilePath), moxierun.Lit(""), []byte(dp.dir))
		} else {
			var src []byte
			_ = src
			if dp == pkg {
				src = concatTestSources([]byte(dp.dir), dp.files, []byte(testMainFile))

				testMxh = []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("testpkg.mxh")))
				TypeCheckOnly(src, []byte(compilePath), testMxh, []byte(dp.dir))
			} else {
				src = concatSources([]byte(dp.dir), dp.files)
				TypeCheckOnly(src, []byte(compilePath), moxierun.Lit(""), []byte(dp.dir))
			}
		}
	}
	if int32(len(testMxh)) != 0 {
		if data, tok := mxutil.ReadFile(testMxh); tok {
			d := data
			_ = d

			asave1 := runtime.CurrentArena()
			_ = asave1
			runtime.SetCurrentArena(runtime.RootArena())
			dispParseMethods([]byte(d), []byte(dispPkgKey(pkg)), &cctx.dispMethodsByPkg)
			dispParseIfaceMethods([]byte(d), &cctx.dispIfaceMethods)
			runtime.SetCurrentArena(asave1)
		}
	}
	var allBcFiles strlist
	_ = allBcFiles
	hasRuntimePkg := false
	_ = hasRuntimePkg
	for _, dp := range pkgs {
		_ = dp
		if moxierun.BytesEqual([]byte(dp.path), moxierun.Lit("runtime")) {
			hasRuntimePkg = true
		}
		compilePath := []byte(dp.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(dp.name)
		}
		if dp == pkg {
			compilePath = moxierun.Lit("main")
		}
		hash := []byte(pkgHash(dp))
		_ = hash
		cached := []byte(cachedBcPath([]byte(cacheBase), []byte(dp.path), []byte(hash), []byte(dp.version)))
		_ = cached
		cachedMxh := []byte(cachedMxhPath([]byte(cacheBase), dp))
		_ = cachedMxh
		if dp != pkg {
			bcOk := mxutil.FileExists([]byte(cached))
			_ = bcOk
			mxhOk := mxhValid([]byte(cachedMxh))
			_ = mxhOk
			if bcOk && mxhOk && !forceRebuild {
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  cached "), []byte(dp.path), moxierun.Lit("\n")}))
				loadMxh([]byte(cachedMxh))
				allBcFiles.add([]byte(cached))
				for _, cf := range dp.cfiles {
					_ = cf
					cPath := []byte(mxutil.JoinPath([]byte(dp.dir), []byte(cf)))
					_ = cPath
					cbcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(dp.path))), moxierun.Lit("_"), []byte(cf), moxierun.Lit(".bc")})))
					_ = cbcFile
					crc := run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(cPath), moxierun.Lit("-o"), []byte(cbcFile)})
					_ = crc
					if crc == 0 {
						allBcFiles.add([]byte(cbcFile))
					}
				}
				for _, bf := range dp.bcfiles {
					_ = bf
					allBcFiles.add([]byte(mxutil.JoinPath([]byte(dp.dir), []byte(bf))))
				}
				continue
			}
			if isStdlib([]byte(dp.path)) && bcOk && !forceRebuild {
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  cached "), []byte(dp.path), moxierun.Lit("\n")}))
				csrc := concatSources([]byte(dp.dir), dp.files)
				_ = csrc
				cdir := []byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(dp.path)))))
				_ = cdir
				mkdirAll([]byte(cdir), 0755)
				TypeCheckOnly(csrc, []byte(compilePath), []byte(cachedMxh), []byte(dp.dir))
				allBcFiles.add([]byte(cached))
				continue
			}
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  compile "), []byte(dp.path), moxierun.Lit("\n")}))
		var src []byte
		_ = src
		if dp == pkg {
			src = concatTestSources([]byte(dp.dir), dp.files, []byte(testMainFile))
		} else {
			src = concatSources([]byte(dp.dir), dp.files)
		}
		ir := []byte(compileSource(src, []byte(compilePath), triple, []byte(dp.dir)))
		_ = ir

		objSuffix := moxierun.Lit("")
		_ = objSuffix
		llName := []byte(dp.path)
		_ = llName
		if dp == pkg {
			objSuffix = moxierun.Lit(".test")
			llName = moxierun.Concat([]byte(dp.path), moxierun.Lit(".test"))
		}
		llFile := []byte(stableLlPath([]byte(tmpdir), []byte(llName)))
		_ = llFile
		writeFile([]byte(llFile), []byte(ir), 0644)
		keepIRFor([]byte(dp.path), []byte(ir))
		bcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(dp.path))), []byte(objSuffix), moxierun.Lit(".bc")})))
		_ = bcFile
		if moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {

			bcFile = []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(dp.path))), []byte(objSuffix), moxierun.Lit(".ll")})))
			writeFile([]byte(bcFile), []byte(ir), 0644)
		}
		var drc int32 = 0
		_ = drc
		if !moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {
			drc = run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), moxierun.Lit("-Wno-everything"), moxierun.Lit("-Xclang"), moxierun.Lit("-disable-O0-optnone"), []byte(llFile), moxierun.Lit("-o"), []byte(bcFile)})
		}
		if drc != 0 {

			keep := moxierun.Lit("clang-failed.ll")
			_ = keep
			writeFile(keep, []byte(ir), 0644)
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: kept the emitted IR in "), []byte(keep), moxierun.Lit("\n")}))
			fatal(moxierun.Concat(moxierun.Lit("clang failed for "), []byte(dp.path)))
		}
		optBc([]byte(bcFile))
		if dp != pkg {
			cacheDir := []byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(dp.path)))))
			_ = cacheDir
			mkdirAll([]byte(cacheDir), 0755)
			data, rok := mxutil.ReadFile([]byte(bcFile))
			_ = data
			_ = rok
			if rok {
				cacheWrite([]byte(cached), data)
			}
			if int32(len(cctx.lastMxhData)) > 0 {
				cacheWrite([]byte(cachedMxh), []byte(cctx.lastMxhData))
				cctx.lastMxhData = moxierun.Lit("")
			}
		}
		allBcFiles.add([]byte(bcFile))
		for _, cf := range dp.cfiles {
			_ = cf
			cPath := []byte(mxutil.JoinPath([]byte(dp.dir), []byte(cf)))
			_ = cPath
			cbcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(dp.path))), moxierun.Lit("_"), []byte(cf), moxierun.Lit(".bc")})))
			_ = cbcFile
			drc = run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(cPath), moxierun.Lit("-o"), []byte(cbcFile)})
			if drc != 0 {
				fatal(moxierun.Concat(moxierun.Lit("clang failed for "), []byte(cf)))
			}
			allBcFiles.add([]byte(cbcFile))
		}
		for _, bf := range dp.bcfiles {
			_ = bf
			allBcFiles.add([]byte(mxutil.JoinPath([]byte(dp.dir), []byte(bf))))
		}
	}
	loadSysroot([]byte(mxutil.JoinPath([]byte(root), moxierun.Lit("_sysroot.env"))))
	sysroot := []byte(mxutil.JoinPath([]byte(root), moxierun.Lit("sysroot")))
	_ = sysroot
	runtimeBc := []byte(getenv(moxierun.Lit("RUNTIME_BC")))
	_ = runtimeBc
	if int32(len(runtimeBc)) == 0 {
		runtimeBc = []byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("runtime.bc")))
	}
	muslDir := []byte(getenv(moxierun.Lit("MUSL_DIR")))
	_ = muslDir
	if int32(len(muslDir)) == 0 {
		muslDir = []byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("musl")))
	}
	comprtLib := []byte(getenv(moxierun.Lit("COMPRT_LIB")))
	_ = comprtLib
	if int32(len(comprtLib)) == 0 {
		comprtLib = []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("compiler-rt"))), moxierun.Lit("lib.a")))
	}
	muslLib := []byte(getenv(moxierun.Lit("MUSL_LIB")))
	_ = muslLib
	if int32(len(muslLib)) == 0 {
		muslLib = []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("musl"))), moxierun.Lit("lib.a")))
	}
	mxutil.WriteStr(2, moxierun.Lit("  generate initAll\n"))

	var syms strlist
	_ = syms
	var initCalls []byte
	_ = initCalls
	for _, dp := range pkgs {
		_ = dp
		compilePath := []byte(dp.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(dp.name)
		}
		if dp == pkg {
			continue
		}
		initSym := []byte(irGlobalSymbol([]byte(compilePath), moxierun.Lit("main")))
		_ = initSym
		syms.add([]byte(initSym))
	}
	var prevSym []byte
	_ = prevSym
	for _, sym := range syms {
		_ = sym
		if moxierun.BytesEqual([]byte(sym), []byte(prevSym)) {
			continue
		}
		prevSym = []byte(sym)
		initCalls = moxierun.ConcatN([][]byte{[]byte(initCalls), moxierun.Lit("  call void "), []byte(sym), moxierun.Lit("(ptr null)\n")})
	}
	initAllIR := moxierun.ConcatN([][]byte{moxierun.Lit("\ndefine dso_local void @runtime.initAll(ptr %_ctx) {\nentry:\n"), []byte(initCalls), moxierun.Lit("  ret void\n}\n")})
	_ = initAllIR
	if hasRuntimePkg {

		initAllIR = moxierun.ConcatN([][]byte{[]byte(initAllIR), moxierun.Lit("declare ptr @llvm.stacksave.p0()\n"), moxierun.Lit("define ptr @runtime.stacksave(ptr %_ctx) {\n"), moxierun.Lit("  %1 = call ptr @llvm.stacksave.p0()\n"), moxierun.Lit("  ret ptr %1\n"), moxierun.Lit("}\n")})
	}
	declaredPrev := moxierun.Lit("")
	_ = declaredPrev
	for _, sym := range syms {
		_ = sym
		if moxierun.BytesEqual([]byte(sym), declaredPrev) {
			continue
		}
		declaredPrev = []byte(sym)
		initAllIR = moxierun.ConcatN([][]byte{[]byte(initAllIR), moxierun.Lit("declare void "), []byte(sym), moxierun.Lit("(ptr)\n")})
	}
	initAllFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("initall.ll")))
	_ = initAllFile
	writeFile([]byte(initAllFile), []byte(initAllIR), 0644)
	initAllBc := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("initall.bc")))
	_ = initAllBc
	rc := run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(initAllFile), moxierun.Lit("-o"), []byte(initAllBc)})
	_ = rc
	if rc != 0 {
		fatal(moxierun.Lit("clang failed for initall"))
	}
	mxutil.WriteStr(2, moxierun.Lit("  compile objects\n"))
	var objList strlist
	_ = objList
	if !hasRuntimePkg {
		runtimeGoBc := []byte(ensureRuntimeBake([]byte(sysroot), []byte(root)))
		_ = runtimeGoBc
		objList.add([]byte(clangCompileToObj(clang, triple, []byte(runtimeGoBc))))
	}
	if !hasRuntimePkg {
		rtShims := []byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("rt_shims.bc")))
		_ = rtShims
		if _, rsk := mxutil.ReadFile([]byte(rtShims)); rsk {
			objList.add([]byte(clangCompileToObj(clang, triple, []byte(rtShims))))
		}
	}
	for _, o := range objFiles(clang, triple, [][]byte(allBcFiles)) {
		_ = o
		objList.add([]byte(o))
	}
	objList.add([]byte(clangCompileToObj(clang, triple, []byte(initAllBc))))
	objDir := []byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("obj")))
	_ = objDir
	objEntries := listFiles([]byte(objDir), moxierun.Lit(".bc"))
	_ = objEntries
	if objEntries != nil {
		for _, e := range objEntries {
			_ = e
			objList.add([]byte(clangCompileToObj(clang, triple, []byte(mxutil.JoinPath([]byte(objDir), []byte(e))))))
		}
	}
	oEntries := listFiles([]byte(objDir), moxierun.Lit(".o"))
	_ = oEntries
	if oEntries != nil {
		for _, e := range oEntries {
			_ = e
			objList.add([]byte(mxutil.JoinPath([]byte(objDir), []byte(e))))
		}
	}
	outpath := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("test.bin")))
	_ = outpath
	mxutil.WriteStr(2, moxierun.Lit("  link\n"))
	linker := moxierun.Lit("ld.lld")
	_ = linker
	ldArgs := strlist{linker, moxierun.Lit("--gc-sections"), moxierun.Lit("-o"), outpath, mxutil.JoinPath([]byte(muslDir), moxierun.Lit("crt1.o"))}
	_ = ldArgs
	for _, o := range objList {
		_ = o
		ldArgs.add([]byte(o))
	}
	for _, la := range [][]byte{[]byte(comprtLib), []byte(muslLib), moxierun.Lit("-z"), moxierun.Lit("stack-size=67108864")} {
		_ = la
		ldArgs.add([]byte(la))
	}
	rc = run(ldArgs)
	if rc != 0 {
		fatal(moxierun.Lit("linker failed"))
	}
	writeCoverSites([]byte(outpath))
	countsPath := moxierun.Lit("")
	_ = countsPath
	if bst.cover {

		countsPath = []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("cover.counts")))
		mxutil.WriteFile(countsPath, []byte{}, 0644)
		mxutil.Setenv(moxierun.Lit("MOXIE_COVER_OUT"), countsPath)
	}
	mxutil.WriteStr(2, moxierun.Lit("  run tests\n"))
	rc = run([][]byte{[]byte(outpath)})
	if bst.cover {
		mxutil.Setenv(moxierun.Lit("MOXIE_COVER_OUT"), moxierun.Lit(""))
		prefix := []byte(coverModPrefix())
		_ = prefix
		if int32(len(prefix)) != 0 {
			prefix = moxierun.Concat([]byte(prefix), moxierun.Lit("/"))
		}

		rep, coverErr := mxcover.Report(moxierun.Concat([]byte(outpath), moxierun.Lit(".cover_sites.json")), countsPath, []byte(prefix))
		_ = rep
		_ = coverErr
		if int32(len(coverErr)) != 0 {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("coverage: "), []byte(coverErr), moxierun.Lit("\n")}))
		} else {
			mxutil.WriteStr(1, []byte(rep))
		}
	}
	exitNow(int32(rc))
}

func hasImportStr(imports [][]byte, pkg []byte) (ok bool) {
	for _, imp := range imports {
		_ = imp
		if moxierun.BytesEqual([]byte(imp), []byte(pkg)) {
			return true
		}
	}
	return false
}

func resolveTestDeps(testPkg *pkgInfo, root []byte) (ss []*pkgInfo) {
	r := &resolver{visited: mxutil.StrTab{}, root: []byte(root)}
	_ = r
	for _, imp := range testPkg.imports {
		_ = imp
		r.walk([]byte(imp), []byte(testPkg.path))
	}
	growPkgInfos(&r.order, testPkg)
	return r.order
}

func renamePkgMain(src []byte) (out []byte) {
	lines := mxutil.SplitLines([]byte(src))
	_ = lines
	changed := false
	_ = changed
	for __moxie_i, line := range lines {
		_ = __moxie_i
		_ = line
		var i int32 = int32(__moxie_i)
		_ = i
		trimmed := []byte(mxutil.TrimSpace([]byte(line)))
		_ = trimmed
		if mxutil.HasPrefix([]byte(trimmed), moxierun.Lit("func main(")) {
			lines[i] = moxierun.Concat(moxierun.Lit("func __moxie_pkg_main("), []byte(trimmed[int32(int32(len(moxierun.Lit("func main(")))):]))
			changed = true
		}
	}
	if !changed {
		return []byte(src)
	}
	return []byte(joinStrings(lines, moxierun.Lit("\n")))
}

func concatTestSources(dir []byte, files [][]byte, testMainFile []byte) (buf []byte) {
	imports := mxutil.StrTab{}
	_ = imports
	var bodies byteList
	_ = bodies
	var bodyFiles strlist
	_ = bodyFiles
	var bodyStartLines []int32
	_ = bodyStartLines
	var bodyImports [][][]byte
	_ = bodyImports
	pkgName := moxierun.Lit("main")
	_ = pkgName
	allFiles := make(strlist, 0, int32(len(files))+1)
	_ = allFiles
	for _, f := range files {
		_ = f
		if moxierun.BytesEqual([]byte(f), []byte(testMainFile)) {
			continue
		}
		allFiles.add([]byte(f))
	}
	for _, f := range allFiles {
		_ = f
		var data []byte
		_ = data
		var ok bool
		_ = ok
		if mxutil.HasPrefix([]byte(f), moxierun.Lit("/")) {
			data, ok = mxutil.ReadFile([]byte(f))
		} else {
			data, ok = mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(dir), []byte(f))))
		}
		if !ok {
			continue
		}
		lines := mxutil.SplitLines(data)
		_ = lines
		var body [][]byte
		_ = body
		var fimps [][]byte
		_ = fimps
		i := int32(0)
		_ = i
		firstBodyLine := int32(0)
		_ = firstBodyLine
		for i < int32(int32(len(lines))) {
			line := []byte(mxutil.TrimSpace([]byte(lines[i])))
			_ = line
			if mxutil.HasPrefix([]byte(line), moxierun.Lit("package ")) {
				i++
				continue
			}
			if moxierun.BytesEqual([]byte(line), moxierun.Lit("import (")) {
				i++
				for i < int32(int32(len(lines))) {
					imp := []byte(mxutil.TrimSpace([]byte(lines[i])))
					_ = imp
					i++
					if moxierun.BytesEqual([]byte(imp), moxierun.Lit(")")) {
						break
					}
					if int32(len(imp)) != 0 {
						imports.Set([]byte(imp), 1)
						growStrings(&fimps, []byte(imp))
					}
				}
				continue
			}
			if mxutil.HasPrefix([]byte(line), moxierun.Lit("import ")) && !mxutil.HasPrefix([]byte(line), moxierun.Lit("import (")) {
				imp := []byte(line[7:])
				_ = imp
				imports.Set([]byte(imp), 1)
				growStrings(&fimps, []byte(imp))
				i++
				continue
			}
			if int32(len(body)) == 0 {
				firstBodyLine = i + 1
			}
			growStrings(&body, []byte(lines[i]))
			i++
		}
		bodies.add([]byte(renamePkgMain([]byte(joinStrings(body, moxierun.Lit("\n"))))))
		bodyFiles.add([]byte(f))
		growI32s(&bodyStartLines, firstBodyLine)
		growStrLists(&bodyImports, fimps)
	}
	tmData, tmOk := mxutil.ReadFile([]byte(testMainFile))
	_ = tmData
	_ = tmOk
	if tmOk {
		lines := mxutil.SplitLines(tmData)
		_ = lines
		var body [][]byte
		_ = body
		var fimps [][]byte
		_ = fimps
		i := int32(0)
		_ = i
		firstBodyLine := int32(0)
		_ = firstBodyLine
		for i < int32(int32(len(lines))) {
			line := []byte(mxutil.TrimSpace([]byte(lines[i])))
			_ = line
			if mxutil.HasPrefix([]byte(line), moxierun.Lit("package ")) {
				i++
				continue
			}
			if moxierun.BytesEqual([]byte(line), moxierun.Lit("import (")) {
				i++
				for i < int32(int32(len(lines))) {
					imp := []byte(mxutil.TrimSpace([]byte(lines[i])))
					_ = imp
					i++
					if moxierun.BytesEqual([]byte(imp), moxierun.Lit(")")) {
						break
					}
					if int32(len(imp)) != 0 {
						imports.Set([]byte(imp), 1)
						growStrings(&fimps, []byte(imp))
					}
				}
				continue
			}
			if mxutil.HasPrefix([]byte(line), moxierun.Lit("import ")) && !mxutil.HasPrefix([]byte(line), moxierun.Lit("import (")) {
				imp := []byte(line[7:])
				_ = imp
				imports.Set([]byte(imp), 1)
				growStrings(&fimps, []byte(imp))
				i++
				continue
			}
			if int32(len(body)) == 0 {
				firstBodyLine = i + 1
			}
			growStrings(&body, []byte(lines[i]))
			i++
		}
		bodies.add([]byte(joinStrings(body, moxierun.Lit("\n"))))
		bodyFiles.add(moxierun.Lit("_testmain.mx"))
		growI32s(&bodyStartLines, firstBodyLine)
		growStrLists(&bodyImports, fimps)
	}
	var out bytesBuf
	_ = out
	out = moxierun.Concat([]byte(out), []byte((moxierun.ConcatN([][]byte{moxierun.Lit("package "), []byte(pkgName), moxierun.Lit("\n")}))))
	if imports.Len() > 0 {
		impKeys := make(strlist, 0, imports.Len())
		_ = impKeys
		for si := int32(0); si < imports.Slots(); si++ {
			imp, ok := imports.KeyAt(si)
			_ = imp
			_ = ok
			if !ok {
				continue
			}
			impKeys.add([]byte(imp))
		}
		for i := int32(1); i < int32(int32(len(impKeys))); i++ {
			for j := i; j > 0 && moxierun.BytesLess([]byte(impKeys[j]), []byte(impKeys[j-1])); j-- {
				impKeys[j], impKeys[j-1] = impKeys[j-1], impKeys[j]
			}
		}
		out = moxierun.Concat([]byte(out), moxierun.Lit("import (\n"))
		for _, imp := range impKeys {
			_ = imp
			out = moxierun.ConcatN([][]byte{[]byte(out), moxierun.Lit("\t"), []byte(imp), moxierun.Lit("\n")})
		}
		out = moxierun.Concat([]byte(out), moxierun.Lit(")\n"))
	}
	cctx.concatSourceMap = nil
	mxutil.ResetConcatImportSegs()
	outLine := int32(1)
	_ = outLine
	for j := int32(0); j < int32(int32(len(out))); j++ {
		if out[j] == '\n' {
			outLine++
		}
	}
	for __moxie_i, b := range bodies {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		growSrcSpans(&cctx.concatSourceMap, srcSpan{file: []byte(bodyFiles[i]), outStart: outLine, srcLine: bodyStartLines[i]})
		segArena := runtime.CurrentArena()
		_ = segArena
		runtime.SetCurrentArena(runtime.RootArena())
		mxutil.AppendConcatImportSeg(mxutil.ImportSeg{OutStart: outLine, Specs: CopySegSpecs(runtime.RootArena(), bodyImports[i])})
		runtime.SetCurrentArena(segArena)
		for j := int32(0); j < int32(int32(len(b))); j++ {
			if b[j] == '\n' {
				outLine++
			}
		}
		outLine++
		out = moxierun.Concat([]byte(out), []byte(b))
		out.add('\n')
		bodies[i] = nil
	}
	bodies = nil
	imports = mxutil.StrTab{}
	return out
}

func resolveTargetFlag(args [][]byte) {
	for i := int32(2); i < int32(int32(len(args))); i++ {
		if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-target")) && i+1 < int32(int32(len(args))) {
			applyTargetFlag([]byte(args[i+1]))
			return
		}
	}
	applyTargetFlag(moxierun.Lit(""))
}

func applyTargetFlag(flag []byte) {
	mxutil.SetTarget(moxierun.Lit("linux"), moxierun.Lit("amd64"))
	if moxierun.BytesEqual([]byte(flag), moxierun.Lit("js/wasm")) || moxierun.BytesEqual([]byte(flag), moxierun.Lit("wasm")) {
		mxutil.SetTarget(moxierun.Lit("js"), moxierun.Lit("wasm"))
	} else if moxierun.BytesEqual([]byte(flag), moxierun.Lit("wasi/wasm")) {
		mxutil.SetTarget(moxierun.Lit("wasi"), moxierun.Lit("wasm"))
	}
}

func prepareDispatchIndex(pkgs []*pkgInfo, cacheBase []byte, skip *pkgInfo) {

	if moxierun.BytesEqual(cctx.mxhLoaded.used, nil) {
		cctx.mxhLoaded = newStrSetGrow(runtime.CurrentArena())
	}
	if cctx.mxhGenerics.a == nil {
		cctx.mxhGenerics = newSetByStr(runtime.RootArena())
	}
	graphNeedsInit(pkgs)
	for __moxie_i, pkg := range pkgs {
		_ = __moxie_i
		_ = pkg
		var pi int32 = int32(__moxie_i)
		_ = pi
		_ = pi
		if pkg.baked || pkg == skip {
			continue
		}
		compilePath := []byte(pkg.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(pkg.name)
		}
		cachedMxh := []byte(cachedMxhPath([]byte(cacheBase), pkg))
		_ = cachedMxh

		var needs [][]byte
		_ = needs
		if ni := cctx.pkgNeeds.slotOf([]byte(dispPkgKey(pkg))); ni >= 0 {
			needs = cctx.pkgNeeds.vals[ni]
		}
		retainGraphsOnly(needs)
		resetParseScope()
		before := cctx.universe.Registry.Len()
		_ = before
		for _, nk := range needs {
			_ = nk
			ensurePkgLoaded([]byte(nk), &cctx.pkgByPath, []byte(cacheBase))
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  pre "), []byte(pkg.path), moxierun.Lit(" needs="), []byte(simpleItoa(int32(int32(len(needs))))), moxierun.Lit(" reg "), []byte(simpleItoa(before)), moxierun.Lit("->"), []byte(simpleItoa(cctx.universe.Registry.Len())), moxierun.Lit("\n")}))
		typeCheckPkgSource([]byte(cacheBase), []byte(pkg.dir), pkg.files, []byte(pkg.path), []byte(compilePath), []byte(cachedMxh))
	}
	cctx.dispIfaceMethods.Clear()
	cctx.dispMethodsByPkg.Clear()
	if cctx.typeDB == nil {
		cctx.typeDB = typeDBNew()
	}
	for _, ipkg := range pkgs {
		_ = ipkg
		if ipkg.baked || ipkg == skip {
			continue
		}
		if data, ok := mxutil.ReadFile([]byte(cachedMxhPath([]byte(cacheBase), ipkg))); ok {
			d := data
			_ = d

			asave2 := runtime.CurrentArena()
			_ = asave2
			runtime.SetCurrentArena(runtime.RootArena())
			dispParseMethods([]byte(d), []byte(dispPkgKey(ipkg)), &cctx.dispMethodsByPkg)
			dispParseIfaceMethods([]byte(d), &cctx.dispIfaceMethods)
			runtime.SetCurrentArena(asave2)
			typeDBLoadMxh(cctx.typeDB, data)
		}
	}
	typeDBCheck(cctx.typeDB)

	cctx.dispProviders = nil
	cctx.dispProvIndex.Clear()
	asave3 := runtime.CurrentArena()
	_ = asave3
	runtime.SetCurrentArena(runtime.RootArena())
	for si := int32(0); si < cctx.dispMethodsByPkg.Slots(); si++ {
		k, ok := cctx.dispMethodsByPkg.KeyAt(si)
		_ = k
		_ = ok
		if !ok {
			continue
		}
		key, name, split := dispSplitKey([]byte(k))
		_ = key
		_ = name
		_ = split
		if !split {
			continue
		}
		idx, hit := cctx.dispProvIndex.Get([]byte(name))
		_ = idx
		_ = hit
		if !hit {
			idx = int32(int32(len(cctx.dispProviders)))
			cctx.dispProvIndex.Set([]byte(name), idx)
			growDispProviders(&cctx.dispProviders, dispProvider{method: []byte(name), pkgs: nil})
		}
		ps := cctx.dispProviders[idx]
		_ = ps
		growStrings(&ps.pkgs, []byte(key))
		cctx.dispProviders[idx] = ps
	}
	for pi := int32(0); pi < int32(int32(len(cctx.dispProviders))); pi++ {
		ps := cctx.dispProviders[pi]
		_ = ps
		for i := int32(1); i < int32(len(ps.pkgs)); i++ {
			for j := int32(i); j > 0 && moxierun.BytesLess([]byte(ps.pkgs[j]), []byte(ps.pkgs[j-1])); j-- {
				ps.pkgs[j], ps.pkgs[j-1] = ps.pkgs[j-1], ps.pkgs[j]
			}
		}
		cctx.dispProviders[pi] = ps
	}
	runtime.SetCurrentArena(asave3)
}

func pkgClosure(key []byte, byPath *pkgTab, out *mxutil.StrTab) {
	if int32(len(key)) == 0 || out.Has([]byte(key)) {
		return
	}
	out.Set([]byte(key), 1)
	p := byPath.find([]byte(key))
	_ = p
	if p == nil {
		return
	}
	for _, imp := range p.imports {
		_ = imp
		pkgClosure([]byte(imp), byPath, out)
	}
}

func ensurePkgClosure(key []byte) {
	if int32(len(key)) == 0 || cctx.pkgByPath.len() == 0 {
		return
	}
	set := mxutil.StrTab{}
	_ = set
	set.Reserve(cctx.pkgByPath.len() + 1)
	pkgClosure([]byte(key), &cctx.pkgByPath, &set)
	ks := make(strlist, 0)
	_ = ks
	for si := int32(0); si < set.Slots(); si++ {
		k, ok := set.KeyAt(si)
		_ = k
		_ = ok
		if !ok {
			continue
		}
		ks.add([]byte(k))
	}
	sortByPkgOrder(ks)
	for _, k := range ks {
		_ = k
		ensurePkgLoaded([]byte(k), &cctx.pkgByPath, []byte(cctx.graphCacheBase))
		if l, ok := cctx.dispLastUse.Get([]byte(k)); !ok || l < cctx.curPkgIdx {
			dispLastUseSet([]byte(k), cctx.curPkgIdx)
		}
	}
}

func dispLastUseSet(k []byte, idx int32) {
	asave4 := runtime.CurrentArena()
	_ = asave4
	runtime.SetCurrentArena(runtime.RootArena())
	cctx.dispLastUse.Set([]byte(k), idx)
	runtime.SetCurrentArena(asave4)
}

func sortByPkgOrder(ks [][]byte) {
	for a := int32(1); a < int32(len(ks)); a++ {
		for b := int32(a); b > 0; b-- {
			bv, _ := cctx.pkgOrder.Get([]byte(ks[b]))
			_ = bv
			pv, _ := cctx.pkgOrder.Get([]byte(ks[b-1]))
			_ = pv
			if bv >= pv {
				break
			}
			ks[b], ks[b-1] = ks[b-1], ks[b]
		}
	}
}

func computeGraphNeeds(pkgs []*pkgInfo) {
	byPath := pkgTab{}
	_ = byPath
	order := mxutil.StrTab{}
	_ = order
	asave5 := runtime.CurrentArena()
	_ = asave5
	runtime.SetCurrentArena(runtime.RootArena())

	byPath.ents = make([]pkgEnt, int32(int32(len(pkgs)))*2+8)
	for __moxie_i, p := range pkgs {
		_ = __moxie_i
		_ = p
		var i int32 = int32(__moxie_i)
		_ = i
		byPath.set([]byte(p.path), p)
		byPath.set([]byte(dispPkgKey(p)), p)
		order.Set([]byte(p.path), int32(i))
		order.Set([]byte(dispPkgKey(p)), int32(i))
	}
	runtime.SetCurrentArena(asave5)
	if cctx.pkgNeeds.len() == 0 {
		cctx.pkgNeeds = newStrsTab(runtime.RootArena())
	}
	cctx.pkgByPath = byPath
	cctx.pkgOrder = order
	cctx.dispLastUse.Clear()
	for __moxie_i, p := range pkgs {
		_ = __moxie_i
		_ = p
		var i int32 = int32(__moxie_i)
		_ = i
		key := []byte(dispPkgKey(p))
		_ = key

		set := mxutil.StrTab{}
		_ = set
		set.Reserve(byPath.len() + 1)
		pkgClosure([]byte(key), &byPath, &set)
		ks := make(strlist, 0)
		_ = ks
		for si := int32(0); si < set.Slots(); si++ {
			k, ok := set.KeyAt(si)
			_ = k
			_ = ok
			if !ok {
				continue
			}
			ks.add([]byte(k))
		}
		sortByPkgOrder(ks)
		cctx.pkgNeeds.set([]byte(key), ks)
		for _, k := range ks {
			_ = k
			dispLastUseSet([]byte(k), int32(i))
		}
	}
}

func measureDispFingerprints(pkgs []*pkgInfo) {

	if moxierun.BytesEqual(bst.pkgDispFingerprint.used, nil) {
		rootStrTable(&bst.pkgDispFingerprint)
	}
	for _, dp := range pkgs {
		_ = dp
		if dp.baked {
			continue
		}
		measureDispFingerprint(dp)
	}
}

func measureDispFingerprint(dp *pkgInfo) {
	if moxierun.BytesEqual(bst.pkgDispFingerprint.used, nil) {
		rootStrTable(&bst.pkgDispFingerprint)
	}
	if _, done := bst.pkgDispFingerprint.get2([]byte(dp.path)); done {
		return
	}
	src := concatSources([]byte(dp.dir), dp.files)
	_ = src
	if int32(len(src)) == 0 {
		return
	}

	save := runtime.CurrentArena()
	_ = save
	mArena := runtime.ArenaNew(16 * 1024 * 1024)
	_ = mArena
	runtime.SetCurrentArena(mArena)

	methods := scanSelectorCalls(src)
	_ = methods
	fp := moxierun.Lit("")
	_ = fp
	if int32(len(methods)) > 0 {
		e := &irEmitter{}
		_ = e
		e.init(nil, moxierun.Lit("x86_64-unknown-linux-musleabihf"), int32(0))
		e.fingerprintOnly = true
		fp = []byte(e.dispFingerprintForMethods(methods))
	}
	runtime.SetCurrentArena(save)

	if int32(len(fp)) > 0 {
		fb := make([]byte, int32(len(fp)))
		_ = fb
		for i := int32(0); i < int32(int32(len(fp))); i++ {
			fb[i] = fp[i]
		}
		fp = fb
	}
	var ka, kb []byte
	_ = ka
	_ = kb
	keepStrInto(&ka, []byte(dp.path))
	keepStrInto(&kb, fp)
	bst.pkgDispFingerprint.set([]byte(ka), []byte(kb))
	runtime.ArenaFree(mArena)
}

func scanIsIdentStart(c byte) (ok bool) {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func scanIsIdentPart(c byte) (ok bool) {
	return scanIsIdentStart(c) || (c >= '0' && c <= '9')
}

func scanSelectorCalls(src []byte) (methods strlist) {
	n := int32(int32(len(src)))
	_ = n
	pos := int32(0)
	_ = pos
	for pos < n {
		c := src[pos]
		_ = c
		if c == '/' && pos+1 < n && src[pos+1] == '/' {
			for pos < n && src[pos] != '\n' {
				pos++
			}
			continue
		}
		if c == '/' && pos+1 < n && src[pos+1] == '*' {
			pos += 2
			for pos+1 < n && !(src[pos] == '*' && src[pos+1] == '/') {
				pos++
			}
			pos += 2
			continue
		}
		if c == '"' || c == '`' || c == '\'' {
			quote := c
			_ = quote
			pos++
			for pos < n {
				if src[pos] == '\\' && quote != '`' {
					pos += 2
					continue
				}
				if src[pos] == quote {
					pos++
					break
				}
				pos++
			}
			continue
		}
		if !scanIsIdentStart(c) {
			pos++
			continue
		}
		for pos < n && scanIsIdentPart(src[pos]) {
			pos++
		}
		if pos >= n || src[pos] != '.' {
			continue
		}
		pos++
		if pos >= n || !scanIsIdentStart(src[pos]) {
			continue
		}
		ms := pos
		_ = ms
		for pos < n && scanIsIdentPart(src[pos]) {
			pos++
		}
		if pos >= n || src[pos] != '(' {
			continue
		}

		known := false
		_ = known
		for mi := int32(0); mi < int32(len(methods)); mi++ {
			m := []byte(methods[mi])
			_ = m
			if int32(int32(len(m))) != pos-ms {
				continue
			}
			same := true
			_ = same
			for k := int32(0); k < int32(int32(len(m))); k++ {
				if m[k] != src[ms+k] {
					same = false
					break
				}
			}
			if same {
				known = true
				break
			}
		}
		if known {
			continue
		}

		name := moxierun.Reslice(src, int32(ms), int32(pos))
		_ = name
		methods.add([]byte(name))
	}
	for i := int32(1); i < int32(int32(len(methods))); i++ {
		for j := int32(i); j > 0 && moxierun.BytesLess([]byte(methods[j]), []byte(methods[j-1])); j-- {
			methods[j], methods[j-1] = methods[j-1], methods[j]
		}
	}
	return [][]byte(methods)
}

func inMemoryBox() (ok bool) {
	data, err := os.ReadFile(moxierun.Lit("/proc/self/cgroup"))
	_ = data
	_ = err
	if err != nil {

		return true
	}
	want := moxierun.Lit("mxbuild")
	_ = want
	for i := int32(0); i+int32(len(want)) <= int32(len(data)); i++ {
		hit := true
		_ = hit
		for j := int32(0); j < int32(len(want)); j++ {
			if data[i+j] != want[j] {
				hit = false
				break
			}
		}
		if hit {
			return true
		}
	}
	return false
}

func tracerAttached() (ok bool) {
	data, err := os.ReadFile(moxierun.Lit("/proc/self/status"))
	_ = data
	_ = err
	if err != nil {
		return false
	}
	want := moxierun.Lit("TracerPid:")
	_ = want
	for i := int32(0); i+int32(len(want)) <= int32(len(data)); i++ {
		hit := true
		_ = hit
		for j := int32(0); j < int32(len(want)); j++ {
			if data[i+j] != want[j] {
				hit = false
				break
			}
		}
		if !hit {
			continue
		}
		k := i + int32(len(want))
		_ = k
		for k < int32(len(data)) && (data[k] == ' ' || data[k] == '\t') {
			k++
		}
		return k < int32(len(data)) && data[k] >= '1' && data[k] <= '9'
	}
	return false
}

func main() {

	if v := []byte(getenv(moxierun.Lit("MOXIE_ALLOC_STACK"))); int32(len(v)) != 0 {
		mb := int64(0)
		_ = mb
		for vi := int32(0); vi < int32(len(v)); vi++ {
			if v[vi] < '0' || v[vi] > '9' {
				break
			}
			mb = mb*10 + int64(v[vi]-'0')
		}
		if mb > 0 {
			runtime.ArmAllocStackProbe(uint64(mb) << 20)
		}
	}
	if !inMemoryBox() && !tracerAttached() {
		mxutil.WriteStr(2, moxierun.Concat([]byte(moxierun.Concat(moxierun.Lit("mxc: refusing to run outside the memory box\n"), moxierun.Lit("  every build and every run belongs in scripts/moxbox.sh (1 GB, two CPUs);\n"))), moxierun.Lit("  this process is not in the mxbuild cgroup.\n")))
		os.Exit(2)
	}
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

	runtime.SysSetMemoryCeiling(3 << 30)

	if v := []byte(getenv(moxierun.Lit("MOXIE_MAP_TRACE"))); int32(len(v)) != 0 {
		runtime.SysSetMapTrace(uintptr(mxutil.ParseInt64([]byte(v))))
	}

	initCompilerState()
	initObjectFlags()
	initCompileCtx()
	runtime.SetCodecSeenIndex(int32(len(getenv(moxierun.Lit("MOXIE_CODEC_SEEN_INDEX")))) != 0)
	runtime.SetCodecSeenVerify(int32(len(getenv(moxierun.Lit("MOXIE_CODEC_SEEN_VERIFY")))) != 0)
	runtime.SetPoisonFree(int32(len(getenv(moxierun.Lit("MOXIE_POISON_FREE")))) != 0)
	runtime.SetProtectFree(int32(len(getenv(moxierun.Lit("MOXIE_PROTECT_FREE")))) != 0)
	cctx.emitDiag = int32(len(getenv(moxierun.Lit("MOXIE_EMIT_DIAG")))) != 0
	cctx.blkDiagOn = int32(len(getenv(moxierun.Lit("MOXIE_BLK_DIAG")))) != 0
	resolveGenManifestFlag(os.Args)
	defer writeGenManifest()

	resolveTargetFlag(os.Args)
	cctx.universe = types.InitUniverse()
	types.SetUniverseGlobals(cctx.universe)
	initBuildState()

	defer cleanupScratch()

	defer releaseHeldRepoLocks()

	bst.buildJobs = adaptiveJobs()
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {

		bst.buildJobs = 1
	}
	bst.builtinOnly = keepStrs([][]byte{moxierun.Lit("unsafe")})
	args := os.Args
	_ = args
	if int32(len(args)) < 2 {
		mxutil.WriteStr(2, moxierun.Lit("usage: mxc <build|test|version|cache|get|update> ...\n"))
		exitNow(1)
	}
	cmd := []byte(args[1])
	_ = cmd
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("version")) {
		mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("mxc "), []byte(mxcVersion()), moxierun.Lit(" ("), []byte(compilerHash()), moxierun.Lit(")\n")}))
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("help")) {
		printHelp()
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("env")) {
		printEnv()
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("dispindex")) {
		cmdDispIndex()
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("typedb")) {
		cmdTypeDB(moxierun.Reslice(args, int32(2), int32(len(args))))
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("targets")) {
		printTargets()
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("info")) {
		printInfo()
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("list")) {
		cmdList()
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("clean")) {
		cacheRoot := []byte(mxutil.JoinPath([]byte(getMoxiePath()), moxierun.Lit("cache")))
		_ = cacheRoot
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("cleaning cache: "), []byte(cacheRoot), moxierun.Lit("\n")}))
		removeAll([]byte(cacheRoot))
		mxutil.WriteStr(2, moxierun.Lit("  done\n"))
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("header")) {
		pkgName := moxierun.Lit("")
		_ = pkgName
		outdir := moxierun.Lit(".")
		_ = outdir
		ai := int32(2)
		_ = ai
		for ai < int32(int32(len(args))) {
			if moxierun.BytesEqual([]byte(args[ai]), moxierun.Lit("-o")) && ai+1 < int32(int32(len(args))) {
				outdir = []byte(args[ai+1])
				ai = ai + 2
				continue
			}
			if int32(len(pkgName)) == 0 {
				pkgName = []byte(args[ai])
			}
			ai++
		}
		cmdHeader(pkgName, outdir)
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("install")) {
		if int32(len(args)) < 3 {
			mxutil.WriteStr(2, moxierun.Lit("usage: mxc install <package>\n"))
			exitNow(1)
		}
		cmdInstall([]byte(args[2]))
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("cache")) {
		if int32(len(args)) >= 3 && moxierun.BytesEqual([]byte(args[2]), moxierun.Lit("clean")) {
			cacheClean()
			return
		}
		if int32(len(args)) >= 3 && moxierun.BytesEqual([]byte(args[2]), moxierun.Lit("warm")) {
			cmdCacheWarm()
			return
		}
		mxutil.WriteStr(2, moxierun.Lit("usage: mxc cache <clean|warm>\n"))
		exitNow(1)
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("get")) {
		cmdGet(args)
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("update")) {
		rebuildAll := false
		_ = rebuildAll
		for ai := int32(2); ai < int32(int32(len(args))); ai++ {
			if moxierun.BytesEqual([]byte(args[ai]), moxierun.Lit("--all")) {
				rebuildAll = true
			}
		}
		cmdUpdate(rebuildAll)
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("test")) {
		cmdTest(args)
		return
	}
	if moxierun.BytesEqual([]byte(cmd), moxierun.Lit("build-runtime")) {
		cmdBuildRuntime()
		return
	}
	if !moxierun.BytesEqual([]byte(cmd), moxierun.Lit("build")) && !moxierun.BytesEqual([]byte(cmd), moxierun.Lit("run")) {
		mxutil.WriteStr(2, moxierun.Lit("usage: mxc <build|run|test|version|cache|get|update|build-runtime> ...\n"))
		exitNow(1)
	}
	runAfter := moxierun.BytesEqual([]byte(cmd), moxierun.Lit("run"))
	_ = runAfter
	outpath := moxierun.Lit("")
	_ = outpath
	var runArgs strlist
	_ = runArgs
	pkgPath := moxierun.Lit("")
	_ = pkgPath
	printIR := false
	_ = printIR
	forceRebuild := false
	_ = forceRebuild
	compileOnly := false
	_ = compileOnly
	targetFlag := moxierun.Lit("")
	_ = targetFlag
	buildMode := moxierun.Lit("")
	_ = buildMode
	i := int32(2)
	_ = i
	for i < int32(int32(len(args))) {
		if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-o")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("flag needs an argument: -o"))
			}
			outpath = []byte(args[i+1])
			i += 2
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-target")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("flag needs an argument: -target"))
			}
			targetFlag = []byte(args[i+1])
			i += 2
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-print-ir")) {
			printIR = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-a")) {
			forceRebuild = true
			bst.forceRebuild = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-c")) {

			compileOnly = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-j")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("flag needs an argument: -j"))
			}
			bst.buildJobs = parseInt32([]byte(args[i+1]))
			if bst.buildJobs < 1 {
				bst.buildJobs = 1
			}
			bst.jobsExplicit = true
			i += 2
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-tags")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("flag needs an argument: -tags"))
			}
			appendBuildTags([]byte(args[i+1]))
			i += 2
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-no-main-arena")) {
			bst.noMainArena = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-no-sov")) {
			bst.noSov = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-no-sov-notes")) {
			bst.noSovNotes = true
			i++
		} else if mxutil.HasPrefix([]byte(args[i]), moxierun.Lit("-codegen=")) {
			cg := []byte(args[i][9:])
			_ = cg
			if moxierun.BytesEqual([]byte(cg), moxierun.Lit("mxc")) {

				fatal(moxierun.Lit("-codegen=mxc is disabled: the direct amd64 backend is paused"))
			}
			if !moxierun.BytesEqual([]byte(cg), moxierun.Lit("llvm")) {
				fatal(moxierun.ConcatN([][]byte{moxierun.Lit("-codegen must be llvm, not '"), []byte(cg), moxierun.Lit("'")}))
			}
			bst.codegen = []byte(cg)
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-print-allocs")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("flag needs an argument: -print-allocs"))
			}
			setPrintAllocs([]byte(args[i+1]))
			i += 2
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-cover")) {
			enableCover()
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-allow-closure-captures")) {
			setAllowCaptures()
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-report-closure-captures")) {
			setReportCaptures()
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-buildmode")) {
			if i+1 >= int32(int32(len(args))) {
				fatal(moxierun.Lit("flag needs an argument: -buildmode"))
			}
			buildMode = []byte(args[i+1])
			i += 2
		} else if mxutil.HasPrefix([]byte(args[i]), moxierun.Lit("-buildmode=")) {
			buildMode = []byte(args[i][int32(int32(len(moxierun.Lit("-buildmode=")))):])
			i++
		} else if mxutil.HasPrefix([]byte(args[i]), moxierun.Lit("-gen-manifest=")) {
			cctx.genManifestPath = []byte(args[i][int32(int32(len(moxierun.Lit("-gen-manifest=")))):])
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-x")) {
			bst.printCommands = true
			i++
		} else if moxierun.BytesEqual([]byte(args[i]), moxierun.Lit("-work")) {
			bst.keepWork = true
			i++
		} else if mxutil.HasPrefix([]byte(args[i]), moxierun.Lit("-")) && int32(len(pkgPath)) == 0 {

			fatal(moxierun.Concat(moxierun.Lit("flag provided but not defined: "), []byte(args[i])))
		} else if int32(len(pkgPath)) == 0 {
			pkgPath = []byte(args[i])
			i++
		} else {
			runArgs.add([]byte(args[i]))
			i++
		}
	}
	if printIR {

		bst.buildJobs = 1
	}
	if int32(len(buildMode)) != 0 && !moxierun.BytesEqual(buildMode, moxierun.Lit("default")) {
		if !moxierun.BytesEqual(buildMode, moxierun.Lit("c-shared")) {
			fatal(moxierun.ConcatN([][]byte{moxierun.Lit("invalid buildmode option '"), []byte(buildMode), moxierun.Lit("': valid values are default, c-shared")}))
		}

		fatal(moxierun.Lit("buildmode c-shared is not implemented by this compiler; only the legacy bootstrap compiler builds shared libraries"))
	}
	if mxutil.AllocSitesEnabled() || bst.cover {

		forceRebuild = true
		bst.forceRebuild = true
	}
	if int32(len(pkgPath)) == 0 {
		fatal(moxierun.Lit("no package specified"))
	}
	pkgPath = []byte(normalizeTarget(pkgPath))
	if int32(len(outpath)) == 0 {
		outpath = []byte(pathBase(pkgPath))
	}
	root := []byte(moxieRoot())
	_ = root
	applyTargetFlag(targetFlag)

	pruneCacheGenerations()
	triple := moxierun.Lit("x86_64-unknown-linux-musleabihf")
	_ = triple
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		triple = moxierun.Lit("wasm32-unknown-wasi")
	}
	isWasm := moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm"))
	_ = isWasm
	clang := moxierun.Lit("clang")
	_ = clang

	if isDirPath(pkgPath) {
		ensureModuleRoot(pkgPath)
	}
	memLine(moxierun.Lit("  startup"))
	registerBuiltins()
	memLine(moxierun.Lit("  builtins"))
	pkgs := resolveAll(pkgPath, []byte(root))
	_ = pkgs
	memLine(moxierun.Lit("  resolved"))
	bst.linkSetKey = []byte(linkSetHash(pkgs))
	setLlSubDir([]byte(bst.linkSetKey))

	for _, tp := range pkgs {
		_ = tp
		if !moxierun.BytesEqual([]byte(tp.path), pkgPath) {
			continue
		}
		cp := []byte(tp.path)
		_ = cp
		if mxutil.HasPrefix([]byte(cp), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(cp), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(cp), moxierun.Lit("../")) {
			cp = []byte(tp.name)
		}
		bst.targetPkgPath = []byte(cp)
	}

	{
		var deduped pkgList
		_ = deduped
		deduped = make(pkgList, 0, int32(len(pkgs)))
		var prev []byte
		_ = prev
		for _, p := range pkgs {
			_ = p
			if moxierun.BytesEqual([]byte(p.path), []byte(prev)) {
				continue
			}
			prev = []byte(p.path)
			deduped.add(p)
		}
		pkgs = deduped
	}
	cacheBase := []byte(pkgCacheDir())
	_ = cacheBase

	if isWasm {
		hasRT := false
		_ = hasRT
		for _, p := range pkgs {
			_ = p
			if moxierun.BytesEqual([]byte(p.path), moxierun.Lit("runtime")) {
				hasRT = true
				break
			}
		}
		if !hasRT {
			rtPkgs := resolveAll(moxierun.Lit("runtime"), []byte(root))
			_ = rtPkgs

			var merged []*pkgInfo
			_ = merged
			seen := mxutil.StrTab{}
			_ = seen
			for _, p := range rtPkgs {
				_ = p
				if !seen.Has([]byte(p.path)) {
					seen.Set([]byte(p.path), 1)
					growPkgInfos(&merged, p)
				}
			}
			for _, p := range pkgs {
				_ = p
				if !seen.Has([]byte(p.path)) {
					seen.Set([]byte(p.path), 1)
					growPkgInfos(&merged, p)
				}
			}
			pkgs = merged
		}
	} else {

		hasRT := false
		_ = hasRT
		for _, p := range pkgs {
			_ = p
			if moxierun.BytesEqual([]byte(p.path), moxierun.Lit("runtime")) {
				hasRT = true
				break
			}
		}
		if !hasRT {
			baked := mxutil.StrTab{}
			_ = baked
			for _, rp := range [][]byte{moxierun.Lit("internal/task"), moxierun.Lit("runtime")} {
				_ = rp
				for _, bp := range resolveAll([]byte(rp), []byte(root)) {
					_ = bp
					baked.Set([]byte(bp.path), 1)
				}
			}
			var filtered []*pkgInfo
			_ = filtered
			for _, p := range pkgs {
				_ = p
				if baked.Has([]byte(p.path)) {
					mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  baked "), []byte(p.path), moxierun.Lit("\n")}))
					compilePath := []byte(p.path)
					_ = compilePath
					if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
						compilePath = []byte(p.name)
					}
					src := concatSources([]byte(p.dir), p.files)
					_ = src
					cachedMxh := []byte(cachedMxhPath([]byte(cacheBase), p))
					_ = cachedMxh
					cdir := []byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(p.path)))))
					_ = cdir
					mkdirAll([]byte(cdir), 0755)
					TypeCheckOnly(src, []byte(compilePath), []byte(cachedMxh), []byte(p.dir))
					p.baked = true
					growPkgInfos(&filtered, p)
					continue
				}
				growPkgInfos(&filtered, p)
			}
			pkgs = filtered
		}
	}
	if int32(len(pkgs)) == 0 {
		fatal(moxierun.Lit("no packages to compile"))
	}
	tmpdir := []byte(buildScratchDir(moxierun.Lit("./tmp"), moxierun.Lit("mxc-build")))
	_ = tmpdir
	mkdirAll([]byte(tmpdir), 0755)
	registerScratch([]byte(tmpdir))

	if bst.buildJobs > 1 && cDetectTLS() == 0 {
		mxutil.WriteStr(2, moxierun.Lit("  note: globals not TLS-isolated, forcing -j 1 (rebuild with self-compiled mxc for parallel)\n"))
		bst.tlsFailed = true
		bst.buildJobs = 1
	}

	prepareDispatchIndex(pkgs, []byte(cacheBase), nil)
	memLine(moxierun.Lit("  dispindex"))

	if int32(len(getenv(moxierun.Lit("MOXIE_TYPEDB_STATS")))) != 0 && cctx.typeDB != nil {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("typedb: facts="), []byte(simpleItoa(typeDBFactCount(cctx.typeDB))), moxierun.Lit(" methods="), []byte(simpleItoa(typeDBMethodCount(cctx.typeDB))), moxierun.Lit(" convs="), []byte(simpleItoa(typeDBConvCount(cctx.typeDB))), moxierun.Lit(" ifaces="), []byte(simpleItoa(typeDBEdgeCount(cctx.typeDB, EdgeImplements, moxierun.Lit("")))), moxierun.Lit("\n")}))
	}

	measureDispFingerprints(pkgs)

	for _, p := range pkgs {
		_ = p
		if fp, ok := bst.pkgDispFingerprint.get2([]byte(p.path)); ok {
			p.dispFP = []byte(fp)
			p.dispFPSet = true
		}
	}
	memLine(moxierun.Lit("  fingerprints"))
	var allBcFiles [][]byte
	_ = allBcFiles
	var hasRuntimePkg bool
	_ = hasRuntimePkg

	if bst.buildJobs > 1 && !moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {
		a, h := buildPkgsParallel(pkgs, triple, clang, []byte(tmpdir), []byte(cacheBase), forceRebuild, bst.buildJobs)
		_ = a
		_ = h
		allBcFiles = a
		hasRuntimePkg = h
	} else {
		a, h := buildPkgsSerial(pkgs, triple, clang, []byte(tmpdir), []byte(cacheBase), forceRebuild, printIR)
		_ = a
		_ = h
		allBcFiles = a
		hasRuntimePkg = h
	}
	memLine(moxierun.Lit("  built"))

	var asmObjs strlist
	_ = asmObjs
	for _, dp := range pkgs {
		_ = dp
		if moxierun.BytesEqual([]byte(dp.path), moxierun.Lit("runtime")) || moxierun.BytesEqual([]byte(dp.path), moxierun.Lit("internal/runtime/syscall")) {
			continue
		}
		for _, af := range collectAsmFiles([]byte(dp.dir)) {
			_ = af
			aPath := []byte(mxutil.JoinPath([]byte(dp.dir), []byte(af)))
			_ = aPath
			aoFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(dp.path))), moxierun.Lit("_"), []byte(af), moxierun.Lit(".o")})))
			_ = aoFile
			arc := run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-c"), []byte(aPath), moxierun.Lit("-o"), []byte(aoFile)})
			_ = arc
			if arc == 0 {
				asmObjs.add([]byte(aoFile))
			}
		}
	}
	for mi := int32(1); mi < int32(int32(len(asmObjs))); mi++ {
		for mj := mi; mj > 0 && moxierun.BytesLess([]byte(asmObjs[mj]), []byte(asmObjs[mj-1])); mj-- {
			asmObjs[mj], asmObjs[mj-1] = asmObjs[mj-1], asmObjs[mj]
		}
	}
	loadSysroot([]byte(mxutil.JoinPath([]byte(root), moxierun.Lit("_sysroot.env"))))
	sysroot := []byte(mxutil.JoinPath([]byte(root), moxierun.Lit("sysroot")))
	_ = sysroot
	runtimeBc := moxierun.Lit("")
	_ = runtimeBc
	muslDir := moxierun.Lit("")
	_ = muslDir
	comprtLib := moxierun.Lit("")
	_ = comprtLib
	muslLib := moxierun.Lit("")
	_ = muslLib
	if !isWasm {
		runtimeBc = []byte(getenv(moxierun.Lit("RUNTIME_BC")))
		if int32(len(runtimeBc)) == 0 {
			runtimeBc = []byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("runtime.bc")))
		}
		muslDir = []byte(getenv(moxierun.Lit("MUSL_DIR")))
		if int32(len(muslDir)) == 0 {
			muslDir = []byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("musl")))
		}
		comprtLib = []byte(getenv(moxierun.Lit("COMPRT_LIB")))
		if int32(len(comprtLib)) == 0 {
			comprtLib = []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("compiler-rt"))), moxierun.Lit("lib.a")))
		}
		muslLib = []byte(getenv(moxierun.Lit("MUSL_LIB")))
		if int32(len(muslLib)) == 0 {
			muslLib = []byte(mxutil.JoinPath([]byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("musl"))), moxierun.Lit("lib.a")))
		}
	}
	if compileOnly {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  cache filled: "), []byte(simpleItoa(int32(int32(len(pkgs))))), moxierun.Lit(" packages, "), []byte(simpleItoa(int32(int32(len(allBcFiles))))), moxierun.Lit(" objects\n")}))
		return
	}
	mxutil.WriteStr(2, moxierun.Lit("  generate initAll\n"))

	var syms strlist
	_ = syms
	for _, pkg := range pkgs {
		_ = pkg
		compilePath := []byte(pkg.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(pkg.name)
		}
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("main")) {
			continue
		}
		initSym := []byte(irGlobalSymbol([]byte(compilePath), moxierun.Lit("main")))
		_ = initSym
		syms.add([]byte(initSym))
	}
	var initCalls []byte
	_ = initCalls
	var prevSym []byte
	_ = prevSym
	for _, sym := range syms {
		_ = sym
		if moxierun.BytesEqual([]byte(sym), []byte(prevSym)) {
			continue
		}
		prevSym = []byte(sym)
		initCalls = moxierun.ConcatN([][]byte{[]byte(initCalls), moxierun.Lit("  call void "), []byte(sym), moxierun.Lit("(ptr null)\n")})
	}
	initAllIR := moxierun.ConcatN([][]byte{moxierun.Lit("\ndefine dso_local void @runtime.initAll(ptr %_ctx) {\nentry:\n"), []byte(initCalls), moxierun.Lit("  ret void\n}\n")})
	_ = initAllIR
	if hasRuntimePkg {

		initAllIR = moxierun.ConcatN([][]byte{[]byte(initAllIR), moxierun.Lit("declare ptr @llvm.stacksave.p0()\n"), moxierun.Lit("define ptr @runtime.stacksave(ptr %_ctx) {\n"), moxierun.Lit("  %1 = call ptr @llvm.stacksave.p0()\n"), moxierun.Lit("  ret ptr %1\n"), moxierun.Lit("}\n")})
	}
	declaredPrev := moxierun.Lit("")
	_ = declaredPrev
	for _, sym := range syms {
		_ = sym
		if moxierun.BytesEqual([]byte(sym), declaredPrev) {
			continue
		}
		declaredPrev = []byte(sym)
		initAllIR = moxierun.ConcatN([][]byte{[]byte(initAllIR), moxierun.Lit("declare void "), []byte(sym), moxierun.Lit("(ptr)\n")})
	}
	initAllFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("initall.ll")))
	_ = initAllFile
	writeFile([]byte(initAllFile), []byte(initAllIR), 0644)
	memLine(moxierun.Lit("  initall-pre"))
	initAllBc := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("initall.bc")))
	_ = initAllBc
	rc := run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(initAllFile), moxierun.Lit("-o"), []byte(initAllBc)})
	_ = rc
	if rc != 0 {
		fatal(moxierun.Lit("clang failed for initall"))
	}
	if isWasm {

		mxutil.WriteStr(2, moxierun.Lit("  compile objects\n"))
		memLine(moxierun.Lit("  objs-pre"))
		wasmTriple := moxierun.Lit("wasm32-unknown-wasi")
		_ = wasmTriple
		objList := objFiles(clang, wasmTriple, allBcFiles)
		_ = objList
		objList.add([]byte(clangCompileToObj(clang, wasmTriple, []byte(initAllBc))))

		stubSS := moxierun.Lit("")
		_ = stubSS
		if !hasRuntimePkg {
			stubSS = []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit("declare ptr @llvm.stacksave.p0()\n"), moxierun.Lit("define ptr @runtime.stacksave(ptr %_ctx) {\n")), moxierun.Lit("  %1 = call ptr @llvm.stacksave.p0()\n")), moxierun.Lit("  ret ptr %1\n")), moxierun.Lit("}\n")))
		}
		wasiStubs := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("wasi_stubs.ll")))
		_ = wasiStubs
		writeFile([]byte(wasiStubs), moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("target datalayout = \"e-m:e-p:32:32-p10:8:8-p20:8:8-i64:64-n32:64-S128-ni:1:10:20\"\n"), moxierun.Lit("target triple = \"wasm32-unknown-wasi\"\n"))), []byte(stubSS), moxierun.Lit("define void @moxie_longjmp(ptr %0, ptr %1) {\n"), moxierun.Lit("  call void @llvm.trap()\n"), moxierun.Lit("  unreachable\n"), moxierun.Lit("}\n"), moxierun.Lit("define i32 @\"time.timezoneOffsetMinutes\"(ptr %_ctx) {\n"), moxierun.Lit("  ret i32 0\n"), moxierun.Lit("}\n"), moxierun.Lit("declare ptr @runtime.alloc(i32, ptr, ptr, ptr)\n"), moxierun.Lit("define ptr @malloc(i32 %size) {\n"), moxierun.Lit("  %p = call ptr @runtime.alloc(i32 %size, ptr null, ptr null, ptr null)\n"), moxierun.Lit("  ret ptr %p\n"), moxierun.Lit("}\n"), moxierun.Lit("define i32 @strlen(ptr %s) {\n"), moxierun.Lit("entry:\n"), moxierun.Lit("  br label %loop\n"), moxierun.Lit("loop:\n"), moxierun.Lit("  %i = phi i32 [0, %entry], [%i1, %next]\n"), moxierun.Lit("  %cp = getelementptr i8, ptr %s, i32 %i\n"), moxierun.Lit("  %c = load i8, ptr %cp\n"), moxierun.Lit("  %z = icmp eq i8 %c, 0\n"), moxierun.Lit("  br i1 %z, label %done, label %next\n"), moxierun.Lit("next:\n"), moxierun.Lit("  %i1 = add i32 %i, 1\n"), moxierun.Lit("  br label %loop\n"), moxierun.Lit("done:\n"), moxierun.Lit("  ret i32 %i\n"), moxierun.Lit("}\n"), moxierun.Lit("declare void @llvm.trap()\n")}), 0644)
		objList.add([]byte(clangCompileToObj(clang, wasmTriple, []byte(wasiStubs))))
		mxutil.WriteStr(2, moxierun.Lit("  link\n"))
		ldArgs := strlist{moxierun.Lit("wasm-ld"), moxierun.Lit("--export-dynamic"), moxierun.Lit("--allow-undefined"), moxierun.Lit("--gc-sections"), moxierun.Lit("-o"), outpath}
		_ = ldArgs
		for _, o := range objList {
			_ = o
			ldArgs.add([]byte(o))
		}
		for _, la := range [][]byte{moxierun.Lit("-z"), moxierun.Lit("stack-size=67108864")} {
			_ = la
			ldArgs.add([]byte(la))
		}
		rc = run(ldArgs)
		if rc != 0 {
			fatal(moxierun.Lit("linker failed"))
		}
		emitWasmHost(outpath)
	} else {

		mxutil.WriteStr(2, moxierun.Lit("  compile objects\n"))
		memLine(moxierun.Lit("  objs-pre"))
		var objList [][]byte
		_ = objList
		if !hasRuntimePkg {
			runtimeGoBc := []byte(ensureRuntimeBake([]byte(sysroot), []byte(root)))
			_ = runtimeGoBc
			growStrings(&objList, []byte(clangCompileToObj(clang, triple, []byte(runtimeGoBc))))
		}
		rtShims := []byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("rt_shims.bc")))
		_ = rtShims
		if _, rsk := mxutil.ReadFile([]byte(rtShims)); rsk {
			growStrings(&objList, []byte(clangCompileToObj(clang, triple, []byte(rtShims))))
		}
		for _, o := range objFiles(clang, triple, allBcFiles) {
			_ = o
			growStrings(&objList, []byte(o))
		}
		growStrings(&objList, []byte(clangCompileToObj(clang, triple, []byte(initAllBc))))
		objDir := []byte(mxutil.JoinPath([]byte(sysroot), moxierun.Lit("obj")))
		_ = objDir
		objEntries := listFiles([]byte(objDir), moxierun.Lit(".bc"))
		_ = objEntries
		if objEntries != nil {
			for _, e := range objEntries {
				_ = e
				growStrings(&objList, []byte(clangCompileToObj(clang, triple, []byte(mxutil.JoinPath([]byte(objDir), []byte(e))))))
			}
		}
		oEntries := listFiles([]byte(objDir), moxierun.Lit(".o"))
		_ = oEntries
		if oEntries != nil {
			for _, e := range oEntries {
				_ = e
				growStrings(&objList, []byte(mxutil.JoinPath([]byte(objDir), []byte(e))))
			}
		}
		for _, ao := range asmObjs {
			_ = ao
			growStrings(&objList, []byte(ao))
		}
		mxutil.WriteStr(2, moxierun.Lit("  link\n"))
		ldArgs := strlist{moxierun.Lit("ld.lld"), moxierun.Lit("--gc-sections"), moxierun.Lit("-o"), outpath, mxutil.JoinPath(muslDir, moxierun.Lit("crt1.o"))}
		_ = ldArgs
		for _, o := range objList {
			_ = o
			ldArgs.add([]byte(o))
		}
		for _, la := range [][]byte{comprtLib, muslLib, moxierun.Lit("-z"), moxierun.Lit("stack-size=67108864")} {
			_ = la
			ldArgs.add([]byte(la))
		}
		rc = run(ldArgs)
		if rc != 0 {
			fatal(moxierun.Lit("linker failed"))
		}
	}
	writeAllocSites(outpath)
	writeCoverSites(outpath)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  -> "), []byte(outpath), moxierun.Lit("\n")}))
	if runAfter {
		execArgs := strlist{outpath}
		_ = execArgs
		for _, a := range runArgs {
			_ = a
			execArgs.add([]byte(a))
		}
		exitNow(run(execArgs))
	}
}

func rssPeak(what []byte) (isNew bool) {
	r := rssKB()
	_ = r
	if cctx == nil || r <= cctx.peakRSSKB {
		return false
	}
	cctx.peakRSSKB = r
	cctx.peakAt = []byte(what)
	return true
}

func rssKB() (kb int64) {
	data, rerr := os.ReadFile(moxierun.Lit("/proc/self/statm"))
	_ = data
	_ = rerr
	if rerr != nil {
		return 0
	}

	i := int32(0)
	_ = i
	for i < int32(len(data)) && data[i] != ' ' {
		i++
	}
	i++
	var pages int64
	_ = pages
	for i < int32(len(data)) && data[i] >= '0' && data[i] <= '9' {
		pages = pages*10 + int64(data[i]-'0')
		i++
	}
	return pages * 4
}

func mapCensus() (lines int32, totalKB int64) {
	data, merr := os.ReadFile(moxierun.Lit("/proc/self/maps"))
	_ = data
	_ = merr
	if merr != nil {
		return 0, 0
	}
	i := int32(0)
	_ = i
	for i < int32(len(data)) {
		start := i
		_ = start
		for i < int32(len(data)) && data[i] != '\n' {
			i++
		}
		nl := i - start
		_ = nl
		var a, b int64
		_ = a
		_ = b
		j := start
		_ = j
		for j < start+nl && isHexDigit(data[j]) {
			a = a*16 + int64(hexVal(data[j]))
			j++
		}
		if j < start+nl && data[j] == '-' {
			j++
			for j < start+nl && isHexDigit(data[j]) {
				b = b*16 + int64(hexVal(data[j]))
				j++
			}
		}
		if b > a {
			totalKB += (b - a) / 1024
		}
		lines++
		if i < int32(len(data)) {
			i++
		}
	}
	return lines, totalKB
}

func isHexDigit(c byte) (ok bool) {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func hexVal(c byte) (v int32) {
	if c >= '0' && c <= '9' {
		return int32(c - '0')
	}
	if c >= 'a' && c <= 'f' {
		return int32(c-'a') + 10
	}
	return int32(c-'A') + 10
}

func memLine(tag []byte) {
	var reg, byname, mxhg, scang, genS, genF, genM, iren int32
	_ = reg
	_ = byname
	_ = mxhg
	_ = scang
	_ = genS
	_ = genF
	_ = genM
	_ = iren

	dtms := int64(-1)
	_ = dtms
	now := runtime.NowNano()
	_ = now
	if cctx != nil {
		if cctx.memT0 != 0 {
			dtms = (now - cctx.memT0) / 1000000
		}
		cctx.memT0 = now
	}
	if cctx != nil {
		if cctx.universe != nil {
			if cctx.universe.Registry != nil {
				reg = cctx.universe.Registry.Len()
			}
			byname = cctx.universe.ByName.Len()
		}
		mxhg = cctx.mxhGenerics.len()
		scang = cctx.scannedGeneric.Len()
		genS = cctx.genericPkgScopes.len()
		genF = cctx.genericFuncDecls.len()
		genM = cctx.genericMethodDecls.len()
		iren = int32(int32(len(cctx.irResults)))
	}
	maps, mapKB := mapCensus()
	_ = maps
	_ = mapKB
	if mxutil.HasPrefix([]byte(tag), moxierun.Lit("   ci-")) {
		runtime.SovDomainReport(tag)
	}
	rnreg, ralloc := runtime.ArenaRootUsage()
	_ = rnreg
	_ = ralloc
	if runtime.SysMapTraceOn() {
		runtime.PrintRootArenaTag()
	}
	glive, _, gcap := runtime.SovGroupTotals()
	_ = glive
	_ = gcap
	net := runtime.SysMapNet()
	_ = net
	acap := runtime.LiveArenaCap()
	_ = acap

	gap := uint64(0)
	_ = gap
	if net > acap {
		gap = net - acap
	}

	cau, cac := int32(0), int32(0)
	_ = cau
	_ = cac
	if cctx != nil && cctx.compileArena != nil {
		cau = int32(runtime.ArenaUsed(cctx.compileArena) >> 20)
		cac = int32(runtime.ArenaCap(cctx.compileArena) >> 20)
	}

	if runtime.LiveArenaCount() > 20000 {
		mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit("  scope "), []byte(runtime.ArenaScopeReport())))
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  mem "), []byte(tag), moxierun.Lit(" dt="), []byte(simpleItoa64(dtms)), moxierun.Lit("ms rss="), []byte(simpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB maps="), []byte(simpleItoa(maps)), moxierun.Lit(" mapMB="), []byte(simpleItoa(int32(mapKB / 1024))), moxierun.Lit(" root="), []byte(simpleItoa(int32(rnreg))), moxierun.Lit("/"), []byte(simpleItoa(int32(ralloc / 1048576))), moxierun.Lit("MB cau="), []byte(simpleItoa(cau)), moxierun.Lit("MB cac="), []byte(simpleItoa(cac)), moxierun.Lit("MB net="), []byte(simpleItoa(int32(net / 1048576))), moxierun.Lit(" acap="), []byte(simpleItoa(int32(acap / 1048576))), moxierun.Lit(" narena="), []byte(simpleItoa(runtime.LiveArenaCount())), moxierun.Lit(" lrep="), []byte(simpleItoa(int32(runtime.LiveWalkRepeats()))), moxierun.Lit(" dfgap="), []byte(simpleItoa(int32(gap / 1048576))), moxierun.Lit(" glive="), []byte(simpleItoa(int32(glive / 1048576))), moxierun.Lit(" gcap="), []byte(simpleItoa(int32(gcap / 1048576))), moxierun.Lit(" reg="), []byte(simpleItoa(reg)), moxierun.Lit(" byname="), []byte(simpleItoa(byname)), moxierun.Lit(" mxhg="), []byte(simpleItoa(mxhg)), moxierun.Lit(" scang="), []byte(simpleItoa(scang)), moxierun.Lit(" genS="), []byte(simpleItoa(genS)), moxierun.Lit(" genF="), []byte(simpleItoa(genF)), moxierun.Lit(" genM="), []byte(simpleItoa(genM)), moxierun.Lit(" iren="), []byte(simpleItoa(iren)), moxierun.Lit("\n")}))
}

func buildPkgsSerial(pkgs []*pkgInfo, triple []byte, clang []byte, tmpdir []byte, cacheBase []byte, forceRebuild bool, printIR bool) (bcs strlist, hasRT bool) {
	var deferredClang [][][]byte
	_ = deferredClang
	isWasmTarget := moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm"))
	_ = isWasmTarget

	if cctx.buildArena == nil {
		cctx.buildArena = runtime.CurrentArena()
		cctx.graphCacheBase = []byte(cacheBase)
		if cctx.pkgNeeds.len() == 0 {
			computeGraphNeeds(pkgs)
		}

		retainGraphsOnly(nil)
		resetParseScope()
		cctx.genericMethodInsts.clear()
		rootScopeMap(&cctx.genericPkgScopes)
		rootFuncDeclMap(&cctx.genericFuncDecls)
		rootFuncDeclMap(&cctx.genericMethodDecls)
		rootFuncDeclMap(&cctx.genericPkgLocalDecls)
		cctx.scannedGeneric.Clear()
		cctx.sigDeclPkgImports = nil
	}

	rootArenaMap(&cctx.dispTier2Arena)

	cctx.arenaCheckBase = runtime.ArenaUsed(cctx.buildArena)
	byPathT2 := pkgTab{}
	_ = byPathT2
	byPathT2.ents = make([]pkgEnt, int32(int32(len(pkgs)))*2+8)
	for _, tp := range pkgs {
		_ = tp
		byPathT2.set([]byte(tp.path), tp)
		byPathT2.set([]byte(dispPkgKey(tp)), tp)
	}
	for __moxie_i, pkg := range pkgs {
		_ = __moxie_i
		_ = pkg
		var pi int32 = int32(__moxie_i)
		_ = pi

		if runtime.SovCheckpoint() {
			interruptNow()
		}
		memLine([]byte(pkg.path))

		if int32(len(getenv(moxierun.Lit("MOXIE_ARENA_CHECK")))) != 0 && cctx.buildArena != nil {
			used := runtime.ArenaUsed(cctx.buildArena)
			_ = used
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  arena pkg="), []byte(pkg.path), moxierun.Lit(" used="), []byte(simpleItoa(int32(used / (1024 * 1024)))), moxierun.Lit("MB\n")}))
		}

		pkgKey := []byte(dispPkgKey(pkg))
		_ = pkgKey
		cctx.curPkgIdx = int32(pi)
		var needs [][]byte
		_ = needs
		if ni := cctx.pkgNeeds.slotOf([]byte(pkgKey)); ni >= 0 {
			needs = cctx.pkgNeeds.vals[ni]
		}
		resetParseScope()

		if needs != nil {
			for _, nk := range needs {
				_ = nk
				ensurePkgLoaded([]byte(nk), &byPathT2, []byte(cacheBase))
			}
		}
		if int32(len(getenv(moxierun.Lit("MOXIE_GRAPH_LOG")))) != 0 {
			miss := moxierun.Lit("")
			_ = miss
			for _, nk := range needs {
				_ = nk
				if cctx.universe.Registry.Get([]byte(nk)) == nil {
					miss = moxierun.ConcatN([][]byte{[]byte(miss), moxierun.Lit(" "), []byte(nk)})
				}
			}
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  ws "), []byte(pkg.path), moxierun.Lit(" need="), []byte(simpleItoa(int32(int32(len(needs))))), moxierun.Lit(" missing="), []byte(miss), moxierun.Lit("\n")}))
		}
		isTier2 := !tier1([]byte(pkgKey), &cctx.dispIfaceMethods, &cctx.dispMethodsByPkg)
		_ = isTier2

		if !pkg.baked {
			for _, imp := range pkg.imports {
				_ = imp
				ip := byPathT2.find([]byte(imp))
				_ = ip
				if ip == nil || ip.baked {
					continue
				}
				ik := []byte(dispPkgKey(ip))
				_ = ik
				if cctx.dispTier2Arena.get([]byte(ik)) != nil || cctx.universe.Registry.Get([]byte(ik)) != nil {
					continue
				}
				if tier1([]byte(ik), &cctx.dispIfaceMethods, &cctx.dispMethodsByPkg) {
					continue
				}
				if data, ok := mxutil.ReadFile([]byte(cachedMxhPath([]byte(cacheBase), ip))); ok {

					ar := runtime.ArenaNew(4 * 1024 * 1024)
					_ = ar
					cctx.loadArena = ar
					loadMxhInto(data)
					cctx.loadArena = nil
					cctx.dispTier2Arena.set([]byte(ik), ar)
				}
			}
			if isTier2 && cctx.dispTier2Arena.get([]byte(pkgKey)) == nil {

				cctx.dispTier2Arena.set([]byte(pkgKey), runtime.ArenaNew(4*1024*1024))
			}
		}

		if pkg.baked {
			continue
		}
		if moxierun.BytesEqual([]byte(pkg.path), moxierun.Lit("runtime")) {
			if !isWasmTarget {
				hasRT = true
			}
		}
		compilePath := []byte(pkg.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(pkg.name)
		}
		hash := []byte(pkgHash(pkg))
		_ = hash
		cached := []byte(cachedBcPath([]byte(cacheBase), []byte(pkg.path), []byte(hash), []byte(pkg.version)))
		_ = cached
		cachedMxh := []byte(cachedMxhPath([]byte(cacheBase), pkg))
		_ = cachedMxh
		bcOk := mxutil.FileExists([]byte(cached))
		_ = bcOk
		mxhOk := mxhValid([]byte(cachedMxh))
		_ = mxhOk
		if bcOk && mxhOk && !forceRebuild {
			mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit("  cached "), []byte(pkg.path)))
			if int32(len(pkg.version)) != 0 {
				mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit(" @ "), []byte(pkg.version)))
			}
			mxutil.WriteStr(2, moxierun.Lit("\n"))
			loadMxh([]byte(cachedMxh))
			scanPkgGenerics([]byte(pkg.dir), pkg.files, []byte(compilePath))
			bcs.add([]byte(cached))
			for _, cf := range pkg.cfiles {
				_ = cf
				cPath := []byte(mxutil.JoinPath([]byte(pkg.dir), []byte(cf)))
				_ = cPath
				cbcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(pkg.path))), moxierun.Lit("_"), []byte(cf), moxierun.Lit(".bc")})))
				_ = cbcFile
				crc := run([][]byte{[]byte(clang), moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(cPath), moxierun.Lit("-o"), []byte(cbcFile)})
				_ = crc
				if crc == 0 {
					bcs.add([]byte(cbcFile))
				}
			}
			for _, bf := range pkg.bcfiles {
				_ = bf
				bcs.add([]byte(mxutil.JoinPath([]byte(pkg.dir), []byte(bf))))
			}
			continue
		}
		if isStdlib([]byte(pkg.path)) && bcOk && !forceRebuild {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  cached "), []byte(pkg.path), moxierun.Lit("\n")}))
			cctx.loadArena = cctx.dispTier2Arena.get([]byte(pkgKey))
			typeCheckPkgSource([]byte(cacheBase), []byte(pkg.dir), pkg.files, []byte(pkg.path), []byte(compilePath), []byte(cachedMxh))
			cctx.loadArena = nil
			if cctx.compileArena != nil {
				runtime.ArenaFree(cctx.compileArena)
				cctx.compileArena = nil
			}
			bcs.add([]byte(cached))
			continue
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  compile "), []byte(pkg.path), moxierun.Lit("\n")}))
		llFile := []byte(stableLlPath([]byte(tmpdir), []byte(pkg.path)))
		_ = llFile

		cctx.irOutputFile = []byte(llFile)
		cctx.loadArena = cctx.dispTier2Arena.get([]byte(pkgKey))
		ir := []byte(compilePkgSource([]byte(pkg.dir), pkg.files, []byte(compilePath), []byte(triple)))
		_ = ir
		cctx.loadArena = nil
		cctx.irOutputFile = moxierun.Lit("")
		if printIR && int32(len(ir)) > 0 {
			mxutil.WriteStr(1, []byte(ir))
		}
		if int32(len(ir)) > 0 {

			writeFile([]byte(llFile), []byte(ir), 0644)
		}

		if keep := []byte(getenv(moxierun.Lit("MOXIE_KEEP_IR"))); int32(len(keep)) != 0 && (moxierun.BytesEqual([]byte(keep), []byte(pkg.path)) || mxutil.HasSuffix([]byte(pkg.path), []byte(keep))) {
			if data, rok2 := mxutil.ReadFile([]byte(llFile)); rok2 {
				kept := moxierun.ConcatN([][]byte{moxierun.Lit("keep-"), []byte(safeName([]byte(pkg.path))), moxierun.Lit(".ll")})
				_ = kept
				writeFile(kept, data, 0644)
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: kept the IR of "), []byte(pkg.path), moxierun.Lit(" in "), []byte(kept), moxierun.Lit("\n")}))
			}
		}
		bcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(pkg.path))), moxierun.Lit(".bc"))))
		_ = bcFile
		if moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {

			bcFile = []byte(llFile)
			if int32(len(ir)) > 0 {
				writeFile([]byte(bcFile), []byte(ir), 0644)
			}
		} else {

			growStrLists(&deferredClang, [][]byte{[]byte(clang), moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), moxierun.Lit("-Wno-everything"), moxierun.Lit("-Xclang"), moxierun.Lit("-disable-O0-optnone"), []byte(llFile), moxierun.Lit("-o"), []byte(bcFile)})
		}

		if int32(len(cctx.lastMxhData)) > 0 {
			cdir := []byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(pkg.path)))))
			_ = cdir
			mkdirAll([]byte(cdir), 0755)
			cacheWrite([]byte(cachedMxh), []byte(cctx.lastMxhData))
			cctx.lastMxhData = moxierun.Lit("")
		}
		bcs.add([]byte(bcFile))
		for _, cf := range pkg.cfiles {
			_ = cf
			cPath := []byte(mxutil.JoinPath([]byte(pkg.dir), []byte(cf)))
			_ = cPath
			cbcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(pkg.path))), moxierun.Lit("_"), []byte(cf), moxierun.Lit(".bc")})))
			_ = cbcFile
			growStrLists(&deferredClang, [][]byte{[]byte(clang), moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(cPath), moxierun.Lit("-o"), []byte(cbcFile)})

			if false {
				fatal(moxierun.Concat(moxierun.Lit("clang failed for "), []byte(cf)))
			}
			bcs.add([]byte(cbcFile))
		}
		for _, bf := range pkg.bcfiles {
			_ = bf
			bcs.add([]byte(mxutil.JoinPath([]byte(pkg.dir), []byte(bf))))
		}
	}
	if int32(len(getenv(moxierun.Lit("MOXIE_TYPEDB_STATS")))) != 0 && cctx.typeDB != nil {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("typedb: facts="), []byte(simpleItoa(typeDBFactCount(cctx.typeDB))), moxierun.Lit(" methods="), []byte(simpleItoa(typeDBMethodCount(cctx.typeDB))), moxierun.Lit(" convs="), []byte(simpleItoa(typeDBConvCount(cctx.typeDB))), moxierun.Lit(" stringer="), []byte(simpleItoa(typeDBImplCount(cctx.typeDB, moxierun.Lit("fmt|Stringer")))), moxierun.Lit("\n")}))
	}

	if int32(len(deferredClang)) > 0 {

		nproc := bst.buildJobs
		_ = nproc
		if bst.tlsFailed {
			nproc = adaptiveJobs()
		}
		if int32(int32(len(deferredClang))) < nproc {
			nproc = int32(int32(len(deferredClang)))
		}
		memLine(moxierun.Lit("  loop-end"))
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  bitcode: "), []byte(simpleItoa(int32(len(deferredClang)))), moxierun.Lit(" files, "), []byte(simpleItoa(nproc)), moxierun.Lit(" parallel\n")}))
		if !runPool(deferredClang, nproc) {
			fatal(moxierun.Lit("object compile failed"))
		}
	}

	for _, pkg := range pkgs {
		_ = pkg
		cacheCompiledBc([]byte(cacheBase), []byte(tmpdir), []byte(pkg.path), []byte(pkgHash(pkg)), []byte(pkg.version))
	}
	memLine(moxierun.Lit("  cached-bc"))
	return moxierun.Clone([][]byte(bcs)), hasRT
}

func cacheCompiledBc(cacheBase []byte, tmpdir []byte, pkgPath []byte, hash []byte, version []byte) {

	text := bst != nil && moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc"))
	_ = text
	bcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(pkgPath))), moxierun.Lit(".bc"))))
	_ = bcFile
	if text {
		bcFile = []byte(stableLlPath([]byte(tmpdir), []byte(pkgPath)))
	}
	if !mxutil.FileExists([]byte(bcFile)) {
		return
	}
	if !text {
		optBc([]byte(bcFile))
	}
	mkdirAll([]byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(pkgPath))))), 0755)
	data, rok := mxutil.ReadFile([]byte(bcFile))
	_ = data
	_ = rok
	if rok {
		cp := []byte(cachedBcPath([]byte(cacheBase), []byte(pkgPath), []byte(hash), []byte(version)))
		_ = cp
		cacheWrite([]byte(cp), data)

		rootStrMap(&bst.bcTwin)

		var kBc, kCp []byte
		_ = kBc
		_ = kCp
		keepStrInto(&kBc, []byte(bcFile))
		keepStrInto(&kCp, []byte(cp))
		bst.bcTwin.set([]byte(kBc), []byte(kCp))
	}
}

func ringSend(ring unsafe.Pointer, data []byte) (ok bool) {
	var dp unsafe.Pointer
	_ = dp
	if int32(len(data)) > 0 {
		dp = unsafe.Pointer(unsafe.SliceData(data))
	}
	for {
		rc := cRingSend(ring, dp, int32(int32(len(data))))
		_ = rc
		if rc == 0 {
			return true
		}
		if rc < 0 {
			return false
		}

		if cRingWaitSpace(ring, int32(int32(len(data)))) < 0 {
			return false
		}
	}
	panic("moxie: unreachable")
}

func ringRecv(ring unsafe.Pointer) (data []byte, ok bool) {
	for {
		pn := cRingPeekLen(ring)
		_ = pn
		if pn > 0 {
			buf := make(bytesBuf, pn)
			_ = buf
			n := cRingRecv(ring, unsafe.Pointer(unsafe.SliceData(buf)), pn)
			_ = n
			if n > 0 {
				return moxierun.Clone(moxierun.Reslice(buf, int32(0), int32(n))), true
			}
			if n < 0 {
				return nil, false
			}
		}
		if pn < 0 {
			return nil, false
		}

		if cRingWait(ring) < 0 {
			return nil, false
		}
	}
	panic("moxie: unreachable")
}

func ringRecvNonblock(ring unsafe.Pointer) (data []byte, ok bool) {
	pn := cRingPeekLen(ring)
	_ = pn
	if pn == 0 {
		return nil, true
	}
	if pn < 0 {
		return nil, false
	}
	buf := make(bytesBuf, pn)
	_ = buf
	n := cRingRecv(ring, unsafe.Pointer(unsafe.SliceData(buf)), pn)
	_ = n
	if n > 0 {
		return moxierun.Clone(moxierun.Reslice(buf, int32(0), int32(n))), true
	}
	if n < 0 {
		return nil, false
	}
	return nil, true
}

func ringSendInt32(ring unsafe.Pointer, v int32) (ok bool) {
	b := make([]byte, 4)
	_ = b
	b[0] = byte(v >> 24)
	b[1] = byte(v >> 16)
	b[2] = byte(v >> 8)
	b[3] = byte(v)
	return ringSend(ring, b)
}

func ringRecvInt32(ring unsafe.Pointer) (v int32, ok bool) {
	d, rok := ringRecv(ring)
	_ = d
	_ = rok
	if !rok || int32(len(d)) < 4 {
		return -1, false
	}
	v = int32(d[0])<<24 | int32(d[1])<<16 | int32(d[2])<<8 | int32(d[3])
	return v, true
}

func serializePkgMeta(pkgs []*pkgInfo, triple []byte, clang []byte, tmpdir []byte, cacheBase []byte, root []byte, modPrefix []byte, modDir []byte, rootModPrefix []byte, targetPkgPath []byte) (data []byte) {
	var b mxutil.ByteBuf
	_ = b
	b = moxierun.Concat([]byte(b), []byte(simpleItoa(int32(len(pkgs)))))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(triple))
	b.Add('\n')

	b = moxierun.Concat([]byte(b), []byte(mxutil.TargetOS()))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(mxutil.TargetArch()))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(clang))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(tmpdir))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(cacheBase))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(root))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(modPrefix))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(modDir))
	b.Add('\n')
	b = moxierun.Concat([]byte(b), []byte(rootModPrefix))
	b.Add('\n')

	b = moxierun.Concat([]byte(b), []byte(targetPkgPath))
	b.Add('\n')

	if bst != nil && bst.noSovNotes {
		b = moxierun.Concat([]byte(b), moxierun.Lit("1"))
	} else {
		b = moxierun.Concat([]byte(b), moxierun.Lit("0"))
	}
	b.Add('\n')

	if bst != nil && bst.noSov {
		b = moxierun.Concat([]byte(b), moxierun.Lit("1"))
	} else {
		b = moxierun.Concat([]byte(b), moxierun.Lit("0"))
	}
	b.Add('\n')
	if bst != nil && bst.noMainArena {
		b = moxierun.Concat([]byte(b), moxierun.Lit("1"))
	} else {
		b = moxierun.Concat([]byte(b), moxierun.Lit("0"))
	}
	b.Add('\n')

	b = moxierun.Concat([]byte(b), []byte(bst.linkSetKey))
	b.Add('\n')
	if bst.cover {
		b = moxierun.Concat([]byte(b), moxierun.Lit("1"))
	} else {
		b = moxierun.Concat([]byte(b), moxierun.Lit("0"))
	}
	b.Add('\n')
	if bst.allowCaptures {
		b = moxierun.Concat([]byte(b), moxierun.Lit("1"))
	} else {
		b = moxierun.Concat([]byte(b), moxierun.Lit("0"))
	}
	b.Add('\n')
	for _, p := range pkgs {
		_ = p
		b = moxierun.Concat([]byte(b), []byte(p.path))
		b.Add('\n')
		b = moxierun.Concat([]byte(b), []byte(p.name))
		b.Add('\n')
		b = moxierun.Concat([]byte(b), []byte(p.dir))
		b.Add('\n')
		b = moxierun.Concat([]byte(b), []byte(p.version))
		b.Add('\n')
		if p.dispFPSet {
			b = moxierun.ConcatN([][]byte{[]byte(b), moxierun.Lit("1"), []byte(p.dispFP)})
		} else {
			b = moxierun.Concat([]byte(b), moxierun.Lit("0"))
		}
		b.Add('\n')
		b = moxierun.Concat([]byte(b), []byte(simpleItoa(int32(len(p.files)))))
		b.Add('\n')
		for _, f := range p.files {
			_ = f
			b = moxierun.Concat([]byte(b), []byte(f))
			b.Add('\n')
		}
		b = moxierun.Concat([]byte(b), []byte(simpleItoa(int32(len(p.cfiles)))))
		b.Add('\n')
		for _, f := range p.cfiles {
			_ = f
			b = moxierun.Concat([]byte(b), []byte(f))
			b.Add('\n')
		}
		b = moxierun.Concat([]byte(b), []byte(simpleItoa(int32(len(p.bcfiles)))))
		b.Add('\n')
		for _, f := range p.bcfiles {
			_ = f
			b = moxierun.Concat([]byte(b), []byte(f))
			b.Add('\n')
		}
		b = moxierun.Concat([]byte(b), []byte(simpleItoa(int32(len(p.imports)))))
		b.Add('\n')
		for _, im := range p.imports {
			_ = im
			b = moxierun.Concat([]byte(b), []byte(im))
			b.Add('\n')
		}
	}
	return []byte([]byte(b))
}

func deserLine(data []byte, pos int32) (line []byte, next int32) {
	start := pos
	_ = start
	for pos < int32(int32(len(data))) && data[pos] != '\n' {
		pos++
	}
	line = moxierun.Reslice(data, int32(start), int32(pos))
	if pos < int32(int32(len(data))) {
		pos++
	}
	return []byte(line), pos
}

func deserInt(data []byte, pos int32) (v int32, next int32) {
	s, np := deserLine(data, pos)
	_ = s
	_ = np
	return parseInt32([]byte(s)), np
}

type workerMeta struct {
	pkgs          []*pkgInfo
	triple        []byte
	targetOS      []byte
	targetArch    []byte
	clang         []byte
	tmpdir        []byte
	cacheBase     []byte
	root          []byte
	modPrefix     []byte
	modDir        []byte
	rootModPrefix []byte
	targetPkgPath []byte
	noSovNotes    bool
	noSov         bool
	noMainArena   bool
	linkSetKey    []byte
	cover         bool
	allowCaptures bool
}

func deserializePkgMeta(data []byte, m *workerMeta) {
	pos := int32(0)
	_ = pos
	numPkgs, pos := deserInt(data, pos)
	_ = numPkgs
	_ = pos
	m.triple, pos = deserLine(data, pos)
	m.targetOS, pos = deserLine(data, pos)
	m.targetArch, pos = deserLine(data, pos)
	m.clang, pos = deserLine(data, pos)
	m.tmpdir, pos = deserLine(data, pos)
	m.cacheBase, pos = deserLine(data, pos)
	m.root, pos = deserLine(data, pos)
	m.modPrefix, pos = deserLine(data, pos)
	m.modDir, pos = deserLine(data, pos)
	m.rootModPrefix, pos = deserLine(data, pos)
	m.targetPkgPath, pos = deserLine(data, pos)
	sov, pos := deserLine(data, pos)
	_ = sov
	_ = pos
	m.noSovNotes = false
	if moxierun.BytesEqual([]byte(sov), moxierun.Lit("1")) {
		m.noSovNotes = true
	}
	sovMain, pos := deserLine(data, pos)
	_ = sovMain
	_ = pos
	m.noSov = false
	if moxierun.BytesEqual([]byte(sovMain), moxierun.Lit("1")) {
		m.noSov = true
	}
	nma, pos := deserLine(data, pos)
	_ = nma
	_ = pos
	m.noMainArena = false
	if moxierun.BytesEqual([]byte(nma), moxierun.Lit("1")) {
		m.noMainArena = true
	}
	lsKey, pos := deserLine(data, pos)
	_ = lsKey
	_ = pos
	keepStrInto(&m.linkSetKey, []byte(lsKey))
	cov, pos := deserLine(data, pos)
	_ = cov
	_ = pos
	m.cover = moxierun.BytesEqual([]byte(cov), moxierun.Lit("1"))
	caps, pos := deserLine(data, pos)
	_ = caps
	_ = pos
	m.allowCaptures = moxierun.BytesEqual([]byte(caps), moxierun.Lit("1"))
	m.pkgs = make(pkgList, numPkgs)
	for i := int32(0); i < numPkgs; i++ {
		p := &pkgInfo{}
		_ = p
		p.path, pos = deserLine(data, pos)
		p.name, pos = deserLine(data, pos)
		p.dir, pos = deserLine(data, pos)
		p.version, pos = deserLine(data, pos)
		fpLine, fpn := deserLine(data, pos)
		_ = fpLine
		_ = fpn
		pos = fpn
		if mxutil.HasPrefix([]byte(fpLine), moxierun.Lit("1")) {
			p.dispFPSet = true
			keepStrInto(&p.dispFP, []byte(fpLine[1:]))
		}
		nf, np := deserInt(data, pos)
		_ = nf
		_ = np
		pos = np
		if nf > 0 {
			p.files = make([][]byte, nf)
			for j := int32(0); j < nf; j++ {
				var line []byte
				_ = line
				line, pos = deserLine(data, pos)

				keepStrInto(&p.files[j], []byte(line))
			}
		}
		nc, npc := deserInt(data, pos)
		_ = nc
		_ = npc
		pos = npc
		if nc > 0 {
			p.cfiles = make([][]byte, nc)
			for j := int32(0); j < nc; j++ {
				p.cfiles[j], pos = deserLine(data, pos)
			}
		}
		nb, npb := deserInt(data, pos)
		_ = nb
		_ = npb
		pos = npb
		if nb > 0 {
			p.bcfiles = make([][]byte, nb)
			for j := int32(0); j < nb; j++ {
				var line []byte
				_ = line
				line, pos = deserLine(data, pos)

				keepStrInto(&p.bcfiles[j], []byte(line))
			}
		}
		ni, npi := deserInt(data, pos)
		_ = ni
		_ = npi
		pos = npi
		if ni > 0 {
			p.imports = make([][]byte, ni)
			for j := int32(0); j < ni; j++ {
				var line []byte
				_ = line
				line, pos = deserLine(data, pos)
				keepStrInto(&p.imports[j], []byte(line))
			}
		}
		m.pkgs[i] = p
	}
}

func pkgVarInit() {
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  pkgVarInit cap="), []byte(simpleItoa(pkgTabCap)), moxierun.Lit(" big="), []byte(simpleItoa(int32(bigAggregateElems))), moxierun.Lit("\n")}))
}

type workerRings struct {
	ringA unsafe.Pointer
	ringB unsafe.Pointer
}

//export mxc_worker_entry
func workerEntryExport(arg unsafe.Pointer) {

	runtime.InitCShared()
	pkgVarInit()
	initCompilerState()
	initObjectFlags()
	initCompileCtx()
	cctx.universe = types.InitUniverse()
	types.SetUniverseGlobals(cctx.universe)
	initBuildState()
	wr := (*workerRings)(arg)
	_ = wr
	ringA := wr.ringA
	_ = ringA
	ringB := wr.ringB
	_ = ringB
	metaData, metaOk := ringRecv(ringA)
	_ = metaData
	_ = metaOk
	if !metaOk {
		return
	}
	meta := &workerMeta{}
	_ = meta
	deserializePkgMeta(metaData, meta)
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  worker meta bytes="), []byte(simpleItoa(int32(int32(len(metaData))))), moxierun.Lit(" pkgs="), []byte(simpleItoa(int32(int32(len(meta.pkgs))))), moxierun.Lit("\n")}))
	metaData = nil

	bst.globalModPrefix = []byte(meta.modPrefix)
	bst.globalModDir = []byte(meta.modDir)
	bst.rootModPrefix = []byte(meta.rootModPrefix)
	bst.targetPkgPath = []byte(meta.targetPkgPath)
	bst.noSovNotes = meta.noSovNotes
	bst.noSov = meta.noSov
	bst.noMainArena = meta.noMainArena
	bst.quietDiscover = true

	bst.linkSetKey = []byte(meta.linkSetKey)

	setLlSubDir([]byte(bst.linkSetKey))
	bst.cover = meta.cover
	bst.allowCaptures = meta.allowCaptures
	rootStrTable(&bst.pkgDispFingerprint)
	for i := int32(0); i < int32(int32(len(meta.pkgs))); i++ {
		if meta.pkgs[i].dispFPSet {
			bst.pkgDispFingerprint.set([]byte(meta.pkgs[i].path), []byte(meta.pkgs[i].dispFP))
		}
	}

	mxutil.SetTarget([]byte(meta.targetOS), []byte(meta.targetArch))

	registerBuiltins()

	idxByPath := pathIdx{}
	_ = idxByPath
	idxByPath.ents = make([]pathIdxEnt, int32(int32(len(meta.pkgs)))+8)
	for i := int32(0); i < int32(int32(len(meta.pkgs))); i++ {
		idxByPath.set([]byte(meta.pkgs[i].path), i)
	}

	rootPkgMap(&bst.pkgByPath, pkgTabCap)
	for i := int32(0); i < int32(int32(len(meta.pkgs))); i++ {
		bst.pkgByPath.set([]byte(meta.pkgs[i].path), meta.pkgs[i])
	}
	for i := int32(0); i < int32(int32(len(meta.pkgs))); i++ {
		for _, imp := range meta.pkgs[i].imports {
			_ = imp
			if di, ok := idxByPath.get([]byte(imp)); ok {
				bst.pkgByPath.set([]byte(imp), meta.pkgs[di])
			}
		}
	}

	hashes := make([][]byte, int32(len(meta.pkgs)))
	_ = hashes
	for i := int32(0); i < int32(int32(len(meta.pkgs))); i++ {
		hashes[i] = pkgHash(meta.pkgs[i])
	}

	if lsErr := []byte(workerLoadLinkSet(meta)); int32(len(lsErr)) != 0 {
		workerSendResult(ringB, -1, []byte(lsErr))
		return
	}

	for {
		idx, ok := ringRecvInt32(ringA)
		_ = idx
		_ = ok
		if !ok {
			break
		}
		if idx < 0 || idx >= int32(int32(len(meta.pkgs))) {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  worker idx="), []byte(simpleItoa(idx)), moxierun.Lit(" pkgs="), []byte(simpleItoa(int32(int32(len(meta.pkgs))))), moxierun.Lit("\n")}))
			workerSendResult(ringB, idx, moxierun.Lit("invalid package index"))
			continue
		}
		pkg := meta.pkgs[idx]
		_ = pkg
		errMsg := []byte(workerCompilePkg(pkg, []byte(hashes[idx]), meta, &idxByPath))
		_ = errMsg
		workerSendResult(ringB, idx, []byte(errMsg))
	}
}

func workerSendResult(ring unsafe.Pointer, idx int32, errMsg []byte) {
	elen := int32(int32(len(errMsg)))
	_ = elen
	msg := make([]byte, 8+elen)
	_ = msg
	msg[0] = byte(idx >> 24)
	msg[1] = byte(idx >> 16)
	msg[2] = byte(idx >> 8)
	msg[3] = byte(idx)
	msg[4] = byte(elen >> 24)
	msg[5] = byte(elen >> 16)
	msg[6] = byte(elen >> 8)
	msg[7] = byte(elen)
	for i := int32(0); i < elen; i++ {
		msg[8+i] = errMsg[i]
	}
	ringSend(ring, msg)
}

func workerLoadDeps(pkg *pkgInfo, meta *workerMeta, idxByPath *pathIdx) (errMsg []byte) {
	for _, imp := range pkg.imports {
		_ = imp
		di, ok := idxByPath.get([]byte(imp))
		_ = di
		_ = ok
		if !ok {
			continue
		}
		dep := meta.pkgs[di]
		_ = dep
		compilePath := []byte(dep.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(dep.name)
		}
		if existing := cctx.universe.Registry.Get([]byte(compilePath)); existing != nil && !existing.Synthetic {
			continue
		}

		if depErr := []byte(workerLoadDeps(dep, meta, idxByPath)); int32(len(depErr)) != 0 {
			return []byte(depErr)
		}
		cachedMxh := []byte(cachedMxhPath([]byte(meta.cacheBase), dep))
		_ = cachedMxh
		if !loadMxh([]byte(cachedMxh)) {
			return []byte(moxierun.Concat(moxierun.Lit("missing dep .mxh for "), []byte(dep.path)))
		}
		src := concatSources([]byte(dep.dir), dep.files)
		_ = src
		ScanGenericDecls(src, []byte(compilePath))
	}
	return moxierun.Lit("")
}

func workerLoadLinkSet(meta *workerMeta) (errMsg []byte) {
	for i := int32(0); i < int32(int32(len(meta.pkgs))); i++ {
		dep := meta.pkgs[i]
		_ = dep
		compilePath := []byte(dep.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(dep.name)
		}
		if existing := cctx.universe.Registry.Get([]byte(compilePath)); existing != nil && !existing.Synthetic {
			continue
		}
		cachedMxh := []byte(cachedMxhPath([]byte(meta.cacheBase), dep))
		_ = cachedMxh
		if !mxutil.FileExists([]byte(cachedMxh)) {
			continue
		}
		if !loadMxh([]byte(cachedMxh)) {
			return []byte(moxierun.Concat(moxierun.Lit("missing link-set .mxh for "), []byte(dep.path)))
		}
		src := concatSources([]byte(dep.dir), dep.files)
		_ = src
		ScanGenericDecls(src, []byte(compilePath))
	}
	return moxierun.Lit("")
}

func workerCompilePkg(pkg *pkgInfo, hash []byte, meta *workerMeta, idxByPath *pathIdx) (errMsg []byte) {

	if loadErr := []byte(workerLoadDeps(pkg, meta, idxByPath)); int32(len(loadErr)) != 0 {
		return []byte(loadErr)
	}
	compilePath := []byte(pkg.path)
	_ = compilePath
	if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
		compilePath = []byte(pkg.name)
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  compile "), []byte(pkg.path), moxierun.Lit("\n")}))
	src := concatSources([]byte(pkg.dir), pkg.files)
	_ = src
	cctx.compilePkgDir = []byte(pkg.dir)
	ir := []byte(CompileToIR(src, []byte(compilePath), []byte(meta.triple), []byte(pkg.dir)))
	_ = ir
	if int32(len(ir)) > 0 && ir[0] == ';' {
		return []byte(remapErrorLines([]byte(ir)))
	}
	if int32(len(ir)) == 0 {
		return []byte(moxierun.Concat(moxierun.Lit("empty IR for "), []byte(pkg.path)))
	}
	llFile := []byte(stableLlPath([]byte(meta.tmpdir), []byte(pkg.path)))
	_ = llFile
	writeFile([]byte(llFile), []byte(ir), 0644)
	keepIRFor([]byte(pkg.path), []byte(ir))
	bcFile := []byte(mxutil.JoinPath([]byte(meta.tmpdir), moxierun.Concat([]byte(safeName([]byte(pkg.path))), moxierun.Lit(".bc"))))
	_ = bcFile
	rc := run([][]byte{[]byte(meta.clang), moxierun.Concat(moxierun.Lit("--target="), []byte(meta.triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), moxierun.Lit("-Wno-everything"), moxierun.Lit("-Xclang"), moxierun.Lit("-disable-O0-optnone"), []byte(llFile), moxierun.Lit("-o"), []byte(bcFile)})
	_ = rc
	if rc != 0 {

		keep := moxierun.Lit("clang-failed.ll")
		_ = keep
		writeFile(keep, []byte(ir), 0644)
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: kept the emitted IR in "), []byte(keep), moxierun.Lit("\n")}))
		return []byte(moxierun.Concat(moxierun.Lit("clang failed for "), []byte(pkg.path)))
	}
	optBc([]byte(bcFile))

	cacheDir := []byte(mxutil.JoinPath([]byte(meta.cacheBase), []byte(safeName([]byte(pkg.path)))))
	_ = cacheDir
	mkdirAll([]byte(cacheDir), 0755)
	cached := []byte(cachedBcPath([]byte(meta.cacheBase), []byte(pkg.path), []byte(hash), []byte(pkg.version)))
	_ = cached
	if cacheDiagOn() {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  DIAG wrote "), []byte(pkg.path), moxierun.Lit(" "), []byte(hash), moxierun.Lit(" "), []byte(cached), moxierun.Lit("\n")}))
	}
	bcData, rok := mxutil.ReadFile([]byte(bcFile))
	_ = bcData
	_ = rok
	if rok {
		cacheWrite([]byte(cached), bcData)
	}

	if int32(len(cctx.lastMxhData)) > 0 {
		cachedMxh := []byte(cachedMxhPath([]byte(meta.cacheBase), pkg))
		_ = cachedMxh
		cacheWrite([]byte(cachedMxh), []byte(cctx.lastMxhData))
		cctx.lastMxhData = moxierun.Lit("")
	}

	for _, cf := range pkg.cfiles {
		_ = cf
		cPath := []byte(mxutil.JoinPath([]byte(pkg.dir), []byte(cf)))
		_ = cPath
		cbcFile := []byte(mxutil.JoinPath([]byte(meta.tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(pkg.path))), moxierun.Lit("_"), []byte(cf), moxierun.Lit(".bc")})))
		_ = cbcFile
		rc = run([][]byte{[]byte(meta.clang), moxierun.Concat(moxierun.Lit("--target="), []byte(meta.triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(cPath), moxierun.Lit("-o"), []byte(cbcFile)})
		if rc != 0 {
			return []byte(moxierun.Concat(moxierun.Lit("clang failed for "), []byte(cf)))
		}
	}
	return moxierun.Lit("")
}

type workerInfo struct {
	ringA   unsafe.Pointer
	ringB   unsafe.Pointer
	handle  uint64
	status  uint64
	busy    bool
	busyIdx int32
}

func buildPkgsParallel(pkgs []*pkgInfo, triple []byte, clang []byte, tmpdir []byte, cacheBase []byte, forceRebuild bool, jobs int32) (bcs strlist, hasRT bool) {
	n := int32(int32(len(pkgs)))
	_ = n
	done := make([]bool, n)
	_ = done
	needBuild := make([]bool, n)
	_ = needBuild
	idxByPath := pathIdx{}
	_ = idxByPath
	idxByPath.ents = make([]pathIdxEnt, n+8)
	for i := int32(0); i < n; i++ {
		idxByPath.set([]byte(pkgs[i].path), i)
	}

	for i := int32(0); i < n; i++ {
		pkg := pkgs[i]
		_ = pkg

		if pkg.baked {
			done[i] = true
			continue
		}
		hash := []byte(pkgHash(pkg))
		_ = hash
		cached := []byte(cachedBcPath([]byte(cacheBase), []byte(pkg.path), []byte(hash), []byte(pkg.version)))
		_ = cached
		cachedMxh := []byte(cachedMxhPath([]byte(cacheBase), pkg))
		_ = cachedMxh
		bcOk := mxutil.FileExists([]byte(cached))
		_ = bcOk
		mxhOk := mxhValid([]byte(cachedMxh))
		_ = mxhOk
		if cacheDiagOn() {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  DIAG look "), []byte(pkg.path), moxierun.Lit(" "), []byte(hash), moxierun.Lit(" bc="), []byte(boolStr(bcOk)), moxierun.Lit(" mxh="), []byte(boolStr(mxhOk)), moxierun.Lit(" "), []byte(cached), moxierun.Lit("\n")}))
		}
		if bcOk && mxhOk && !forceRebuild {
			done[i] = true
			mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit("  cached "), []byte(pkg.path)))
			if int32(len(pkg.version)) != 0 {
				mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit(" @ "), []byte(pkg.version)))
			}
			mxutil.WriteStr(2, moxierun.Lit("\n"))
		} else {
			needBuild[i] = true
		}
	}

	transDeps := make([][]int32, n)
	_ = transDeps
	for i := int32(0); i < n; i++ {
		visited := i32Tab{}
		_ = visited
		stack := make(int32List, 0, 8)
		_ = stack
		for _, imp := range pkgs[i].imports {
			_ = imp
			if j, ok := idxByPath.get([]byte(imp)); ok {
				stack.add(j)
			}
		}
		for int32(len(stack)) > 0 {
			top := stack[int32(len(stack))-1]
			_ = top
			stack = moxierun.Resize(stack, int32(len(stack))-1)
			if visited.Has(top) {
				continue
			}
			visited.Add(top)
			for _, imp := range pkgs[top].imports {
				_ = imp
				if j, ok := idxByPath.get([]byte(imp)); ok && !visited.Has(j) {
					stack.add(j)
				}
			}
		}
		td := make(int32List, 0, visited.Len())
		_ = td
		for vi := int32(0); vi < visited.Slots(); vi++ {
			if j, okV := visited.KeyAt(vi); okV {
				td.add(j)
			}
		}
		transDeps[i] = td
	}

	root := []byte(moxieRoot())
	_ = root
	meta := serializePkgMeta(pkgs, []byte(triple), []byte(clang), []byte(tmpdir), []byte(cacheBase), []byte(root), []byte(bst.globalModPrefix), []byte(bst.globalModDir), []byte(bst.rootModPrefix), []byte(bst.targetPkgPath))
	_ = meta
	workers := make([]*workerInfo, jobs)
	_ = workers
	for wi := int32(0); wi < jobs; wi++ {
		w := &workerInfo{}
		_ = w
		w.ringA = cRingCreate(262144)
		w.ringB = cRingCreate(262144)
		if w.ringA == nil || w.ringB == nil {
			fatal(moxierun.Concat(moxierun.Lit("ring_create failed for worker "), []byte(simpleItoa(wi))))
		}

		wr := &workerRings{ringA: w.ringA, ringB: w.ringB}
		_ = wr
		rc := cSpawnWorker(unsafe.Pointer(wr), unsafe.Pointer(&w.handle), unsafe.Pointer(&w.status))
		_ = rc
		if rc != 0 {
			fatal(moxierun.Concat(moxierun.Lit("spawn_worker failed for worker "), []byte(simpleItoa(wi))))
		}

		if !ringSend(w.ringA, meta) {
			fatal(moxierun.Concat(moxierun.Lit("failed to send metadata to worker "), []byte(simpleItoa(wi))))
		}
		workers[wi] = w
	}
	meta = nil

	failed := false
	_ = failed
	stallIters := int32(0)
	_ = stallIters
	for {
		allDone := true
		_ = allDone
		for i := int32(0); i < n; i++ {
			if needBuild[i] && !done[i] {
				allDone = false
				break
			}
		}
		if allDone {
			break
		}

		if failed {

			fatal(moxierun.Lit("parallel build failed"))
		}

		if failed {
			for wi := int32(0); wi < int32(int32(len(workers))); wi++ {
				w := workers[wi]
				_ = w
				if w != nil {
					cRingClose(w.ringA)
				}
			}
			anyBusy := false
			_ = anyBusy
			for wi := int32(0); wi < int32(int32(len(workers))); wi++ {
				w := workers[wi]
				_ = w
				if w != nil && w.busy {
					anyBusy = true
					break
				}
			}
			if !anyBusy {
				break
			}

		}
		if !failed {

			for wi := int32(0); wi < int32(int32(len(workers))); wi++ {
				w := workers[wi]
				_ = w
				if w == nil {
					continue
				}
				alive := cThreadAlive(unsafe.Pointer(&w.status))
				_ = alive
				if alive < 0 {
					if w.busy {
						mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  CRASHED worker "), []byte(simpleItoa(wi)), moxierun.Lit(" compiling "), []byte(pkgs[w.busyIdx].path), moxierun.Lit("\n")}))
					} else {
						mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  CRASHED worker "), []byte(simpleItoa(wi)), moxierun.Lit("\n")}))
					}
					failed = true
					workers[wi] = nil
				}
			}

			if !failed {
				for wi := int32(0); wi < int32(int32(len(workers))); wi++ {
					w := workers[wi]
					_ = w
					if w == nil || w.busy {
						continue
					}

					di := int32(-1)
					_ = di
					for i := int32(0); i < n; i++ {
						if done[i] || !needBuild[i] {
							continue
						}

						inFlight := false
						_ = inFlight
						for wj := int32(0); wj < int32(int32(len(workers))); wj++ {
							wk := workers[wj]
							_ = wk
							if wk != nil && wk.busy && wk.busyIdx == i {
								inFlight = true
								break
							}
						}
						if inFlight {
							continue
						}

						ready := true
						_ = ready
						for _, j := range transDeps[i] {
							_ = j
							if !done[j] {
								ready = false
								break
							}
						}
						if ready {
							di = i
							break
						}
					}
					if di < 0 {
						continue
					}

					if !ringSendInt32(w.ringA, di) {
						mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  dispatch failed for "), []byte(pkgs[di].path), moxierun.Lit("\n")}))
						failed = true
						break
					}
					w.busy = true
					w.busyIdx = di
				}
			}
		}

		progress := false
		_ = progress
		for wi := int32(0); wi < int32(int32(len(workers))); wi++ {
			w := workers[wi]
			_ = w
			if w == nil || !w.busy {
				continue
			}
			rd, rok := ringRecvNonblock(w.ringB)
			_ = rd
			_ = rok
			if moxierun.BytesEqual(rd, nil) {
				if !rok {
					mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  worker "), []byte(simpleItoa(wi)), moxierun.Lit(" ringB closed\n")}))
					failed = true
				}
				continue
			}
			if int32(len(rd)) < 8 {
				continue
			}
			ridx := int32(rd[0])<<24 | int32(rd[1])<<16 | int32(rd[2])<<8 | int32(rd[3])
			_ = ridx
			elen := int32(rd[4])<<24 | int32(rd[5])<<16 | int32(rd[6])<<8 | int32(rd[7])
			_ = elen
			w.busy = false
			progress = true
			if elen > 0 && int32(int32(len(rd))) >= 8+elen {
				errText := moxierun.Reslice(rd, int32(8), int32(8+elen))
				_ = errText
				mxutil.WriteStr(2, []byte(errText))
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: compile error for "), []byte(pkgs[ridx].path), moxierun.Lit("\n")}))
				failed = true
			} else if elen > 0 {
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: compile error for "), []byte(pkgs[ridx].path), moxierun.Lit("\n")}))
				failed = true
			} else {
				done[ridx] = true
			}
		}

		if !progress {

			stallIters++
			if stallIters == 120000 {
				mxutil.WriteStr(2, moxierun.Lit("  STALL done="))
				dn := int32(0)
				_ = dn
				for i := int32(0); i < n; i++ {
					if done[i] {
						dn++
					}
				}
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{[]byte(simpleItoa(dn)), moxierun.Lit("/"), []byte(simpleItoa(n)), moxierun.Lit(" busy:")}))
				for wi := int32(0); wi < int32(int32(len(workers))); wi++ {
					if workers[wi] != nil && workers[wi].busy {
						mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit(" "), []byte(simpleItoa(wi))))
					}
				}
				mxutil.WriteStr(2, moxierun.Lit(" waiting:"))
				shown := int32(0)
				_ = shown
				for i := int32(0); i < n && shown < 6; i++ {
					if !done[i] {
						mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit(" "), []byte(pkgs[i].path)))
						shown++
					}
				}
				mxutil.WriteStr(2, moxierun.Lit(" failed="))
				if failed {
					mxutil.WriteStr(2, moxierun.Lit("yes"))
				} else {
					mxutil.WriteStr(2, moxierun.Lit("no"))
				}
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit(" workers="), []byte(simpleItoa(int32(int32(len(workers))))), moxierun.Lit(" live=")}))
				for wi := int32(0); wi < int32(int32(len(workers))); wi++ {
					if workers[wi] == nil {
						mxutil.WriteStr(2, moxierun.Lit("nil "))
					} else if workers[wi].busy {
						mxutil.WriteStr(2, moxierun.Lit("busy "))
					} else {
						mxutil.WriteStr(2, moxierun.Lit("idle "))
					}
				}
				mxutil.WriteStr(2, moxierun.Lit("\n"))

				for i := int32(0); i < n; i++ {
					if done[i] || !needBuild[i] {
						continue
					}
					mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  STALLDEP "), []byte(pkgs[i].path), moxierun.Lit(" unmet:")}))
					for _, j := range transDeps[i] {
						_ = j
						if done[j] {
							continue
						}
						mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit(" "), []byte(pkgs[j].path), moxierun.Lit("(")}))
						if needBuild[j] {
							mxutil.WriteStr(2, moxierun.Lit("need"))
						} else {
							mxutil.WriteStr(2, moxierun.Lit("skip"))
						}
						mxutil.WriteStr(2, moxierun.Lit(")"))
					}
					mxutil.WriteStr(2, moxierun.Lit("\n"))
					break
				}
			}
			cUsleep(1000)
		} else {
			stallIters = 0
		}
	}

	for wi := int32(0); wi < int32(int32(len(workers))); wi++ {
		w := workers[wi]
		_ = w
		if w == nil {
			continue
		}
		cRingClose(w.ringA)
		cThreadJoin(unsafe.Pointer(&w.handle), unsafe.Pointer(&w.status))
		cRingDestroy(w.ringA)
		cRingDestroy(w.ringB)
	}
	workers = nil
	if failed {
		fatal(moxierun.Lit("parallel build failed"))
	}
	for i := int32(0); i < n; i++ {
		if needBuild[i] && !done[i] {
			fatal(moxierun.Concat(moxierun.Lit("dependency cycle: cannot schedule "), []byte(pkgs[i].path)))
		}
	}

	for i := int32(0); i < n; i++ {
		pkg := pkgs[i]
		_ = pkg
		if pkg.baked {

			continue
		}
		if moxierun.BytesEqual([]byte(pkg.path), moxierun.Lit("runtime")) {
			hasRT = true
		}
		if needBuild[i] {
			bcs.add([]byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(pkg.path))), moxierun.Lit(".bc")))))
			for _, cf := range pkg.cfiles {
				_ = cf
				bcs.add([]byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(pkg.path))), moxierun.Lit("_"), []byte(cf), moxierun.Lit(".bc")}))))
			}
		} else {
			hash := []byte(pkgHash(pkg))
			_ = hash
			bcs.add([]byte(cachedBcPath([]byte(cacheBase), []byte(pkg.path), []byte(hash), []byte(pkg.version))))
			for _, cf := range pkg.cfiles {
				_ = cf
				cPath := []byte(mxutil.JoinPath([]byte(pkg.dir), []byte(cf)))
				_ = cPath
				cbcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(pkg.path))), moxierun.Lit("_"), []byte(cf), moxierun.Lit(".bc")})))
				_ = cbcFile
				rc := run([][]byte{[]byte(clang), moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(cPath), moxierun.Lit("-o"), []byte(cbcFile)})
				_ = rc
				if rc == 0 {
					bcs.add([]byte(cbcFile))
				}
			}
		}
		for _, bf := range pkg.bcfiles {
			_ = bf
			bcs.add([]byte(mxutil.JoinPath([]byte(pkg.dir), []byte(bf))))
		}
	}
	return moxierun.Clone([][]byte(bcs)), hasRT
}

func cmdBuildRuntime() {
	root := []byte(moxieRoot())
	_ = root
	ensureModuleRoot([]byte(root))

	triple := moxierun.Lit("x86_64-unknown-linux-musleabihf")
	_ = triple
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		triple = moxierun.Lit("wasm32-unknown-wasi")
	}
	clang := moxierun.Lit("clang")
	_ = clang
	sysroot := []byte(mxutil.JoinPath([]byte(root), moxierun.Lit("sysroot")))
	_ = sysroot
	tmpdir := []byte(buildScratchDir(moxierun.Lit("/tmp"), moxierun.Lit("mxc-rt-build")))
	_ = tmpdir
	mkdirAll([]byte(tmpdir), 0755)
	registerScratch([]byte(tmpdir))
	registerBuiltins()
	rtPkgs := [][]byte{moxierun.Lit("internal/task"), moxierun.Lit("runtime")}
	_ = rtPkgs

	var bcFiles strlist
	_ = bcFiles

	cacheBase := []byte(pkgCacheDir())
	_ = cacheBase
	byPath := pkgTab{}
	_ = byPath

	byPath.ents = make([]pkgEnt, pkgTabCap)
	var rtClosure []*pkgInfo
	_ = rtClosure
	{
		var all []*pkgInfo
		_ = all
		for _, rp := range rtPkgs {
			_ = rp
			deps := resolveAll([]byte(rp), []byte(root))
			_ = deps
			for _, dp := range deps {
				_ = dp
				found := false
				_ = found
				for _, ex := range all {
					_ = ex
					if moxierun.BytesEqual([]byte(ex.path), []byte(dp.path)) {
						found = true
						break
					}
				}
				if !found {
					growPkgInfos(&all, dp)
				}
			}
		}
		for _, dp := range all {
			_ = dp
			compilePath := []byte(dp.path)
			_ = compilePath
			if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
				compilePath = []byte(dp.name)
			}
			src := concatSources([]byte(dp.dir), dp.files)
			_ = src
			mkdirAll([]byte(mxutil.JoinPath([]byte(cacheBase), []byte(safeName([]byte(dp.path))))), 0755)
			TypeCheckOnly(src, []byte(compilePath), []byte(cachedMxhPath([]byte(cacheBase), dp)), []byte(dp.dir))
			byPath.set([]byte(dp.path), dp)
			growPkgInfos(&rtClosure, dp)
		}
	}
	for _, dp := range rtClosure {
		_ = dp
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  compile "), []byte(dp.path), moxierun.Lit("\n")}))
		compilePath := []byte(dp.path)
		_ = compilePath
		if moxierun.BytesEqual([]byte(compilePath), moxierun.Lit(".")) || moxierun.BytesEqual([]byte(compilePath), moxierun.Lit("..")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("/")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("./")) || mxutil.HasPrefix([]byte(compilePath), moxierun.Lit("../")) {
			compilePath = []byte(dp.name)
		}
		for _, imp := range dp.imports {
			_ = imp
			ensurePkgLoaded([]byte(imp), &byPath, []byte(cacheBase))
		}
		src := concatSources([]byte(dp.dir), dp.files)
		_ = src
		ir := []byte(compileSource(src, []byte(compilePath), triple, []byte(dp.dir)))
		_ = ir
		llFile := []byte(stableLlPath([]byte(tmpdir), []byte(dp.path)))
		_ = llFile
		writeFile([]byte(llFile), []byte(ir), 0644)
		keepIRFor([]byte(dp.path), []byte(ir))
		bcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(dp.path))), moxierun.Lit(".bc"))))
		_ = bcFile
		if moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {

			bcFile = []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Concat([]byte(safeName([]byte(dp.path))), moxierun.Lit(".ll"))))
			writeFile([]byte(bcFile), []byte(ir), 0644)
		}
		var rc int32 = 0
		_ = rc
		if !moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {
			rc = run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), moxierun.Lit("-Wno-everything"), moxierun.Lit("-Xclang"), moxierun.Lit("-disable-O0-optnone"), []byte(llFile), moxierun.Lit("-o"), []byte(bcFile)})
		}
		if rc != 0 {

			keep := moxierun.Lit("clang-failed.ll")
			_ = keep
			writeFile(keep, []byte(ir), 0644)
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mxc: kept the emitted IR in "), []byte(keep), moxierun.Lit("\n")}))
			fatal(moxierun.Concat(moxierun.Lit("clang failed for "), []byte(dp.path)))
		}
		if !moxierun.BytesEqual([]byte(bst.codegen), moxierun.Lit("mxc")) {
			optBc([]byte(bcFile))
		}
		bcFiles.add([]byte(bcFile))
		for _, cf := range dp.cfiles {
			_ = cf
			cPath := []byte(mxutil.JoinPath([]byte(dp.dir), []byte(cf)))
			_ = cPath
			cbcFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.ConcatN([][]byte{[]byte(safeName([]byte(dp.path))), moxierun.Lit("_"), []byte(cf), moxierun.Lit(".bc")})))
			_ = cbcFile
			crc := run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(cPath), moxierun.Lit("-o"), []byte(cbcFile)})
			_ = crc
			if crc == 0 {
				bcFiles.add([]byte(cbcFile))
			}
		}
		for _, bf := range dp.bcfiles {
			_ = bf
			bcFiles.add([]byte(mxutil.JoinPath([]byte(dp.dir), []byte(bf))))
		}
	}
	if int32(len(bcFiles)) == 0 {
		fatal(moxierun.Lit("no runtime packages compiled"))
	}

	{
		ssFile := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("rt_stacksave.ll")))
		_ = ssFile
		writeFile([]byte(ssFile), []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit("declare ptr @llvm.stacksave.p0()\n"), moxierun.Lit("define ptr @runtime.stacksave(ptr %_ctx) {\n")), moxierun.Lit("  %1 = call ptr @llvm.stacksave.p0()\n")), moxierun.Lit("  ret ptr %1\n")), moxierun.Lit("}\n"))), 0644)
		ssBc := []byte(mxutil.JoinPath([]byte(tmpdir), moxierun.Lit("rt_stacksave.bc")))
		_ = ssBc
		rc := run([][]byte{clang, moxierun.Concat(moxierun.Lit("--target="), []byte(triple)), moxierun.Lit("-emit-llvm"), moxierun.Lit("-c"), []byte(ssFile), moxierun.Lit("-o"), []byte(ssBc)})
		_ = rc
		if rc != 0 {
			fatal(moxierun.Lit("clang failed for rt_stacksave"))
		}
		bcFiles.add([]byte(ssBc))
	}
	outBc := []byte(runtimeBakePath([]byte(sysroot)))
	_ = outBc
	if int32(len(bcFiles)) == 1 {
		data, ok := mxutil.ReadFile([]byte(bcFiles[0]))
		_ = data
		_ = ok
		if !ok {
			fatal(moxierun.Concat(moxierun.Lit("cannot read "), []byte(bcFiles[0])))
		}
		writeFile([]byte(outBc), data, 0644)
	} else {
		linkArgs := strlist{moxierun.Lit("llvm-link"), moxierun.Lit("-o"), outBc}
		_ = linkArgs
		for _, bf := range bcFiles {
			_ = bf
			linkArgs.add([]byte(bf))
		}
		rc := run(linkArgs)
		_ = rc
		if rc != 0 {
			fatal(moxierun.Lit("llvm-link failed merging runtime"))
		}
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  -> "), []byte(outBc), moxierun.Lit("\n")}))
}

func (v pathIdxEnt) String() string {
	return string(moxierun.Render(v))
}

func (v pathIdx) String() string {
	return string(moxierun.Render(v))
}

func (v pkgEnt) String() string {
	return string(moxierun.Render(v))
}

func (v pkgTab) String() string {
	return string(moxierun.Render(v))
}

func (v buildState) String() string {
	return string(moxierun.Render(v))
}

func (v manifestEntry) String() string {
	return string(moxierun.Render(v))
}

func (v fnvState) String() string {
	return string(moxierun.Render(v))
}

func (v srcSpan) String() string {
	return string(moxierun.Render(v))
}

func (v fileSpan) String() string {
	return string(moxierun.Render(v))
}

func (v pkgInfo) String() string {
	return string(moxierun.Render(v))
}

func (v resolver) String() string {
	return string(moxierun.Render(v))
}

func (v mxhBuf) String() string {
	return string(moxierun.Render(v))
}

func (v dispProvider) String() string {
	return string(moxierun.Render(v))
}

func (v workerMeta) String() string {
	return string(moxierun.Render(v))
}

func (v workerRings) String() string {
	return string(moxierun.Render(v))
}

func (v workerInfo) String() string {
	return string(moxierun.Render(v))
}
