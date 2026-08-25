package core

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/starter-go/base/lang"
	"github.com/starter-go/json-web-index/common/api/jwi"
)

type innerHolder struct {
	context *myContext
	mu      sync.Mutex
	table   map[singleCacheKey]*singleCacheHolder
}

func (inst *innerHolder) init(context *myContext) {
	inst.context = context
	inst.table = make(map[singleCacheKey]*singleCacheHolder)
}

func (inst *innerHolder) innerGetKey(u lang.URL) singleCacheKey {
	u2, err := url.Parse(u.String())
	if err != nil {
		return "ERROR"
	}
	return singleCacheKey(u2.Host)
}

func (inst *innerHolder) innerGetDomain(u lang.URL) string {
	u2, err := url.Parse(u.String())
	if err != nil {
		return err.Error()
	}
	return u2.Hostname()
}

func (inst *innerHolder) innerGetTTL(v *jwi.VO) time.Duration {

	if v == nil {
		return 0
	}

	all := v.Services
	min := time.Hour * 24
	const limit = time.Second

	if len(all) == 0 {
		return limit
	}

	for _, it := range all {
		ttl := it.TTL.Duration()
		if ttl < min {
			min = ttl
		}
	}

	if min < limit {
		min = limit
	}

	return min
}

// GetCache implements [jwi.Holder].
func (inst *innerHolder) GetCache(c context.Context, url lang.URL, reload bool) (*jwi.Cache, error) {

	mu := &inst.mu
	mu.Lock()
	defer mu.Unlock()

	var err error
	key := inst.innerGetKey(url)
	tab := inst.table
	h := tab[key]

	if h == nil {
		reload = true
		h = new(singleCacheHolder)
		h.key = key
	}

	if reload {
		err = inst.innerLoadCache(c, url, h)
	}

	if h.cache == nil {
		if err == nil {
			err = fmt.Errorf("no cached data")
		}
		return nil, err
	}

	tab[key] = h

	return h.cache, nil
}

func (inst *innerHolder) innerLoadCache(c context.Context, url lang.URL, dst *singleCacheHolder) error {

	ser := inst.context.service
	loader := ser.GetLoader()
	cache := new(jwi.Cache)

	vo, err := loader.Load(c, url)
	if err != nil {
		return err
	}

	domain := inst.innerGetDomain(url)
	ttl := inst.innerGetTTL(vo)

	cache.LoadedAt = time.Now()
	cache.Data = vo
	cache.TTL = ttl
	cache.Domain = domain
	cache.URL = url

	dst.cache = cache
	return nil
}

// GetCacheAuto implements [jwi.Holder].
func (inst *innerHolder) GetCacheAuto(c context.Context, url lang.URL) (*jwi.Cache, error) {

	const (
		reload_yes = true
		reload_not = false
	)

	cache, err := inst.GetCache(c, url, reload_not)
	if err != nil {
		return nil, err
	}

	now := lang.Now()
	t0 := lang.NewTime(cache.LoadedAt)
	t1 := t0.Add(-time.Second)
	t2 := t0.Add(cache.TTL)
	if (t1 < now) && (now < t2) {
		return cache, nil
	}

	return inst.GetCache(c, url, reload_yes)
}

func (inst *innerHolder) _impl() jwi.Holder {
	return inst
}
