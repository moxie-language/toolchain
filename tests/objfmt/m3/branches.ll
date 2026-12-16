target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %c1 = icmp slt i64 1, 2
  %s1 = select i1 %c1, i64 10, i64 20
  %c2 = icmp sgt i64 %s1, 15
  %s2 = select i1 %c2, i64 30, i64 %s1
  %c3 = icmp eq i64 %s2, 10
  %s3 = select i1 %c3, i64 12, i64 99
  %d1 = icmp slt i64 %s3, 20
  br i1 %d1, label %t1, label %f1
t1:
  %a1 = add i64 %s3, 10
  br label %m1
f1:
  %b1 = sub i64 %s3, 10
  br label %m1
m1:
  %p1 = phi i64 [ %a1, %t1 ], [ %b1, %f1 ]
  %d2 = icmp sgt i64 %p1, 5
  br i1 %d2, label %t2, label %f2
t2:
  %a2 = add i64 %p1, 15
  br label %m2
f2:
  %b2 = sub i64 %p1, 15
  br label %m2
m2:
  %p2 = phi i64 [ %a2, %t2 ], [ %b2, %f2 ]
  %d3 = icmp ne i64 %p2, 0
  br i1 %d3, label %t3, label %f3
t3:
  %a3 = add i64 %p2, 5
  br label %m3
f3:
  %b3 = sub i64 %p2, 5
  br label %m3
m3:
  %p3 = phi i64 [ %a3, %t3 ], [ %b3, %f3 ]
  %r = trunc i64 %p3 to i32
  ret i32 %r
}
