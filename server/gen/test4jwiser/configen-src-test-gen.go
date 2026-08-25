package test4jwiser
import (
    p3e90a56b8 "github.com/starter-go/json-web-index/server/src/test/golang/testcom"
     "github.com/starter-go/application"
)

// type p3e90a56b8.Example4t in package:github.com/starter-go/json-web-index/server/src/test/golang/testcom
//
// id:com-3e90a56b8bd839e3-testcom-Example4t
// class:
// alias:
// scope:singleton
//
type p3e90a56b8b_testcom_Example4t struct {
}

func (inst* p3e90a56b8b_testcom_Example4t) register(cr application.ComponentRegistry) error {
	r := cr.NewRegistration()
	r.ID = "com-3e90a56b8bd839e3-testcom-Example4t"
	r.Classes = ""
	r.Aliases = ""
	r.Scope = "singleton"
	r.NewFunc = inst.new
	r.InjectFunc = inst.inject
	return r.Commit()
}

func (inst* p3e90a56b8b_testcom_Example4t) new() any {
    return &p3e90a56b8.Example4t{}
}

func (inst* p3e90a56b8b_testcom_Example4t) inject(injext application.InjectionExt, instance any) error {
	ie := injext
	com := instance.(*p3e90a56b8.Example4t)
	nop(ie, com)

	


    return nil
}


