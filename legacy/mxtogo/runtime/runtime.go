// Package moxierun is the runtime of a transpiled Moxie program.
//
// It is emitted into the output module as moxieout/moxierun and imported by
// generated code. It exists because several Moxie builtins have no Go
// equivalent with the same statement semantics, and because a panic in Moxie
// is death rather than an unwind.
package moxierun

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	gos "os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unsafe"
)

// Push appends to a slice and returns the new header. The emitter stores the
// result back into the first argument, which is what makes push a statement.
func Push[T any](s []T, v ...T) []T {
	if len(v) == 0 {
		return s
	}
	n := len(s) + len(v)
	if n <= cap(s) {
		return append(s, v...)
	}
	// Moxie growth: a zero-capacity slice lazy-inits to max(len(v), 4), then
	// the capacity doubles until the new length fits.
	newCap := cap(s)
	if newCap == 0 {
		newCap = len(v)
		if newCap < 4 {
			newCap = 4
		}
	}
	for newCap < n {
		newCap *= 2
	}
	out := make([]T, len(s), newCap)
	copy(out, s)
	return append(out, v...)
}

// Lit is a text literal: one fresh object per occurrence, which is what makes
// two separately written literals distinct headers under slice equality.
// Lit builds a text literal. The argument is a string constant in the usual
// case and text ([]byte) when a literal already went through this function.
func Lit[T ~string | ~[]byte](s T) []byte {
	str := string(s)
	b := make([]byte, len(str))
	copy(b, str)
	return b
}

// Put writes at len(s) and advances the length. It never allocates.
func Put[T any](s []T, v ...T) []T {
	n := len(s)
	if n+len(v) > cap(s) {
		Fatal(errors.New("put: capacity exceeded; presize with []T{:n} - put does not grow"))
	}
	s = s[:n+len(v)]
	copy(s[n:], v)
	return s
}

// Pop removes and returns the last element.
func Pop[T any](s *[]T) T {
	n := len(*s)
	if n == 0 {
		Fatal(errors.New("slice out of range"))
	}
	v := (*s)[n-1]
	*s = (*s)[:n-1]
	return v
}

// Resize sets the caller's header to length n and returns it. It never touches
// capacity and never allocates: the result is a view of the same backing, which
// is what makes it the mutator that both writes the variable and yields a value.
func Resize[T any](s_ *[]T, n int32) []T {
	s := *s_
	if n < 0 || int(n) > cap(s) {
		Fatal(errors.New("slice out of range"))
	}
	*s_ = s[:n]
	return s[:n]
}

// ResizeTmp is resize for an argument that is not addressable (a call result, a
// composite literal): there is no variable to write, so the view is returned and
// nothing is rebound.
// The G helpers take a pointer to a value whose type is a TYPE PARAMETER
// constrained to a slice (`S ~[]E`). Go cannot convert *S to *[]E, so the
// generic Push/Resize cannot be called there, but *S can be dereferenced,
// appended and stored back - which is what these do. E is inferred from the
// element argument, so no call site has to spell the instantiation.

// PushG appends to a value whose own type is a type parameter constrained to a
// slice. It takes and returns S, so the statement rewrite stores the grown
// header back into the caller's variable - the same shape as Push, which cannot
// take S because Go has no conversion from S to []E.
func PushG[S ~[]E, E any](s S, v ...E) (out S) {
	out = append(s, v...)
	return
}

// PopG removes and returns the last element.
func PopG[S ~[]E, E any](p *S) (out E) {
	s := *p
	out = s[len(s)-1]
	*p = s[:len(s)-1]
	return
}

// ResizeG sets the length of a value whose own type is a type parameter
// constrained to a slice.
func ResizeG[S ~[]E, E any](s S, n int32) (out S) {
	out = s[:n]
	return
}

func ResizeTmp[T any](s []T, n int32) []T {
	if n < 0 || int(n) > cap(s) {
		Fatal(errors.New("slice out of range"))
	}
	return s[:n]
}

// Concat is the `|` operator on text and slices.
// PushTextIn appends text to the string the pointer names: the statement form of
// push(s, ", "), where nothing is rebound because the variable's own storage is written.
func PushTextIn(dst *[]byte, parts ...[]byte) {
	s := *dst
	for _, p := range parts {
		s = append(s, p...)
	}
	*dst = s
}

