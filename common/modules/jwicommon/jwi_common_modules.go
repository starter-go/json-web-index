package jwicommon

import (
	"github.com/starter-go/application"
	"github.com/starter-go/httpagent/modules/httpagent"
	"github.com/starter-go/json-web-index/common"
	"github.com/starter-go/json-web-index/common/gen/main4jwicom"
	"github.com/starter-go/json-web-index/common/gen/test4jwicom"
	"github.com/starter-go/libafs/modules/libafs"
	"github.com/starter-go/starter"
	"github.com/starter-go/units/modules/units"
)

func Module() application.Module {
	return ModuleForMain()
}

func ModuleForTest() application.Module {

	mb := common.BuildModuleForTest()
	mb.Components(test4jwicom.ExportComponents)

	mb.Depend(ModuleForMain())
	mb.Depend(units.Module())

	return mb.Create()
}

func ModuleForMain() application.Module {

	mb := common.BuildModuleForMain()
	mb.Components(main4jwicom.ExportComponents)

	mb.Depend(starter.Module())
	mb.Depend(httpagent.Module())
	mb.Depend(libafs.Module())

	return mb.Create()
}
