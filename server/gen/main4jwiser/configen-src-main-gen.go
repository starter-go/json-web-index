package main4jwiser
import (
    p738345ccf "github.com/starter-go/json-web-index/common/api/jwi"
    pb84d6841e "github.com/starter-go/json-web-index/server/app/web/controllers"
     "github.com/starter-go/application"
)

// type pb84d6841e.JwiIndexController in package:github.com/starter-go/json-web-index/server/app/web/controllers
//
// id:com-b84d6841e6ee8e66-controllers-JwiIndexController
// class:class-d1a916a203352fd5d33eabc36896b42e-Controller
// alias:
// scope:singleton
//
type pb84d6841e6_controllers_JwiIndexController struct {
}

func (inst* pb84d6841e6_controllers_JwiIndexController) register(cr application.ComponentRegistry) error {
	r := cr.NewRegistration()
	r.ID = "com-b84d6841e6ee8e66-controllers-JwiIndexController"
	r.Classes = "class-d1a916a203352fd5d33eabc36896b42e-Controller"
	r.Aliases = ""
	r.Scope = "singleton"
	r.NewFunc = inst.new
	r.InjectFunc = inst.inject
	return r.Commit()
}

func (inst* pb84d6841e6_controllers_JwiIndexController) new() any {
    return &pb84d6841e.JwiIndexController{}
}

func (inst* pb84d6841e6_controllers_JwiIndexController) inject(injext application.InjectionExt, instance any) error {
	ie := injext
	com := instance.(*pb84d6841e.JwiIndexController)
	nop(ie, com)

	
    com.JwiSer = inst.getJwiSer(ie)
    com.ConfigURL = inst.getConfigURL(ie)


    return nil
}


func (inst*pb84d6841e6_controllers_JwiIndexController) getJwiSer(ie application.InjectionExt)p738345ccf.Service{
    return ie.GetComponent("#alias-738345ccfb313e4ced6e14735e8d1118-Service").(p738345ccf.Service)
}


func (inst*pb84d6841e6_controllers_JwiIndexController) getConfigURL(ie application.InjectionExt)string{
    return ie.GetString("${json-web-index.server.source-json-file}")
}


