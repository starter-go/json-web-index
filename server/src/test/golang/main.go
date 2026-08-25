package main

import (
	"os"

	"github.com/starter-go/json-web-index/server/modules/jwiserver"
	"github.com/starter-go/units"
)

func main() {

	a := os.Args
	m := jwiserver.ModuleForTest()

	c := &units.Context{
		Arguments: a,
		Module:    m,
		UsePanic:  true,
	}

	units.Run(c)
}
