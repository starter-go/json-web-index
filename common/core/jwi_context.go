package core

import (
	"github.com/starter-go/afs"
	"github.com/starter-go/application"
	"github.com/starter-go/httpagent"
	"github.com/starter-go/json-web-index/common/api/jwi"
)

type myContext struct {
	ac application.Context

	fs afs.FS

	ht httpagent.Clients

	service    jwi.Service
	discoverer jwi.Discoverer
	holder     jwi.Holder
	loader     jwi.Loader
}
