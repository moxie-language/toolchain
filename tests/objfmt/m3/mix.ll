target triple = "x86_64-unknown-linux-musleabihf"
%st = type { i64, i64 }
define i64 @"x.mixadd"(i64 %a, i64 %b) {
bb.entry:
  %r = add i64 %a, %b
  ret i64 %r
}
define i32 @main() {
bb.entry:
  %v = call i64 @"x.mix"(i64 10, i64 20, i8 0, double 0.000000e+00)
  %t = trunc i64 %v to i32
  ret i32 %t
}
define i64 @"x.mix"(i64 %a, i64 %b, i8 %c, double %d) {
bb.entry:
  %t1 = add i64 %a, %b
  %t2 = mul i64 %t1, 2
  %t3 = sub i64 %t2, 18
  %t4 = and i64 %t3, 255
  %t5 = or i64 %t4, 0
  %t6 = xor i64 %t5, 0
  %t7 = shl i64 %t6, 1
  %t8 = lshr i64 %t7, 1
  %t9 = ashr i64 %t8, 0
  %d1 = udiv i64 %t9, 2
  %d2 = mul i64 %d1, 2
  %d3 = sdiv i64 %d2, 3
  %d4 = srem i64 %d2, 3
  %d5 = urem i64 %d2, 5
  %s1 = add i64 %d3, %d5
  %s2 = add i64 %s1, %d4
  %c1 = icmp sgt i64 %d2, %s2
  %sl = select i1 %c1, i64 %d2, i64 %s2
  %z1 = zext i8 %c to i64
  %z2 = add i64 %sl, %z1
  %f1 = fptosi double %d to i64
  %z3 = add i64 %z2, %f1
  %p = alloca %st
  %f0 = getelementptr %st, ptr %p, i32 0, i32 0
  %g1 = getelementptr %st, ptr %p, i32 0, i32 1
  store i64 %z3, ptr %f0
  store i64 0, ptr %g1
  %w = load i64, ptr %f0
  %c2 = call i64 @"x.mixadd"(i64 %w, i64 0)
  br label %loop
loop:
  %i = phi i64 [ 0, %bb.entry ], [ %i2, %loop ]
  %acc = phi i64 [ %c2, %bb.entry ], [ %acc2, %loop ]
  %acc2 = mul i64 %acc, 1
  %i2 = add i64 %i, 1
  %done = icmp eq i64 %i2, 3
  br i1 %done, label %out, label %loop
out:
  %res = phi i64 [ %acc2, %loop ]
  ret i64 %res
}
