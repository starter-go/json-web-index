package test4jwicom
import (
    p738345ccf "github.com/starter-go/json-web-index/common/api/jwi"
    pff3c19752 "github.com/starter-go/json-web-index/common/src/test/golang/testcom"
     "github.com/starter-go/application"
)

// type pff3c19752.JwiComUnits in package:github.com/starter-go/json-web-index/common/src/test/golang/testcom
//
// id:com-ff3c197522b73446-testcom-JwiComUnits
// class:
// alias:
// scope:singleton
//
type pff3c197522_testcom_JwiComUnits struct {
}

func (inst* pff3c197522_testcom_JwiComUnits) register(cr application.ComponentRegistry) error {
	r := cr.NewRegistration()
	r.ID = "com-ff3c197522b73446-testcom-JwiComUnits"
	r.Classes = ""
	r.Aliases = ""
	r.Scope = "singleton"
	r.NewFunc = inst.new
	r.InjectFunc = inst.inject
	return r.Commit()
}

func (inst* pff3c197522_testcom_JwiComUnits) new() any {
    return &pff3c19752.JwiComUnits{}
}

func (inst* pff3c197522_testcom_JwiComUnits) inject(injext application.InjectionExt, instance any) error {
	ie := injext
	com := instance.(*pff3c19752.JwiComUnits)
	nop(ie, com)

	
    com.Service = inst.getService(ie)
    com.ConfigTestEndpointURL = inst.getConfigTestEndpointURL(ie)


    return nil
}


func (inst*pff3c197522_testcom_JwiComUnits) getService(ie application.InjectionExt)p738345ccf.Service{
    return ie.GetComponent("#alias-738345ccfb313e4ced6e14735e8d1118-Service").(p738345ccf.Service)
}


func (inst*pff3c197522_testcom_JwiComUnits) getConfigTestEndpointURL(ie application.InjectionExt)string{
    return ie.GetString("${unit.jwi-common.end-point-url}")
}


