package fips140cache

import "moxieout/moxierun"

type Cache[K any, V any] struct {
	m map[*K]*V
}

func (c *Cache[K, V]) Get(k *K, new func() (*V, error), check func(*V) bool) (v *V, gerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fips140cache.(*Cache[K, V]).Get called on nil"))
	}
	if c.m == nil {
		c.m = map[*K]*V{}
	}
	if v2, ok := c.m[k]; ok {
		if check(v2) {
			return v2, nil
		}
	}
	v1, err := new()
	_ = v1
	_ = err
	if err != nil {
		return nil, err
	}
	c.m[k] = v1
	return v1, nil
}
