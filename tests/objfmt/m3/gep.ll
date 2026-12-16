target triple = "x86_64-unknown-linux-musleabihf"
%main.pair = type { i32, i32 }
define i32 @main() {
bb.entry:
  %p = alloca %main.pair
  %g0 = getelementptr %main.pair, ptr %p, i32 0, i32 0
  %g1 = getelementptr %main.pair, ptr %p, i32 0, i32 1
  store i32 1, ptr %g0
  store i32 41, ptr %g1
  %v = load i32, ptr %g1
  %r = add i32 %v, 1
  ret i32 %r
}
