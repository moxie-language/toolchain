target datalayout = "e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"
target triple = "x86_64-unknown-linux-musleabihf"

define internal {ptr, i64, i64} @"basic:bool.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:int8.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:int16.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:int32.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:int64.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:uint8.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:uint16.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:uint32.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:uint64.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:uintptr.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:float32.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:float64.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
define internal {ptr, i64, i64} @"basic:bytes.String$identity"(ptr %idp, ptr %idc) {
entry:
  %idr = load {ptr, i64, i64}, ptr %idp
  ret {ptr, i64, i64} %idr
}
; [emit] BEAppendUint16

define {ptr, i64, i64} @"internal/byteorder.BEAppendUint16"({ptr, i64, i64} %b, i16 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i16
  %t3 = alloca {ptr, i64, i64}
  %ap1 = alloca [2 x i8]
  %cb16 = alloca { {ptr, i64, i64}, i32 }
  %ss17 = alloca [64 x ptr]
  %cet18 = alloca {ptr, i64, i64}
  %dcb23 = alloca { {ptr, i64, i64}, i32 }
  %cds31 = alloca [64 x ptr]
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i16 zeroinitializer, ptr %t2
  store volatile i16 %v, ptr %t2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i16, ptr %t2
  %t6 = lshr i16 %t5, 8
  %t7 = trunc i16 %t6 to i8
  %t8 = load i16, ptr %t2
  %t9 = trunc i16 %t8 to i8
  %ap2 = getelementptr inbounds [2 x i8], ptr %ap1, i32 0, i32 0
  store volatile i8 %t7, ptr %ap2
  %ap3 = getelementptr inbounds [2 x i8], ptr %ap1, i32 0, i32 1
  store volatile i8 %t9, ptr %ap3
  %ap4 = extractvalue {ptr, i64, i64} %t4, 0
  %ap5 = extractvalue {ptr, i64, i64} %t4, 1
  %ap6 = extractvalue {ptr, i64, i64} %t4, 2
  %ap7 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ap8 = call {ptr, i64, i64} @runtime.slicePush(ptr %ap4, i64 %ap5, i64 %ap6, i64 2, i64 %ap7, ptr null)
  %ap9 = extractvalue {ptr, i64, i64} %ap8, 0
  %ap10 = extractvalue {ptr, i64, i64} %ap8, 1
  %ap11 = extractvalue {ptr, i64, i64} %ap8, 2
  %ap12 = getelementptr inbounds i8, ptr %ap9, i64 %ap5
  %ap13 = mul i64 2, %ap7
  call void @runtime.memmove(ptr %ap12, ptr %ap1, i64 %ap13, ptr null)
  %ap14 = insertvalue {ptr, i64, i64} undef, ptr %ap9, 0
  %ap15 = insertvalue {ptr, i64, i64} %ap14, i64 %ap10, 1
  %t10 = insertvalue {ptr, i64, i64} %ap15, i64 %ap11, 2
  store volatile {ptr, i64, i64} %t10, ptr %t1
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb16
  store volatile [64 x ptr] zeroinitializer, ptr %ss17
  call void @runtime.codecBufInit(ptr %cb16, ptr null)
  call void @runtime.codecSeenInit(ptr %ss17, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t10, ptr %cet18
  call void @runtime.codecEncodeValue(ptr %cb16, ptr %ss17, ptr %cet18, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl19 = load { {ptr, i64, i64}, i32 }, ptr %cb16
  %csd20 = extractvalue { {ptr, i64, i64}, i32 } %cbl19, 0
  %csp21 = extractvalue {ptr, i64, i64} %csd20, 1
  %cfn22 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb23, ptr null)
  %dcd24 = extractvalue {ptr, i64, i64} %csd20, 0
  %dcp25 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd24, 0
  %dcf26 = insertvalue {ptr, i64, i64} %dcp25, i64 %csp21, 1
  %dcg27 = insertvalue {ptr, i64, i64} %dcf26, i64 %csp21, 2
  %dbl28 = load { {ptr, i64, i64}, i32 }, ptr %dcb23
  %dci29 = insertvalue { {ptr, i64, i64}, i32 } %dbl28, {ptr, i64, i64} %dcg27, 0
  %dcj30 = insertvalue { {ptr, i64, i64}, i32 } %dci29, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj30, ptr %dcb23
  call void @runtime.codecDecodeSeenInit(ptr %cds31, ptr null)
  %cdv32 = call ptr @runtime.codecDecodeValue(ptr %dcb23, ptr %cds31, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl33 = load {ptr, i64, i64}, ptr %cdv32
  call void @runtime.ArenaRelease(ptr %cfn22, ptr null)
  ret {ptr, i64, i64} %cdl33
}
; [emit] BEAppendUint32

define {ptr, i64, i64} @"internal/byteorder.BEAppendUint32"({ptr, i64, i64} %b, i32 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca {ptr, i64, i64}
  %ap1 = alloca [4 x i8]
  %cb18 = alloca { {ptr, i64, i64}, i32 }
  %ss19 = alloca [64 x ptr]
  %cet20 = alloca {ptr, i64, i64}
  %dcb25 = alloca { {ptr, i64, i64}, i32 }
  %cds33 = alloca [64 x ptr]
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %v, ptr %t2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i32, ptr %t2
  %t6 = lshr i32 %t5, 24
  %t7 = trunc i32 %t6 to i8
  %t8 = load i32, ptr %t2
  %t9 = lshr i32 %t8, 16
  %t10 = trunc i32 %t9 to i8
  %t11 = load i32, ptr %t2
  %t12 = lshr i32 %t11, 8
  %t13 = trunc i32 %t12 to i8
  %t14 = load i32, ptr %t2
  %t15 = trunc i32 %t14 to i8
  %ap2 = getelementptr inbounds [4 x i8], ptr %ap1, i32 0, i32 0
  store volatile i8 %t7, ptr %ap2
  %ap3 = getelementptr inbounds [4 x i8], ptr %ap1, i32 0, i32 1
  store volatile i8 %t10, ptr %ap3
  %ap4 = getelementptr inbounds [4 x i8], ptr %ap1, i32 0, i32 2
  store volatile i8 %t13, ptr %ap4
  %ap5 = getelementptr inbounds [4 x i8], ptr %ap1, i32 0, i32 3
  store volatile i8 %t15, ptr %ap5
  %ap6 = extractvalue {ptr, i64, i64} %t4, 0
  %ap7 = extractvalue {ptr, i64, i64} %t4, 1
  %ap8 = extractvalue {ptr, i64, i64} %t4, 2
  %ap9 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ap10 = call {ptr, i64, i64} @runtime.slicePush(ptr %ap6, i64 %ap7, i64 %ap8, i64 4, i64 %ap9, ptr null)
  %ap11 = extractvalue {ptr, i64, i64} %ap10, 0
  %ap12 = extractvalue {ptr, i64, i64} %ap10, 1
  %ap13 = extractvalue {ptr, i64, i64} %ap10, 2
  %ap14 = getelementptr inbounds i8, ptr %ap11, i64 %ap7
  %ap15 = mul i64 4, %ap9
  call void @runtime.memmove(ptr %ap14, ptr %ap1, i64 %ap15, ptr null)
  %ap16 = insertvalue {ptr, i64, i64} undef, ptr %ap11, 0
  %ap17 = insertvalue {ptr, i64, i64} %ap16, i64 %ap12, 1
  %t16 = insertvalue {ptr, i64, i64} %ap17, i64 %ap13, 2
  store volatile {ptr, i64, i64} %t16, ptr %t1
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb18
  store volatile [64 x ptr] zeroinitializer, ptr %ss19
  call void @runtime.codecBufInit(ptr %cb18, ptr null)
  call void @runtime.codecSeenInit(ptr %ss19, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t16, ptr %cet20
  call void @runtime.codecEncodeValue(ptr %cb18, ptr %ss19, ptr %cet20, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl21 = load { {ptr, i64, i64}, i32 }, ptr %cb18
  %csd22 = extractvalue { {ptr, i64, i64}, i32 } %cbl21, 0
  %csp23 = extractvalue {ptr, i64, i64} %csd22, 1
  %cfn24 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb25, ptr null)
  %dcd26 = extractvalue {ptr, i64, i64} %csd22, 0
  %dcp27 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd26, 0
  %dcf28 = insertvalue {ptr, i64, i64} %dcp27, i64 %csp23, 1
  %dcg29 = insertvalue {ptr, i64, i64} %dcf28, i64 %csp23, 2
  %dbl30 = load { {ptr, i64, i64}, i32 }, ptr %dcb25
  %dci31 = insertvalue { {ptr, i64, i64}, i32 } %dbl30, {ptr, i64, i64} %dcg29, 0
  %dcj32 = insertvalue { {ptr, i64, i64}, i32 } %dci31, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj32, ptr %dcb25
  call void @runtime.codecDecodeSeenInit(ptr %cds33, ptr null)
  %cdv34 = call ptr @runtime.codecDecodeValue(ptr %dcb25, ptr %cds33, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl35 = load {ptr, i64, i64}, ptr %cdv34
  call void @runtime.ArenaRelease(ptr %cfn24, ptr null)
  ret {ptr, i64, i64} %cdl35
}
; [emit] BEAppendUint64

define {ptr, i64, i64} @"internal/byteorder.BEAppendUint64"({ptr, i64, i64} %b, i64 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i64
  %t3 = alloca {ptr, i64, i64}
  %ap1 = alloca [8 x i8]
  %cb22 = alloca { {ptr, i64, i64}, i32 }
  %ss23 = alloca [64 x ptr]
  %cet24 = alloca {ptr, i64, i64}
  %dcb29 = alloca { {ptr, i64, i64}, i32 }
  %cds37 = alloca [64 x ptr]
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i64 zeroinitializer, ptr %t2
  store volatile i64 %v, ptr %t2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i64, ptr %t2
  %t6 = lshr i64 %t5, 56
  %t7 = trunc i64 %t6 to i8
  %t8 = load i64, ptr %t2
  %t9 = lshr i64 %t8, 48
  %t10 = trunc i64 %t9 to i8
  %t11 = load i64, ptr %t2
  %t12 = lshr i64 %t11, 40
  %t13 = trunc i64 %t12 to i8
  %t14 = load i64, ptr %t2
  %t15 = lshr i64 %t14, 32
  %t16 = trunc i64 %t15 to i8
  %t17 = load i64, ptr %t2
  %t18 = lshr i64 %t17, 24
  %t19 = trunc i64 %t18 to i8
  %t20 = load i64, ptr %t2
  %t21 = lshr i64 %t20, 16
  %t22 = trunc i64 %t21 to i8
  %t23 = load i64, ptr %t2
  %t24 = lshr i64 %t23, 8
  %t25 = trunc i64 %t24 to i8
  %t26 = load i64, ptr %t2
  %t27 = trunc i64 %t26 to i8
  %ap2 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 0
  store volatile i8 %t7, ptr %ap2
  %ap3 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 1
  store volatile i8 %t10, ptr %ap3
  %ap4 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 2
  store volatile i8 %t13, ptr %ap4
  %ap5 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 3
  store volatile i8 %t16, ptr %ap5
  %ap6 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 4
  store volatile i8 %t19, ptr %ap6
  %ap7 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 5
  store volatile i8 %t22, ptr %ap7
  %ap8 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 6
  store volatile i8 %t25, ptr %ap8
  %ap9 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 7
  store volatile i8 %t27, ptr %ap9
  %ap10 = extractvalue {ptr, i64, i64} %t4, 0
  %ap11 = extractvalue {ptr, i64, i64} %t4, 1
  %ap12 = extractvalue {ptr, i64, i64} %t4, 2
  %ap13 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ap14 = call {ptr, i64, i64} @runtime.slicePush(ptr %ap10, i64 %ap11, i64 %ap12, i64 8, i64 %ap13, ptr null)
  %ap15 = extractvalue {ptr, i64, i64} %ap14, 0
  %ap16 = extractvalue {ptr, i64, i64} %ap14, 1
  %ap17 = extractvalue {ptr, i64, i64} %ap14, 2
  %ap18 = getelementptr inbounds i8, ptr %ap15, i64 %ap11
  %ap19 = mul i64 8, %ap13
  call void @runtime.memmove(ptr %ap18, ptr %ap1, i64 %ap19, ptr null)
  %ap20 = insertvalue {ptr, i64, i64} undef, ptr %ap15, 0
  %ap21 = insertvalue {ptr, i64, i64} %ap20, i64 %ap16, 1
  %t28 = insertvalue {ptr, i64, i64} %ap21, i64 %ap17, 2
  store volatile {ptr, i64, i64} %t28, ptr %t1
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb22
  store volatile [64 x ptr] zeroinitializer, ptr %ss23
  call void @runtime.codecBufInit(ptr %cb22, ptr null)
  call void @runtime.codecSeenInit(ptr %ss23, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t28, ptr %cet24
  call void @runtime.codecEncodeValue(ptr %cb22, ptr %ss23, ptr %cet24, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl25 = load { {ptr, i64, i64}, i32 }, ptr %cb22
  %csd26 = extractvalue { {ptr, i64, i64}, i32 } %cbl25, 0
  %csp27 = extractvalue {ptr, i64, i64} %csd26, 1
  %cfn28 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb29, ptr null)
  %dcd30 = extractvalue {ptr, i64, i64} %csd26, 0
  %dcp31 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd30, 0
  %dcf32 = insertvalue {ptr, i64, i64} %dcp31, i64 %csp27, 1
  %dcg33 = insertvalue {ptr, i64, i64} %dcf32, i64 %csp27, 2
  %dbl34 = load { {ptr, i64, i64}, i32 }, ptr %dcb29
  %dci35 = insertvalue { {ptr, i64, i64}, i32 } %dbl34, {ptr, i64, i64} %dcg33, 0
  %dcj36 = insertvalue { {ptr, i64, i64}, i32 } %dci35, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj36, ptr %dcb29
  call void @runtime.codecDecodeSeenInit(ptr %cds37, ptr null)
  %cdv38 = call ptr @runtime.codecDecodeValue(ptr %dcb29, ptr %cds37, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl39 = load {ptr, i64, i64}, ptr %cdv38
  call void @runtime.ArenaRelease(ptr %cfn28, ptr null)
  ret {ptr, i64, i64} %cdl39
}
; [emit] BEPutUint16

define void @"internal/byteorder.BEPutUint16"({ptr, i64, i64} %b, i16 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i16
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i16 zeroinitializer, ptr %t2
  store volatile i16 %v, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 1
  %t5 = load i8, ptr %t4
  %t6 = load i16, ptr %t2
  %t7 = lshr i16 %t6, 8
  %t8 = trunc i16 %t7 to i8
  %t9 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t9, 0
  %t10 = getelementptr inbounds i8, ptr %sp2, i32 0
  store volatile i8 %t8, ptr %t10
  %t11 = load i16, ptr %t2
  %t12 = trunc i16 %t11 to i8
  %t13 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t13, 0
  %t14 = getelementptr inbounds i8, ptr %sp3, i32 1
  store volatile i8 %t12, ptr %t14
  ret void
}
; [emit] BEPutUint16At

define void @"internal/byteorder.BEPutUint16At"({ptr, i64, i64} %b, i32 %off, i16 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i16
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i16 zeroinitializer, ptr %t3
  store volatile i16 %v, ptr %t3
  br label %b1
b1:
  %t4 = load i16, ptr %t3
  %t5 = lshr i16 %t4, 8
  %t6 = trunc i16 %t5 to i8
  %t7 = load {ptr, i64, i64}, ptr %t1
  %t8 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t7, 0
  %t9 = getelementptr inbounds i8, ptr %sp1, i32 %t8
  store volatile i8 %t6, ptr %t9
  %t10 = load i16, ptr %t3
  %t11 = trunc i16 %t10 to i8
  %t12 = load {ptr, i64, i64}, ptr %t1
  %t13 = load i32, ptr %t2
  %t14 = add i32 %t13, 1
  %sp2 = extractvalue {ptr, i64, i64} %t12, 0
  %t15 = getelementptr inbounds i8, ptr %sp2, i32 %t14
  store volatile i8 %t11, ptr %t15
  ret void
}
; [emit] BEPutUint32

define void @"internal/byteorder.BEPutUint32"({ptr, i64, i64} %b, i32 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %v, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 3
  %t5 = load i8, ptr %t4
  %t6 = load i32, ptr %t2
  %t7 = lshr i32 %t6, 24
  %t8 = trunc i32 %t7 to i8
  %t9 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t9, 0
  %t10 = getelementptr inbounds i8, ptr %sp2, i32 0
  store volatile i8 %t8, ptr %t10
  %t11 = load i32, ptr %t2
  %t12 = lshr i32 %t11, 16
  %t13 = trunc i32 %t12 to i8
  %t14 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t14, 0
  %t15 = getelementptr inbounds i8, ptr %sp3, i32 1
  store volatile i8 %t13, ptr %t15
  %t16 = load i32, ptr %t2
  %t17 = lshr i32 %t16, 8
  %t18 = trunc i32 %t17 to i8
  %t19 = load {ptr, i64, i64}, ptr %t1
  %sp4 = extractvalue {ptr, i64, i64} %t19, 0
  %t20 = getelementptr inbounds i8, ptr %sp4, i32 2
  store volatile i8 %t18, ptr %t20
  %t21 = load i32, ptr %t2
  %t22 = trunc i32 %t21 to i8
  %t23 = load {ptr, i64, i64}, ptr %t1
  %sp5 = extractvalue {ptr, i64, i64} %t23, 0
  %t24 = getelementptr inbounds i8, ptr %sp5, i32 3
  store volatile i8 %t22, ptr %t24
  ret void
}
; [emit] BEPutUint32At

define void @"internal/byteorder.BEPutUint32At"({ptr, i64, i64} %b, i32 %off, i32 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i32
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i32 zeroinitializer, ptr %t3
  store volatile i32 %v, ptr %t3
  br label %b1
b1:
  %t4 = load i32, ptr %t3
  %t5 = lshr i32 %t4, 24
  %t6 = trunc i32 %t5 to i8
  %t7 = load {ptr, i64, i64}, ptr %t1
  %t8 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t7, 0
  %t9 = getelementptr inbounds i8, ptr %sp1, i32 %t8
  store volatile i8 %t6, ptr %t9
  %t10 = load i32, ptr %t3
  %t11 = lshr i32 %t10, 16
  %t12 = trunc i32 %t11 to i8
  %t13 = load {ptr, i64, i64}, ptr %t1
  %t14 = load i32, ptr %t2
  %t15 = add i32 %t14, 1
  %sp2 = extractvalue {ptr, i64, i64} %t13, 0
  %t16 = getelementptr inbounds i8, ptr %sp2, i32 %t15
  store volatile i8 %t12, ptr %t16
  %t17 = load i32, ptr %t3
  %t18 = lshr i32 %t17, 8
  %t19 = trunc i32 %t18 to i8
  %t20 = load {ptr, i64, i64}, ptr %t1
  %t21 = load i32, ptr %t2
  %t22 = add i32 %t21, 2
  %sp3 = extractvalue {ptr, i64, i64} %t20, 0
  %t23 = getelementptr inbounds i8, ptr %sp3, i32 %t22
  store volatile i8 %t19, ptr %t23
  %t24 = load i32, ptr %t3
  %t25 = trunc i32 %t24 to i8
  %t26 = load {ptr, i64, i64}, ptr %t1
  %t27 = load i32, ptr %t2
  %t28 = add i32 %t27, 3
  %sp4 = extractvalue {ptr, i64, i64} %t26, 0
  %t29 = getelementptr inbounds i8, ptr %sp4, i32 %t28
  store volatile i8 %t25, ptr %t29
  ret void
}
; [emit] BEPutUint64

define void @"internal/byteorder.BEPutUint64"({ptr, i64, i64} %b, i64 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i64
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i64 zeroinitializer, ptr %t2
  store volatile i64 %v, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 7
  %t5 = load i8, ptr %t4
  %t6 = load i64, ptr %t2
  %t7 = lshr i64 %t6, 56
  %t8 = trunc i64 %t7 to i8
  %t9 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t9, 0
  %t10 = getelementptr inbounds i8, ptr %sp2, i32 0
  store volatile i8 %t8, ptr %t10
  %t11 = load i64, ptr %t2
  %t12 = lshr i64 %t11, 48
  %t13 = trunc i64 %t12 to i8
  %t14 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t14, 0
  %t15 = getelementptr inbounds i8, ptr %sp3, i32 1
  store volatile i8 %t13, ptr %t15
  %t16 = load i64, ptr %t2
  %t17 = lshr i64 %t16, 40
  %t18 = trunc i64 %t17 to i8
  %t19 = load {ptr, i64, i64}, ptr %t1
  %sp4 = extractvalue {ptr, i64, i64} %t19, 0
  %t20 = getelementptr inbounds i8, ptr %sp4, i32 2
  store volatile i8 %t18, ptr %t20
  %t21 = load i64, ptr %t2
  %t22 = lshr i64 %t21, 32
  %t23 = trunc i64 %t22 to i8
  %t24 = load {ptr, i64, i64}, ptr %t1
  %sp5 = extractvalue {ptr, i64, i64} %t24, 0
  %t25 = getelementptr inbounds i8, ptr %sp5, i32 3
  store volatile i8 %t23, ptr %t25
  %t26 = load i64, ptr %t2
  %t27 = lshr i64 %t26, 24
  %t28 = trunc i64 %t27 to i8
  %t29 = load {ptr, i64, i64}, ptr %t1
  %sp6 = extractvalue {ptr, i64, i64} %t29, 0
  %t30 = getelementptr inbounds i8, ptr %sp6, i32 4
  store volatile i8 %t28, ptr %t30
  %t31 = load i64, ptr %t2
  %t32 = lshr i64 %t31, 16
  %t33 = trunc i64 %t32 to i8
  %t34 = load {ptr, i64, i64}, ptr %t1
  %sp7 = extractvalue {ptr, i64, i64} %t34, 0
  %t35 = getelementptr inbounds i8, ptr %sp7, i32 5
  store volatile i8 %t33, ptr %t35
  %t36 = load i64, ptr %t2
  %t37 = lshr i64 %t36, 8
  %t38 = trunc i64 %t37 to i8
  %t39 = load {ptr, i64, i64}, ptr %t1
  %sp8 = extractvalue {ptr, i64, i64} %t39, 0
  %t40 = getelementptr inbounds i8, ptr %sp8, i32 6
  store volatile i8 %t38, ptr %t40
  %t41 = load i64, ptr %t2
  %t42 = trunc i64 %t41 to i8
  %t43 = load {ptr, i64, i64}, ptr %t1
  %sp9 = extractvalue {ptr, i64, i64} %t43, 0
  %t44 = getelementptr inbounds i8, ptr %sp9, i32 7
  store volatile i8 %t42, ptr %t44
  ret void
}
; [emit] BEPutUint64At

define void @"internal/byteorder.BEPutUint64At"({ptr, i64, i64} %b, i32 %off, i64 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i64
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i64 zeroinitializer, ptr %t3
  store volatile i64 %v, ptr %t3
  br label %b1
b1:
  %t4 = load i64, ptr %t3
  %t5 = lshr i64 %t4, 56
  %t6 = trunc i64 %t5 to i8
  %t7 = load {ptr, i64, i64}, ptr %t1
  %t8 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t7, 0
  %t9 = getelementptr inbounds i8, ptr %sp1, i32 %t8
  store volatile i8 %t6, ptr %t9
  %t10 = load i64, ptr %t3
  %t11 = lshr i64 %t10, 48
  %t12 = trunc i64 %t11 to i8
  %t13 = load {ptr, i64, i64}, ptr %t1
  %t14 = load i32, ptr %t2
  %t15 = add i32 %t14, 1
  %sp2 = extractvalue {ptr, i64, i64} %t13, 0
  %t16 = getelementptr inbounds i8, ptr %sp2, i32 %t15
  store volatile i8 %t12, ptr %t16
  %t17 = load i64, ptr %t3
  %t18 = lshr i64 %t17, 40
  %t19 = trunc i64 %t18 to i8
  %t20 = load {ptr, i64, i64}, ptr %t1
  %t21 = load i32, ptr %t2
  %t22 = add i32 %t21, 2
  %sp3 = extractvalue {ptr, i64, i64} %t20, 0
  %t23 = getelementptr inbounds i8, ptr %sp3, i32 %t22
  store volatile i8 %t19, ptr %t23
  %t24 = load i64, ptr %t3
  %t25 = lshr i64 %t24, 32
  %t26 = trunc i64 %t25 to i8
  %t27 = load {ptr, i64, i64}, ptr %t1
  %t28 = load i32, ptr %t2
  %t29 = add i32 %t28, 3
  %sp4 = extractvalue {ptr, i64, i64} %t27, 0
  %t30 = getelementptr inbounds i8, ptr %sp4, i32 %t29
  store volatile i8 %t26, ptr %t30
  %t31 = load i64, ptr %t3
  %t32 = lshr i64 %t31, 24
  %t33 = trunc i64 %t32 to i8
  %t34 = load {ptr, i64, i64}, ptr %t1
  %t35 = load i32, ptr %t2
  %t36 = add i32 %t35, 4
  %sp5 = extractvalue {ptr, i64, i64} %t34, 0
  %t37 = getelementptr inbounds i8, ptr %sp5, i32 %t36
  store volatile i8 %t33, ptr %t37
  %t38 = load i64, ptr %t3
  %t39 = lshr i64 %t38, 16
  %t40 = trunc i64 %t39 to i8
  %t41 = load {ptr, i64, i64}, ptr %t1
  %t42 = load i32, ptr %t2
  %t43 = add i32 %t42, 5
  %sp6 = extractvalue {ptr, i64, i64} %t41, 0
  %t44 = getelementptr inbounds i8, ptr %sp6, i32 %t43
  store volatile i8 %t40, ptr %t44
  %t45 = load i64, ptr %t3
  %t46 = lshr i64 %t45, 8
  %t47 = trunc i64 %t46 to i8
  %t48 = load {ptr, i64, i64}, ptr %t1
  %t49 = load i32, ptr %t2
  %t50 = add i32 %t49, 6
  %sp7 = extractvalue {ptr, i64, i64} %t48, 0
  %t51 = getelementptr inbounds i8, ptr %sp7, i32 %t50
  store volatile i8 %t47, ptr %t51
  %t52 = load i64, ptr %t3
  %t53 = trunc i64 %t52 to i8
  %t54 = load {ptr, i64, i64}, ptr %t1
  %t55 = load i32, ptr %t2
  %t56 = add i32 %t55, 7
  %sp8 = extractvalue {ptr, i64, i64} %t54, 0
  %t57 = getelementptr inbounds i8, ptr %sp8, i32 %t56
  store volatile i8 %t53, ptr %t57
  ret void
}
; [emit] BEUint16

define i16 @"internal/byteorder.BEUint16"({ptr, i64, i64} %b, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i16
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i16 zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 1
  %t5 = load i8, ptr %t4
  %t6 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t6, 0
  %t7 = getelementptr inbounds i8, ptr %sp2, i32 1
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i16
  %t10 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t10, 0
  %t11 = getelementptr inbounds i8, ptr %sp3, i32 0
  %t12 = load i8, ptr %t11
  %t13 = zext i8 %t12 to i16
  %t14 = shl i16 %t13, 8
  %t15 = or i16 %t9, %t14
  ret i16 %t15
}
; [emit] BEUint16At

define i16 @"internal/byteorder.BEUint16At"({ptr, i64, i64} %b, i32 %off, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i16
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i16 zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i32, ptr %t2
  %t6 = add i32 %t5, 1
  %sp1 = extractvalue {ptr, i64, i64} %t4, 0
  %t7 = getelementptr inbounds i8, ptr %sp1, i32 %t6
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i16
  %t10 = load {ptr, i64, i64}, ptr %t1
  %t11 = load i32, ptr %t2
  %sp2 = extractvalue {ptr, i64, i64} %t10, 0
  %t12 = getelementptr inbounds i8, ptr %sp2, i32 %t11
  %t13 = load i8, ptr %t12
  %t14 = zext i8 %t13 to i16
  %t15 = shl i16 %t14, 8
  %t16 = or i16 %t9, %t15
  ret i16 %t16
}
; [emit] BEUint32

define i32 @"internal/byteorder.BEUint32"({ptr, i64, i64} %b, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 3
  %t5 = load i8, ptr %t4
  %t6 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t6, 0
  %t7 = getelementptr inbounds i8, ptr %sp2, i32 3
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i32
  %t10 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t10, 0
  %t11 = getelementptr inbounds i8, ptr %sp3, i32 2
  %t12 = load i8, ptr %t11
  %t13 = zext i8 %t12 to i32
  %t14 = shl i32 %t13, 8
  %t15 = or i32 %t9, %t14
  %t16 = load {ptr, i64, i64}, ptr %t1
  %sp4 = extractvalue {ptr, i64, i64} %t16, 0
  %t17 = getelementptr inbounds i8, ptr %sp4, i32 1
  %t18 = load i8, ptr %t17
  %t19 = zext i8 %t18 to i32
  %t20 = shl i32 %t19, 16
  %t21 = or i32 %t15, %t20
  %t22 = load {ptr, i64, i64}, ptr %t1
  %sp5 = extractvalue {ptr, i64, i64} %t22, 0
  %t23 = getelementptr inbounds i8, ptr %sp5, i32 0
  %t24 = load i8, ptr %t23
  %t25 = zext i8 %t24 to i32
  %t26 = shl i32 %t25, 24
  %t27 = or i32 %t21, %t26
  ret i32 %t27
}
; [emit] BEUint32At

define i32 @"internal/byteorder.BEUint32At"({ptr, i64, i64} %b, i32 %off, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i32
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i32 zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i32, ptr %t2
  %t6 = add i32 %t5, 3
  %sp1 = extractvalue {ptr, i64, i64} %t4, 0
  %t7 = getelementptr inbounds i8, ptr %sp1, i32 %t6
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i32
  %t10 = load {ptr, i64, i64}, ptr %t1
  %t11 = load i32, ptr %t2
  %t12 = add i32 %t11, 2
  %sp2 = extractvalue {ptr, i64, i64} %t10, 0
  %t13 = getelementptr inbounds i8, ptr %sp2, i32 %t12
  %t14 = load i8, ptr %t13
  %t15 = zext i8 %t14 to i32
  %t16 = shl i32 %t15, 8
  %t17 = or i32 %t9, %t16
  %t18 = load {ptr, i64, i64}, ptr %t1
  %t19 = load i32, ptr %t2
  %t20 = add i32 %t19, 1
  %sp3 = extractvalue {ptr, i64, i64} %t18, 0
  %t21 = getelementptr inbounds i8, ptr %sp3, i32 %t20
  %t22 = load i8, ptr %t21
  %t23 = zext i8 %t22 to i32
  %t24 = shl i32 %t23, 16
  %t25 = or i32 %t17, %t24
  %t26 = load {ptr, i64, i64}, ptr %t1
  %t27 = load i32, ptr %t2
  %sp4 = extractvalue {ptr, i64, i64} %t26, 0
  %t28 = getelementptr inbounds i8, ptr %sp4, i32 %t27
  %t29 = load i8, ptr %t28
  %t30 = zext i8 %t29 to i32
  %t31 = shl i32 %t30, 24
  %t32 = or i32 %t25, %t31
  ret i32 %t32
}
; [emit] BEUint64

define i64 @"internal/byteorder.BEUint64"({ptr, i64, i64} %b, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i64
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i64 zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 7
  %t5 = load i8, ptr %t4
  %t6 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t6, 0
  %t7 = getelementptr inbounds i8, ptr %sp2, i32 7
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i64
  %t10 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t10, 0
  %t11 = getelementptr inbounds i8, ptr %sp3, i32 6
  %t12 = load i8, ptr %t11
  %t13 = zext i8 %t12 to i64
  %t14 = shl i64 %t13, 8
  %t15 = or i64 %t9, %t14
  %t16 = load {ptr, i64, i64}, ptr %t1
  %sp4 = extractvalue {ptr, i64, i64} %t16, 0
  %t17 = getelementptr inbounds i8, ptr %sp4, i32 5
  %t18 = load i8, ptr %t17
  %t19 = zext i8 %t18 to i64
  %t20 = shl i64 %t19, 16
  %t21 = or i64 %t15, %t20
  %t22 = load {ptr, i64, i64}, ptr %t1
  %sp5 = extractvalue {ptr, i64, i64} %t22, 0
  %t23 = getelementptr inbounds i8, ptr %sp5, i32 4
  %t24 = load i8, ptr %t23
  %t25 = zext i8 %t24 to i64
  %t26 = shl i64 %t25, 24
  %t27 = or i64 %t21, %t26
  %t28 = load {ptr, i64, i64}, ptr %t1
  %sp6 = extractvalue {ptr, i64, i64} %t28, 0
  %t29 = getelementptr inbounds i8, ptr %sp6, i32 3
  %t30 = load i8, ptr %t29
  %t31 = zext i8 %t30 to i64
  %t32 = shl i64 %t31, 32
  %t33 = or i64 %t27, %t32
  %t34 = load {ptr, i64, i64}, ptr %t1
  %sp7 = extractvalue {ptr, i64, i64} %t34, 0
  %t35 = getelementptr inbounds i8, ptr %sp7, i32 2
  %t36 = load i8, ptr %t35
  %t37 = zext i8 %t36 to i64
  %t38 = shl i64 %t37, 40
  %t39 = or i64 %t33, %t38
  %t40 = load {ptr, i64, i64}, ptr %t1
  %sp8 = extractvalue {ptr, i64, i64} %t40, 0
  %t41 = getelementptr inbounds i8, ptr %sp8, i32 1
  %t42 = load i8, ptr %t41
  %t43 = zext i8 %t42 to i64
  %t44 = shl i64 %t43, 48
  %t45 = or i64 %t39, %t44
  %t46 = load {ptr, i64, i64}, ptr %t1
  %sp9 = extractvalue {ptr, i64, i64} %t46, 0
  %t47 = getelementptr inbounds i8, ptr %sp9, i32 0
  %t48 = load i8, ptr %t47
  %t49 = zext i8 %t48 to i64
  %t50 = shl i64 %t49, 56
  %t51 = or i64 %t45, %t50
  ret i64 %t51
}
; [emit] BEUint64At

define i64 @"internal/byteorder.BEUint64At"({ptr, i64, i64} %b, i32 %off, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i64
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i64 zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i32, ptr %t2
  %t6 = add i32 %t5, 7
  %sp1 = extractvalue {ptr, i64, i64} %t4, 0
  %t7 = getelementptr inbounds i8, ptr %sp1, i32 %t6
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i64
  %t10 = load {ptr, i64, i64}, ptr %t1
  %t11 = load i32, ptr %t2
  %t12 = add i32 %t11, 6
  %sp2 = extractvalue {ptr, i64, i64} %t10, 0
  %t13 = getelementptr inbounds i8, ptr %sp2, i32 %t12
  %t14 = load i8, ptr %t13
  %t15 = zext i8 %t14 to i64
  %t16 = shl i64 %t15, 8
  %t17 = or i64 %t9, %t16
  %t18 = load {ptr, i64, i64}, ptr %t1
  %t19 = load i32, ptr %t2
  %t20 = add i32 %t19, 5
  %sp3 = extractvalue {ptr, i64, i64} %t18, 0
  %t21 = getelementptr inbounds i8, ptr %sp3, i32 %t20
  %t22 = load i8, ptr %t21
  %t23 = zext i8 %t22 to i64
  %t24 = shl i64 %t23, 16
  %t25 = or i64 %t17, %t24
  %t26 = load {ptr, i64, i64}, ptr %t1
  %t27 = load i32, ptr %t2
  %t28 = add i32 %t27, 4
  %sp4 = extractvalue {ptr, i64, i64} %t26, 0
  %t29 = getelementptr inbounds i8, ptr %sp4, i32 %t28
  %t30 = load i8, ptr %t29
  %t31 = zext i8 %t30 to i64
  %t32 = shl i64 %t31, 24
  %t33 = or i64 %t25, %t32
  %t34 = load {ptr, i64, i64}, ptr %t1
  %t35 = load i32, ptr %t2
  %t36 = add i32 %t35, 3
  %sp5 = extractvalue {ptr, i64, i64} %t34, 0
  %t37 = getelementptr inbounds i8, ptr %sp5, i32 %t36
  %t38 = load i8, ptr %t37
  %t39 = zext i8 %t38 to i64
  %t40 = shl i64 %t39, 32
  %t41 = or i64 %t33, %t40
  %t42 = load {ptr, i64, i64}, ptr %t1
  %t43 = load i32, ptr %t2
  %t44 = add i32 %t43, 2
  %sp6 = extractvalue {ptr, i64, i64} %t42, 0
  %t45 = getelementptr inbounds i8, ptr %sp6, i32 %t44
  %t46 = load i8, ptr %t45
  %t47 = zext i8 %t46 to i64
  %t48 = shl i64 %t47, 40
  %t49 = or i64 %t41, %t48
  %t50 = load {ptr, i64, i64}, ptr %t1
  %t51 = load i32, ptr %t2
  %t52 = add i32 %t51, 1
  %sp7 = extractvalue {ptr, i64, i64} %t50, 0
  %t53 = getelementptr inbounds i8, ptr %sp7, i32 %t52
  %t54 = load i8, ptr %t53
  %t55 = zext i8 %t54 to i64
  %t56 = shl i64 %t55, 48
  %t57 = or i64 %t49, %t56
  %t58 = load {ptr, i64, i64}, ptr %t1
  %t59 = load i32, ptr %t2
  %sp8 = extractvalue {ptr, i64, i64} %t58, 0
  %t60 = getelementptr inbounds i8, ptr %sp8, i32 %t59
  %t61 = load i8, ptr %t60
  %t62 = zext i8 %t61 to i64
  %t63 = shl i64 %t62, 56
  %t64 = or i64 %t57, %t63
  ret i64 %t64
}
; [emit] LEAppendUint16

define {ptr, i64, i64} @"internal/byteorder.LEAppendUint16"({ptr, i64, i64} %b, i16 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i16
  %t3 = alloca {ptr, i64, i64}
  %ap1 = alloca [2 x i8]
  %cb16 = alloca { {ptr, i64, i64}, i32 }
  %ss17 = alloca [64 x ptr]
  %cet18 = alloca {ptr, i64, i64}
  %dcb23 = alloca { {ptr, i64, i64}, i32 }
  %cds31 = alloca [64 x ptr]
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i16 zeroinitializer, ptr %t2
  store volatile i16 %v, ptr %t2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i16, ptr %t2
  %t6 = trunc i16 %t5 to i8
  %t7 = load i16, ptr %t2
  %t8 = lshr i16 %t7, 8
  %t9 = trunc i16 %t8 to i8
  %ap2 = getelementptr inbounds [2 x i8], ptr %ap1, i32 0, i32 0
  store volatile i8 %t6, ptr %ap2
  %ap3 = getelementptr inbounds [2 x i8], ptr %ap1, i32 0, i32 1
  store volatile i8 %t9, ptr %ap3
  %ap4 = extractvalue {ptr, i64, i64} %t4, 0
  %ap5 = extractvalue {ptr, i64, i64} %t4, 1
  %ap6 = extractvalue {ptr, i64, i64} %t4, 2
  %ap7 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ap8 = call {ptr, i64, i64} @runtime.slicePush(ptr %ap4, i64 %ap5, i64 %ap6, i64 2, i64 %ap7, ptr null)
  %ap9 = extractvalue {ptr, i64, i64} %ap8, 0
  %ap10 = extractvalue {ptr, i64, i64} %ap8, 1
  %ap11 = extractvalue {ptr, i64, i64} %ap8, 2
  %ap12 = getelementptr inbounds i8, ptr %ap9, i64 %ap5
  %ap13 = mul i64 2, %ap7
  call void @runtime.memmove(ptr %ap12, ptr %ap1, i64 %ap13, ptr null)
  %ap14 = insertvalue {ptr, i64, i64} undef, ptr %ap9, 0
  %ap15 = insertvalue {ptr, i64, i64} %ap14, i64 %ap10, 1
  %t10 = insertvalue {ptr, i64, i64} %ap15, i64 %ap11, 2
  store volatile {ptr, i64, i64} %t10, ptr %t1
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb16
  store volatile [64 x ptr] zeroinitializer, ptr %ss17
  call void @runtime.codecBufInit(ptr %cb16, ptr null)
  call void @runtime.codecSeenInit(ptr %ss17, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t10, ptr %cet18
  call void @runtime.codecEncodeValue(ptr %cb16, ptr %ss17, ptr %cet18, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl19 = load { {ptr, i64, i64}, i32 }, ptr %cb16
  %csd20 = extractvalue { {ptr, i64, i64}, i32 } %cbl19, 0
  %csp21 = extractvalue {ptr, i64, i64} %csd20, 1
  %cfn22 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb23, ptr null)
  %dcd24 = extractvalue {ptr, i64, i64} %csd20, 0
  %dcp25 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd24, 0
  %dcf26 = insertvalue {ptr, i64, i64} %dcp25, i64 %csp21, 1
  %dcg27 = insertvalue {ptr, i64, i64} %dcf26, i64 %csp21, 2
  %dbl28 = load { {ptr, i64, i64}, i32 }, ptr %dcb23
  %dci29 = insertvalue { {ptr, i64, i64}, i32 } %dbl28, {ptr, i64, i64} %dcg27, 0
  %dcj30 = insertvalue { {ptr, i64, i64}, i32 } %dci29, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj30, ptr %dcb23
  call void @runtime.codecDecodeSeenInit(ptr %cds31, ptr null)
  %cdv32 = call ptr @runtime.codecDecodeValue(ptr %dcb23, ptr %cds31, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl33 = load {ptr, i64, i64}, ptr %cdv32
  call void @runtime.ArenaRelease(ptr %cfn22, ptr null)
  ret {ptr, i64, i64} %cdl33
}
; [emit] LEAppendUint32

define {ptr, i64, i64} @"internal/byteorder.LEAppendUint32"({ptr, i64, i64} %b, i32 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca {ptr, i64, i64}
  %ap1 = alloca [4 x i8]
  %cb18 = alloca { {ptr, i64, i64}, i32 }
  %ss19 = alloca [64 x ptr]
  %cet20 = alloca {ptr, i64, i64}
  %dcb25 = alloca { {ptr, i64, i64}, i32 }
  %cds33 = alloca [64 x ptr]
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %v, ptr %t2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i32, ptr %t2
  %t6 = trunc i32 %t5 to i8
  %t7 = load i32, ptr %t2
  %t8 = lshr i32 %t7, 8
  %t9 = trunc i32 %t8 to i8
  %t10 = load i32, ptr %t2
  %t11 = lshr i32 %t10, 16
  %t12 = trunc i32 %t11 to i8
  %t13 = load i32, ptr %t2
  %t14 = lshr i32 %t13, 24
  %t15 = trunc i32 %t14 to i8
  %ap2 = getelementptr inbounds [4 x i8], ptr %ap1, i32 0, i32 0
  store volatile i8 %t6, ptr %ap2
  %ap3 = getelementptr inbounds [4 x i8], ptr %ap1, i32 0, i32 1
  store volatile i8 %t9, ptr %ap3
  %ap4 = getelementptr inbounds [4 x i8], ptr %ap1, i32 0, i32 2
  store volatile i8 %t12, ptr %ap4
  %ap5 = getelementptr inbounds [4 x i8], ptr %ap1, i32 0, i32 3
  store volatile i8 %t15, ptr %ap5
  %ap6 = extractvalue {ptr, i64, i64} %t4, 0
  %ap7 = extractvalue {ptr, i64, i64} %t4, 1
  %ap8 = extractvalue {ptr, i64, i64} %t4, 2
  %ap9 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ap10 = call {ptr, i64, i64} @runtime.slicePush(ptr %ap6, i64 %ap7, i64 %ap8, i64 4, i64 %ap9, ptr null)
  %ap11 = extractvalue {ptr, i64, i64} %ap10, 0
  %ap12 = extractvalue {ptr, i64, i64} %ap10, 1
  %ap13 = extractvalue {ptr, i64, i64} %ap10, 2
  %ap14 = getelementptr inbounds i8, ptr %ap11, i64 %ap7
  %ap15 = mul i64 4, %ap9
  call void @runtime.memmove(ptr %ap14, ptr %ap1, i64 %ap15, ptr null)
  %ap16 = insertvalue {ptr, i64, i64} undef, ptr %ap11, 0
  %ap17 = insertvalue {ptr, i64, i64} %ap16, i64 %ap12, 1
  %t16 = insertvalue {ptr, i64, i64} %ap17, i64 %ap13, 2
  store volatile {ptr, i64, i64} %t16, ptr %t1
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb18
  store volatile [64 x ptr] zeroinitializer, ptr %ss19
  call void @runtime.codecBufInit(ptr %cb18, ptr null)
  call void @runtime.codecSeenInit(ptr %ss19, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t16, ptr %cet20
  call void @runtime.codecEncodeValue(ptr %cb18, ptr %ss19, ptr %cet20, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl21 = load { {ptr, i64, i64}, i32 }, ptr %cb18
  %csd22 = extractvalue { {ptr, i64, i64}, i32 } %cbl21, 0
  %csp23 = extractvalue {ptr, i64, i64} %csd22, 1
  %cfn24 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb25, ptr null)
  %dcd26 = extractvalue {ptr, i64, i64} %csd22, 0
  %dcp27 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd26, 0
  %dcf28 = insertvalue {ptr, i64, i64} %dcp27, i64 %csp23, 1
  %dcg29 = insertvalue {ptr, i64, i64} %dcf28, i64 %csp23, 2
  %dbl30 = load { {ptr, i64, i64}, i32 }, ptr %dcb25
  %dci31 = insertvalue { {ptr, i64, i64}, i32 } %dbl30, {ptr, i64, i64} %dcg29, 0
  %dcj32 = insertvalue { {ptr, i64, i64}, i32 } %dci31, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj32, ptr %dcb25
  call void @runtime.codecDecodeSeenInit(ptr %cds33, ptr null)
  %cdv34 = call ptr @runtime.codecDecodeValue(ptr %dcb25, ptr %cds33, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl35 = load {ptr, i64, i64}, ptr %cdv34
  call void @runtime.ArenaRelease(ptr %cfn24, ptr null)
  ret {ptr, i64, i64} %cdl35
}
; [emit] LEAppendUint64

define {ptr, i64, i64} @"internal/byteorder.LEAppendUint64"({ptr, i64, i64} %b, i64 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i64
  %t3 = alloca {ptr, i64, i64}
  %ap1 = alloca [8 x i8]
  %cb22 = alloca { {ptr, i64, i64}, i32 }
  %ss23 = alloca [64 x ptr]
  %cet24 = alloca {ptr, i64, i64}
  %dcb29 = alloca { {ptr, i64, i64}, i32 }
  %cds37 = alloca [64 x ptr]
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i64 zeroinitializer, ptr %t2
  store volatile i64 %v, ptr %t2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i64, ptr %t2
  %t6 = trunc i64 %t5 to i8
  %t7 = load i64, ptr %t2
  %t8 = lshr i64 %t7, 8
  %t9 = trunc i64 %t8 to i8
  %t10 = load i64, ptr %t2
  %t11 = lshr i64 %t10, 16
  %t12 = trunc i64 %t11 to i8
  %t13 = load i64, ptr %t2
  %t14 = lshr i64 %t13, 24
  %t15 = trunc i64 %t14 to i8
  %t16 = load i64, ptr %t2
  %t17 = lshr i64 %t16, 32
  %t18 = trunc i64 %t17 to i8
  %t19 = load i64, ptr %t2
  %t20 = lshr i64 %t19, 40
  %t21 = trunc i64 %t20 to i8
  %t22 = load i64, ptr %t2
  %t23 = lshr i64 %t22, 48
  %t24 = trunc i64 %t23 to i8
  %t25 = load i64, ptr %t2
  %t26 = lshr i64 %t25, 56
  %t27 = trunc i64 %t26 to i8
  %ap2 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 0
  store volatile i8 %t6, ptr %ap2
  %ap3 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 1
  store volatile i8 %t9, ptr %ap3
  %ap4 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 2
  store volatile i8 %t12, ptr %ap4
  %ap5 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 3
  store volatile i8 %t15, ptr %ap5
  %ap6 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 4
  store volatile i8 %t18, ptr %ap6
  %ap7 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 5
  store volatile i8 %t21, ptr %ap7
  %ap8 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 6
  store volatile i8 %t24, ptr %ap8
  %ap9 = getelementptr inbounds [8 x i8], ptr %ap1, i32 0, i32 7
  store volatile i8 %t27, ptr %ap9
  %ap10 = extractvalue {ptr, i64, i64} %t4, 0
  %ap11 = extractvalue {ptr, i64, i64} %t4, 1
  %ap12 = extractvalue {ptr, i64, i64} %t4, 2
  %ap13 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ap14 = call {ptr, i64, i64} @runtime.slicePush(ptr %ap10, i64 %ap11, i64 %ap12, i64 8, i64 %ap13, ptr null)
  %ap15 = extractvalue {ptr, i64, i64} %ap14, 0
  %ap16 = extractvalue {ptr, i64, i64} %ap14, 1
  %ap17 = extractvalue {ptr, i64, i64} %ap14, 2
  %ap18 = getelementptr inbounds i8, ptr %ap15, i64 %ap11
  %ap19 = mul i64 8, %ap13
  call void @runtime.memmove(ptr %ap18, ptr %ap1, i64 %ap19, ptr null)
  %ap20 = insertvalue {ptr, i64, i64} undef, ptr %ap15, 0
  %ap21 = insertvalue {ptr, i64, i64} %ap20, i64 %ap16, 1
  %t28 = insertvalue {ptr, i64, i64} %ap21, i64 %ap17, 2
  store volatile {ptr, i64, i64} %t28, ptr %t1
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb22
  store volatile [64 x ptr] zeroinitializer, ptr %ss23
  call void @runtime.codecBufInit(ptr %cb22, ptr null)
  call void @runtime.codecSeenInit(ptr %ss23, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t28, ptr %cet24
  call void @runtime.codecEncodeValue(ptr %cb22, ptr %ss23, ptr %cet24, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl25 = load { {ptr, i64, i64}, i32 }, ptr %cb22
  %csd26 = extractvalue { {ptr, i64, i64}, i32 } %cbl25, 0
  %csp27 = extractvalue {ptr, i64, i64} %csd26, 1
  %cfn28 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb29, ptr null)
  %dcd30 = extractvalue {ptr, i64, i64} %csd26, 0
  %dcp31 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd30, 0
  %dcf32 = insertvalue {ptr, i64, i64} %dcp31, i64 %csp27, 1
  %dcg33 = insertvalue {ptr, i64, i64} %dcf32, i64 %csp27, 2
  %dbl34 = load { {ptr, i64, i64}, i32 }, ptr %dcb29
  %dci35 = insertvalue { {ptr, i64, i64}, i32 } %dbl34, {ptr, i64, i64} %dcg33, 0
  %dcj36 = insertvalue { {ptr, i64, i64}, i32 } %dci35, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj36, ptr %dcb29
  call void @runtime.codecDecodeSeenInit(ptr %cds37, ptr null)
  %cdv38 = call ptr @runtime.codecDecodeValue(ptr %dcb29, ptr %cds37, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl39 = load {ptr, i64, i64}, ptr %cdv38
  call void @runtime.ArenaRelease(ptr %cfn28, ptr null)
  ret {ptr, i64, i64} %cdl39
}
; [emit] LEPutUint16

define void @"internal/byteorder.LEPutUint16"({ptr, i64, i64} %b, i16 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i16
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i16 zeroinitializer, ptr %t2
  store volatile i16 %v, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 1
  %t5 = load i8, ptr %t4
  %t6 = load i16, ptr %t2
  %t7 = trunc i16 %t6 to i8
  %t8 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t8, 0
  %t9 = getelementptr inbounds i8, ptr %sp2, i32 0
  store volatile i8 %t7, ptr %t9
  %t10 = load i16, ptr %t2
  %t11 = lshr i16 %t10, 8
  %t12 = trunc i16 %t11 to i8
  %t13 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t13, 0
  %t14 = getelementptr inbounds i8, ptr %sp3, i32 1
  store volatile i8 %t12, ptr %t14
  ret void
}
; [emit] LEPutUint16At

define void @"internal/byteorder.LEPutUint16At"({ptr, i64, i64} %b, i32 %off, i16 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i16
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i16 zeroinitializer, ptr %t3
  store volatile i16 %v, ptr %t3
  br label %b1
b1:
  %t4 = load i16, ptr %t3
  %t5 = trunc i16 %t4 to i8
  %t6 = load {ptr, i64, i64}, ptr %t1
  %t7 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t6, 0
  %t8 = getelementptr inbounds i8, ptr %sp1, i32 %t7
  store volatile i8 %t5, ptr %t8
  %t9 = load i16, ptr %t3
  %t10 = lshr i16 %t9, 8
  %t11 = trunc i16 %t10 to i8
  %t12 = load {ptr, i64, i64}, ptr %t1
  %t13 = load i32, ptr %t2
  %t14 = add i32 %t13, 1
  %sp2 = extractvalue {ptr, i64, i64} %t12, 0
  %t15 = getelementptr inbounds i8, ptr %sp2, i32 %t14
  store volatile i8 %t11, ptr %t15
  ret void
}
; [emit] LEPutUint32

define void @"internal/byteorder.LEPutUint32"({ptr, i64, i64} %b, i32 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %v, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 3
  %t5 = load i8, ptr %t4
  %t6 = load i32, ptr %t2
  %t7 = trunc i32 %t6 to i8
  %t8 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t8, 0
  %t9 = getelementptr inbounds i8, ptr %sp2, i32 0
  store volatile i8 %t7, ptr %t9
  %t10 = load i32, ptr %t2
  %t11 = lshr i32 %t10, 8
  %t12 = trunc i32 %t11 to i8
  %t13 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t13, 0
  %t14 = getelementptr inbounds i8, ptr %sp3, i32 1
  store volatile i8 %t12, ptr %t14
  %t15 = load i32, ptr %t2
  %t16 = lshr i32 %t15, 16
  %t17 = trunc i32 %t16 to i8
  %t18 = load {ptr, i64, i64}, ptr %t1
  %sp4 = extractvalue {ptr, i64, i64} %t18, 0
  %t19 = getelementptr inbounds i8, ptr %sp4, i32 2
  store volatile i8 %t17, ptr %t19
  %t20 = load i32, ptr %t2
  %t21 = lshr i32 %t20, 24
  %t22 = trunc i32 %t21 to i8
  %t23 = load {ptr, i64, i64}, ptr %t1
  %sp5 = extractvalue {ptr, i64, i64} %t23, 0
  %t24 = getelementptr inbounds i8, ptr %sp5, i32 3
  store volatile i8 %t22, ptr %t24
  ret void
}
; [emit] LEPutUint32At

define void @"internal/byteorder.LEPutUint32At"({ptr, i64, i64} %b, i32 %off, i32 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i32
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i32 zeroinitializer, ptr %t3
  store volatile i32 %v, ptr %t3
  br label %b1
b1:
  %t4 = load i32, ptr %t3
  %t5 = trunc i32 %t4 to i8
  %t6 = load {ptr, i64, i64}, ptr %t1
  %t7 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t6, 0
  %t8 = getelementptr inbounds i8, ptr %sp1, i32 %t7
  store volatile i8 %t5, ptr %t8
  %t9 = load i32, ptr %t3
  %t10 = lshr i32 %t9, 8
  %t11 = trunc i32 %t10 to i8
  %t12 = load {ptr, i64, i64}, ptr %t1
  %t13 = load i32, ptr %t2
  %t14 = add i32 %t13, 1
  %sp2 = extractvalue {ptr, i64, i64} %t12, 0
  %t15 = getelementptr inbounds i8, ptr %sp2, i32 %t14
  store volatile i8 %t11, ptr %t15
  %t16 = load i32, ptr %t3
  %t17 = lshr i32 %t16, 16
  %t18 = trunc i32 %t17 to i8
  %t19 = load {ptr, i64, i64}, ptr %t1
  %t20 = load i32, ptr %t2
  %t21 = add i32 %t20, 2
  %sp3 = extractvalue {ptr, i64, i64} %t19, 0
  %t22 = getelementptr inbounds i8, ptr %sp3, i32 %t21
  store volatile i8 %t18, ptr %t22
  %t23 = load i32, ptr %t3
  %t24 = lshr i32 %t23, 24
  %t25 = trunc i32 %t24 to i8
  %t26 = load {ptr, i64, i64}, ptr %t1
  %t27 = load i32, ptr %t2
  %t28 = add i32 %t27, 3
  %sp4 = extractvalue {ptr, i64, i64} %t26, 0
  %t29 = getelementptr inbounds i8, ptr %sp4, i32 %t28
  store volatile i8 %t25, ptr %t29
  ret void
}
; [emit] LEPutUint64

define void @"internal/byteorder.LEPutUint64"({ptr, i64, i64} %b, i64 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i64
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i64 zeroinitializer, ptr %t2
  store volatile i64 %v, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 7
  %t5 = load i8, ptr %t4
  %t6 = load i64, ptr %t2
  %t7 = trunc i64 %t6 to i8
  %t8 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t8, 0
  %t9 = getelementptr inbounds i8, ptr %sp2, i32 0
  store volatile i8 %t7, ptr %t9
  %t10 = load i64, ptr %t2
  %t11 = lshr i64 %t10, 8
  %t12 = trunc i64 %t11 to i8
  %t13 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t13, 0
  %t14 = getelementptr inbounds i8, ptr %sp3, i32 1
  store volatile i8 %t12, ptr %t14
  %t15 = load i64, ptr %t2
  %t16 = lshr i64 %t15, 16
  %t17 = trunc i64 %t16 to i8
  %t18 = load {ptr, i64, i64}, ptr %t1
  %sp4 = extractvalue {ptr, i64, i64} %t18, 0
  %t19 = getelementptr inbounds i8, ptr %sp4, i32 2
  store volatile i8 %t17, ptr %t19
  %t20 = load i64, ptr %t2
  %t21 = lshr i64 %t20, 24
  %t22 = trunc i64 %t21 to i8
  %t23 = load {ptr, i64, i64}, ptr %t1
  %sp5 = extractvalue {ptr, i64, i64} %t23, 0
  %t24 = getelementptr inbounds i8, ptr %sp5, i32 3
  store volatile i8 %t22, ptr %t24
  %t25 = load i64, ptr %t2
  %t26 = lshr i64 %t25, 32
  %t27 = trunc i64 %t26 to i8
  %t28 = load {ptr, i64, i64}, ptr %t1
  %sp6 = extractvalue {ptr, i64, i64} %t28, 0
  %t29 = getelementptr inbounds i8, ptr %sp6, i32 4
  store volatile i8 %t27, ptr %t29
  %t30 = load i64, ptr %t2
  %t31 = lshr i64 %t30, 40
  %t32 = trunc i64 %t31 to i8
  %t33 = load {ptr, i64, i64}, ptr %t1
  %sp7 = extractvalue {ptr, i64, i64} %t33, 0
  %t34 = getelementptr inbounds i8, ptr %sp7, i32 5
  store volatile i8 %t32, ptr %t34
  %t35 = load i64, ptr %t2
  %t36 = lshr i64 %t35, 48
  %t37 = trunc i64 %t36 to i8
  %t38 = load {ptr, i64, i64}, ptr %t1
  %sp8 = extractvalue {ptr, i64, i64} %t38, 0
  %t39 = getelementptr inbounds i8, ptr %sp8, i32 6
  store volatile i8 %t37, ptr %t39
  %t40 = load i64, ptr %t2
  %t41 = lshr i64 %t40, 56
  %t42 = trunc i64 %t41 to i8
  %t43 = load {ptr, i64, i64}, ptr %t1
  %sp9 = extractvalue {ptr, i64, i64} %t43, 0
  %t44 = getelementptr inbounds i8, ptr %sp9, i32 7
  store volatile i8 %t42, ptr %t44
  ret void
}
; [emit] LEPutUint64At

define void @"internal/byteorder.LEPutUint64At"({ptr, i64, i64} %b, i32 %off, i64 %v, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i64
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i64 zeroinitializer, ptr %t3
  store volatile i64 %v, ptr %t3
  br label %b1
b1:
  %t4 = load i64, ptr %t3
  %t5 = trunc i64 %t4 to i8
  %t6 = load {ptr, i64, i64}, ptr %t1
  %t7 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t6, 0
  %t8 = getelementptr inbounds i8, ptr %sp1, i32 %t7
  store volatile i8 %t5, ptr %t8
  %t9 = load i64, ptr %t3
  %t10 = lshr i64 %t9, 8
  %t11 = trunc i64 %t10 to i8
  %t12 = load {ptr, i64, i64}, ptr %t1
  %t13 = load i32, ptr %t2
  %t14 = add i32 %t13, 1
  %sp2 = extractvalue {ptr, i64, i64} %t12, 0
  %t15 = getelementptr inbounds i8, ptr %sp2, i32 %t14
  store volatile i8 %t11, ptr %t15
  %t16 = load i64, ptr %t3
  %t17 = lshr i64 %t16, 16
  %t18 = trunc i64 %t17 to i8
  %t19 = load {ptr, i64, i64}, ptr %t1
  %t20 = load i32, ptr %t2
  %t21 = add i32 %t20, 2
  %sp3 = extractvalue {ptr, i64, i64} %t19, 0
  %t22 = getelementptr inbounds i8, ptr %sp3, i32 %t21
  store volatile i8 %t18, ptr %t22
  %t23 = load i64, ptr %t3
  %t24 = lshr i64 %t23, 24
  %t25 = trunc i64 %t24 to i8
  %t26 = load {ptr, i64, i64}, ptr %t1
  %t27 = load i32, ptr %t2
  %t28 = add i32 %t27, 3
  %sp4 = extractvalue {ptr, i64, i64} %t26, 0
  %t29 = getelementptr inbounds i8, ptr %sp4, i32 %t28
  store volatile i8 %t25, ptr %t29
  %t30 = load i64, ptr %t3
  %t31 = lshr i64 %t30, 32
  %t32 = trunc i64 %t31 to i8
  %t33 = load {ptr, i64, i64}, ptr %t1
  %t34 = load i32, ptr %t2
  %t35 = add i32 %t34, 4
  %sp5 = extractvalue {ptr, i64, i64} %t33, 0
  %t36 = getelementptr inbounds i8, ptr %sp5, i32 %t35
  store volatile i8 %t32, ptr %t36
  %t37 = load i64, ptr %t3
  %t38 = lshr i64 %t37, 40
  %t39 = trunc i64 %t38 to i8
  %t40 = load {ptr, i64, i64}, ptr %t1
  %t41 = load i32, ptr %t2
  %t42 = add i32 %t41, 5
  %sp6 = extractvalue {ptr, i64, i64} %t40, 0
  %t43 = getelementptr inbounds i8, ptr %sp6, i32 %t42
  store volatile i8 %t39, ptr %t43
  %t44 = load i64, ptr %t3
  %t45 = lshr i64 %t44, 48
  %t46 = trunc i64 %t45 to i8
  %t47 = load {ptr, i64, i64}, ptr %t1
  %t48 = load i32, ptr %t2
  %t49 = add i32 %t48, 6
  %sp7 = extractvalue {ptr, i64, i64} %t47, 0
  %t50 = getelementptr inbounds i8, ptr %sp7, i32 %t49
  store volatile i8 %t46, ptr %t50
  %t51 = load i64, ptr %t3
  %t52 = lshr i64 %t51, 56
  %t53 = trunc i64 %t52 to i8
  %t54 = load {ptr, i64, i64}, ptr %t1
  %t55 = load i32, ptr %t2
  %t56 = add i32 %t55, 7
  %sp8 = extractvalue {ptr, i64, i64} %t54, 0
  %t57 = getelementptr inbounds i8, ptr %sp8, i32 %t56
  store volatile i8 %t53, ptr %t57
  ret void
}
; [emit] LEUint16

define i16 @"internal/byteorder.LEUint16"({ptr, i64, i64} %b, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i16
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i16 zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 1
  %t5 = load i8, ptr %t4
  %t6 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t6, 0
  %t7 = getelementptr inbounds i8, ptr %sp2, i32 0
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i16
  %t10 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t10, 0
  %t11 = getelementptr inbounds i8, ptr %sp3, i32 1
  %t12 = load i8, ptr %t11
  %t13 = zext i8 %t12 to i16
  %t14 = shl i16 %t13, 8
  %t15 = or i16 %t9, %t14
  ret i16 %t15
}
; [emit] LEUint16At

define i16 @"internal/byteorder.LEUint16At"({ptr, i64, i64} %b, i32 %off, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i16
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i16 zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t4, 0
  %t6 = getelementptr inbounds i8, ptr %sp1, i32 %t5
  %t7 = load i8, ptr %t6
  %t8 = zext i8 %t7 to i16
  %t9 = load {ptr, i64, i64}, ptr %t1
  %t10 = load i32, ptr %t2
  %t11 = add i32 %t10, 1
  %sp2 = extractvalue {ptr, i64, i64} %t9, 0
  %t12 = getelementptr inbounds i8, ptr %sp2, i32 %t11
  %t13 = load i8, ptr %t12
  %t14 = zext i8 %t13 to i16
  %t15 = shl i16 %t14, 8
  %t16 = or i16 %t8, %t15
  ret i16 %t16
}
; [emit] LEUint32

define i32 @"internal/byteorder.LEUint32"({ptr, i64, i64} %b, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 3
  %t5 = load i8, ptr %t4
  %t6 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t6, 0
  %t7 = getelementptr inbounds i8, ptr %sp2, i32 0
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i32
  %t10 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t10, 0
  %t11 = getelementptr inbounds i8, ptr %sp3, i32 1
  %t12 = load i8, ptr %t11
  %t13 = zext i8 %t12 to i32
  %t14 = shl i32 %t13, 8
  %t15 = or i32 %t9, %t14
  %t16 = load {ptr, i64, i64}, ptr %t1
  %sp4 = extractvalue {ptr, i64, i64} %t16, 0
  %t17 = getelementptr inbounds i8, ptr %sp4, i32 2
  %t18 = load i8, ptr %t17
  %t19 = zext i8 %t18 to i32
  %t20 = shl i32 %t19, 16
  %t21 = or i32 %t15, %t20
  %t22 = load {ptr, i64, i64}, ptr %t1
  %sp5 = extractvalue {ptr, i64, i64} %t22, 0
  %t23 = getelementptr inbounds i8, ptr %sp5, i32 3
  %t24 = load i8, ptr %t23
  %t25 = zext i8 %t24 to i32
  %t26 = shl i32 %t25, 24
  %t27 = or i32 %t21, %t26
  ret i32 %t27
}
; [emit] LEUint32At

define i32 @"internal/byteorder.LEUint32At"({ptr, i64, i64} %b, i32 %off, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i32
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i32 zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t4, 0
  %t6 = getelementptr inbounds i8, ptr %sp1, i32 %t5
  %t7 = load i8, ptr %t6
  %t8 = zext i8 %t7 to i32
  %t9 = load {ptr, i64, i64}, ptr %t1
  %t10 = load i32, ptr %t2
  %t11 = add i32 %t10, 1
  %sp2 = extractvalue {ptr, i64, i64} %t9, 0
  %t12 = getelementptr inbounds i8, ptr %sp2, i32 %t11
  %t13 = load i8, ptr %t12
  %t14 = zext i8 %t13 to i32
  %t15 = shl i32 %t14, 8
  %t16 = or i32 %t8, %t15
  %t17 = load {ptr, i64, i64}, ptr %t1
  %t18 = load i32, ptr %t2
  %t19 = add i32 %t18, 2
  %sp3 = extractvalue {ptr, i64, i64} %t17, 0
  %t20 = getelementptr inbounds i8, ptr %sp3, i32 %t19
  %t21 = load i8, ptr %t20
  %t22 = zext i8 %t21 to i32
  %t23 = shl i32 %t22, 16
  %t24 = or i32 %t16, %t23
  %t25 = load {ptr, i64, i64}, ptr %t1
  %t26 = load i32, ptr %t2
  %t27 = add i32 %t26, 3
  %sp4 = extractvalue {ptr, i64, i64} %t25, 0
  %t28 = getelementptr inbounds i8, ptr %sp4, i32 %t27
  %t29 = load i8, ptr %t28
  %t30 = zext i8 %t29 to i32
  %t31 = shl i32 %t30, 24
  %t32 = or i32 %t24, %t31
  ret i32 %t32
}
; [emit] LEUint64

define i64 @"internal/byteorder.LEUint64"({ptr, i64, i64} %b, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i64
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i64 zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load {ptr, i64, i64}, ptr %t1
  %sp1 = extractvalue {ptr, i64, i64} %t3, 0
  %t4 = getelementptr inbounds i8, ptr %sp1, i32 7
  %t5 = load i8, ptr %t4
  %t6 = load {ptr, i64, i64}, ptr %t1
  %sp2 = extractvalue {ptr, i64, i64} %t6, 0
  %t7 = getelementptr inbounds i8, ptr %sp2, i32 0
  %t8 = load i8, ptr %t7
  %t9 = zext i8 %t8 to i64
  %t10 = load {ptr, i64, i64}, ptr %t1
  %sp3 = extractvalue {ptr, i64, i64} %t10, 0
  %t11 = getelementptr inbounds i8, ptr %sp3, i32 1
  %t12 = load i8, ptr %t11
  %t13 = zext i8 %t12 to i64
  %t14 = shl i64 %t13, 8
  %t15 = or i64 %t9, %t14
  %t16 = load {ptr, i64, i64}, ptr %t1
  %sp4 = extractvalue {ptr, i64, i64} %t16, 0
  %t17 = getelementptr inbounds i8, ptr %sp4, i32 2
  %t18 = load i8, ptr %t17
  %t19 = zext i8 %t18 to i64
  %t20 = shl i64 %t19, 16
  %t21 = or i64 %t15, %t20
  %t22 = load {ptr, i64, i64}, ptr %t1
  %sp5 = extractvalue {ptr, i64, i64} %t22, 0
  %t23 = getelementptr inbounds i8, ptr %sp5, i32 3
  %t24 = load i8, ptr %t23
  %t25 = zext i8 %t24 to i64
  %t26 = shl i64 %t25, 24
  %t27 = or i64 %t21, %t26
  %t28 = load {ptr, i64, i64}, ptr %t1
  %sp6 = extractvalue {ptr, i64, i64} %t28, 0
  %t29 = getelementptr inbounds i8, ptr %sp6, i32 4
  %t30 = load i8, ptr %t29
  %t31 = zext i8 %t30 to i64
  %t32 = shl i64 %t31, 32
  %t33 = or i64 %t27, %t32
  %t34 = load {ptr, i64, i64}, ptr %t1
  %sp7 = extractvalue {ptr, i64, i64} %t34, 0
  %t35 = getelementptr inbounds i8, ptr %sp7, i32 5
  %t36 = load i8, ptr %t35
  %t37 = zext i8 %t36 to i64
  %t38 = shl i64 %t37, 40
  %t39 = or i64 %t33, %t38
  %t40 = load {ptr, i64, i64}, ptr %t1
  %sp8 = extractvalue {ptr, i64, i64} %t40, 0
  %t41 = getelementptr inbounds i8, ptr %sp8, i32 6
  %t42 = load i8, ptr %t41
  %t43 = zext i8 %t42 to i64
  %t44 = shl i64 %t43, 48
  %t45 = or i64 %t39, %t44
  %t46 = load {ptr, i64, i64}, ptr %t1
  %sp9 = extractvalue {ptr, i64, i64} %t46, 0
  %t47 = getelementptr inbounds i8, ptr %sp9, i32 7
  %t48 = load i8, ptr %t47
  %t49 = zext i8 %t48 to i64
  %t50 = shl i64 %t49, 56
  %t51 = or i64 %t45, %t50
  ret i64 %t51
}
; [emit] LEUint64At

define i64 @"internal/byteorder.LEUint64At"({ptr, i64, i64} %b, i32 %off, ptr %_ctx) {
_entry:
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca i64
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %b, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %off, ptr %t2
  store volatile i64 zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %t5 = load i32, ptr %t2
  %sp1 = extractvalue {ptr, i64, i64} %t4, 0
  %t6 = getelementptr inbounds i8, ptr %sp1, i32 %t5
  %t7 = load i8, ptr %t6
  %t8 = zext i8 %t7 to i64
  %t9 = load {ptr, i64, i64}, ptr %t1
  %t10 = load i32, ptr %t2
  %t11 = add i32 %t10, 1
  %sp2 = extractvalue {ptr, i64, i64} %t9, 0
  %t12 = getelementptr inbounds i8, ptr %sp2, i32 %t11
  %t13 = load i8, ptr %t12
  %t14 = zext i8 %t13 to i64
  %t15 = shl i64 %t14, 8
  %t16 = or i64 %t8, %t15
  %t17 = load {ptr, i64, i64}, ptr %t1
  %t18 = load i32, ptr %t2
  %t19 = add i32 %t18, 2
  %sp3 = extractvalue {ptr, i64, i64} %t17, 0
  %t20 = getelementptr inbounds i8, ptr %sp3, i32 %t19
  %t21 = load i8, ptr %t20
  %t22 = zext i8 %t21 to i64
  %t23 = shl i64 %t22, 16
  %t24 = or i64 %t16, %t23
  %t25 = load {ptr, i64, i64}, ptr %t1
  %t26 = load i32, ptr %t2
  %t27 = add i32 %t26, 3
  %sp4 = extractvalue {ptr, i64, i64} %t25, 0
  %t28 = getelementptr inbounds i8, ptr %sp4, i32 %t27
  %t29 = load i8, ptr %t28
  %t30 = zext i8 %t29 to i64
  %t31 = shl i64 %t30, 24
  %t32 = or i64 %t24, %t31
  %t33 = load {ptr, i64, i64}, ptr %t1
  %t34 = load i32, ptr %t2
  %t35 = add i32 %t34, 4
  %sp5 = extractvalue {ptr, i64, i64} %t33, 0
  %t36 = getelementptr inbounds i8, ptr %sp5, i32 %t35
  %t37 = load i8, ptr %t36
  %t38 = zext i8 %t37 to i64
  %t39 = shl i64 %t38, 32
  %t40 = or i64 %t32, %t39
  %t41 = load {ptr, i64, i64}, ptr %t1
  %t42 = load i32, ptr %t2
  %t43 = add i32 %t42, 5
  %sp6 = extractvalue {ptr, i64, i64} %t41, 0
  %t44 = getelementptr inbounds i8, ptr %sp6, i32 %t43
  %t45 = load i8, ptr %t44
  %t46 = zext i8 %t45 to i64
  %t47 = shl i64 %t46, 40
  %t48 = or i64 %t40, %t47
  %t49 = load {ptr, i64, i64}, ptr %t1
  %t50 = load i32, ptr %t2
  %t51 = add i32 %t50, 6
  %sp7 = extractvalue {ptr, i64, i64} %t49, 0
  %t52 = getelementptr inbounds i8, ptr %sp7, i32 %t51
  %t53 = load i8, ptr %t52
  %t54 = zext i8 %t53 to i64
  %t55 = shl i64 %t54, 48
  %t56 = or i64 %t48, %t55
  %t57 = load {ptr, i64, i64}, ptr %t1
  %t58 = load i32, ptr %t2
  %t59 = add i32 %t58, 7
  %sp8 = extractvalue {ptr, i64, i64} %t57, 0
  %t60 = getelementptr inbounds i8, ptr %sp8, i32 %t59
  %t61 = load i8, ptr %t60
  %t62 = zext i8 %t61 to i64
  %t63 = shl i64 %t62, 56
  %t64 = or i64 %t56, %t63
  ret i64 %t64
}

define void @"internal/byteorder.main"(ptr %_ctx) {
_entry:
  ret void
}

declare void @runtime.ArenaRelease(ptr, ptr)
declare ptr @runtime.FnArenaPop(ptr)
declare ptr @runtime.FnArenaPush(i64, ptr)
declare void @runtime.codecBufInit(ptr, ptr)
declare void @runtime.codecDecodeSeenInit(ptr, ptr)
declare ptr @runtime.codecDecodeValue(ptr, ptr, ptr, ptr)
declare void @runtime.codecEncodeValue(ptr, ptr, ptr, ptr, ptr)
declare void @runtime.codecSeenInit(ptr, ptr)
declare void @runtime.codecSetRetTransient(i1, ptr)
declare void @runtime.memmove(ptr, ptr, i64, ptr)
declare {ptr, i64, i64} @runtime.slicePush(ptr, i64, i64, i64, i64, ptr)
%runtime.structField = type { ptr, ptr }
@"reflect/types.type:pointer:basic:bool" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:bool" }, align 8
@"reflect/types.type:basic:bool" = linkonce_odr constant { i8, ptr } { i8 65, ptr @"reflect/types.type:pointer:basic:bool" }, align 8
@"reflect/types.type:basic:byte" = linkonce_odr constant { i8, ptr } { i8 0, ptr null }, align 8
@"reflect/types.type:pointer:basic:bytes" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:bytes" }, align 8
@"reflect/types.type:basic:bytes" = linkonce_odr constant { i8, ptr } { i8 81, ptr @"reflect/types.type:pointer:basic:bytes" }, align 8
@"reflect/types.type:pointer:basic:float32" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:float32" }, align 8
@"reflect/types.type:basic:float32" = linkonce_odr constant { i8, ptr } { i8 77, ptr @"reflect/types.type:pointer:basic:float32" }, align 8
@"reflect/types.type:pointer:basic:float64" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:float64" }, align 8
@"reflect/types.type:basic:float64" = linkonce_odr constant { i8, ptr } { i8 78, ptr @"reflect/types.type:pointer:basic:float64" }, align 8
@"reflect/types.type:pointer:basic:int16" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:int16" }, align 8
@"reflect/types.type:basic:int16" = linkonce_odr constant { i8, ptr } { i8 68, ptr @"reflect/types.type:pointer:basic:int16" }, align 8
@"reflect/types.type:pointer:basic:int32" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:int32" }, align 8
@"reflect/types.type:basic:int32" = linkonce_odr constant { i8, ptr } { i8 69, ptr @"reflect/types.type:pointer:basic:int32" }, align 8
@"reflect/types.type:pointer:basic:int64" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:int64" }, align 8
@"reflect/types.type:basic:int64" = linkonce_odr constant { i8, ptr } { i8 70, ptr @"reflect/types.type:pointer:basic:int64" }, align 8
@"reflect/types.type:pointer:basic:int8" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:int8" }, align 8
@"reflect/types.type:basic:int8" = linkonce_odr constant { i8, ptr } { i8 67, ptr @"reflect/types.type:pointer:basic:int8" }, align 8
@"reflect/types.type:basic:rune" = linkonce_odr constant { i8, ptr } { i8 0, ptr null }, align 8
@"reflect/types.type:basic:string" = linkonce_odr constant { i8, ptr } { i8 0, ptr null }, align 8
@"reflect/types.type:pointer:basic:uint16" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:uint16" }, align 8
@"reflect/types.type:basic:uint16" = linkonce_odr constant { i8, ptr } { i8 73, ptr @"reflect/types.type:pointer:basic:uint16" }, align 8
@"reflect/types.type:pointer:basic:uint32" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:uint32" }, align 8
@"reflect/types.type:basic:uint32" = linkonce_odr constant { i8, ptr } { i8 74, ptr @"reflect/types.type:pointer:basic:uint32" }, align 8
@"reflect/types.type:pointer:basic:uint64" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:uint64" }, align 8
@"reflect/types.type:basic:uint64" = linkonce_odr constant { i8, ptr } { i8 75, ptr @"reflect/types.type:pointer:basic:uint64" }, align 8
@"reflect/types.type:pointer:basic:uint8" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:uint8" }, align 8
@"reflect/types.type:basic:uint8" = linkonce_odr constant { i8, ptr } { i8 72, ptr @"reflect/types.type:pointer:basic:uint8" }, align 8
@"reflect/types.type:pointer:basic:uintptr" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:uintptr" }, align 8
@"reflect/types.type:basic:uintptr" = linkonce_odr constant { i8, ptr } { i8 76, ptr @"reflect/types.type:pointer:basic:uintptr" }, align 8
@"reflect/types.type.pkgpath.empty" = private constant [1 x i8] c"\00", align 1
@"reflect/types.type:pointer:named:byte" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:named:byte" }, align 8
@"reflect/types.type:named:byte" = linkonce_odr constant { i8, i16, ptr, ptr, ptr, [6 x i8] } { i8 104, i16 0, ptr @"reflect/types.type:pointer:named:byte", ptr @"reflect/types.type:basic:uint8", ptr @"reflect/types.type.pkgpath.empty", [6 x i8] c".byte\00" }, align 8
@"reflect/types.type:basic:invalid" = linkonce_odr constant { i8, ptr } { i8 0, ptr null }, align 8
@"reflect/types.type:pointer:basic:invalid" = linkonce_odr constant { i8, i16, ptr } { i8 85, i16 0, ptr @"reflect/types.type:basic:invalid" }, align 8
