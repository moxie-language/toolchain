target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %n = add i64 0, 16
  %p = alloca i8, i64 %n
  store i8 42, ptr %p
  %v = load i8, ptr %p
  %r = zext i8 %v to i32
  ret i32 %r
}