// AnySlice widens a typed slice for a variadic ...any call.
func AnySlice[T any](s []T) []any {
	out := make([]any, len(s))
	for i := range s {
		out[i] = s[i]
	}
	return out
}

// TextString adapts Moxie text to Go's fmt.Stringer; every Moxie type has a
// String, but []byte does not in Go.
type TextString []byte

func (t TextString) String() string { return string(t) }

// AsStringer wraps text or a kept Go string as a fmt.Stringer.
func AsStringer[T ~[]byte | ~string](v T) TextString { return TextString(v) }

// PushText appends text to a string: push(s, ", ") where s is a string. A string's element
// type is byte, so the generic Push infers byte and rejects a whole string argument.
func PushText(s_ *[]byte, parts ...[]byte) []byte {
	s := *s_
	for _, p := range parts {
		s = append(s, p...)
	}
	return s
}

// AsStringerAny renders any value the way fmt.Sprint does. Every Moxie type prints, so this
// is the widget of last resort: numbers and text have their own adapters with Moxie's exact
// formatting, composites have theirs, and anything else - a struct, a pointer, a named type
// without a String of its own - prints through Go's own formatting.
func AsStringerAny[T any](v T) TextString { return TextString(fmt.Sprint(v)) }

// Element rendering for the composite stringers. A Moxie string is a []byte in the
// generated Go, so it prints as text; an interface prints through its String method; anything
// else falls back to Go's own formatting.
func stringerElem(v any) string {
	switch t := v.(type) {
	case []byte:
		return string(t)
	case TextString:
		return string(t)
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	}
	return fmt.Sprint(v)
}

// AsStringerSlice renders a slice the way Moxie prints one: [a b c], one space between
// elements.
func AsStringerSlice[T any](s []T) TextString {
	out := make([]byte, 0, 2+len(s)*4)
	out = append(out, '[')
	for i := range s {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, stringerElem(s[i])...)
	}
	return TextString(append(out, ']'))
}

// AsStringerMap renders a map the way Moxie prints one: {k: v k: v}, keys sorted by their
// rendered text so the output is deterministic.
func AsStringerMap[K comparable, V any](m map[K]V) TextString {
	keys := make([]string, 0, len(m))
	byKey := make(map[string]K, len(m))
	for k := range m {
		r := stringerElem(k)
		keys = append(keys, r)
		byKey[r] = k
	}
	sort.Strings(keys)
	out := make([]byte, 0, 2+len(m)*8)
	out = append(out, '{')
	for i, r := range keys {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, r...)
		out = append(out, ':', ' ')
		out = append(out, stringerElem(m[byKey[r]])...)
	}
	return TextString(append(out, '}'))
}

// Basic stringers: every Moxie basic type has a String method, Go basics do not.

func AsStringerInt32[T ~int32 | ~int16 | ~int8 | ~int](v T) TextString {
	return TextString(strconv.FormatInt(int64(v), 10))
}
func AsStringerInt64[T ~int64 | ~int](v T) TextString {
	return TextString(strconv.FormatInt(int64(v), 10))
}
func AsStringerUint32[T ~uint32 | ~uint16 | ~uint8 | ~uint](v T) TextString {
	return TextString(strconv.FormatUint(uint64(v), 10))
}
func AsStringerUint64[T ~uint64 | ~uint | ~uintptr](v T) TextString {
	return TextString(strconv.FormatUint(uint64(v), 10))
}

// moxieFloat is how Moxie's builtin float String() prints: the shortest decimal that reads
// back as the same value, which is what Go's own %v does. Six fixed decimals and a forced
// exponent is the C printf convention, and it turns 3.14 into 3.140000e+00 - a value the
// reader has to decode and a representation the language never asked for.
func moxieFloat(f float64, bits int) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "+Inf"
	case math.IsInf(f, -1):
		return "-Inf"
	}
	return strconv.FormatFloat(f, 'g', -1, bits)
}

