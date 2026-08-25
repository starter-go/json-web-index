package jwi

import (
	"context"
	"time"

	"github.com/starter-go/base/lang"
)

type Service interface {
	GetLoader() Loader

	GetDiscoverer() Discoverer

	GetHolder() Holder
}

type Discoverer interface {
	DiscoverWithURL(c context.Context, url lang.URL) (*VO, error)

	DiscoverWithDomainName(c context.Context, dn string) (*VO, error)
}

type Holder interface {
	GetCache(c context.Context, url lang.URL, reload bool) (*Cache, error)

	GetCacheAuto(c context.Context, url lang.URL) (*Cache, error)
}

type Cache struct {
	Domain   string
	URL      lang.URL
	LoadedAt time.Time
	TTL      time.Duration
	Data     *VO
}

type Loader interface {

	// 这里的url, 可以是: [ '/' , 'file:/' | 'res:/' | 'http:/' | 'https:/' ]
	Load(c context.Context, url lang.URL) (*VO, error)
}
