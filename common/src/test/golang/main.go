package main

import (
	"os"

	"github.com/starter-go/json-web-index/common/modules/jwicommon"
	"github.com/starter-go/units"
)

func main() {

	a := os.Args
	m := jwicommon.ModuleForTest()

	c := &units.Context{
		Arguments: a,
		Module:    m,
		UsePanic:  true,
	}

	units.Run(c)
}
