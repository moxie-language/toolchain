target triple = "x86_64-unknown-linux-musleabihf"
%i5 = type { i64, i64, i64, i64, i64 }
%i6 = type { i64, i64, i64, i64, i64, i64 }
%i7 = type { i64, i64, i64, i64, i64, i64, i64 }
%i8 = type { i64, i64, i64, i64, i64, i64, i64, i64 }
%f3 = type { double, double, double }
%f2 = type { double, double }
%nest = type { { i64, i64 }, { i64, i64 } }
%two32 = type { i32, i32 }
%two8 = type { i8, i8 }
%arr = type { [3 x i64] }
define i64 @g5(%i5 %x) { %v = extractvalue %i5 %x, 4
 ret i64 %v }
define i64 @g6(%i6 %x) { %v = extractvalue %i6 %x, 5
 ret i64 %v }
define i64 @g7(%i7 %x) { %v = extractvalue %i7 %x, 6
 ret i64 %v }
define i64 @g8(%i8 %x) { %v = extractvalue %i8 %x, 7
 ret i64 %v }
define %i5 @h5() {
 %a = insertvalue %i5 undef, i64 1, 0
 %b = insertvalue %i5 %a, i64 2, 1
 %c = insertvalue %i5 %b, i64 3, 2
 %d = insertvalue %i5 %c, i64 4, 3
 %e = insertvalue %i5 %d, i64 5, 4
 ret %i5 %e
}
define %f3 @kf3() {
 %a = insertvalue %f3 undef, double 1.0, 0
 %b = insertvalue %f3 %a, double 2.0, 1
 %c = insertvalue %f3 %b, double 3.0, 2
 ret %f3 %c
}
define %f2 @kf2() { ret %f2 { double 1.0, double 2.0 } }
define i64 @gn(%nest %x) { %v = extractvalue %nest %x, 1, 1
 ret i64 %v }
define i64 @gt(%two32 %x) { %v = extractvalue %two32 %x, 1
 %w = zext i32 %v to i64
 ret i64 %w }
define i64 @gb(%two8 %x) { %v = extractvalue %two8 %x, 1
 %w = zext i8 %v to i64
 ret i64 %w }
define i64 @ga(%arr %x) { %v = extractvalue %arr %x, 0, 2
 ret i64 %v }
define %two32 @kt() { ret %two32 { i32 7, i32 9 } }
define %two8 @kb() { ret %two8 { i8 7, i8 9 } }
