package webgl

import "moxieout/moxierun"

func CreateContext(canvasID int32) (out Context) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func CreateContextFromHandle(el int32) (out Context) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func DeleteContext(ctx Context) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func Enable(ctx Context, glcap int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func Disable(ctx Context, glcap int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func Viewport(ctx Context, x int32, y int32, w int32, h int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func Scissor(ctx Context, x int32, y int32, w int32, h int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func BlendFunc(ctx Context, src int32, dst int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func BlendFuncSeparate(ctx Context, srcRGB int32, dstRGB int32, srcA int32, dstA int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func BlendEquation(ctx Context, mode int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func DepthFunc(ctx Context, fn int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func DepthMask(ctx Context, flag int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func ClearColor(ctx Context, r float32, g float32, b float32, a float32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func ClearDepth(ctx Context, d float32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func Clear(ctx Context, mask int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func Flush(ctx Context) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func Finish(ctx Context) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func GetError(ctx Context) (out int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func GetInteger(ctx Context, pname int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func IsEnabled(ctx Context, glcap int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func PixelStorei(ctx Context, pname int32, param int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func ReadPixels(ctx Context, x int32, y int32, w int32, h int32, format int32, typ int32, bufPtr *byte, bufLen int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func CreateBuffer(ctx Context) (out Buffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func DeleteBuffer(ctx Context, buf Buffer) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func BindBuffer(ctx Context, target int32, buf Buffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func BufferData(ctx Context, target int32, dataPtr *byte, dataLen int32, usage int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func BufferSubData(ctx Context, target int32, offset int32, dataPtr *byte, dataLen int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func CreateTexture(ctx Context) (out Texture) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func DeleteTexture(ctx Context, tex Texture) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func BindTexture(ctx Context, target int32, tex Texture) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func ActiveTexture(ctx Context, unit int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func TexParameteri(ctx Context, target int32, pname int32, param int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func TexImage2D(ctx Context, target int32, level int32, internalformat int32, width int32, height int32, border int32, format int32, typ int32, dataPtr *byte, dataLen int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func TexStorage2D(ctx Context, target int32, levels int32, internalformat int32, width int32, height int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func TexSubImage2D(ctx Context, target int32, level int32, xoff int32, yoff int32, width int32, height int32, format int32, typ int32, dataPtr *byte, dataLen int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func CopyTexSubImage2D(ctx Context, target int32, level int32, xoff int32, yoff int32, x int32, y int32, w int32, h int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func GenerateMipmap(ctx Context, target int32) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func CreateFramebuffer(ctx Context) (out Framebuffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func DeleteFramebuffer(ctx Context, fbo Framebuffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func BindFramebuffer(ctx Context, target int32, fbo Framebuffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func FramebufferTexture2D(ctx Context, target int32, attachment int32, textarget int32, tex Texture, level int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func CheckFramebufferStatus(ctx Context, target int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func InvalidateFramebuffer(ctx Context, target int32, attachment int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func CreateRenderbuffer(ctx Context) (out Renderbuffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func DeleteRenderbuffer(ctx Context, rbo Renderbuffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func BindRenderbuffer(ctx Context, target int32, rbo Renderbuffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func RenderbufferStorage(ctx Context, target int32, internalformat int32, width int32, height int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func FramebufferRenderbuffer(ctx Context, target int32, attachment int32, renderbuffertarget int32, rbo Renderbuffer) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func CreateShader(ctx Context, typ int32) (out Shader) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func DeleteShader(ctx Context, shader Shader) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func ShaderSource(ctx Context, shader Shader, srcPtr *byte, srcLen int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func CompileShader(ctx Context, shader Shader) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func GetShaderParameter(ctx Context, shader Shader, pname int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func GetShaderInfoLog(ctx Context, shader Shader, bufPtr *byte, bufLen int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func CreateProgram(ctx Context) (out Program) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func DeleteProgram(ctx Context, prog Program) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func AttachShader(ctx Context, prog Program, shader Shader) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func LinkProgram(ctx Context, prog Program) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func UseProgram(ctx Context, prog Program) { moxierun.Fatal(moxierun.Lit("webgl: not wasm")) }

func GetProgramParameter(ctx Context, prog Program, pname int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func GetProgramInfoLog(ctx Context, prog Program, bufPtr *byte, bufLen int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func BindAttribLocation(ctx Context, prog Program, index int32, namePtr *byte, nameLen int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func GetUniformLocation(ctx Context, prog Program, namePtr *byte, nameLen int32) (out UniformLocation) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
	panic("moxie: unreachable")
}

func Uniform1f(ctx Context, loc UniformLocation, v0 float32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func Uniform2f(ctx Context, loc UniformLocation, v0 float32, v1 float32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func Uniform3f(ctx Context, loc UniformLocation, v0 float32, v1 float32, v2 float32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func Uniform4f(ctx Context, loc UniformLocation, v0 float32, v1 float32, v2 float32, v3 float32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func Uniform1i(ctx Context, loc UniformLocation, v0 int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func EnableVertexAttribArray(ctx Context, index int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func DisableVertexAttribArray(ctx Context, index int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func VertexAttribPointer(ctx Context, index int32, size int32, typ int32, normalized int32, stride int32, offset int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func DrawArrays(ctx Context, mode int32, first int32, count int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}

func DrawElements(ctx Context, mode int32, count int32, typ int32, offset int32) {
	moxierun.Fatal(moxierun.Lit("webgl: not wasm"))
}
