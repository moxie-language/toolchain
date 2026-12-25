package debug

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/strconv"
)

func SetMaxStack(n int32) (out int32) { return n }

func PrintStack() {
}

func Stack() (out []byte) { return nil }

func ReadBuildInfo() (info *BuildInfo, ok bool) {
	return &BuildInfo{GoVersion: moxierun.Concat([]byte(runtime.Compiler), []byte(runtime.Version()))}, true
}

type BuildInfo struct {
	GoVersion []byte
	Path      []byte
	Main      Module
	Deps      []*Module
	Settings  []BuildSetting
}

type BuildSetting struct {
	Key   []byte
	Value []byte
}

type Module struct {
	Path    []byte
	Version []byte
	Sum     []byte
	Replace *Module
}

func SetGCPercent(n int32) (out int32) { return n }

func quoteKey(key []byte) (out bool) {
	return int32(len(key)) == 0 || bytes.ContainsAny([]byte(key), moxierun.Lit("= \t\r\n\"`"))
}

func quoteValue(value []byte) (out bool) {
	return bytes.ContainsAny([]byte(value), moxierun.Lit(" \t\r\n\"`"))
}

func (bi BuildInfo) String() (out string) {
	buf := &bytes.Buffer{}
	_ = buf
	if int32(len(bi.GoVersion)) != 0 {
		fmt.Fprintf(buf, moxierun.Lit("go\t%s\n"), bi.GoVersion)
	}
	if int32(len(bi.Path)) != 0 {
		fmt.Fprintf(buf, moxierun.Lit("path\t%s\n"), bi.Path)
	}
	var formatMod func([]byte, Module)
	_ = formatMod
	formatMod = func(word []byte, m Module) {
		buf.WriteString([]byte(word))
		buf.WriteByte('\t')
		buf.WriteString([]byte(m.Path))
		buf.WriteByte('\t')
		buf.WriteString([]byte(m.Version))
		if m.Replace == nil {
			buf.WriteByte('\t')
			buf.WriteString([]byte(m.Sum))
		} else {
			buf.WriteByte('\n')
			formatMod(moxierun.Lit("=>"), *m.Replace)
		}
		buf.WriteByte('\n')
	}
	if !moxierun.Equal(bi.Main, (Module{})) {
		formatMod(moxierun.Lit("mod"), bi.Main)
	}
	for _, dep := range bi.Deps {
		_ = dep
		formatMod(moxierun.Lit("dep"), *dep)
	}
	for _, s := range bi.Settings {
		_ = s
		key := []byte(s.Key)
		_ = key
		if quoteKey(key) {
			key = strconv.Quote([]byte(key))
		}
		value := []byte(s.Value)
		_ = value
		if quoteValue(value) {
			value = strconv.Quote([]byte(value))
		}
		fmt.Fprintf(buf, moxierun.Lit("build\t%s=%s\n"), key, value)
	}
	return string(buf.String())
}

//mxtogo:generated stringer
func (v BuildSetting) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Module) String() string {
	return string(moxierun.Render(v))
}
