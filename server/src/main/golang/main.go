package main

import (
	"os"

	"github.com/starter-go/json-web-index/server/modules/jwiserver"
	"github.com/starter-go/starter"
)

func main() {

	a := os.Args
	m := jwiserver.ModuleForMain()
	i := starter.Init(a)

	i.MainModule(m)

	i.WithPanic(true).Run()
}
