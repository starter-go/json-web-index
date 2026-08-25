package testcom

import (
	"context"
	"encoding/json"
	"time"

	"github.com/starter-go/base/lang"
	"github.com/starter-go/json-web-index/common/api/jwi"
	"github.com/starter-go/units"
	"github.com/starter-go/vlog"
)

type JwiComUnits struct {

	//starter:component

	Service jwi.Service //starter:inject("#")

	ConfigTestEndpointURL string //starter:inject("${unit.jwi-common.end-point-url}")
}

// ListRegistrations implements units.Unit.
func (inst *JwiComUnits) ListRegistrations(list []*units.Registration) []*units.Registration {

	u1 := &units.Registration{
		Name:     "try-jwi-discover",
		Enabled:  true,
		Priority: 11,
		Do:       inst.runTryDiscoverer,
	}

	u2 := &units.Registration{
		Name:     "try-jwi-cache",
		Enabled:  true,
		Priority: 22,
		Do:       inst.runTryCache,
	}

	u3 := &units.Registration{
		Name:     "try-jwi-loader",
		Enabled:  true,
		Priority: 33,
		Do:       inst.runTryLoader,
	}

	list = append(list, u1, u2, u3)
	return list
}

func (inst *JwiComUnits) runTryLoader(cc context.Context) error {

	ser := inst.Service
	loader := ser.GetLoader()
	url := inst.ConfigTestEndpointURL

	view, err := loader.Load(cc, lang.URL(url))
	if (view != nil) && (err == nil) {

		vlog.Info("try load with URL '%s'", url)
		inst.innerLogView(view)

	}

	return err
}

func (inst *JwiComUnits) runTryCache(cc context.Context) error {

	ser := inst.Service
	holder := ser.GetHolder()
	url := inst.ConfigTestEndpointURL

	cache, err := holder.GetCacheAuto(cc, lang.URL(url))
	if (cache != nil) && (err == nil) {

		vlog.Info("try holder_get_cache with URL '%s'", url)
		inst.innerLogView(cache.Data)

	}

	const step = time.Second / 3
	ttl := time.Second * 10
	index := 0
	disc := ser.GetDiscoverer()

	for ttl > 0 {

		view, err := disc.DiscoverWithURL(cc, lang.URL(url))
		if err != nil {
			vlog.Error("%s", err.Error())
		}

		count := len(view.Services)

		// bin, err := json.Marshal(view)
		// if err != nil {
		// 	vlog.Error("%s", err.Error())
		// }
		// txt := string(bin)

		vlog.Info("retry-jwi[%d]: fetch from cache, count(services) = %d", index, count)

		time.Sleep(step)
		index++
		ttl -= step
	}

	return nil
}

func (inst *JwiComUnits) runTryDiscoverer(cc context.Context) error {

	ser := inst.Service
	disc := ser.GetDiscoverer()
	url := inst.ConfigTestEndpointURL

	view, err := disc.DiscoverWithURL(cc, lang.URL(url))
	if (view != nil) && (err == nil) {
		vlog.Info("try discover with URL '%s'", url)
		inst.innerLogView(view)
	}

	return nil
}

func (inst *JwiComUnits) innerLogView(v *jwi.VO) {
	bin, err := json.MarshalIndent(v, "", "\t")
	if err == nil && bin != nil {
		txt := string(bin)
		vlog.Info("index.json = %s", txt)
	}
}

func (inst *JwiComUnits) _impl() units.Unit {
	return inst
}
