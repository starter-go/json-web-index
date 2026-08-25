package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/starter-go/base/lang"
	"github.com/starter-go/json-web-index/common/api/jwi"
)

////////////////////////////////////////////////////////////////////////////////

type innerDiscoverer struct {
	context *myContext
}

// DiscoverWithDomainName implements [jwi.Discoverer].
func (inst *innerDiscoverer) DiscoverWithDomainName(c context.Context, dn string) (*jwi.VO, error) {

	const empty = ""
	dn = strings.TrimSpace(dn)
	dn = strings.ToLower(dn)
	url := "https://" + dn + "/index.json"

	if dn == empty {
		return nil, fmt.Errorf("JWI: the domain-name is empty")
	}

	return inst.DiscoverWithURL(c, lang.URL(url))
}

// DiscoverWithURL implements [jwi.Discoverer].
func (inst *innerDiscoverer) DiscoverWithURL(c context.Context, url lang.URL) (*jwi.VO, error) {

	ser := inst.context.service
	holder := ser.GetHolder()

	cache, err := holder.GetCacheAuto(c, url)
	if err != nil {
		return nil, err
	}

	if cache == nil {
		return nil, fmt.Errorf("JWI: cache is nil")
	}
	if cache.Data == nil {
		return nil, fmt.Errorf("JWI: cache-data is nil")
	}

	return cache.Data, nil
}

func (inst *innerDiscoverer) _impl() jwi.Discoverer {
	return inst
}