func AsStringerFloat32[T ~float32](v T) TextString {
	return TextString(moxieFloat(float64(v), 32))
}
func AsStringerFloat64[T ~float64](v T) TextString {
	return TextString(moxieFloat(float64(v), 64))
}
func AsStringerBool[T ~bool](v T) TextString {
	if v {
		return TextString("true")
	}
	return TextString("false")
}

// byteReader is the Moxie io.Reader shape; the runtime cannot import the
// emitted io package, so the method set is declared here.
type byteReader interface {
	Read(*[]byte) (int32, error)
}

type readerAdapter struct{ r byteReader }

// Read keeps Go's io.Reader signature: it is the bridge from Moxie's
// reference-parameter reader to the one the Go runtime asks for.
func (a readerAdapter) Read(p []byte) (int, error) {
	n, err := a.r.Read(&p)
	return int(n), err
}

// BinaryReadAs is binary.Read without a type descriptor: the pointer carries
// the type.
func BinaryReadAs[T any](r byteReader, order int32, p *T) error {
	// The order crosses the boundary as an integer: a Moxie interface cannot have
	// the same method types as a Go one, so the shim picks Go's own from the tag.
	o := binary.ByteOrder(binary.LittleEndian)
	switch order {
	case 1:
		o = binary.BigEndian
	case 2:
		o = binary.NativeEndian
	}
	return binary.Read(readerAdapter{r}, o, p)
}

// Assert is a Moxie type assertion. A value whose interface methods are
// declared on a pointer receiver is stored as a pointer by the emitter, so an
// assertion to the value type unwraps it; an assertion to a value that was
// stored as a value works directly.
func Assert[T any](x any) T {
	if v, ok := x.(T); ok {
		return v
	}
	if v, ok := pointerElem[T](x); ok {
		return v
	}
	panic("interface conversion: unexpected dynamic type")
}

// AssertOK is the comma-ok form of Assert.
func AssertOK[T any](x any) (T, bool) {
	if v, ok := x.(T); ok {
		return v, true
	}
	if v, ok := pointerElem[T](x); ok {
		return v, true
	}
	var zero T
	return zero, false
}

func pointerElem[T any](x any) (T, bool) {
	var zero T
	rv := reflect.ValueOf(x)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return zero, false
	}
	ev := rv.Elem()
	if ev.Type() != reflect.TypeOf(zero) {
		return zero, false
	}
	v, ok := ev.Interface().(T)
	return v, ok
}

// ConcatSlice joins two slices of the same element type.
func ConcatSlice[T any](a, b []T) []T {
	out := make([]T, len(a)+len(b))
	copy(out, a)
	copy(out[len(a):], b)
	return out
}

func Concat(a_, b_ *[]byte) []byte {
	a := *a_
	b := *b_
	out := make([]byte, 0, len(a)+len(b))
	out = append(out, a...)
	out = append(out, b...)
	return out
}

// ConcatN is one `|` chain: one allocation sized from the segment list.
func ConcatN(segs_ *[][]byte) []byte {
	segs := *segs_
	n := 0
	for _, s := range segs {
		n += len(s)
	}
	out := make([]byte, 0, n)
	for _, s := range segs {
		out = append(out, s...)
	}
	return out
}

// BytesEqual is slice equality by content. The operands are values: a
// comparison is an expression, and requiring an address for one meant the
// emitter had to materialise a temporary for a subslice before the guard that
// makes the subslice safe was evaluated - `HasPrefix` panicked on a short string
// because `s[:len(prefix)]` was built above the length check.
func BytesEqual(a_, b_ []byte) bool {
	return bytes.Equal(a_, b_)
}

// BytesNotEqual is the same comparison, negated, for the literal path that emits
// it by name.
func BytesNotEqual(a_, b_ []byte) bool {
	return !bytes.Equal(a_, b_)
}

// BytesLess is the lexicographic comparison used by byte switches.
func BytesLess(a_, b_ []byte) bool {
	return bytes.Compare(a_, b_) < 0
}

