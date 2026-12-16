target triple = "x86_64-unknown-linux-musleabihf"
%R = type {i64, i64, i64, i64}
define %R @cal(i64 %a1, i64 %a2, i64 %a3, i64 %a4, i64 %a5, i64 %a6, i64 %a7, double %d1, double %d2, double %d3, double %d4, double %d5) {
bb.entry:
  %s1 = add i64 %a1, %a2
  %s2 = add i64 %s1, %a3
  %s3 = add i64 %s2, %a4
  %s4 = add i64 %s3, %a5
  %s5 = add i64 %s4, %a6
  %s6 = add i64 %s5, %a7
  %f1 = fadd double %d1, %d2
  %f2 = fadd double %f1, %d3
  %f3 = fadd double %f2, %d4
  %f4 = fadd double %f3, %d5
  %fi = fptosi double %f4 to i64
  %r0 = add i64 %s6, %fi
  %r1 = sub i64 %s6, %fi
  %r2 = mul i64 %r0, 3
  %r3 = sub i64 %r1, %r2
  %o1 = insertvalue %R undef, i64 %r0, 0
  %o2 = insertvalue %R %o1, i64 %r1, 1
  %o3 = insertvalue %R %o2, i64 %r2, 2
  %o4 = insertvalue %R %o3, i64 %r3, 3
  ret %R %o4
}
