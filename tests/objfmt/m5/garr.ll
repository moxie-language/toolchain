target triple = "x86_64-unknown-linux-musleabihf"
@main.arr = private constant [3 x i64] [i64 10, i64 20, i64 30]
define i32 @main() {
bb.entry:
  %p = getelementptr [3 x i64], ptr @main.arr, i32 0, i32 2
  %v = load i64, ptr %p
  %r = trunc i64 %v to i32
  ret i32 %r
}
