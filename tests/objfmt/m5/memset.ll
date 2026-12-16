target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %p = alloca [4 x i64]
  call void @llvm.memset.p0.i64(ptr %p, i8 0, i64 32, i1 false)
  %q = getelementptr [4 x i64], ptr %p, i32 0, i32 3
  %v = load i64, ptr %q
  store i64 42, ptr %q
  %w = load i64, ptr %q
  %r = trunc i64 %w to i32
  ret i32 %r
}
