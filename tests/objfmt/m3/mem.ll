target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %p = alloca i32
  store i32 41, ptr %p
  %v = load i32, ptr %p
  %r = add i32 %v, 1
  ret i32 %r
}
