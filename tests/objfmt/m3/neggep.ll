target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = alloca [8 x i32]
  %p4 = getelementptr [8 x i32], ptr %a, i32 0, i32 4
  store i32 100, ptr %p4
  %base = getelementptr [8 x i32], ptr %a, i32 0, i32 4
  %i = add i32 0, -2
  %q = getelementptr i32, ptr %base, i32 %i
  store i32 42, ptr %q
  %v = load i32, ptr %q
  ret i32 %v
}
