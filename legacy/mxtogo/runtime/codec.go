package moxierun

// Domain codec: one deterministic binary form for values that cross a spawn
// boundary, used by the native stdio transport and the wasm port transport.
//
// Layout: a tag byte per value. Pointers, slices and maps are entered in an
// object table in encounter order and repeated references emit a ref tag, so
// identity inside one message survives the round trip. Maps are written in
// ascending encoded-key order, so the bytes do not depend on Go map iteration.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
)

const (
	ctagNil = iota
	ctagFalse
	ctagTrue
	ctagInt
	ctagUint
	ctagFloat32
	ctagFloat64
	ctagBytes
	ctagSlice
	ctagStruct
	ctagMap
	ctagPtr
	ctagError
	ctagRef
)

type coder struct {
	buf  []byte
	refs map[uintptr]uint32
	next uint32
}

// Encode returns the domain encoding of v.
func Encode(v any) ([]byte, error) {
	c := &coder{refs: map[uintptr]uint32{}}
	if err := c.value(reflect.ValueOf(v)); err != nil {
		return nil, err
	}
	return c.buf, nil
}

// Decode reads one domain-encoded value into a T.
func Decode[T any](b_ *[]byte) (T, error) {
	b := *b_
	var zero T
	v, err := decodeValue(&b, reflect.TypeOf(zero))
	if err != nil {
		return zero, err
	}
	return v.Interface().(T), nil
}

// decodeValue is Decode without the generic instantiation, so a TinyGo build
// does not have to generate a dictionary for every element type.
func decodeValue(b_ *[]byte, t reflect.Type) (reflect.Value, error) {
	b := *b_
	d := &decoder{buf: b, refs: map[uint32]reflect.Value{}}
	v := reflect.New(t).Elem()
	if err := d.value(v); err != nil {
		return reflect.Value{}, err
	}
	if d.pos != len(d.buf) {
		return reflect.Value{}, fmt.Errorf("moxie codec: %d trailing bytes", len(d.buf)-d.pos)
	}
	return v, nil
}

func (c *coder) tag(t byte) { c.buf = append(c.buf, t) }

func (c *coder) uv(n uint64) { c.buf = binary.AppendUvarint(c.buf, n) }

func (c *coder) key(v reflect.Value) uintptr {
	switch v.Kind() {
	case reflect.Pointer:
		return v.Pointer()
	case reflect.Slice:
		return v.Pointer()
	case reflect.Map:
		return v.Pointer()
	}
	return 0
}

