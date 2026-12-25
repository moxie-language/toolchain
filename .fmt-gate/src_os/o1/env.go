package os

import (
	"moxieout/internal/testlog"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func Expand(s []byte, mapping func([]byte) []byte) (rs []byte) {
	var buf []byte
	_ = buf
	var i int32 = 0
	_ = i
	for j := int32(0); j < int32(len(s)); j++ {
		if s[j] == '$' && j+1 < int32(len(s)) {
			if moxierun.BytesEqual(buf, nil) {
				buf = make([]byte, 0, 2*int32(len(s)))
			}
			buf = moxierun.Push(buf, []byte(s[i:j])...)
			name, w := getShellName(s[j+1:])
			_ = name
			_ = w
			if int32(len(name)) == 0 && w > 0 {

			} else if int32(len(name)) == 0 {

				buf = moxierun.Push(buf, s[j])
			} else {
				buf = moxierun.Push(buf, []byte(mapping([]byte(name)))...)
			}
			j += w
			i = j + 1
		}
	}
	if moxierun.BytesEqual(buf, nil) {
		return []byte(s)
	}
	return []byte(moxierun.Concat([]byte(buf), []byte(s[i:])))
}

func ExpandEnv(s []byte) (rs []byte) { return []byte(Expand(s, Getenv)) }

func isShellSpecialVar(c uint8) (rok bool) {
	switch c {
	case '*', '#', '$', '@', '!', '?', '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return true
	}
	return false
}

func isAlphaNum(c uint8) (rok bool) {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func getShellName(s []byte) (rs []byte, rn int32) {
	switch {
	case s[0] == '{':
		if int32(len(s)) > 2 && isShellSpecialVar(s[1]) && s[2] == '}' {
			return []byte(s[1:2]), 3
		}

		for j := int32(1); j < int32(len(s)); j++ {
			if s[j] == '}' {
				if j == 1 {
					return moxierun.Lit(""), 2
				}
				return []byte(s[1:j]), j + 1
			}
		}
		return moxierun.Lit(""), 1
	case isShellSpecialVar(s[0]):
		return []byte(s[0:1]), 1
	}

	var i int32
	_ = i
	for i = 0; i < int32(len(s)) && isAlphaNum(s[i]); i++ {
	}
	return []byte(s[:i]), i
}

func Getenv(key []byte) (rs []byte) {
	testlog.Getenv([]byte(key))
	v, _ := syscall.Getenv([]byte(key))
	_ = v
	return []byte(v)
}

func LookupEnv(key []byte) (rs []byte, rok bool) {
	testlog.Getenv([]byte(key))
	return syscall.Getenv([]byte(key))
}

func Setenv(key []byte, value []byte) (rerr error) {
	err := syscall.Setenv([]byte(key), []byte(value))
	_ = err
	if err != nil {
		return NewSyscallError(moxierun.Lit("setenv"), err)
	}
	return nil
}

func Unsetenv(key []byte) (rerr error) { return syscall.Unsetenv([]byte(key)) }

func Clearenv() { syscall.Clearenv() }

func Environ() (rss [][]byte) { return syscall.Environ() }
