package diff

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
)

type pair struct {
	x int32
	y int32
}

func Diff(oldName []byte, old []byte, newName []byte, new []byte) (ret []byte) {
	if bytes.Equal(old, new) {
		return nil
	}
	x := lines(old)
	_ = x
	y := lines(new)
	_ = y

	var out bytes.Buffer
	_ = out
	fmt.Fprintf(&out, moxierun.Lit("diff %s %s\n"), oldName, newName)
	fmt.Fprintf(&out, moxierun.Lit("--- %s\n"), oldName)
	fmt.Fprintf(&out, moxierun.Lit("+++ %s\n"), newName)

	var (
		done  pair
		chunk pair
		count pair
		ctext [][]byte
	)
	_ = done
	_ = chunk
	_ = count
	_ = ctext

	for _, m := range tgs(x, y) {
		_ = m
		if m.x < done.x {

			continue
		}

		start := m
		_ = start
		for start.x > done.x && start.y > done.y && moxierun.BytesEqual(x[start.x-1], y[start.y-1]) {
			start.x--
			start.y--
		}
		end := m
		_ = end
		for end.x < int32(len(x)) && end.y < int32(len(y)) && moxierun.BytesEqual(x[end.x], y[end.y]) {
			end.x++
			end.y++
		}

		for _, s := range moxierun.Reslice(x, int32(done.x), int32(start.x)) {
			_ = s
			ctext = moxierun.Push(ctext, moxierun.Concat(moxierun.Lit("-"), []byte(s)))
			count.x++
		}
		for _, s := range moxierun.Reslice(y, int32(done.y), int32(start.y)) {
			_ = s
			ctext = moxierun.Push(ctext, moxierun.Concat(moxierun.Lit("+"), []byte(s)))
			count.y++
		}

		var C int32 = 3
		_ = C
		if (end.x < int32(len(x)) || end.y < int32(len(y))) && (end.x-start.x < C || (int32(len(ctext)) > 0 && end.x-start.x < 2*C)) {
			for _, s := range moxierun.Reslice(x, int32(start.x), int32(end.x)) {
				_ = s
				ctext = moxierun.Push(ctext, moxierun.Concat(moxierun.Lit(" "), []byte(s)))
				count.x++
				count.y++
			}
			done = end
			continue
		}

		if int32(len(ctext)) > 0 {
			n := end.x - start.x
			_ = n
			if n > C {
				n = C
			}
			for _, s := range moxierun.Reslice(x, int32(start.x), int32(start.x+n)) {
				_ = s
				ctext = moxierun.Push(ctext, moxierun.Concat(moxierun.Lit(" "), []byte(s)))
				count.x++
				count.y++
			}
			done = pair{start.x + n, start.y + n}

			if count.x > 0 {
				chunk.x++
			}
			if count.y > 0 {
				chunk.y++
			}
			fmt.Fprintf(&out, moxierun.Lit("@@ -%d,%d +%d,%d @@\n"), chunk.x, count.x, chunk.y, count.y)
			for _, s := range ctext {
				_ = s
				out.WriteString(s)
			}
			count.x = 0
			count.y = 0
			ctext = moxierun.Resize(ctext, 0)
		}

		if end.x >= int32(len(x)) && end.y >= int32(len(y)) {
			break
		}

		chunk = pair{end.x - C, end.y - C}
		for _, s := range moxierun.Reslice(x, int32(chunk.x), int32(end.x)) {
			_ = s
			ctext = moxierun.Push(ctext, moxierun.Concat(moxierun.Lit(" "), []byte(s)))
			count.x++
			count.y++
		}
		done = end
	}
	return []byte(out.Bytes())
}

func lines(x []byte) (out [][]byte) {
	l := bytes.SplitAfter([]byte(x), moxierun.Lit("\n"))
	_ = l
	if int32(len(l[int32(len(l))-1])) == 0 {
		l = moxierun.Resize(l, int32(len(l))-1)
	} else {

		l[int32(int32(len(l)))-1] = moxierun.Concat([]byte(l[int32(int32(len(l)))-1]), moxierun.Lit("\n\\ No newline at end of file\n"))
	}
	return l
}

func tgs(x [][]byte, y [][]byte) (out []pair) {

	m := map[string]int32{}
	_ = m
	for _, s := range x {
		_ = s
		if c := m[string(s)]; c > -2 {
			m[string(s)] = c - 1
		}
	}
	for _, s := range y {
		_ = s
		if c := m[string(s)]; c > -8 {
			m[string(s)] = c - 4
		}
	}

	var xi, yi, inv []int32
	_ = xi
	_ = yi
	_ = inv
	for __moxie_i, s := range y {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		if m[string(s)] == -1+-4 {
			m[string(s)] = int32(len(yi))
			yi = moxierun.Push(yi, i)
		}
	}
	for __moxie_i, s := range x {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		if j, ok := m[string(s)]; ok && j >= 0 {
			xi = moxierun.Push(xi, i)
			inv = moxierun.Push(inv, j)
		}
	}

	J := inv
	_ = J
	var n int32 = int32(len(xi))
	_ = n
	T := make([]int32, n)
	_ = T
	L := make([]int32, n)
	_ = L
	for __moxie_i := range T {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		T[i] = n + 1
	}
	for i := int32(0); i < n; i++ {
		var (
			lo       = int32(0)
			hi int32 = int32(n)
		)
		_ = lo
		_ = hi
		for lo < hi {
			h := int32(uint32(lo+hi) >> 1)
			_ = h
			if T[h] >= J[i] {
				hi = h
			} else {
				lo = h + 1
			}
		}
		kb := lo
		_ = kb
		T[kb] = J[i]
		L[i] = kb + 1
	}
	var k int32 = 0
	_ = k
	for _, v := range L {
		_ = v
		if k < v {
			k = v
		}
	}
	seq := make([]pair, 2+k)
	_ = seq
	seq[1+k] = pair{int32(len(x)), int32(len(y))}
	var lastj int32 = n
	_ = lastj
	for i := int32(n - 1); i >= 0; i-- {
		if L[i] == k && J[i] < lastj {
			seq[k] = pair{xi[i], yi[J[i]]}
			k--
		}
	}
	seq[0] = pair{0, 0}
	return seq
}

//mxtogo:generated stringer
func (v pair) String() string {
	return string(moxierun.Render(v))
}
