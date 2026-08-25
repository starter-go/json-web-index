package jwiserver

import (
	"github.com/starter-go/application"
	"github.com/starter-go/json-web-index/common/modules/jwicommon"
	"github.com/starter-go/json-web-index/server"
	"github.com/starter-go/json-web-index/server/gen/main4jwiser"
	"github.com/starter-go/json-web-index/server/gen/test4jwiser"
	"github.com/starter-go/libgin/modules/libgin"
	"github.com/starter-go/starter"
	"github.com/starter-go/units/modules/units"
)

func Module() application.Module {
	return ModuleForMain()
}

func ModuleForMain() application.Module {

	mb := server.BuildModuleForMain()
	mb.Components(main4jwiser.ExportComponents)

	mb.Depend(starter.Module())
	mb.Depend(libgin.Module())
	mb.Depend(jwicommon.Module())

	return mb.Create()
}

func ModuleForTest() application.Module {

	mb := server.BuildModuleForTest()
	mb.Components(test4jwiser.ExportComponents)

	mb.Depend(Module())
	mb.Depend(units.Module())

	return mb.Create()
}
