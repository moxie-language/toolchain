target triple = "x86_64-unknown-linux-musleabihf"
@.str.0 = private constant [6 x i8] c"hello\00"
define i32 @"x.len"({ptr, i64, i64} %s, ptr %ctx) {
bb.entry:
  %l = extractvalue {ptr, i64, i64} %s, 1
  %r = trunc i64 %l to i32
  ret i32 %r
}
define i32 @main() {
bb.entry:
  %v = call i32 @"x.len"({ptr, i64, i64} { ptr @.str.0, i64 5, i64 5 }, ptr null)
  ret i32 %v
}
