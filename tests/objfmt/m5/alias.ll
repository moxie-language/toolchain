target triple = "x86_64-unknown-linux-musleabihf"
@main.t = hidden global i64 42
@main.a = alias i64, ptr @main.t
define i32 @main() {
bb.entry:
  %v = load i64, ptr @main.a
  %r = trunc i64 %v to i32
  ret i32 %r
}
