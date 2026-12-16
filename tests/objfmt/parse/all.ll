; Raw-style IR fixture for mxc-llc's M1 parser: every opcode and module-level
; construct the emitter is allowed to produce, in the shape it produces them
; (quoted names, bb.entry labels, a trailing %_ctx parameter).
;
; It is also valid input for llc, so the same file checks both sides: llc
; accepts it (it is real IR) and mxc-llc accepts it (it is inside the subset).
; tests/objfmt/parse/run.sh runs both.

target datalayout = "e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"
target triple = "x86_64-unknown-linux-musleabihf"

%main.Node = type { ptr, i64, { i64, ptr } }
%main.Pair = type { i64, double }
%main.Empty = type { }

@main.gCount = hidden thread_local(initialexec) global i64 zeroinitializer
@main.gPair = hidden thread_local(initialexec) global %main.Pair zeroinitializer
@main.gNode = hidden thread_local(initialexec) global %main.Node zeroinitializer
@main.gTable = hidden thread_local(initialexec) global { ptr, i64, i64 } zeroinitializer
@.str.0 = private constant [6 x i8] c"hello\00"
@.arr.0 = private constant [3 x i64] [i64 1, i64 2, i64 3]
@llvm.used = appending global [1 x ptr] [ptr @"main.used"]

declare i64 @"main.callee"(i64, ptr)
declare extern_weak i32 @"main.maybe"(ptr)
declare void @llvm.memset.p0.i64(ptr, i8, i64, i1)
declare void @llvm.memcpy.p0.p0.i64(ptr, ptr, i64, i1)
declare ptr @llvm.stacksave.p0()
declare void @llvm.stackrestore.p0(ptr)
declare ptr @llvm.returnaddress(i32)
declare void @llvm.trap()

attributes #0 = { nounwind }

define hidden void @"main.used"(ptr %_ctx) {
bb.entry:
  ret void
}

define hidden i64 @"main.arith"(i64 %a, i64 %b, ptr %_ctx) {
bb.entry:
  %add = add i64 %a, %b
  %sub = sub i64 %add, 1
  %mul = mul i64 %sub, 3
  %ud = udiv i64 %mul, 2
  %sd = sdiv i64 %ud, 2
  %ur = urem i64 %sd, 5
  %sr = srem i64 %ur, 5
  %sh = shl i64 %sr, 2
  %ls = lshr i64 %sh, 1
  %as = ashr i64 %ls, 1
  %an = and i64 %as, 255
  %or = or i64 %an, 1
  %xo = xor i64 %or, 3
  %c1 = icmp eq i64 %xo, 4
  %c2 = icmp ne i64 %xo, 5
  %c3 = icmp slt i64 %xo, 6
  %c4 = icmp sle i64 %xo, 7
  %c5 = icmp sgt i64 %xo, 8
  %c6 = icmp sge i64 %xo, 9
  %c7 = icmp ult i64 %xo, 10
  %c8 = icmp ule i64 %xo, 11
  %c9 = icmp ugt i64 %xo, 12
  %c10 = icmp uge i64 %xo, 13
  ret i64 %xo
}

define hidden void @"main.mem"(ptr %p, ptr %_ctx) {
bb.entry:
  %a = alloca [64 x ptr], align 8
  %s = alloca { i64, ptr }, align 8
  %e = alloca %main.Empty
  %d = alloca i8, i64 32
  %v = load i64, ptr %p, align 8
  store i64 %v, ptr %p, align 8
  %sv = load { i64, ptr }, ptr %s, align 8
  store { i64, ptr } %sv, ptr %s, align 8
  %g = getelementptr inbounds %main.Node, ptr %p, i32 0, i32 2
  %g2 = getelementptr inbounds [64 x ptr], ptr %a, i64 0, i64 7
  %g3 = getelementptr inbounds { i64, ptr }, ptr %s, i32 0, i32 1
  %iv0 = insertvalue { i64, ptr } undef, i64 5, 0
  %iv1 = insertvalue { i64, ptr } %iv0, ptr %p, 1
  %ev = extractvalue { i64, ptr } %iv1, 0
  %sel = select i1 true, i64 %ev, i64 0
  store i64 %sel, ptr %p, align 8
  br label %next
next:
  %z = phi i64 [ %sel, %bb.entry ], [ %z2, %next ]
  %z2 = add i64 %z, 1
  %cc = icmp slt i64 %z2, 10
  br i1 %cc, label %next, label %done
done:
  %sp = call ptr @llvm.stacksave.p0()
  call void @llvm.stackrestore.p0(ptr %sp)
  unreachable
}

define hidden double @"main.conv"(float %f, double %dd, ptr %_ctx) {
bb.entry:
  %e = fpext float %f to double
  %t = fptrunc double %dd to float
  %fa = fadd double %e, %dd
  %fs = fsub double %fa, %dd
  %fm = fmul double %fs, %dd
  %fd = fdiv double %fm, %dd
  %c1 = fcmp oeq double %fd, %dd
  %c2 = fcmp une double %fd, %dd
  %c3 = fcmp olt double %fd, %dd
  %c4 = fcmp ole double %fd, %dd
  %c5 = fcmp ogt double %fd, %dd
  %c6 = fcmp oge double %fd, %dd
  %i = fptosi double %fd to i64
  %sf = sitofp i64 %i to double
  %uf = uitofp i64 %i to double
  %p2i = ptrtoint ptr %_ctx to i64
  %i2p = inttoptr i64 %p2i to ptr
  %tr = trunc i64 %i to i32
  %ze = zext i32 %tr to i64
  %se = sext i32 %tr to i64
  %bc = bitcast double %sf to i64
  ret double %uf
}

define hidden i64 @"main.calls"(i64 %x, ptr %_ctx) {
bb.entry:
  %r = call i64 @"main.callee"(i64 %x, ptr null)
  %fp = extractvalue { ptr, ptr } { ptr @"main.used", ptr @"main.used" }, 0
  %r2 = call i64 %fp(i64 %r, ptr %_ctx)
  tail call void @llvm.memset.p0.i64(ptr null, i8 0, i64 0, i1 false)
  call void @llvm.memcpy.p0.p0.i64(ptr null, ptr null, i64 0, i1 false)
  call void @llvm.trap()
  %ra = call ptr @llvm.returnaddress(i32 0)
  %d = call i64 asm sideeffect "leaq 1f(%rip), %rax\0Amovq %rax, 8($1)\0Axorq %rax, %rax\0A1:", "={rax},{rbx},~{rbx},~{memory}"(ptr %_ctx)
  ret i64 %r2
}

define hidden { i64, i64, i64 } @"main.three"(i64 %a, { i64, double, i64 } %m, ptr %_ctx) {
bb.entry:
  %r0 = insertvalue { i64, i64, i64 } undef, i64 %a, 0
  %r1 = insertvalue { i64, i64, i64 } %r0, i64 2, 1
  %r2 = insertvalue { i64, i64, i64 } %r1, i64 3, 2
  ret { i64, i64, i64 } %r2
}

define hidden { i64, i64, i64, i64 } @"main.four"(ptr %_ctx) {
bb.entry:
  ret { i64, i64, i64, i64 } zeroinitializer
}

define hidden { i64, i64, i64 } @"main.slices"({ ptr, i64, i64 } %s, { ptr, i64, i64 } %t, ptr %_ctx) {
bb.entry:
  ret { i64, i64, i64 } zeroinitializer
}
