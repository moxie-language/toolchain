package image

import (
	"moxieout/image/color"
	"moxieout/math/bits"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type Point struct {
	X int32
	Y int32
}

func (p Point) String() (out string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("("), []byte(strconv.Itoa(p.X)), moxierun.Lit(","), []byte(strconv.Itoa(p.Y)), moxierun.Lit(")")}))
}

func (p *Point) Add(q Point) (out Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Point).Add called on nil"))
	}
	return Point{p.X + q.X, p.Y + q.Y}
}

func (p *Point) Sub(q Point) (out Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Point).Sub called on nil"))
	}
	return Point{p.X - q.X, p.Y - q.Y}
}

func (p *Point) Mul(k int32) (out Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Point).Mul called on nil"))
	}
	return Point{p.X * k, p.Y * k}
}

func (p *Point) Div(k int32) (out Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Point).Div called on nil"))
	}
	return Point{p.X / k, p.Y / k}
}

func (p *Point) In(r Rectangle) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Point).In called on nil"))
	}
	return r.Min.X <= p.X && p.X < r.Max.X && r.Min.Y <= p.Y && p.Y < r.Max.Y
}

func (p *Point) Mod(r Rectangle) (out Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Point).Mod called on nil"))
	}
	w, h := r.Dx(), r.Dy()
	_ = w
	_ = h
	q := p.Sub(r.Min)
	_ = q
	q.X = q.X % w
	if q.X < 0 {
		q.X += w
	}
	q.Y = q.Y % h
	if q.Y < 0 {
		q.Y += h
	}
	return q.Add(r.Min)
}

func (p *Point) Eq(q Point) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Point).Eq called on nil"))
	}
	return *p == q
}

func ZP() (out Point) { return Point{} }

func Pt(X int32, Y int32) (out Point) { return Point{X, Y} }

type Rectangle struct {
	Min Point
	Max Point
}

func (r Rectangle) String() (out string) {
	return string(moxierun.ConcatN([][]byte{[]byte(r.Min.String()), moxierun.Lit("-"), []byte(r.Max.String())}))
}

func (r *Rectangle) Dx() (out int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Dx called on nil"))
	}
	return r.Max.X - r.Min.X
}

func (r *Rectangle) Dy() (out int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Dy called on nil"))
	}
	return r.Max.Y - r.Min.Y
}

func (r *Rectangle) Size() (out Point) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Size called on nil"))
	}
	return Point{r.Max.X - r.Min.X, r.Max.Y - r.Min.Y}
}

func (r *Rectangle) Add(p Point) (out Rectangle) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Add called on nil"))
	}
	return Rectangle{Point{r.Min.X + p.X, r.Min.Y + p.Y}, Point{r.Max.X + p.X, r.Max.Y + p.Y}}
}

func (r *Rectangle) Sub(p Point) (out Rectangle) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Sub called on nil"))
	}
	return Rectangle{Point{r.Min.X - p.X, r.Min.Y - p.Y}, Point{r.Max.X - p.X, r.Max.Y - p.Y}}
}

func (r *Rectangle) Inset(n int32) (out Rectangle) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Inset called on nil"))
	}
	if r.Dx() < 2*n {
		r.Min.X = (r.Min.X + r.Max.X) / 2
		r.Max.X = r.Min.X
	} else {
		r.Min.X += n
		r.Max.X -= n
	}
	if r.Dy() < 2*n {
		r.Min.Y = (r.Min.Y + r.Max.Y) / 2
		r.Max.Y = r.Min.Y
	} else {
		r.Min.Y += n
		r.Max.Y -= n
	}
	return *r
}

func (r *Rectangle) Intersect(s Rectangle) (out Rectangle) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Intersect called on nil"))
	}
	if r.Min.X < s.Min.X {
		r.Min.X = s.Min.X
	}
	if r.Min.Y < s.Min.Y {
		r.Min.Y = s.Min.Y
	}
	if r.Max.X > s.Max.X {
		r.Max.X = s.Max.X
	}
	if r.Max.Y > s.Max.Y {
		r.Max.Y = s.Max.Y
	}

	if r.Empty() {
		return Rectangle{}
	}
	return *r
}

