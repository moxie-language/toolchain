package trace

import (
	"moxieout/cmp"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/slices"
)

type mud struct {
	sorted      []edge
	unsorted    []edge
	trackMass   float64
	trackBucket int32
	trackSum    float64
	hist        []float64
}

var mudDegree int32 = 1024

type edge struct {
	x     float64
	delta float64
	dirac float64
}

func (d *mud) add(l float64, r float64, area float64) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*mud).add called on nil"))
	}
	if area == 0 {
		return
	}
	if r < l {
		l, r = r, l
	}

	if l == r {
		d.unsorted = moxierun.Push(d.unsorted, edge{l, 0, area})
	} else {
		delta := area / (r - l)
		_ = delta
		d.unsorted = moxierun.Push(d.unsorted, edge{l, delta, 0}, edge{r, -delta, 0})
	}

	h := d.hist
	_ = h
	lbFloat, lf := math.Modf(l * float64(mudDegree))
	_ = lbFloat
	_ = lf
	lb := int32(lbFloat)
	_ = lb
	if lb >= mudDegree {
		lb, lf = mudDegree-1, 1
	}
	if l == r {
		h[lb] += area
	} else {
		rbFloat, rf := math.Modf(r * float64(mudDegree))
		_ = rbFloat
		_ = rf
		rb := int32(rbFloat)
		_ = rb
		if rb >= mudDegree {
			rb, rf = mudDegree-1, 1
		}
		if lb == rb {
			h[lb] += area
		} else {
			perBucket := area / (r - l) / float64(mudDegree)
			_ = perBucket
			h[lb] += perBucket * (1 - lf)
			h[rb] += perBucket * rf
			for i := lb + 1; i < rb; i++ {
				h[i] += perBucket
			}
		}
	}

	if thresh := float64(d.trackBucket) / float64(mudDegree); l < thresh {
		if r < thresh {
			d.trackSum += area
		} else {
			d.trackSum += area * (thresh - l) / (r - l)
		}
		if d.trackSum >= d.trackMass {

			d.setTrackMass(d.trackMass)
		}
	}
}

func (d *mud) setTrackMass(mass float64) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*mud).setTrackMass called on nil"))
	}
	d.trackMass = mass

	sum := 0.0
	_ = sum
	var newSum float64
	_ = newSum
	for __moxie_i, val := range moxierun.Reslice(d.hist, int32(0), int32(len(d.hist))) {
		_ = __moxie_i
		_ = val
		var i int32 = int32(__moxie_i)
		_ = i
		newSum = sum + val
		if newSum > mass {

			d.trackBucket = i
			d.trackSum = sum
			return
		}
		sum = newSum
	}
	d.trackBucket = int32(len(d.hist))
	d.trackSum = sum
}

func (d *mud) approxInvCumulativeSum() (lower float64, upper float64, okay bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*mud).approxInvCumulativeSum called on nil"))
	}
	if d.trackBucket == int32(len(d.hist)) {
		return math.NaN(), math.NaN(), false
	}
	return float64(d.trackBucket) / float64(mudDegree), float64(d.trackBucket+1) / float64(mudDegree), true
}

func (d *mud) invCumulativeSum(y float64) (x float64, okay bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*mud).invCumulativeSum called on nil"))
	}
	if int32(len(d.sorted)) == 0 && int32(len(d.unsorted)) == 0 {
		return math.NaN(), false
	}

	edges := d.unsorted
	_ = edges
	slices.SortFunc(edges, func(a edge, b edge) int32 {
		return cmp.Compare(a.x, b.x)
	})

	d.unsorted = nil
	if d.sorted == nil {
		d.sorted = edges
	} else {
		oldSorted := d.sorted
		_ = oldSorted
		newSorted := make([]edge, int32(len(oldSorted))+int32(len(edges)))
		_ = newSorted
		var (
			i int32 = int32(0)
			j int32 = int32(0)
		)
		_ = i
		_ = j
		for __moxie_i := range newSorted {
			_ = __moxie_i
			var o int32 = int32(__moxie_i)
			_ = o
			if i >= int32(len(oldSorted)) {
				for k := int32(0); o+k < int32(len(newSorted)); k++ {
					newSorted[o+k] = edges[j+k]
				}
				break
			} else if j >= int32(len(edges)) {
				for k := int32(0); o+k < int32(len(newSorted)); k++ {
					newSorted[o+k] = oldSorted[i+k]
				}
				break
			} else if oldSorted[i].x < edges[j].x {
				newSorted[o] = oldSorted[i]
				i++
			} else {
				newSorted[o] = edges[j]
				j++
			}
		}
		d.sorted = newSorted
	}

	csum, rate, prevX := 0.0, 0.0, 0.0
	_ = csum
	_ = rate
	_ = prevX
	var newCsum float64
	_ = newCsum
	for _, e := range d.sorted {
		_ = e
		newCsum = csum + (e.x-prevX)*rate
		if newCsum >= y {

			if rate == 0 {

				return e.x, true
			}
			return (y-csum)/rate + prevX, true
		}
		newCsum += e.dirac
		if newCsum >= y {

			return e.x, true
		}
		csum, prevX = newCsum, e.x
		rate += e.delta
	}
	return prevX, false
}

//mxtogo:generated stringer
func (v mud) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v edge) String() string {
	return string(moxierun.Render(v))
}
