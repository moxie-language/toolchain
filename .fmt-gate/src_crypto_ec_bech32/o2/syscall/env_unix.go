package syscall

import "moxieout/moxierun"

type envStore struct {
	env  map[string]int32
	envs [][]byte
}

var envsHolder *envStore

func runtime_envs() (rss [][]byte) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_envs is not implemented"))
	panic("moxie: unreachable")
}

func (e *envStore) writeEnvs() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*envStore).writeEnvs called on nil"))
	}
	e.envs = runtime_envs()
}

func (e *envStore) writeEnvMap() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*envStore).writeEnvMap called on nil"))
	}
	e.env = map[string]int32{}
}

var envsLoaded bool

func initEnvs() {
	if !envsLoaded {
		envsLoaded = true
		envsHolder.writeEnvs()
	}
}

var copyenvDone bool

func initCopyenv() {
	if copyenvDone {
		return
	}
	copyenvDone = true
	initEnvs()
	envsHolder.writeEnvMap()
	for __moxie_i, s := range envsHolder.envs {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		for j := int32(0); j < int32(len(s)); j++ {
			if s[j] == '=' {
				key := []byte(s[:j])
				_ = key
				if _, ok := envsHolder.env[string(key)]; !ok {
					envsHolder.env[string(key)] = i
				} else {

					envsHolder.envs[i] = moxierun.Lit("")
				}
				break
			}
		}
	}
}

func Unsetenv(key []byte) (rerr error) {
	initCopyenv()
	if i, ok := envsHolder.env[string(key)]; ok {
		envsHolder.envs[i] = moxierun.Lit("")
		delete(envsHolder.env, string(key))
	}
	runtimeUnsetenv([]byte(key))
	return nil
}

func Getenv(key []byte) (value []byte, found bool) {
	initCopyenv()
	if int32(len(key)) == 0 {
		return moxierun.Lit(""), false
	}
	i, ok := envsHolder.env[string(key)]
	_ = i
	_ = ok
	if !ok {
		return moxierun.Lit(""), false
	}
	s := []byte(envsHolder.envs[i])
	_ = s
	for j := int32(0); j < int32(len(s)); j++ {
		if s[j] == '=' {
			return []byte(s[j+1:]), true
		}
	}
	return moxierun.Lit(""), false
}

func Setenv(key []byte, value []byte) (rerr error) {
	initCopyenv()
	if int32(len(key)) == 0 {
		return func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	for ki := int32(0); ki < int32(len(key)); ki++ {
		if key[ki] == '=' || key[ki] == 0 {
			return func() error {
				__moxie_iface := EINVAL
				return &__moxie_iface
			}()
		}
	}
	for vi := int32(0); vi < int32(len(value)); vi++ {
		if value[vi] == 0 {
			return func() error {
				__moxie_iface := EINVAL
				return &__moxie_iface
			}()
		}
	}
	i, ok := envsHolder.env[string(key)]
	_ = i
	_ = ok
	kv := moxierun.ConcatN([][]byte{[]byte(key), moxierun.Lit("="), []byte(value)})
	_ = kv
	if ok {
		envsHolder.envs[i] = kv
	} else {
		i = int32(len(envsHolder.envs))
		envsHolder.envs = moxierun.Push(envsHolder.envs, kv)
	}
	envsHolder.env[string(key)] = i
	runtimeSetenv([]byte(key), []byte(value))
	return nil
}

func Clearenv() {
	initCopyenv()
	for _, k := range moxierun.SortedKeys(envsHolder.env) {
		_ = k
		runtimeUnsetenv([]byte(k))
	}
	envsHolder.env = map[string]int32{}
	envsHolder.envs = [][]byte{}
}

func Environ() (rss [][]byte) {
	initCopyenv()
	a := make([][]byte, 0, int32(len(envsHolder.envs)))
	_ = a
	for _, e := range envsHolder.envs {
		_ = e
		if int32(len(e)) != 0 {
			a = moxierun.Push(a, []byte(e))
		}
	}
	return a
}
//mxtogo:generated stringer
func (v envStore) String() string {
	return string(moxierun.Render(v))
}