// Clone is the domain-boundary copy: a value sent on a channel or passed to
// spawn gets its own storage in the receiver, as the codec would give it.
func Clone[T any](v T) T {
	var zero T
	t := reflect.TypeOf(&zero).Elem()
	c := deepCopy(reflect.ValueOf(v), map[visit]reflect.Value{})
	if !c.IsValid() {
		return zero
	}
	// A defined pointer type (type Object *ONode) is assignable but not
	// identical to its underlying pointer, so a direct interface assertion on
	// the copy fails. Set through reflect to keep the target type.
	out := reflect.New(t).Elem()
	if c.Type().AssignableTo(t) {
		out.Set(c)
	} else if c.Type().ConvertibleTo(t) {
		out.Set(c.Convert(t))
	} else {
		return zero
	}
	return out.Interface().(T)
}

var errorType = reflect.TypeOf((*error)(nil)).Elem()

type visit struct {
	ptr unsafe.Pointer
	typ reflect.Type
}

func deepCopy(v reflect.Value, seen map[visit]reflect.Value) reflect.Value {
	if !v.IsValid() {
		return v
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		key := visit{v.UnsafePointer(), v.Type()}
		if n, ok := seen[key]; ok {
			return n
		}
		n := reflect.New(v.Type().Elem())
		seen[key] = n
		n.Elem().Set(deepCopy(v.Elem(), seen))
		return n
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		if v.Elem().Type().Implements(errorType) {
			return v
		}
		n := reflect.New(v.Type()).Elem()
		n.Set(deepCopy(v.Elem(), seen))
		return n
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		key := visit{v.UnsafePointer(), v.Type()}
		if n, ok := seen[key]; ok {
			return n
		}
		n := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		seen[key] = n
		for i := 0; i < v.Len(); i++ {
			n.Index(i).Set(deepCopy(v.Index(i), seen))
		}
		return n
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		key := visit{v.UnsafePointer(), v.Type()}
		if n, ok := seen[key]; ok {
			return n
		}
		n := reflect.MakeMapWithSize(v.Type(), v.Len())
		seen[key] = n
		it := v.MapRange()
		for it.Next() {
			n.SetMapIndex(deepCopy(it.Key(), seen), deepCopy(it.Value(), seen))
		}
		return n
	case reflect.Struct:
		n := reflect.New(v.Type()).Elem()
		n.Set(v)
		for i := 0; i < v.NumField(); i++ {
			if n.Field(i).CanSet() {
				n.Field(i).Set(deepCopy(v.Field(i), seen))
			}
		}
		return n
	case reflect.Array:
		n := reflect.New(v.Type()).Elem()
		for i := 0; i < v.Len(); i++ {
			n.Index(i).Set(deepCopy(v.Index(i), seen))
		}
		return n
	}
	return v
}

// Sender and Receiver are the one-direction channel types.
type Sender[T any] = chan<- T
type Receiver[T any] = <-chan T

// Edge is the complementary pair: Recv In and Send Out.
type Edge[In, Out any] struct {
	Send chan<- Out
	Recv <-chan In
}

// NewEdge builds one pair of channels and the two complementary edges.
func NewEdge[In, Out any](depth int32) (parent Edge[In, Out], child Edge[Out, In]) {
	in := make(chan In, depth)
	out := make(chan Out, depth)
	parent.Recv = in
	parent.Send = out
	child.Recv = out
	child.Send = in
	return
}

// Spawn starts a domain. The breaker closes when the target returns.
func Spawn(fn func(closed chan struct{})) chan struct{} {
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		fn(closed)
	}()
	return closed
}

// Render is the builtin struct and named-type string form: field names, text
// without quotes, nil for an empty reference, [] for an empty slice.
func Render(x any) string {
	var b strings.Builder
	renderValue(&b, reflect.ValueOf(x))
	return b.String()
}