func (c *coder) value(v reflect.Value) error {
	if !v.IsValid() {
		c.tag(ctagNil)
		return nil
	}
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			c.tag(ctagTrue)
		} else {
			c.tag(ctagFalse)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		c.tag(ctagInt)
		c.uv(uint64(v.Int()) << 1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		c.tag(ctagUint)
		c.uv(v.Uint())
	case reflect.Float32:
		c.tag(ctagFloat32)
		c.buf = binary.LittleEndian.AppendUint32(c.buf, math.Float32bits(float32(v.Float())))
	case reflect.Float64:
		c.tag(ctagFloat64)
		c.buf = binary.LittleEndian.AppendUint64(c.buf, math.Float64bits(v.Float()))
	case reflect.String:
		c.tag(ctagBytes)
		c.uv(uint64(v.Len()))
		c.buf = append(c.buf, v.String()...)
	case reflect.Slice:
		if v.IsNil() {
			c.tag(ctagNil)
			return nil
		}
		if k := c.key(v); k != 0 {
			if id, ok := c.refs[k]; ok {
				c.tag(ctagRef)
				c.uv(uint64(id))
				return nil
			}
			c.refs[k] = c.next
			c.next++
		}
		c.tag(ctagSlice)
		c.uv(uint64(v.Len()))
		for i := 0; i < v.Len(); i++ {
			if err := c.value(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Struct:
		c.tag(ctagStruct)
		for i := 0; i < v.NumField(); i++ {
			if !v.Type().Field(i).IsExported() {
				return fmt.Errorf("moxie codec: unexported field %s", v.Type().Field(i).Name)
			}
			if err := c.value(v.Field(i)); err != nil {
				return err
			}
		}
	case reflect.Pointer:
		if v.IsNil() {
			c.tag(ctagNil)
			return nil
		}
		if k := c.key(v); k != 0 {
			if id, ok := c.refs[k]; ok {
				c.tag(ctagRef)
				c.uv(uint64(id))
				return nil
			}
			c.refs[k] = c.next
			c.next++
		}
		c.tag(ctagPtr)
		return c.value(v.Elem())
	case reflect.Map:
		if v.IsNil() {
			c.tag(ctagNil)
			return nil
		}
		if k := c.key(v); k != 0 {
			if id, ok := c.refs[k]; ok {
				c.tag(ctagRef)
				c.uv(uint64(id))
				return nil
			}
			c.refs[k] = c.next
			c.next++
		}
		type pair struct{ k, v []byte }
		pairs := make([]pair, 0, v.Len())
		it := v.MapRange()
		for it.Next() {
			var kb, vb coder
			kb.refs = map[uintptr]uint32{}
			vb.refs = map[uintptr]uint32{}
			if err := kb.value(it.Key()); err != nil {
				return err
			}
			if err := vb.value(it.Value()); err != nil {
				return err
			}
			pairs = append(pairs, pair{kb.buf, vb.buf})
		}
		sort.Slice(pairs, func(i, j int) bool { return string(pairs[i].k) < string(pairs[j].k) })
		c.tag(ctagMap)
		c.uv(uint64(len(pairs)))
		for _, p := range pairs {
			c.buf = append(c.buf, p.k...)
			c.buf = append(c.buf, p.v...)
		}
	case reflect.Interface:
		if v.IsNil() {
			c.tag(ctagNil)
			return nil
		}
		if err, ok := v.Interface().(error); ok {
			c.tag(ctagError)
			s := err.Error()
			c.uv(uint64(len(s)))
			c.buf = append(c.buf, s...)
			return nil
		}
		return fmt.Errorf("moxie codec: interface %s cannot cross a domain", v.Type())
	case reflect.Chan, reflect.Func:
		return fmt.Errorf("moxie codec: %s cannot cross a domain", v.Kind())
	default:
		return fmt.Errorf("moxie codec: unsupported kind %s", v.Kind())
	}
	return nil
}

type decoder struct {
	buf  []byte
	pos  int
	refs map[uint32]reflect.Value
}

func (d *decoder) byte() (byte, error) {
	if d.pos >= len(d.buf) {
		return 0, errors.New("moxie codec: short frame")
	}
	b := d.buf[d.pos]
	d.pos++
	return b, nil
}

func (d *decoder) uv() (uint64, error) {
	n, k := binary.Uvarint(d.buf[d.pos:])
	if k <= 0 {
		return 0, errors.New("moxie codec: bad varint")
	}
	d.pos += k
	return n, nil
}

func (d *decoder) value(v reflect.Value) error {
	t, err := d.byte()
	if err != nil {
		return err
	}
	if t == ctagNil {
		v.SetZero()
		return nil
	}
	if t == ctagRef {
		id, err := d.uv()
		if err != nil {
			return err
		}
		src, ok := d.refs[uint32(id)]
		if !ok {
			return fmt.Errorf("moxie codec: unknown ref %d", id)
		}
		v.Set(src)
		return nil
	}
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(t == ctagTrue)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := d.uv()
		if err != nil {
			return err
		}
		v.SetInt(int64(n >> 1))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n, err := d.uv()
		if err != nil {
			return err
		}
		v.SetUint(n)
	case reflect.Float32:
		if d.pos+4 > len(d.buf) {
			return errors.New("moxie codec: short float32")
		}
		v.SetFloat(float64(math.Float32frombits(binary.LittleEndian.Uint32(d.buf[d.pos:]))))
		d.pos += 4
	case reflect.Float64:
		if d.pos+8 > len(d.buf) {
			return errors.New("moxie codec: short float64")
		}
		v.SetFloat(math.Float64frombits(binary.LittleEndian.Uint64(d.buf[d.pos:])))
		d.pos += 8
	case reflect.String:
		n, err := d.uv()
		if err != nil {
			return err
		}
		if d.pos+int(n) > len(d.buf) {
			return errors.New("moxie codec: short string")
		}
		v.SetString(string(d.buf[d.pos : d.pos+int(n)]))
		d.pos += int(n)
	case reflect.Slice:
		n, err := d.uv()
		if err != nil {
			return err
		}
		s := reflect.MakeSlice(v.Type(), int(n), int(n))
		id := uint32(len(d.refs))
		d.refs[id] = s
		for i := 0; i < int(n); i++ {
			if err := d.value(s.Index(i)); err != nil {
				return err
			}
		}
		v.Set(s)
	case reflect.Pointer:
		p := reflect.New(v.Type().Elem())
		id := uint32(len(d.refs))
		d.refs[id] = p
		if err := d.value(p.Elem()); err != nil {
			return err
		}
		v.Set(p)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if err := d.value(v.Field(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		n, err := d.uv()
		if err != nil {
			return err
		}
		m := reflect.MakeMapWithSize(v.Type(), int(n))
		id := uint32(len(d.refs))
		d.refs[id] = m
		for i := 0; i < int(n); i++ {
			k := reflect.New(v.Type().Key()).Elem()
			val := reflect.New(v.Type().Elem()).Elem()
			if err := d.value(k); err != nil {
				return err
			}
			if err := d.value(val); err != nil {
				return err
			}
			m.SetMapIndex(k, val)
		}
		v.Set(m)
	case reflect.Interface:
		if t != ctagError {
			return errors.New("moxie codec: only error crosses as an interface")
		}
		n, err := d.uv()
		if err != nil {
			return err
		}
		if d.pos+int(n) > len(d.buf) {
			return errors.New("moxie codec: short error")
		}
		v.Set(reflect.ValueOf(errors.New(string(d.buf[d.pos : d.pos+int(n)]))))
		d.pos += int(n)
	default:
		return fmt.Errorf("moxie codec: unsupported kind %s", v.Kind())
	}
	return nil
}