func (r *Rectangle) Union(s Rectangle) (out Rectangle) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Union called on nil"))
	}
	if r.Empty() {
		return s
	}
	if s.Empty() {
		return *r
	}
	if r.Min.X > s.Min.X {
		r.Min.X = s.Min.X
	}
	if r.Min.Y > s.Min.Y {
		r.Min.Y = s.Min.Y
	}
	if r.Max.X < s.Max.X {
		r.Max.X = s.Max.X
	}
	if r.Max.Y < s.Max.Y {
		r.Max.Y = s.Max.Y
	}
	return *r
}

func (r *Rectangle) Empty() (ok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Empty called on nil"))
	}
	return r.Min.X >= r.Max.X || r.Min.Y >= r.Max.Y
}

func (r *Rectangle) Eq(s Rectangle) (ok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Eq called on nil"))
	}
	return *r == s || r.Empty() && s.Empty()
}

func (r *Rectangle) Overlaps(s Rectangle) (ok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Overlaps called on nil"))
	}
	return !r.Empty() && !s.Empty() && r.Min.X < s.Max.X && s.Min.X < r.Max.X && r.Min.Y < s.Max.Y && s.Min.Y < r.Max.Y
}

func (r *Rectangle) In(s Rectangle) (ok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).In called on nil"))
	}
	if r.Empty() {
		return true
	}

	return s.Min.X <= r.Min.X && r.Max.X <= s.Max.X && s.Min.Y <= r.Min.Y && r.Max.Y <= s.Max.Y
}

func (r *Rectangle) Canon() (out Rectangle) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Canon called on nil"))
	}
	if r.Max.X < r.Min.X {
		r.Min.X, r.Max.X = r.Max.X, r.Min.X
	}
	if r.Max.Y < r.Min.Y {
		r.Min.Y, r.Max.Y = r.Max.Y, r.Min.Y
	}
	return *r
}

func (r *Rectangle) At(x int32, y int32) (out color.Color) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).At called on nil"))
	}
	pt := Point{x, y}
	_ = pt
	if pt.In(*r) {
		return color.Opaque()
	}
	return color.Transparent()
}

func (r *Rectangle) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).RGBA64At called on nil"))
	}
	pt := Point{x, y}
	_ = pt
	if pt.In(*r) {
		return color.RGBA64{0xffff, 0xffff, 0xffff, 0xffff}
	}
	return color.RGBA64{}
}

func (r *Rectangle) Bounds() (out Rectangle) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).Bounds called on nil"))
	}
	return *r
}

func (r *Rectangle) ColorModel() (out color.Model) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Rectangle).ColorModel called on nil"))
	}
	return color.Alpha16Model()
}

func ZR() (out Rectangle) { return Rectangle{} }

func Rect(x0 int32, y0 int32, x1 int32, y1 int32) (out Rectangle) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	return Rectangle{Point{x0, y0}, Point{x1, y1}}
}

func mul3NonNeg(x int32, y int32, z int32) (out int32) {
	if (x < 0) || (y < 0) || (z < 0) {
		return -1
	}
	hi, lo := bits.Mul64(uint64(x), uint64(y))
	_ = hi
	_ = lo
	if hi != 0 {
		return -1
	}
	hi, lo = bits.Mul64(lo, uint64(z))
	if hi != 0 {
		return -1
	}
	a := int32(lo)
	_ = a
	if (a < 0) || (uint64(a) != lo) {
		return -1
	}
	return a
}

func add2NonNeg(x int32, y int32) (out int32) {
	if (x < 0) || (y < 0) {
		return -1
	}
	a := x + y
	_ = a
	if a < 0 {
		return -1
	}
	return a
}
