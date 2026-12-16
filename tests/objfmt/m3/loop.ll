target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  br label %loop
loop:
  %i = phi i32 [ 1, %bb.entry ], [ %i2, %loop ]
  %s = phi i32 [ 0, %bb.entry ], [ %s2, %loop ]
  %s2 = add i32 %s, %i
  %i2 = add i32 %i, 1
  %c = icmp slt i32 %i2, 11
  br i1 %c, label %loop, label %done
done:
  ret i32 %s2
}