func renderValue(b *strings.Builder, v reflect.Value) {
	if !v.IsValid() {
		b.WriteString("nil")
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		renderValue(b, v.Elem())
	case reflect.Interface:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		renderValue(b, v.Elem())
	case reflect.Struct:
		b.WriteByte('{')
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(t.Field(i).Name)
			b.WriteByte(':')
			renderValue(b, v.Field(i))
		}
		b.WriteByte('}')
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			b.WriteString(string(v.Bytes()))
			return
		}
		b.WriteByte('[')
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				b.WriteByte(' ')
			}
			renderValue(b, v.Index(i))
		}
		b.WriteByte(']')
	case reflect.Map:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		b.WriteString("map[")
		first := true
		it := v.MapRange()
		for it.Next() {
			if !first {
				b.WriteByte(' ')
			}
			first = false
			renderValue(b, it.Key())
			b.WriteByte(':')
			renderValue(b, it.Value())
		}
		b.WriteByte(']')
	case reflect.String:
		b.WriteString(v.String())
	case reflect.Bool:
		if v.Bool() {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		b.WriteString(strconv.FormatInt(v.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		b.WriteString(strconv.FormatUint(v.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		b.WriteString(strconv.FormatFloat(v.Float(), 'g', -1, 64))
	case reflect.Func:
		b.WriteString("func")
	default:
		b.WriteString(v.Type().String())
	}
}

// OutWriter and ErrWriter adapt the host's output functions to io.Writer with
// Moxie's int32 count.
type OutWriter struct{}

func (OutWriter) Write(p_ *[]byte) (int32, error) {
	p := *p_
	WriteOut(string(p))
	return int32(len(p)), nil
}

type ErrWriter struct{}

func (ErrWriter) Write(p_ *[]byte) (int32, error) {
	p := *p_
	WriteErr(string(p))
	return int32(len(p)), nil
}

// Equal is Moxie equality for a type parameter. Moxie compares slices and maps
// by content, so Go's == cannot be used and reflect.DeepEqual is the closest
// available meaning.
func Equal[T any](a, b T) bool {
	return reflect.DeepEqual(a, b)
}

// Pair is one entry of a Map.
type Pair[K, V any] struct {
	K K
	V V
}

// Map is the map used when Go cannot key on the element type, which is any
// Moxie map whose key is a slice, a map, a func or a type parameter. Reads on a
// nil map return the zero value; a write panics like a Go nil map.
type Map[K, V any] struct {
	keys []K
	vals []V
	idx  map[string][]int
}

// NewMap returns an empty map.
func NewMap[K, V any]() *Map[K, V] {
	return &Map[K, V]{idx: map[string][]int{}}
}

// MapLit builds a map from a literal's entries.
func MapLit[K, V any](pairs ...Pair[K, V]) *Map[K, V] {
	m := NewMap[K, V]()
	for _, p := range pairs {
		m.Set(p.K, p.V)
	}
	return m
}

func (m *Map[K, V]) find(k K) int {
	if m == nil {
		return -1
	}
	for _, i := range m.idx[keyString(k)] {
		if Equal(m.keys[i], k) {
			return i
		}
	}
	return -1
}

// Get returns the value or the zero value.
func (m *Map[K, V]) Get(k K) V {
	if i := m.find(k); i >= 0 {
		return m.vals[i]
	}
	var zero V
	return zero
}

// GetOK returns the value and whether the key is present.
func (m *Map[K, V]) GetOK(k K) (V, bool) {
	if i := m.find(k); i >= 0 {
		return m.vals[i], true
	}
	var zero V
	return zero, false
}

// Set inserts or replaces.
func (m *Map[K, V]) Set(k K, v V) {
	if m == nil {
		Fatal("assignment to entry in nil map")
	}
	if m.idx == nil {
		m.idx = map[string][]int{}
	}
	h := keyString(k)
	for _, i := range m.idx[h] {
		if Equal(m.keys[i], k) {
			m.vals[i] = v
			return
		}
	}
	m.idx[h] = append(m.idx[h], len(m.keys))
	m.keys = append(m.keys, k)
	m.vals = append(m.vals, v)
}

// Delete removes a key if present.
func (m *Map[K, V]) Delete(k K) {
	i := m.find(k)
	if i < 0 {
		return
	}
	h := keyString(k)
	var keep []int
	for _, j := range m.idx[h] {
		if j != i {
			keep = append(keep, j)
		}
	}
	if len(keep) == 0 {
		delete(m.idx, h)
	} else {
		m.idx[h] = keep
	}
	last := len(m.keys) - 1
	m.keys[i] = m.keys[last]
	m.vals[i] = m.vals[last]
	m.keys = m.keys[:last]
	m.vals = m.vals[:last]
	if i != last {
		nh := keyString(m.keys[i])
		for j, idx := range m.idx[nh] {
			if idx == last {
				m.idx[nh][j] = i
				break
			}
		}
	}
}

// Clear removes every entry.
func (m *Map[K, V]) Clear() {
	if m == nil {
		return
	}
	m.keys = nil
	m.vals = nil
	m.idx = map[string][]int{}
}

// Len returns the entry count.
func (m *Map[K, V]) Len() int32 {
	if m == nil {
		return 0
	}
	return int32(len(m.keys))
}

// Entries returns the entries in Moxie's deterministic key order.
func (m *Map[K, V]) Entries() []Pair[K, V] {
	if m == nil {
		return nil
	}
	out := make([]Pair[K, V], len(m.keys))
	for i := range m.keys {
		out[i] = Pair[K, V]{K: m.keys[i], V: m.vals[i]}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return keyLess(reflect.ValueOf(out[i].K), reflect.ValueOf(out[j].K))
	})
	return out
}

func keyString(k any) string {
	return fmt.Sprintf("%#v", k)
}

// SortedKeys returns a map's keys in the order Moxie ranges a map: ascending
// by the key's encoded value. The comparison is structural and covers the key
// types the language allows.
func SortedKeys[M ~map[K]V, K comparable, V any](m M) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keyLess(reflect.ValueOf(keys[i]), reflect.ValueOf(keys[j]))
	})
	return keys
}

