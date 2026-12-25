package testing

import (
	"moxieout/fmt"
	"moxieout/moxierun"
)

type T struct {
	name    []byte
	failed  bool
	skipped bool
}

func run(f func(*T), t *T) { f(t) }

func (t *T) FailNow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).FailNow called on nil"))
	}
	t.failed = true
	fmt.Println(moxierun.AsStringer(moxierun.Lit("--- FAIL:")), moxierun.AsStringer(t.name), moxierun.AsStringer(moxierun.Lit("(FailNow)")))
	moxierun.Fatal(moxierun.Lit("testing: test failed"))
}

func (t *T) Fatal(args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Fatal called on nil"))
	}
	fmt.Print(moxierun.AsStringer(moxierun.Lit("    ")))
	fmt.Println(moxierun.AnySlice(args)...)
	t.FailNow()
}

func (t *T) Fatalf(format []byte, args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Fatalf called on nil"))
	}
	fmt.Print(moxierun.AsStringer(moxierun.Lit("    ")))
	fmt.Printf(format, moxierun.AnySlice(args)...)
	fmt.Println()
	t.FailNow()
}

func (t *T) Error(args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Error called on nil"))
	}
	fmt.Print(moxierun.AsStringer(moxierun.Lit("    ")))
	fmt.Println(moxierun.AnySlice(args)...)
	t.failed = true
}

func (t *T) Errorf(format []byte, args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Errorf called on nil"))
	}
	fmt.Print(moxierun.AsStringer(moxierun.Lit("    ")))
	fmt.Printf(format, moxierun.AnySlice(args)...)
	fmt.Println()
	t.failed = true
}

func (t *T) Log(args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Log called on nil"))
	}
	fmt.Print(moxierun.AsStringer(moxierun.Lit("    ")))
	fmt.Println(moxierun.AnySlice(args)...)
}

func (t *T) Logf(format []byte, args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Logf called on nil"))
	}
	fmt.Print(moxierun.AsStringer(moxierun.Lit("    ")))
	fmt.Printf(format, moxierun.AnySlice(args)...)
	fmt.Println()
}

func (t *T) Name() (out []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Name called on nil"))
	}
	return []byte(t.name)
}

func (t *T) Failed() (out bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Failed called on nil"))
	}
	return t.failed
}

func (t *T) SkipNow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).SkipNow called on nil"))
	}
	t.skipped = true
}

func (t *T) Skip(args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Skip called on nil"))
	}
	fmt.Print(moxierun.AsStringer(moxierun.Lit("    SKIP: ")))
	fmt.Println(moxierun.AnySlice(args)...)
	t.SkipNow()
}

func (t *T) Skipf(format []byte, args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Skipf called on nil"))
	}
	fmt.Print(moxierun.AsStringer(moxierun.Lit("    SKIP: ")))
	fmt.Printf(format, moxierun.AnySlice(args)...)
	fmt.Println()
	t.SkipNow()
}

func (t *T) Helper() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testing.(*T).Helper called on nil"))
	}
}

func Short() (out bool) { return false }

type InternalTest struct {
	Name []byte
	F    func(*T)
}

func Main(tests []InternalTest) {
	passed := int32(0)
	_ = passed
	failed := int32(0)
	_ = failed
	skipped := int32(0)
	_ = skipped
	for _, test := range tests {
		_ = test
		t := &T{name: []byte(test.Name)}
		_ = t
		fmt.Println(moxierun.AsStringer(moxierun.Lit("=== RUN  ")), moxierun.AsStringer(test.Name))
		run(test.F, t)
		if t.skipped {
			fmt.Println(moxierun.AsStringer(moxierun.Lit("--- SKIP:")), moxierun.AsStringer(test.Name))
			skipped++
		} else if t.failed {
			fmt.Println(moxierun.AsStringer(moxierun.Lit("--- FAIL:")), moxierun.AsStringer(test.Name))
			failed++
		} else {
			fmt.Println(moxierun.AsStringer(moxierun.Lit("--- PASS:")), moxierun.AsStringer(test.Name))
			passed++
		}
	}
	fmt.Println()
	if failed > 0 {
		fmt.Println(moxierun.AsStringer(moxierun.Lit("FAIL:")), moxierun.AsStringerInt32(passed), moxierun.AsStringer(moxierun.Lit("passed,")), moxierun.AsStringerInt32(failed), moxierun.AsStringer(moxierun.Lit("failed,")), moxierun.AsStringerInt32(skipped), moxierun.AsStringer(moxierun.Lit("skipped")))
		moxierun.Fatal(moxierun.Lit("testing: run failed"))
	}
	fmt.Println(moxierun.AsStringer(moxierun.Lit("PASS:")), moxierun.AsStringerInt32(passed), moxierun.AsStringer(moxierun.Lit("passed,")), moxierun.AsStringerInt32(skipped), moxierun.AsStringer(moxierun.Lit("skipped")))
}

//mxtogo:generated stringer
func (v T) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v InternalTest) String() string {
	return string(moxierun.Render(v))
}
