package main

import (
	"os"

	"github.com/starter-go/json-web-index/common/modules/jwicommon"
	"github.com/starter-go/starter"
)

func main() {

	a := os.Args
	m := jwicommon.Module()
	i := starter.Init(a)

	i.MainModule(m)

	i.WithPanic(true).Run()
}
