target triple = "x86_64-unknown-linux-musleabihf"
%b7 = type { i8, i8, i8, i8, i8, i8, i8 }
%w7 = type { i32, i32, i32, i32, i32, i32, i32 }
%d9 = type { double, double, double, double, double, double, double, double, double }
%f4 = type { double, double, double, double }
%i4 = type { i64, i64, i64, i32 }
define i64 @b7l(%b7 %x) { %v = extractvalue %b7 %x, 6
 %w = zext i8 %v to i64
 ret i64 %w }
define i64 @w7l(%w7 %x) { %v = extractvalue %w7 %x, 6
 %w = zext i32 %v to i64
 ret i64 %w }
define i64 @d8l(%d9 %x) { %v = extractvalue %d9 %x, 7
 %w = bitcast double %v to i64
 ret i64 %w }
define i64 @d9l(%d9 %x) { %v = extractvalue %d9 %x, 8
 %w = bitcast double %v to i64
 ret i64 %w }
define %f4 @kf4() { ret %f4 { double 1.0, double 2.0, double 3.0, double 4.0 } }
define %i4 @ki4() { ret %i4 { i64 1, i64 2, i64 3, i32 4 } }
