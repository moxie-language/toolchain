target triple = "x86_64-unknown-linux-musleabihf"
@main.g = hidden global i64 0
define i32 @main() {
bb.entry:
  store i64 42, ptr @main.g
  %v = load i64, ptr @main.g
  %r = trunc i64 %v to i32
  ret i32 %r
}
