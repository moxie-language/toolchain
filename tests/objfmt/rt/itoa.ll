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
; [emit] Itoa

define {ptr, i64, i64} @"internal/itoa.Itoa"(i32 %val, ptr %_ctx) {
_entry:
  %t1 = alloca i32
  %t2 = alloca {ptr, i64, i64}
  %cb13 = alloca { {ptr, i64, i64}, i32 }
  %ss14 = alloca [64 x ptr]
  %cet15 = alloca {ptr, i64, i64}
  %dcb20 = alloca { {ptr, i64, i64}, i32 }
  %cds28 = alloca [64 x ptr]
  %cb31 = alloca { {ptr, i64, i64}, i32 }
  %ss32 = alloca [64 x ptr]
  %cet33 = alloca {ptr, i64, i64}
  %dcb38 = alloca { {ptr, i64, i64}, i32 }
  %cds46 = alloca [64 x ptr]
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile i32 zeroinitializer, ptr %t1
  store volatile i32 %val, ptr %t1
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load i32, ptr %t1
  %t4 = icmp slt i32 %t3, 0
  br i1 %t4, label %b2, label %b3
b2:
  %t5 = load i32, ptr %t1
  %t6 = sub i32 0, %t5
  %t8 = call {ptr, i64, i64} @"internal/itoa.Uitoa"(i32 %t6, ptr null)
  %cc1 = extractvalue {ptr, i64, i64} { ptr @.str.0, i64 1, i64 1 }, 0
  %cc2 = extractvalue {ptr, i64, i64} { ptr @.str.0, i64 1, i64 1 }, 1
  %cc3 = extractvalue {ptr, i64, i64} { ptr @.str.0, i64 1, i64 1 }, 2
  %cc4 = extractvalue {ptr, i64, i64} %t8, 0
  %cc5 = extractvalue {ptr, i64, i64} %t8, 1
  %cc6 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %cc7 = call {ptr, i64, i64} @runtime.sliceConcat(ptr %cc1, ptr %cc4, i64 %cc2, i64 %cc5, i64 %cc3, i64 %cc6, ptr null)
  %cc8 = extractvalue {ptr, i64, i64} %cc7, 0
  %cc9 = extractvalue {ptr, i64, i64} %cc7, 1
  %cc10 = extractvalue {ptr, i64, i64} %cc7, 2
  %cc11 = insertvalue {ptr, i64, i64} undef, ptr %cc8, 0
  %cc12 = insertvalue {ptr, i64, i64} %cc11, i64 %cc9, 1
  %t9 = insertvalue {ptr, i64, i64} %cc12, i64 %cc10, 2
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb13
  store volatile [64 x ptr] zeroinitializer, ptr %ss14
  call void @runtime.codecBufInit(ptr %cb13, ptr null)
  call void @runtime.codecSeenInit(ptr %ss14, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t9, ptr %cet15
  call void @runtime.codecEncodeValue(ptr %cb13, ptr %ss14, ptr %cet15, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl16 = load { {ptr, i64, i64}, i32 }, ptr %cb13
  %csd17 = extractvalue { {ptr, i64, i64}, i32 } %cbl16, 0
  %csp18 = extractvalue {ptr, i64, i64} %csd17, 1
  %cfn19 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb20, ptr null)
  %dcd21 = extractvalue {ptr, i64, i64} %csd17, 0
  %dcp22 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd21, 0
  %dcf23 = insertvalue {ptr, i64, i64} %dcp22, i64 %csp18, 1
  %dcg24 = insertvalue {ptr, i64, i64} %dcf23, i64 %csp18, 2
  %dbl25 = load { {ptr, i64, i64}, i32 }, ptr %dcb20
  %dci26 = insertvalue { {ptr, i64, i64}, i32 } %dbl25, {ptr, i64, i64} %dcg24, 0
  %dcj27 = insertvalue { {ptr, i64, i64}, i32 } %dci26, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj27, ptr %dcb20
  call void @runtime.codecDecodeSeenInit(ptr %cds28, ptr null)
  %cdv29 = call ptr @runtime.codecDecodeValue(ptr %dcb20, ptr %cds28, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl30 = load {ptr, i64, i64}, ptr %cdv29
  call void @runtime.ArenaRelease(ptr %cfn19, ptr null)
  ret {ptr, i64, i64} %cdl30
b3:
  %t10 = load i32, ptr %t1
  %t12 = call {ptr, i64, i64} @"internal/itoa.Uitoa"(i32 %t10, ptr null)
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb31
  store volatile [64 x ptr] zeroinitializer, ptr %ss32
  call void @runtime.codecBufInit(ptr %cb31, ptr null)
  call void @runtime.codecSeenInit(ptr %ss32, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t12, ptr %cet33
  call void @runtime.codecEncodeValue(ptr %cb31, ptr %ss32, ptr %cet33, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl34 = load { {ptr, i64, i64}, i32 }, ptr %cb31
  %csd35 = extractvalue { {ptr, i64, i64}, i32 } %cbl34, 0
  %csp36 = extractvalue {ptr, i64, i64} %csd35, 1
  %cfn37 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb38, ptr null)
  %dcd39 = extractvalue {ptr, i64, i64} %csd35, 0
  %dcp40 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd39, 0
  %dcf41 = insertvalue {ptr, i64, i64} %dcp40, i64 %csp36, 1
  %dcg42 = insertvalue {ptr, i64, i64} %dcf41, i64 %csp36, 2
  %dbl43 = load { {ptr, i64, i64}, i32 }, ptr %dcb38
  %dci44 = insertvalue { {ptr, i64, i64}, i32 } %dbl43, {ptr, i64, i64} %dcg42, 0
  %dcj45 = insertvalue { {ptr, i64, i64}, i32 } %dci44, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj45, ptr %dcb38
  call void @runtime.codecDecodeSeenInit(ptr %cds46, ptr null)
  %cdv47 = call ptr @runtime.codecDecodeValue(ptr %dcb38, ptr %cds46, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl48 = load {ptr, i64, i64}, ptr %cdv47
  call void @runtime.ArenaRelease(ptr %cfn37, ptr null)
  ret {ptr, i64, i64} %cdl48
}
; [emit] Uitoa

define {ptr, i64, i64} @"internal/itoa.Uitoa"(i32 %val, ptr %_ctx) {
_entry:
  %t10 = alloca i32
  %t6 = alloca {ptr, i64, i64}
  %t1 = alloca i32
  %t2 = alloca {ptr, i64, i64}
  %cb1 = alloca { {ptr, i64, i64}, i32 }
  %ss2 = alloca [64 x ptr]
  %cet3 = alloca {ptr, i64, i64}
  %dcb8 = alloca { {ptr, i64, i64}, i32 }
  %cds16 = alloca [64 x ptr]
  %t15 = alloca i32
  %t37 = alloca {ptr, i64, i64}
  %cb72 = alloca { {ptr, i64, i64}, i32 }
  %ss73 = alloca [64 x ptr]
  %cet74 = alloca {ptr, i64, i64}
  %dcb79 = alloca { {ptr, i64, i64}, i32 }
  %cds87 = alloca [64 x ptr]
  store volatile i32 zeroinitializer, ptr %t10
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t6
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile i32 zeroinitializer, ptr %t1
  store volatile i32 %val, ptr %t1
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load i32, ptr %t1
  %t4 = icmp eq i32 %t3, 0
  br i1 %t4, label %b2, label %b3
b2:
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb1
  store volatile [64 x ptr] zeroinitializer, ptr %ss2
  call void @runtime.codecBufInit(ptr %cb1, ptr null)
  call void @runtime.codecSeenInit(ptr %ss2, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} { ptr @.str.1, i64 1, i64 1 }, ptr %cet3
  call void @runtime.codecEncodeValue(ptr %cb1, ptr %ss2, ptr %cet3, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl4 = load { {ptr, i64, i64}, i32 }, ptr %cb1
  %csd5 = extractvalue { {ptr, i64, i64}, i32 } %cbl4, 0
  %csp6 = extractvalue {ptr, i64, i64} %csd5, 1
  %cfn7 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb8, ptr null)
  %dcd9 = extractvalue {ptr, i64, i64} %csd5, 0
  %dcp10 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd9, 0
  %dcf11 = insertvalue {ptr, i64, i64} %dcp10, i64 %csp6, 1
  %dcg12 = insertvalue {ptr, i64, i64} %dcf11, i64 %csp6, 2
  %dbl13 = load { {ptr, i64, i64}, i32 }, ptr %dcb8
  %dci14 = insertvalue { {ptr, i64, i64}, i32 } %dbl13, {ptr, i64, i64} %dcg12, 0
  %dcj15 = insertvalue { {ptr, i64, i64}, i32 } %dci14, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj15, ptr %dcb8
  call void @runtime.codecDecodeSeenInit(ptr %cds16, ptr null)
  %cdv17 = call ptr @runtime.codecDecodeValue(ptr %dcb8, ptr %cds16, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl18 = load {ptr, i64, i64}, ptr %cdv17
  call void @runtime.ArenaRelease(ptr %cfn7, ptr null)
  ret {ptr, i64, i64} %cdl18
b3:
  %sx19 = sext i32 20 to i64
  %ms20 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ms21 = mul i64 %ms20, %sx19
  %ms22 = call ptr @runtime.alloc(i64 %ms21, ptr null, ptr null)
  %ms23 = insertvalue {ptr, i64, i64} undef, ptr %ms22, 0
  %ms24 = insertvalue {ptr, i64, i64} %ms23, i64 %sx19, 1
  %t5 = insertvalue {ptr, i64, i64} %ms24, i64 %sx19, 2
  store volatile {ptr, i64, i64} %t5, ptr %t6
  %t7 = load {ptr, i64, i64}, ptr %t6
  %bl25 = extractvalue {ptr, i64, i64} %t7, 1
  %t8 = trunc i64 %bl25 to i32
  %t9 = sub i32 %t8, 1
  store volatile i32 %t9, ptr %t10
  br label %b4
b4:
  %t11 = load i32, ptr %t1
  %t12 = icmp uge i32 %t11, 10
  br i1 %t12, label %b5, label %b7
b5:
  %t13 = load i32, ptr %t1
  %t14 = udiv i32 %t13, 10
  store volatile i32 zeroinitializer, ptr %t15
  store volatile i32 %t14, ptr %t15
  %t16 = load i32, ptr %t1
  %t17 = add i32 48, %t16
  %t18 = load i32, ptr %t15
  %t19 = mul i32 %t18, 10
  %t20 = sub i32 %t17, %t19
  %t21 = trunc i32 %t20 to i8
  %t22 = load {ptr, i64, i64}, ptr %t6
  %t23 = load i32, ptr %t10
  %sp26 = extractvalue {ptr, i64, i64} %t22, 0
  %t24 = getelementptr inbounds i8, ptr %sp26, i32 %t23
  store volatile i8 %t21, ptr %t24
  %t25 = load i32, ptr %t10
  %t26 = sub i32 %t25, 1
  store volatile i32 %t26, ptr %t10
  %t27 = load i32, ptr %t15
  store volatile i32 %t27, ptr %t1
  br label %b6
b6:
  br label %b4
b7:
  %t28 = load i32, ptr %t1
  %t29 = add i32 48, %t28
  %t30 = trunc i32 %t29 to i8
  %t31 = load {ptr, i64, i64}, ptr %t6
  %t32 = load i32, ptr %t10
  %sp27 = extractvalue {ptr, i64, i64} %t31, 0
  %t33 = getelementptr inbounds i8, ptr %sp27, i32 %t32
  store volatile i8 %t30, ptr %t33
  %t34 = load i32, ptr %t10
  %t35 = sub i32 20, %t34
  %sx28 = sext i32 0 to i64
  %sx29 = sext i32 %t35 to i64
  %ms30 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ms31 = mul i64 %ms30, %sx29
  %ms32 = call ptr @runtime.alloc(i64 %ms31, ptr null, ptr null)
  %ms33 = insertvalue {ptr, i64, i64} undef, ptr %ms32, 0
  %ms34 = insertvalue {ptr, i64, i64} %ms33, i64 %sx28, 1
  %t36 = insertvalue {ptr, i64, i64} %ms34, i64 %sx29, 2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t37
  store volatile {ptr, i64, i64} %t36, ptr %t37
  %t38 = load {ptr, i64, i64}, ptr %t37
  %t39 = load {ptr, i64, i64}, ptr %t6
  %t40 = load i32, ptr %t10
  %sl35 = extractvalue {ptr, i64, i64} %t39, 0
  %sl36 = extractvalue {ptr, i64, i64} %t39, 1
  %37 = extractvalue {ptr, i64, i64} %t39, 2
  %sl38 = sext i32 %t40 to i64
  %sl39 = sub i64 %sl36, %sl38
  %sl40 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %sl41 = mul i64 %sl38, %sl40
  %sl42 = getelementptr inbounds i8, ptr %sl35, i64 %sl41
  %sl43 = sub i64 %37, %sl38
  %sl44 = insertvalue {ptr, i64, i64} undef, ptr %sl42, 0
  %sl45 = insertvalue {ptr, i64, i64} %sl44, i64 %sl39, 1
  %t41 = insertvalue {ptr, i64, i64} %sl45, i64 %sl43, 2
  %bl46 = extractvalue {ptr, i64, i64} %t41, 1
  %t42 = trunc i64 %bl46 to i32
  %t43 = call {ptr, i64, i64} @"internal/itoa.moxielang.dev_pkg_mxutil.Ensure__byte"({ptr, i64, i64} %t38, i32 %t42, ptr null)
  store volatile {ptr, i64, i64} %t43, ptr %t37
  %t44 = load {ptr, i64, i64}, ptr %t37
  %t45 = load {ptr, i64, i64}, ptr %t6
  %t46 = load i32, ptr %t10
  %sl47 = extractvalue {ptr, i64, i64} %t45, 0
  %sl48 = extractvalue {ptr, i64, i64} %t45, 1
  %49 = extractvalue {ptr, i64, i64} %t45, 2
  %sl50 = sext i32 %t46 to i64
  %sl51 = sub i64 %sl48, %sl50
  %sl52 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %sl53 = mul i64 %sl50, %sl52
  %sl54 = getelementptr inbounds i8, ptr %sl47, i64 %sl53
  %sl55 = sub i64 %49, %sl50
  %sl56 = insertvalue {ptr, i64, i64} undef, ptr %sl54, 0
  %sl57 = insertvalue {ptr, i64, i64} %sl56, i64 %sl51, 1
  %t47 = insertvalue {ptr, i64, i64} %sl57, i64 %sl55, 2
  %ap58 = extractvalue {ptr, i64, i64} %t44, 0
  %ap59 = extractvalue {ptr, i64, i64} %t44, 1
  %ap60 = extractvalue {ptr, i64, i64} %t44, 2
  %ap61 = extractvalue {ptr, i64, i64} %t47, 0
  %ap62 = extractvalue {ptr, i64, i64} %t47, 1
  %ap63 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ap64 = call {ptr, i64, i64} @runtime.slicePush(ptr %ap58, i64 %ap59, i64 %ap60, i64 %ap62, i64 %ap63, ptr null)
  %ap65 = extractvalue {ptr, i64, i64} %ap64, 0
  %ap66 = extractvalue {ptr, i64, i64} %ap64, 1
  %ap67 = extractvalue {ptr, i64, i64} %ap64, 2
  %ap68 = getelementptr inbounds i8, ptr %ap65, i64 %ap59
  %ap69 = mul i64 %ap62, %ap63
  call void @runtime.memmove(ptr %ap68, ptr %ap61, i64 %ap69, ptr null)
  %ap70 = insertvalue {ptr, i64, i64} undef, ptr %ap65, 0
  %ap71 = insertvalue {ptr, i64, i64} %ap70, i64 %ap66, 1
  %t48 = insertvalue {ptr, i64, i64} %ap71, i64 %ap67, 2
  store volatile {ptr, i64, i64} %t48, ptr %t37
  store volatile {ptr, i64, i64} %t48, ptr %t37
  %t49 = load {ptr, i64, i64}, ptr %t37
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb72
  store volatile [64 x ptr] zeroinitializer, ptr %ss73
  call void @runtime.codecBufInit(ptr %cb72, ptr null)
  call void @runtime.codecSeenInit(ptr %ss73, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t49, ptr %cet74
  call void @runtime.codecEncodeValue(ptr %cb72, ptr %ss73, ptr %cet74, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl75 = load { {ptr, i64, i64}, i32 }, ptr %cb72
  %csd76 = extractvalue { {ptr, i64, i64}, i32 } %cbl75, 0
  %csp77 = extractvalue {ptr, i64, i64} %csd76, 1
  %cfn78 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb79, ptr null)
  %dcd80 = extractvalue {ptr, i64, i64} %csd76, 0
  %dcp81 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd80, 0
  %dcf82 = insertvalue {ptr, i64, i64} %dcp81, i64 %csp77, 1
  %dcg83 = insertvalue {ptr, i64, i64} %dcf82, i64 %csp77, 2
  %dbl84 = load { {ptr, i64, i64}, i32 }, ptr %dcb79
  %dci85 = insertvalue { {ptr, i64, i64}, i32 } %dbl84, {ptr, i64, i64} %dcg83, 0
  %dcj86 = insertvalue { {ptr, i64, i64}, i32 } %dci85, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj86, ptr %dcb79
  call void @runtime.codecDecodeSeenInit(ptr %cds87, ptr null)
  %cdv88 = call ptr @runtime.codecDecodeValue(ptr %dcb79, ptr %cds87, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl89 = load {ptr, i64, i64}, ptr %cdv88
  call void @runtime.ArenaRelease(ptr %cfn78, ptr null)
  ret {ptr, i64, i64} %cdl89
}
; [emit] Uitox

define {ptr, i64, i64} @"internal/itoa.Uitox"(i32 %val, ptr %_ctx) {
_entry:
  %t10 = alloca i32
  %t6 = alloca {ptr, i64, i64}
  %t1 = alloca i32
  %t2 = alloca {ptr, i64, i64}
  %cb1 = alloca { {ptr, i64, i64}, i32 }
  %ss2 = alloca [64 x ptr]
  %cet3 = alloca {ptr, i64, i64}
  %dcb8 = alloca { {ptr, i64, i64}, i32 }
  %cds16 = alloca [64 x ptr]
  %t15 = alloca i32
  %cb66 = alloca { {ptr, i64, i64}, i32 }
  %ss67 = alloca [64 x ptr]
  %cet68 = alloca {ptr, i64, i64}
  %dcb73 = alloca { {ptr, i64, i64}, i32 }
  %cds81 = alloca [64 x ptr]
  store volatile i32 zeroinitializer, ptr %t10
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t6
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile i32 zeroinitializer, ptr %t1
  store volatile i32 %val, ptr %t1
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load i32, ptr %t1
  %t4 = icmp eq i32 %t3, 0
  br i1 %t4, label %b2, label %b3
b2:
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb1
  store volatile [64 x ptr] zeroinitializer, ptr %ss2
  call void @runtime.codecBufInit(ptr %cb1, ptr null)
  call void @runtime.codecSeenInit(ptr %ss2, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} { ptr @.str.2, i64 3, i64 3 }, ptr %cet3
  call void @runtime.codecEncodeValue(ptr %cb1, ptr %ss2, ptr %cet3, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl4 = load { {ptr, i64, i64}, i32 }, ptr %cb1
  %csd5 = extractvalue { {ptr, i64, i64}, i32 } %cbl4, 0
  %csp6 = extractvalue {ptr, i64, i64} %csd5, 1
  %cfn7 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb8, ptr null)
  %dcd9 = extractvalue {ptr, i64, i64} %csd5, 0
  %dcp10 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd9, 0
  %dcf11 = insertvalue {ptr, i64, i64} %dcp10, i64 %csp6, 1
  %dcg12 = insertvalue {ptr, i64, i64} %dcf11, i64 %csp6, 2
  %dbl13 = load { {ptr, i64, i64}, i32 }, ptr %dcb8
  %dci14 = insertvalue { {ptr, i64, i64}, i32 } %dbl13, {ptr, i64, i64} %dcg12, 0
  %dcj15 = insertvalue { {ptr, i64, i64}, i32 } %dci14, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj15, ptr %dcb8
  call void @runtime.codecDecodeSeenInit(ptr %cds16, ptr null)
  %cdv17 = call ptr @runtime.codecDecodeValue(ptr %dcb8, ptr %cds16, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl18 = load {ptr, i64, i64}, ptr %cdv17
  call void @runtime.ArenaRelease(ptr %cfn7, ptr null)
  ret {ptr, i64, i64} %cdl18
b3:
  %sx19 = sext i32 20 to i64
  %ms20 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ms21 = mul i64 %ms20, %sx19
  %ms22 = call ptr @runtime.alloc(i64 %ms21, ptr null, ptr null)
  %ms23 = insertvalue {ptr, i64, i64} undef, ptr %ms22, 0
  %ms24 = insertvalue {ptr, i64, i64} %ms23, i64 %sx19, 1
  %t5 = insertvalue {ptr, i64, i64} %ms24, i64 %sx19, 2
  store volatile {ptr, i64, i64} %t5, ptr %t6
  %t7 = load {ptr, i64, i64}, ptr %t6
  %bl25 = extractvalue {ptr, i64, i64} %t7, 1
  %t8 = trunc i64 %bl25 to i32
  %t9 = sub i32 %t8, 1
  store volatile i32 %t9, ptr %t10
  br label %b4
b4:
  %t11 = load i32, ptr %t1
  %t12 = icmp uge i32 %t11, 16
  br i1 %t12, label %b5, label %b7
b5:
  %t13 = load i32, ptr %t1
  %t14 = udiv i32 %t13, 16
  store volatile i32 zeroinitializer, ptr %t15
  store volatile i32 %t14, ptr %t15
  %t16 = load i32, ptr %t1
  %t17 = urem i32 %t16, 16
  %sp26 = extractvalue {ptr, i64, i64} { ptr @.str.3, i64 16, i64 16 }, 0
  %t18 = getelementptr inbounds i8, ptr %sp26, i32 %t17
  %t19 = load i8, ptr %t18
  %t20 = load {ptr, i64, i64}, ptr %t6
  %t21 = load i32, ptr %t10
  %sp27 = extractvalue {ptr, i64, i64} %t20, 0
  %t22 = getelementptr inbounds i8, ptr %sp27, i32 %t21
  store volatile i8 %t19, ptr %t22
  %t23 = load i32, ptr %t10
  %t24 = sub i32 %t23, 1
  store volatile i32 %t24, ptr %t10
  %t25 = load i32, ptr %t15
  store volatile i32 %t25, ptr %t1
  br label %b6
b6:
  br label %b4
b7:
  %t26 = load i32, ptr %t1
  %t27 = urem i32 %t26, 16
  %sp28 = extractvalue {ptr, i64, i64} { ptr @.str.3, i64 16, i64 16 }, 0
  %t28 = getelementptr inbounds i8, ptr %sp28, i32 %t27
  %t29 = load i8, ptr %t28
  %t30 = load {ptr, i64, i64}, ptr %t6
  %t31 = load i32, ptr %t10
  %sp29 = extractvalue {ptr, i64, i64} %t30, 0
  %t32 = getelementptr inbounds i8, ptr %sp29, i32 %t31
  store volatile i8 %t29, ptr %t32
  %t33 = load i32, ptr %t10
  %t34 = sub i32 %t33, 1
  store volatile i32 %t34, ptr %t10
  %t35 = load {ptr, i64, i64}, ptr %t6
  %t36 = load i32, ptr %t10
  %sp30 = extractvalue {ptr, i64, i64} %t35, 0
  %t37 = getelementptr inbounds i8, ptr %sp30, i32 %t36
  %tr31 = trunc i32 120 to i8
  store volatile i8 %tr31, ptr %t37
  %t38 = load i32, ptr %t10
  %t39 = sub i32 %t38, 1
  store volatile i32 %t39, ptr %t10
  %t40 = load {ptr, i64, i64}, ptr %t6
  %t41 = load i32, ptr %t10
  %sp32 = extractvalue {ptr, i64, i64} %t40, 0
  %t42 = getelementptr inbounds i8, ptr %sp32, i32 %t41
  %tr33 = trunc i32 48 to i8
  store volatile i8 %tr33, ptr %t42
  %sx34 = sext i32 0 to i64
  %sx35 = sext i32 0 to i64
  %ms36 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ms37 = mul i64 %ms36, %sx35
  %ms38 = call ptr @runtime.alloc(i64 %ms37, ptr null, ptr null)
  %ms39 = insertvalue {ptr, i64, i64} undef, ptr %ms38, 0
  %ms40 = insertvalue {ptr, i64, i64} %ms39, i64 %sx34, 1
  %t43 = insertvalue {ptr, i64, i64} %ms40, i64 %sx35, 2
  %t44 = load {ptr, i64, i64}, ptr %t6
  %t45 = load i32, ptr %t10
  %sl41 = extractvalue {ptr, i64, i64} %t44, 0
  %sl42 = extractvalue {ptr, i64, i64} %t44, 1
  %43 = extractvalue {ptr, i64, i64} %t44, 2
  %sl44 = sext i32 %t45 to i64
  %sl45 = sub i64 %sl42, %sl44
  %sl46 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %sl47 = mul i64 %sl44, %sl46
  %sl48 = getelementptr inbounds i8, ptr %sl41, i64 %sl47
  %sl49 = sub i64 %43, %sl44
  %sl50 = insertvalue {ptr, i64, i64} undef, ptr %sl48, 0
  %sl51 = insertvalue {ptr, i64, i64} %sl50, i64 %sl45, 1
  %t46 = insertvalue {ptr, i64, i64} %sl51, i64 %sl49, 2
  %ap52 = extractvalue {ptr, i64, i64} %t43, 0
  %ap53 = extractvalue {ptr, i64, i64} %t43, 1
  %ap54 = extractvalue {ptr, i64, i64} %t43, 2
  %ap55 = extractvalue {ptr, i64, i64} %t46, 0
  %ap56 = extractvalue {ptr, i64, i64} %t46, 1
  %ap57 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ap58 = call {ptr, i64, i64} @runtime.slicePush(ptr %ap52, i64 %ap53, i64 %ap54, i64 %ap56, i64 %ap57, ptr null)
  %ap59 = extractvalue {ptr, i64, i64} %ap58, 0
  %ap60 = extractvalue {ptr, i64, i64} %ap58, 1
  %ap61 = extractvalue {ptr, i64, i64} %ap58, 2
  %ap62 = getelementptr inbounds i8, ptr %ap59, i64 %ap53
  %ap63 = mul i64 %ap56, %ap57
  call void @runtime.memmove(ptr %ap62, ptr %ap55, i64 %ap63, ptr null)
  %ap64 = insertvalue {ptr, i64, i64} undef, ptr %ap59, 0
  %ap65 = insertvalue {ptr, i64, i64} %ap64, i64 %ap60, 1
  %t47 = insertvalue {ptr, i64, i64} %ap65, i64 %ap61, 2
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb66
  store volatile [64 x ptr] zeroinitializer, ptr %ss67
  call void @runtime.codecBufInit(ptr %cb66, ptr null)
  call void @runtime.codecSeenInit(ptr %ss67, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t47, ptr %cet68
  call void @runtime.codecEncodeValue(ptr %cb66, ptr %ss67, ptr %cet68, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl69 = load { {ptr, i64, i64}, i32 }, ptr %cb66
  %csd70 = extractvalue { {ptr, i64, i64}, i32 } %cbl69, 0
  %csp71 = extractvalue {ptr, i64, i64} %csd70, 1
  %cfn72 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb73, ptr null)
  %dcd74 = extractvalue {ptr, i64, i64} %csd70, 0
  %dcp75 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd74, 0
  %dcf76 = insertvalue {ptr, i64, i64} %dcp75, i64 %csp71, 1
  %dcg77 = insertvalue {ptr, i64, i64} %dcf76, i64 %csp71, 2
  %dbl78 = load { {ptr, i64, i64}, i32 }, ptr %dcb73
  %dci79 = insertvalue { {ptr, i64, i64}, i32 } %dbl78, {ptr, i64, i64} %dcg77, 0
  %dcj80 = insertvalue { {ptr, i64, i64}, i32 } %dci79, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj80, ptr %dcb73
  call void @runtime.codecDecodeSeenInit(ptr %cds81, ptr null)
  %cdv82 = call ptr @runtime.codecDecodeValue(ptr %dcb73, ptr %cds81, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl83 = load {ptr, i64, i64}, ptr %cdv82
  call void @runtime.ArenaRelease(ptr %cfn72, ptr null)
  ret {ptr, i64, i64} %cdl83
}
; [emit] moxielang.dev_pkg_mxutil.Ensure__byte

define {ptr, i64, i64} @"internal/itoa.moxielang.dev_pkg_mxutil.Ensure__byte"({ptr, i64, i64} %s, i32 %n, ptr %_ctx) {
_entry:
  %t22 = alloca i32
  %t1 = alloca {ptr, i64, i64}
  %t2 = alloca i32
  %t3 = alloca {ptr, i64, i64}
  %cb4 = alloca { {ptr, i64, i64}, i32 }
  %ss5 = alloca [64 x ptr]
  %cet6 = alloca {ptr, i64, i64}
  %dcb11 = alloca { {ptr, i64, i64}, i32 }
  %cds19 = alloca [64 x ptr]
  %t38 = alloca {ptr, i64, i64}
  %cb45 = alloca { {ptr, i64, i64}, i32 }
  %ss46 = alloca [64 x ptr]
  %cet47 = alloca {ptr, i64, i64}
  %dcb52 = alloca { {ptr, i64, i64}, i32 }
  %cds60 = alloca [64 x ptr]
  store volatile i32 zeroinitializer, ptr %t22
  %fn_arena = call ptr @runtime.FnArenaPush(i64 65536, ptr null)
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t1
  store volatile {ptr, i64, i64} %s, ptr %t1
  store volatile i32 zeroinitializer, ptr %t2
  store volatile i32 %n, ptr %t2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t3
  br label %b1
b1:
  %t4 = load {ptr, i64, i64}, ptr %t1
  %bl1 = extractvalue {ptr, i64, i64} %t4, 2
  %t5 = trunc i64 %bl1 to i32
  %t6 = call i1 @"internal/itoa.moxielang.dev_pkg_mxutil.capFixed__"(i32 %t5, ptr null)
  br i1 %t6, label %b2, label %b3
b2:
  call void @"internal/itoa.moxielang.dev_pkg_mxutil.sliceFixedPanic__"(ptr null)
  br label %b3
b3:
  %t8 = load i32, ptr %t2
  %t9 = icmp sle i32 %t8, 0
  br i1 %t9, label %b5, label %b4
b4:
  %t10 = load {ptr, i64, i64}, ptr %t1
  %bl2 = extractvalue {ptr, i64, i64} %t10, 2
  %t11 = trunc i64 %bl2 to i32
  %t12 = load {ptr, i64, i64}, ptr %t1
  %bl3 = extractvalue {ptr, i64, i64} %t12, 1
  %t13 = trunc i64 %bl3 to i32
  %t14 = sub i32 %t11, %t13
  %t15 = load i32, ptr %t2
  %t16 = icmp sge i32 %t14, %t15
  br label %b5
b5:
  %t17 = phi i1 [true, %b3], [%t16, %b4]
  br i1 %t17, label %b6, label %b7
b6:
  %t18 = load {ptr, i64, i64}, ptr %t1
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb4
  store volatile [64 x ptr] zeroinitializer, ptr %ss5
  call void @runtime.codecBufInit(ptr %cb4, ptr null)
  call void @runtime.codecSeenInit(ptr %ss5, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t18, ptr %cet6
  call void @runtime.codecEncodeValue(ptr %cb4, ptr %ss5, ptr %cet6, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl7 = load { {ptr, i64, i64}, i32 }, ptr %cb4
  %csd8 = extractvalue { {ptr, i64, i64}, i32 } %cbl7, 0
  %csp9 = extractvalue {ptr, i64, i64} %csd8, 1
  %cfn10 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb11, ptr null)
  %dcd12 = extractvalue {ptr, i64, i64} %csd8, 0
  %dcp13 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd12, 0
  %dcf14 = insertvalue {ptr, i64, i64} %dcp13, i64 %csp9, 1
  %dcg15 = insertvalue {ptr, i64, i64} %dcf14, i64 %csp9, 2
  %dbl16 = load { {ptr, i64, i64}, i32 }, ptr %dcb11
  %dci17 = insertvalue { {ptr, i64, i64}, i32 } %dbl16, {ptr, i64, i64} %dcg15, 0
  %dcj18 = insertvalue { {ptr, i64, i64}, i32 } %dci17, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj18, ptr %dcb11
  call void @runtime.codecDecodeSeenInit(ptr %cds19, ptr null)
  %cdv20 = call ptr @runtime.codecDecodeValue(ptr %dcb11, ptr %cds19, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl21 = load {ptr, i64, i64}, ptr %cdv20
  call void @runtime.ArenaRelease(ptr %cfn10, ptr null)
  ret {ptr, i64, i64} %cdl21
b7:
  %t19 = load {ptr, i64, i64}, ptr %t1
  %bl22 = extractvalue {ptr, i64, i64} %t19, 2
  %t20 = trunc i64 %bl22 to i32
  %t21 = mul i32 %t20, 2
  store volatile i32 %t21, ptr %t22
  %t23 = load i32, ptr %t22
  %t24 = icmp slt i32 %t23, 16
  br i1 %t24, label %b8, label %b9
b8:
  store volatile i32 16, ptr %t22
  br label %b9
b9:
  br label %b10
b10:
  %t25 = load i32, ptr %t22
  %t26 = load {ptr, i64, i64}, ptr %t1
  %bl23 = extractvalue {ptr, i64, i64} %t26, 1
  %t27 = trunc i64 %bl23 to i32
  %t28 = sub i32 %t25, %t27
  %t29 = load i32, ptr %t2
  %t30 = icmp slt i32 %t28, %t29
  br i1 %t30, label %b11, label %b13
b11:
  %t31 = load i32, ptr %t22
  %t32 = mul i32 %t31, 2
  store volatile i32 %t32, ptr %t22
  br label %b12
b12:
  br label %b10
b13:
  %t33 = load i32, ptr %t22
  %sx24 = sext i32 0 to i64
  %sx25 = sext i32 %t33 to i64
  %ms26 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %ms27 = mul i64 %ms26, %sx25
  %ms28 = call ptr @runtime.alloc(i64 %ms27, ptr null, ptr null)
  %ms29 = insertvalue {ptr, i64, i64} undef, ptr %ms28, 0
  %ms30 = insertvalue {ptr, i64, i64} %ms29, i64 %sx24, 1
  %t34 = insertvalue {ptr, i64, i64} %ms30, i64 %sx25, 2
  %t35 = load {ptr, i64, i64}, ptr %t1
  %bl31 = extractvalue {ptr, i64, i64} %t35, 1
  %t36 = trunc i64 %bl31 to i32
  %rs32 = extractvalue {ptr, i64, i64} %t34, 0
  %rs33 = extractvalue {ptr, i64, i64} %t34, 2
  %rs34 = sext i32 %t36 to i64
  %rs35 = icmp ugt i64 %rs34, %rs33
  %rs36 = icmp eq i1 %rs35, 1
  call void @runtime.slicePanic(i1 %rs36, ptr null)
  %rs37 = insertvalue {ptr, i64, i64} undef, ptr %rs32, 0
  %rs38 = insertvalue {ptr, i64, i64} %rs37, i64 %rs34, 1
  %t37 = insertvalue {ptr, i64, i64} %rs38, i64 %rs33, 2
  store volatile {ptr, i64, i64} zeroinitializer, ptr %t38
  store volatile {ptr, i64, i64} %t37, ptr %t38
  %t39 = load {ptr, i64, i64}, ptr %t38
  %t40 = load {ptr, i64, i64}, ptr %t1
  %cp39 = extractvalue {ptr, i64, i64} %t39, 0
  %cp40 = extractvalue {ptr, i64, i64} %t39, 1
  %cp41 = extractvalue {ptr, i64, i64} %t40, 0
  %cp42 = extractvalue {ptr, i64, i64} %t40, 1
  %cp43 = ptrtoint ptr getelementptr (i8, ptr null, i32 1) to i64
  %cp44 = call i64 @runtime.sliceCopy(ptr %cp39, ptr %cp41, i64 %cp40, i64 %cp42, i64 %cp43, ptr null)
  %t41 = trunc i64 %cp44 to i32
  %t42 = load {ptr, i64, i64}, ptr %t38
  store volatile { {ptr, i64, i64}, i32 } zeroinitializer, ptr %cb45
  store volatile [64 x ptr] zeroinitializer, ptr %ss46
  call void @runtime.codecBufInit(ptr %cb45, ptr null)
  call void @runtime.codecSeenInit(ptr %ss46, ptr null)
  call void @runtime.codecSetRetTransient(i1 true, ptr null)
  store volatile {ptr, i64, i64} %t42, ptr %cet47
  call void @runtime.codecEncodeValue(ptr %cb45, ptr %ss46, ptr %cet47, ptr @"reflect/types.type:basic:bytes", ptr null)
  call void @runtime.codecSetRetTransient(i1 false, ptr null)
  %cbl48 = load { {ptr, i64, i64}, i32 }, ptr %cb45
  %csd49 = extractvalue { {ptr, i64, i64}, i32 } %cbl48, 0
  %csp50 = extractvalue {ptr, i64, i64} %csd49, 1
  %cfn51 = call ptr @runtime.FnArenaPop(ptr null)
  call void @runtime.codecBufInit(ptr %dcb52, ptr null)
  %dcd53 = extractvalue {ptr, i64, i64} %csd49, 0
  %dcp54 = insertvalue {ptr, i64, i64} zeroinitializer, ptr %dcd53, 0
  %dcf55 = insertvalue {ptr, i64, i64} %dcp54, i64 %csp50, 1
  %dcg56 = insertvalue {ptr, i64, i64} %dcf55, i64 %csp50, 2
  %dbl57 = load { {ptr, i64, i64}, i32 }, ptr %dcb52
  %dci58 = insertvalue { {ptr, i64, i64}, i32 } %dbl57, {ptr, i64, i64} %dcg56, 0
  %dcj59 = insertvalue { {ptr, i64, i64}, i32 } %dci58, i32 0, 1
  store volatile { {ptr, i64, i64}, i32 } %dcj59, ptr %dcb52
  call void @runtime.codecDecodeSeenInit(ptr %cds60, ptr null)
  %cdv61 = call ptr @runtime.codecDecodeValue(ptr %dcb52, ptr %cds60, ptr @"reflect/types.type:basic:bytes", ptr null)
  %cdl62 = load {ptr, i64, i64}, ptr %cdv61
  call void @runtime.ArenaRelease(ptr %cfn51, ptr null)
  ret {ptr, i64, i64} %cdl62
}
; [emit] moxielang.dev_pkg_mxutil.capFixed__

define i1 @"internal/itoa.moxielang.dev_pkg_mxutil.capFixed__"(i32 %c, ptr %_ctx) {
_entry:
  %t1 = alloca i32
  %t2 = alloca i1
  store volatile i32 zeroinitializer, ptr %t1
  store volatile i32 %c, ptr %t1
  store volatile i1 zeroinitializer, ptr %t2
  br label %b1
b1:
  %t3 = load i32, ptr %t1
  %t4 = icmp slt i32 %t3, 0
  ret i1 %t4
}
; [emit] moxielang.dev_pkg_mxutil.sliceFixedPanic__

define void @"internal/itoa.moxielang.dev_pkg_mxutil.sliceFixedPanic__"(ptr %_ctx) {
_entry:
  call void @runtime._panicstr({ptr, i64, i64} { ptr @.str.4, i64 46, i64 46 }, ptr null)
  unreachable
}

define void @"internal/itoa.main"(ptr %_ctx) {
_entry:
  ret void
}
@.str.0 = private global [1 x i8] c"-"
@.str.1 = private global [1 x i8] c"0"
@.str.2 = private global [3 x i8] c"0x0"
@.str.3 = private global [16 x i8] c"0123456789abcdef"
@.str.4 = private global [46 x i8] c"slice length is fixed: the storage is not ours"

declare void @runtime.ArenaRelease(ptr, ptr)
declare ptr @runtime.FnArenaPop(ptr)
declare ptr @runtime.FnArenaPush(i64, ptr)
declare void @runtime._panicstr({ptr, i64, i64}, ptr)
declare ptr @runtime.alloc(i64, ptr, ptr)
declare void @runtime.codecBufInit(ptr, ptr)
declare void @runtime.codecDecodeSeenInit(ptr, ptr)
declare ptr @runtime.codecDecodeValue(ptr, ptr, ptr, ptr)
declare void @runtime.codecEncodeValue(ptr, ptr, ptr, ptr, ptr)
declare void @runtime.codecSeenInit(ptr, ptr)
declare void @runtime.codecSetRetTransient(i1, ptr)
declare void @runtime.memmove(ptr, ptr, i64, ptr)
declare {ptr, i64, i64} @runtime.sliceConcat(ptr, ptr, i64, i64, i64, i64, i64, ptr)
declare i64 @runtime.sliceCopy(ptr, ptr, i64, i64, i64, ptr)
declare void @runtime.slicePanic(i1, ptr)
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