func keyLess(a, b reflect.Value) bool {
	switch a.Kind() {
	case reflect.String:
		return a.String() < b.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int() < b.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return a.Uint() < b.Uint()
	case reflect.Float32, reflect.Float64:
		return a.Float() < b.Float()
	case reflect.Bool:
		return !a.Bool() && b.Bool()
	case reflect.Pointer:
		return a.Pointer() < b.Pointer()
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if keyLess(a.Field(i), b.Field(i)) {
				return true
			}
			if keyLess(b.Field(i), a.Field(i)) {
				return false
			}
		}
		return false
	case reflect.Array:
		for i := 0; i < a.Len(); i++ {
			if keyLess(a.Index(i), b.Index(i)) {
				return true
			}
			if keyLess(b.Index(i), a.Index(i)) {
				return false
			}
		}
		return false
	}
	return fmt.Sprint(a.Interface()) < fmt.Sprint(b.Interface())
}

// Text is a builtin type's String() method: the value formatted as Moxie text.
func Text(x any) []byte { return []byte(format(x)) }

// SliceEqual is slice equality as Moxie defines it: compare the live bytes of
// the two segments. Lengths are compared first, then the element storage.
// Element headers are compared as headers, so two separately built slices of
// text are not equal, and two slices of the same pointer are.
func SliceEqual[T any](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	size := int(unsafe.Sizeof(*new(T))) * len(a)
	pa := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(a))), size)
	pb := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(b))), size)
	return bytes.Equal(pa, pb)
}

// V formats a Moxie value for the fmt shim. Text is printed as text, a Moxie
// Stringer is called, and everything else falls through to fmt.
func V(x any) fmt.Stringer {
	return value{x}
}

type value struct{ v any }

func (x value) String() string { return format(x.v) }

func format(x any) string {
	switch v := x.(type) {
	case nil:
		return "<nil>"
	case []byte:
		return string(v)
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	case error:
		return v.Error()
	case float64:
		return moxieFloat(v, 64)
	case float32:
		return moxieFloat(float64(v), 32)
	}
	rv := reflect.ValueOf(x)
	if rv.Kind() == reflect.Slice && rv.Type().Elem().Kind() == reflect.Uint8 {
		return string(rv.Bytes())
	}
	return fmt.Sprint(x)
}

// TypeDesc boxes a reflect.Type so a Moxie descriptor, which the source models
// as unsafe.Pointer, can cross a function boundary in the Go build.
type typeDesc struct{ t reflect.Type }

var typeDescMu sync.Mutex
var typeDescs = map[reflect.Type]*typeDesc{}

func TypeDesc(t reflect.Type) unsafe.Pointer {
	typeDescMu.Lock()
	defer typeDescMu.Unlock()
	if d, ok := typeDescs[t]; ok {
		return unsafe.Pointer(d)
	}
	d := &typeDesc{t: t}
	typeDescs[t] = d
	return unsafe.Pointer(d)
}

