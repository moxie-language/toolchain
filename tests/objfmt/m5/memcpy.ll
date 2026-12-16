target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = alloca [2 x i64]
  %b = alloca [2 x i64]
  store i64 40, ptr %a
  %a1 = getelementptr [2 x i64], ptr %a, i32 0, i32 1
  store i64 2, ptr %a1
  call void @llvm.memcpy.p0.p0.i64(ptr %b, ptr %a, i64 16, i1 false)
  %x = load i64, ptr %b
  %b1 = getelementptr [2 x i64], ptr %b, i32 0, i32 1
  %y = load i64, ptr %b1
  %s = add i64 %x, %y
  %r = trunc i64 %s to i32
  ret i32 %r
}
