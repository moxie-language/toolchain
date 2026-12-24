package moxierun

import (
	"errors"
	"testing"
)

type cLeaf struct {
	N int32
	S []byte
}

type cMsg struct {
	A []*cLeaf
	M map[string]int32
	E error
}

func TestCodecRoundTrip(t *testing.T) {
	shared := &cLeaf{N: 7, S: []byte("x")}
	in := cMsg{
		A: []*cLeaf{shared, shared},
		M: map[string]int32{"a": 1, "b": 2},
		E: errors.New("boom"),
	}
	b, err := Encode(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Decode[cMsg](b)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.A) != 2 || out.A[0] != out.A[1] {
		t.Fatalf("identity lost: %p %p", out.A[0], out.A[1])
	}
	if out.A[0].N != 7 || string(out.A[0].S) != "x" {
		t.Fatalf("leaf mismatch: %+v", out.A[0])
	}
	if out.M["a"] != 1 || out.M["b"] != 2 {
		t.Fatalf("map mismatch: %v", out.M)
	}
	if out.E == nil || out.E.Error() != "boom" {
		t.Fatalf("error mismatch: %v", out.E)
	}
}

func TestCodecMapDeterministic(t *testing.T) {
	m := map[string]int32{"z": 1, "a": 2, "m": 3}
	b1, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		b2, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if string(b1) != string(b2) {
			t.Fatal("map encoding is not deterministic")
		}
	}
}
