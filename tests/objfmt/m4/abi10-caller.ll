target triple = "x86_64-unknown-linux-musleabihf"
%R = type {i64, i64, i64, i64}
declare %R @cal(i64, i64, i64, i64, i64, i64, i64, double, double, double, double, double)
define i32 @main() {
bb.entry:
  %r = call %R @cal(i64 1, i64 2, i64 4, i64 8, i64 16, i64 32, i64 64, double 1.0, double 2.0, double 4.0, double 8.0, double 16.0)
  %e0 = extractvalue %R %r, 0
  %e1 = extractvalue %R %r, 1
  %e2 = extractvalue %R %r, 2
  %e3 = extractvalue %R %r, 3
  %t1 = add i64 %e0, %e1
  %t2 = add i64 %t1, %e2
  %t3 = add i64 %t2, %e3
  %res = trunc i64 %t3 to i32
  ret i32 %res
}