func TypeFromDesc(p unsafe.Pointer) reflect.Type {
	if p == nil {
		return nil
	}
	return (*typeDesc)(p).t
}

// Runify converts Moxie text into runes, the Go target's form of []rune(s).
func Runify(b_ *[]byte) []rune { b := *b_; return []rune(string(b)) }

// SortText orders text slices lexicographically, which is how Moxie orders
// strings; Go's sort would need cmp.Ordered and []byte is not in it.
func SortText[T ~[]byte | ~string](x []T) {
	sort.Slice(x, func(i, j int) bool { return string(x[i]) < string(x[j]) })
}

// errorStringer adapts an error to the fmt.Stringer Moxie's fmt takes.
type errorStringer struct{ err error }

// A nil error prints as Go prints it. Wrapping it unconditionally dereferenced the nil
// interface the moment anything formatted a call that returns an error and succeeded -
// `t.Log(f())` with a nil error was a segmentation fault inside fmt.
func (e errorStringer) String() string {
	if e.err == nil {
		return "<nil>"
	}
	return e.err.Error()
}

func AsErrorStringer(err error) errorStringer { return errorStringer{err: err} }

// SortBytes orders a text's bytes, the Moxie meaning of sorting a string.
func SortBytes(x_ *[]byte) { x := *x_; sort.Slice(x, func(i, j int) bool { return x[i] < x[j] }) }

// CompareText is cmp.Compare for text, which Go's cmp.Ordered excludes.
func CompareText(a_, b_ *[]byte) int32 { a := *a_; b := *b_; return int32(bytes.Compare(a, b)) }

func LessText(a_, b_ *[]byte) bool { a := *a_; b := *b_; return bytes.Compare(a, b) < 0 }

// Reslice is Moxie's subslice: the result is a copy of the segment, and an
// index past the end clamps to an empty slice instead of panicking. Moxie emits
// no bounds check - the programmer owns the indices - so a reslice past the end
// must stay a well-formed view, not a negative length.
func Reslice[T any](s []T, lo, hi int32) []T {
	n := int32(len(s))
	if lo < 0 {
		lo = 0
	}
	if lo > n {
		lo = n
	}
	if hi < lo {
		hi = lo
	}
	if hi > n {
		hi = n
	}
	out := make([]T, hi-lo)
	copy(out, s[lo:hi])
	return out
}

// Reslice3 is the three-index form: max is clamped to the capacity and to the
// high index, and the result is a copy.
func Reslice3[T any](s []T, lo, hi, max int32) []T {
	n := int32(len(s))
	c := int32(cap(s))
	if lo < 0 {
		lo = 0
	}
	if lo > n {
		lo = n
	}
	if hi < lo {
		hi = lo
	}
	if hi > n {
		hi = n
	}
	if max < hi {
		max = hi
	}
	if max > c {
		max = c
	}
	out := make([]T, hi-lo, max-lo)
	copy(out, s[lo:hi])
	return out
}

// rawType is the descriptor shape the runtime package's RawType has: one field
// holding the reflect.Type. A caller converts the pointer to *runtime.RawType and
// reads Kind through it, so the layout is the contract, and one descriptor per
// type keeps pointer identity meaningful where the language compares two.
type rawType struct{ t reflect.Type }

var rawTypes = map[reflect.Type]unsafe.Pointer{}

// TypeOf is Moxie's unsafe.TypeOf: the type descriptor of x.
func TypeOf[T any](x T) unsafe.Pointer {
	t := reflect.TypeOf(x)
	if p, ok := rawTypes[t]; ok {
		return p
	}
	p := unsafe.Pointer(&rawType{t: t})
	rawTypes[t] = p
	return p
}

// Setenv and Unsetenv change the host process environment, which is what the
// syscall package's runtime linknames name: those declarations have no Moxie
// body, and a host operation deserves a host implementation rather than a stub
// that panics.
func Setenv(key_, val_ *[]byte) { _ = gos.Setenv(string(*key_), string(*val_)) }

func Unsetenv(key_ *[]byte) { _ = gos.Unsetenv(string(*key_)) }
