target triple = "x86_64-unknown-linux-musleabihf"
%d3 = type { i64, i64, i64 }
%d4 = type { i64, i64, i64, i64 }
%mix3 = type { i64, double, i64 }
define i64 @p3a(%d3 %x) { %v = extractvalue %d3 %x, 0
 ret i64 %v }
define i64 @p3b(%d3 %x) { %v = extractvalue %d3 %x, 1
 ret i64 %v }
define i64 @p3c(%d3 %x) { %v = extractvalue %d3 %x, 2
 ret i64 %v }
define i64 @p4d(%d4 %x) { %v = extractvalue %d4 %x, 3
 ret i64 %v }
define %d3 @mk3() {
 %a = insertvalue %d3 undef, i64 11, 0
 %b = insertvalue %d3 %a, i64 22, 1
 %c = insertvalue %d3 %b, i64 33, 2
 ret %d3 %c
}
define i64 @pm0(%mix3 %x) { %v = extractvalue %mix3 %x, 0
 ret i64 %v }
define i64 @pm1(%mix3 %x) { %v = extractvalue %mix3 %x, 1
 %w = bitcast double %v to i64
 ret i64 %w }
define i64 @pm2(%mix3 %x) { %v = extractvalue %mix3 %x, 2
 ret i64 %v }
