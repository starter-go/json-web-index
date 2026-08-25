package jwi

import (
	"github.com/starter-go/application/properties"
	"github.com/starter-go/base/lang"
)

type ServiceDTO struct {
	Class       string         `json:"class"`
	Description string         `json:"description"`
	Flags       []string       `json:"flags"`
	Host        string         `json:"host"`
	ID          string         `json:"id"`
	Label       string         `json:"label"`
	Name        string         `json:"name"`
	Namespace   string         `json:"namespace"`
	Port        int            `json:"port"`
	Properties  properties.Map `json:"properties"`
	Protocols   []string       `json:"protocols"`
	Scheme      string         `json:"scheme"`
	URL         string         `json:"url"`

	LoadedAt lang.Time         `json:"loaded_at"`
	TTL      lang.Milliseconds `json:"ttl"`
}
