target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = udiv i32 100, 7
  %b = sdiv i32 -100, 7
  %c = urem i32 100, 7
  %d = srem i32 -100, 7
  %e = shl i32 1, 6
  %f = lshr i32 128, 2
  %g = ashr i32 -8, 1
  %h = add i32 %a, %b
  %i = add i32 %h, %c
  %j = add i32 %i, %d
  %k = add i32 %j, %e
  %l = add i32 %k, %f
  %m = add i32 %l, %g
  ret i32 %m
}
