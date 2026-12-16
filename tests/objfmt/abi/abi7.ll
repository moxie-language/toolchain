target triple = "x86_64-unknown-linux-musleabihf"
%b8 = type { i8, i8, i8, i8, i8, i8, i8, i8, i8, i8 }
%h8 = type { i16, i16, i16, i16, i16, i16, i16, i16 }
%w8 = type { i32, i32, i32, i32, i32, i32, i32, i32 }
define i64 @b8l(%b8 %x) { %v = extractvalue %b8 %x, 7
 %w = zext i8 %v to i64
 ret i64 %w }
define i64 @b9l(%b8 %x) { %v = extractvalue %b8 %x, 8
 %w = zext i8 %v to i64
 ret i64 %w }
define i64 @h8l(%h8 %x) { %v = extractvalue %h8 %x, 7
 %w = zext i16 %v to i64
 ret i64 %w }
define i64 @w8l(%w8 %x) { %v = extractvalue %w8 %x, 7
 %w = zext i32 %v to i64
 ret i64 %w }
