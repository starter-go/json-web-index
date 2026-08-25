package main4jwicom
import (
    p0d2a11d16 "github.com/starter-go/afs"
    p0ef6f2938 "github.com/starter-go/application"
    pdea5a0f47 "github.com/starter-go/httpagent"
    p5e0a016b8 "github.com/starter-go/json-web-index/common/core"
     "github.com/starter-go/application"
)

// type p5e0a016b8.JwiServiceImpl in package:github.com/starter-go/json-web-index/common/core
//
// id:com-5e0a016b80bf0e46-core-JwiServiceImpl
// class:
// alias:alias-738345ccfb313e4ced6e14735e8d1118-Service
// scope:singleton
//
type p5e0a016b80_core_JwiServiceImpl struct {
}

func (inst* p5e0a016b80_core_JwiServiceImpl) register(cr application.ComponentRegistry) error {
	r := cr.NewRegistration()
	r.ID = "com-5e0a016b80bf0e46-core-JwiServiceImpl"
	r.Classes = ""
	r.Aliases = "alias-738345ccfb313e4ced6e14735e8d1118-Service"
	r.Scope = "singleton"
	r.NewFunc = inst.new
	r.InjectFunc = inst.inject
	return r.Commit()
}

func (inst* p5e0a016b80_core_JwiServiceImpl) new() any {
    return &p5e0a016b8.JwiServiceImpl{}
}

func (inst* p5e0a016b80_core_JwiServiceImpl) inject(injext application.InjectionExt, instance any) error {
	ie := injext
	com := instance.(*p5e0a016b8.JwiServiceImpl)
	nop(ie, com)

	
    com.TheAC = inst.getTheAC(ie)
    com.TheHTC = inst.getTheHTC(ie)
    com.TheFS = inst.getTheFS(ie)


    return nil
}


func (inst*p5e0a016b80_core_JwiServiceImpl) getTheAC(ie application.InjectionExt)p0ef6f2938.Context{
    return ie.GetContext()
}


func (inst*p5e0a016b80_core_JwiServiceImpl) getTheHTC(ie application.InjectionExt)pdea5a0f47.Clients{
    return ie.GetComponent("#alias-dea5a0f47697e78c03558bf00bc7ff9c-Clients").(pdea5a0f47.Clients)
}


func (inst*p5e0a016b80_core_JwiServiceImpl) getTheFS(ie application.InjectionExt)p0d2a11d16.FS{
    return ie.GetComponent("#alias-0d2a11d163e349503a64168a1cdf48a2-FS").(p0d2a11d16.FS)
}


