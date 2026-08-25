package core

import (
	"github.com/starter-go/afs"
	"github.com/starter-go/application"
	"github.com/starter-go/httpagent"
	"github.com/starter-go/json-web-index/common/api/jwi"
)

type JwiServiceImpl struct {

	//starter:component

	_as func(jwi.Service) //starter:as("#")

	TheAC  application.Context //starter:inject("context")
	TheHTC httpagent.Clients   //starter:inject("#")
	TheFS  afs.FS              //starter:inject("#")

	mContext *myContext
}

func (inst *JwiServiceImpl) innerGetContext() *myContext {
	ctx := inst.mContext
	if ctx == nil {
		ctx = new(myContext)
		ctx.ac = inst.TheAC
		ctx.ht = inst.TheHTC
		ctx.fs = inst.TheFS
		ctx.service = inst
		inst.mContext = ctx
	}
	return ctx
}

// GetDiscoverer implements [jwi.Service].
func (inst *JwiServiceImpl) GetDiscoverer() jwi.Discoverer {
	ctx := inst.innerGetContext()
	d := ctx.discoverer
	if d == nil {
		disc := new(innerDiscoverer)
		disc.context = ctx
		d = disc
		ctx.discoverer = disc
	}
	return d
}

// GetHolder implements [jwi.Service].
func (inst *JwiServiceImpl) GetHolder() jwi.Holder {
	ctx := inst.innerGetContext()
	h := ctx.holder
	if h == nil {
		holder := new(innerHolder)

		// holder.context = ctx
		holder.init(ctx)

		h = holder
		ctx.holder = holder
	}
	return h
}

// GetLoader implements [jwi.Service].
func (inst *JwiServiceImpl) GetLoader() jwi.Loader {
	ctx := inst.innerGetContext()
	l := ctx.loader
	if l == nil {
		loader := new(innerLoader)
		loader.context = ctx
		l = loader
		ctx.loader = loader
	}
	return l
}

func (inst *JwiServiceImpl) _impl() jwi.Service {
	return inst
}
