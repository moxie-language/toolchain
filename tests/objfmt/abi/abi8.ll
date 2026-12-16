target triple = "x86_64-unknown-linux-musleabihf"
%m34 = type { i64, i64, i64, double, double, double, double }
%m24 = type { i64, i64, double, double, double, double }
%q4 = type { i32, i32, i32, i32 }
%one = type { i1, i1 }
%sretarg = type { i64, i64, i64, i64 }
define %m34 @r34() { ret %m34 zeroinitializer }
define %m24 @r24() { ret %m24 zeroinitializer }
define %q4 @rq4() { ret %q4 { i32 1, i32 2, i32 3, i32 4 } }
define i64 @rq4c(%q4 %x) { %v = extractvalue %q4 %x, 3
 %w = zext i32 %v to i64
 ret i64 %w }
define i64 @sretargs(%sretarg %x, i64 %a, i64 %b, i64 %c, i64 %d, i64 %e, i64 %f, i64 %g) { ret i64 %g }
define %one @rone() { ret %one { i1 1, i1 0 } }
define i64 @rone2(%one %x) { %v = extractvalue %one %x, 1
 %w = zext i1 %v to i64
 ret i64 %w }
