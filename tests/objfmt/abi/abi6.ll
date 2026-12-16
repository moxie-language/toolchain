target triple = "x86_64-unknown-linux-musleabihf"
%m4a = type { i64, i64, double, double }
%m4b = type { double, double, i64, i64 }
%m4c = type { i64, i64, i64, double }
%f5 = type { double, double, double, double, double }
%bmix = type { i64, i64, i64, i64, i64, i64, double, double, double, double, double, double, double, double, double }
define %m4a @ra() { ret %m4a zeroinitializer }
define %m4b @rb() { ret %m4b zeroinitializer }
define %m4c @rc() { ret %m4c zeroinitializer }
define %f5 @rf() { ret %f5 zeroinitializer }
define i64 @take(%bmix %x) { %v = extractvalue %bmix %x, 14
 %w = bitcast double %v to i64
 ret i64 %w }
define i64 @take2(%bmix %x) { %v = extractvalue %bmix %x, 6
 %w = bitcast double %v to i64
 ret i64 %w }
