package net

import (
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/time"
)

var nssConfigPath = moxierun.Lit("/etc/nsswitch.conf")

var nssConfig nsswitchConfig

type nsswitchConfig struct {
	initDone bool
	ch       chan struct {
	}
	lastChecked time.Time
	nssConf     *nssConf
}

func getSystemNSS() (rnssConf *nssConf) {
	nssConfig.tryUpdate()
	conf1 := nssConfig.nssConf
	_ = conf1
	return conf1
}

func (conf *nsswitchConfig) init() {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*nsswitchConfig).init called on nil"))
	}
	conf.nssConf = parseNSSConfFile(moxierun.Lit("/etc/nsswitch.conf"))
	conf.lastChecked = time.Now()
	conf.ch = make(chan struct {
	}, 1)
}

func (conf *nsswitchConfig) tryUpdate() {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*nsswitchConfig).tryUpdate called on nil"))
	}
	if !conf.initDone {
		conf.initDone = true
		conf.init()
	}

	if !conf.tryAcquireSema() {
		return
	}
	defer conf.releaseSema()
	now := time.Now()
	_ = now
	if conf.lastChecked.After(now.Add(-5 * time.Second)) {
		return
	}
	conf.lastChecked = now
	var mtime time.Time
	_ = mtime
	if fi, err := os.Stat(nssConfigPath); err == nil {
		mtime = fi.ModTime()
	}
	if mtime.Equal(conf.nssConf.mtime) {
		return
	}
	nssConf1 := parseNSSConfFile(nssConfigPath)
	_ = nssConf1
	conf.nssConf = nssConf1
}

func (conf *nsswitchConfig) acquireSema() {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*nsswitchConfig).acquireSema called on nil"))
	}
	conf.ch <- struct {
	}{}
}

func (conf *nsswitchConfig) tryAcquireSema() (rok bool) {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*nsswitchConfig).tryAcquireSema called on nil"))
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case conf.ch <- struct {
			}{}:
				return true
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{

					return false
				}
			}
		}
	}
	panic("moxie: unreachable")

}

func (conf *nsswitchConfig) releaseSema() {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*nsswitchConfig).releaseSema called on nil"))
	}
	<-conf.ch
}

type nssConf struct {
	mtime   time.Time
	err     error
	sources map[string][]nssSource
}

type nssSource struct {
	source   []byte
	criteria []nssCriterion
}

func (s *nssSource) standardCriteria() (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*nssSource).standardCriteria called on nil"))
	}
	for __moxie_i, crit := range s.criteria {
		_ = __moxie_i
		_ = crit
		var i int32 = int32(__moxie_i)
		_ = i
		if !crit.standardStatusAction(i == int32(len(s.criteria))-1) {
			return false
		}
	}
	return true
}

type nssCriterion struct {
	negate bool
	status []byte
	action []byte
}

func (c *nssCriterion) standardStatusAction(last bool) (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*nssCriterion).standardStatusAction called on nil"))
	}
	if c.negate {
		return false
	}
	var def []byte
	_ = def
	switch {
	case moxierun.BytesEqual([]byte(c.status), moxierun.Lit("success")):
		def = moxierun.Lit("return")
	case moxierun.BytesEqual([]byte(c.status), moxierun.Lit("notfound")), moxierun.BytesEqual([]byte(c.status), moxierun.Lit("unavail")), moxierun.BytesEqual([]byte(c.status), moxierun.Lit("tryagain")):
		def = moxierun.Lit("continue")
	default:

		return false
	}
	if last && moxierun.BytesEqual([]byte(c.action), moxierun.Lit("return")) {
		return true
	}
	return moxierun.BytesEqual([]byte(c.action), []byte(def))
}

func parseNSSConfFile(file []byte) (rnssConf *nssConf) {
	f, err := open(file)
	_ = f
	_ = err
	if err != nil {
		return &nssConf{err: err}
	}
	defer f.close()
	mtime, _, err := f.stat()
	_ = mtime
	_ = err
	if err != nil {
		return &nssConf{err: err}
	}
	conf1 := parseNSSConf(f)
	_ = conf1
	conf1.mtime = mtime
	return conf1
}

func parseNSSConf(f *parseFile) (rnssConf *nssConf) {
	conf1 := &nssConf{}
	_ = conf1
	for line, ok := f.readLine(); ok; line, ok = f.readLine() {
		line = []byte(trimSpace(removeComment(line)))
		if int32(len(line)) == 0 {
			continue
		}
		colon := bytealg.IndexByteString([]byte(line), ':')
		_ = colon
		if colon == -1 {
			conf1.err = errors.New(moxierun.Lit("no colon on line"))
			return conf1
		}
		db := []byte(trimSpace(line[:colon]))
		_ = db
		srcs := []byte(line[colon+1:])
		_ = srcs
		for {
			srcs = []byte(trimSpace(srcs))
			if int32(len(srcs)) == 0 {
				break
			}
			sp := bytealg.IndexByteString([]byte(srcs), ' ')
			_ = sp
			var src []byte
			_ = src
			if sp == -1 {
				src = []byte(srcs)
				srcs = moxierun.Lit("")
			} else {
				src = []byte(srcs[:sp])
				srcs = []byte(trimSpace(srcs[sp+1:]))
			}
			var criteria []nssCriterion
			_ = criteria

			if int32(len(srcs)) > 0 && srcs[0] == '[' {
				bclose := bytealg.IndexByteString([]byte(srcs), ']')
				_ = bclose
				if bclose == -1 {
					conf1.err = errors.New(moxierun.Lit("unclosed criterion bracket"))
					return conf1
				}
				var err error
				_ = err
				criteria, err = parseCriteria(srcs[1:bclose])
				if err != nil {
					conf1.err = errors.New(moxierun.Concat(moxierun.Lit("invalid criteria: "), []byte(srcs[1:bclose])))
					return conf1
				}
				srcs = []byte(srcs[bclose+1:])
			}
			if conf1.sources == nil {
				conf1.sources = map[string][]nssSource{}
			}
			conf1.sources[string(db)] = moxierun.Push(conf1.sources[string(db)], nssSource{source: []byte(src), criteria: criteria})
		}
	}
	return conf1
}

type criteriaBuilder struct {
	c []nssCriterion
}

func (b *criteriaBuilder) add(f []byte) (err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*criteriaBuilder).add called on nil"))
	}
	not := false
	_ = not
	if int32(len(f)) > 0 && f[0] == '!' {
		not = true
		f = []byte(f[1:])
	}
	if int32(len(f)) < 3 {
		return errors.New(moxierun.Lit("criterion too short"))
	}
	eq := bytealg.IndexByteString([]byte(f), '=')
	_ = eq
	if eq == -1 {
		return errors.New(moxierun.Lit("criterion lacks equal sign"))
	}
	if hasUpperCase(f) {
		lower := []byte(f)
		_ = lower
		lowerASCIIBytes(lower)
		f = lower
	}
	b.c = moxierun.Push(b.c, nssCriterion{negate: not, status: []byte(f[:eq]), action: []byte(f[eq+1:])})
	return nil
}

func parseCriteria(x []byte) (c []nssCriterion, err error) {
	b := &criteriaBuilder{}
	_ = b
	err = foreachField(x, b)
	return moxierun.Clone(b.c), err
}

//mxtogo:generated stringer
func (v nsswitchConfig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nssConf) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nssSource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nssCriterion) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v criteriaBuilder) String() string {
	return string(moxierun.Render(v))
}
