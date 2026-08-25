package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/starter-go/afs"
	"github.com/starter-go/base/lang"
	"github.com/starter-go/httpagent"
	"github.com/starter-go/json-web-index/common/api/jwi"
	"github.com/starter-go/vlog"
)

////////////////////////////////////////////////////////////////////////////////

type innerLoader struct {
	context *myContext
}

// Load implements [jwi.Loader].
func (inst *innerLoader) Load(c context.Context, url lang.URL) (*jwi.VO, error) {

	inst.innerTryLogURL(url)

	bin, err := inst.innerLoadText(c, url)
	if err != nil {
		return nil, err
	}

	view := new(jwi.VO)
	err = inst.innerParseJSON(bin, view)
	if err != nil {
		return nil, err
	}

	inst.innerCompleteServices(view)

	return view, nil
}

func (inst *innerLoader) innerTryLogURL(url lang.URL) {
	if vlog.IsDebugEnabled() {
		vlog.Debug("JWI: load JSON from URL '%s'", url)
	}
}

func (inst *innerLoader) innerCompleteServices(dst *jwi.VO) {
	now := lang.Now()
	all := dst.Services
	for _, ser := range all {
		ser.LoadedAt = now
	}
}

func (inst *innerLoader) innerParseJSON(src []byte, dst *jwi.VO) error {
	return json.Unmarshal(src, dst)
}

func (inst *innerLoader) innerIsWeb(url lang.URL) bool {
	str := url.String()

	if strings.HasPrefix(str, "https:/") {
		return true
	}
	if strings.HasPrefix(str, "http:/") {
		return true
	}

	return false
}

func (inst *innerLoader) innerIsJSON(body *httpagent.Entity) bool {
	t := body.ContentType
	if t == "application/json" {
		return true
	}
	return false
}

func (inst *innerLoader) innerIsFile(url lang.URL) bool {

	str := url.String()

	if strings.HasPrefix(str, "/") {
		return true
	}
	if strings.HasPrefix(str, "file:/") {
		return true
	}

	return false
}

func (inst *innerLoader) innerIsRes(url lang.URL) bool {

	str := url.String()

	if strings.HasPrefix(str, "res:") {
		return true
	}
	if strings.HasPrefix(str, "resource:") {
		return true
	}
	if strings.HasPrefix(str, "resources:") {
		return true
	}

	return false
}

func (inst *innerLoader) innerLoadTextFromWeb(c context.Context, url lang.URL) ([]byte, error) {

	client := inst.context.ht.GetClient()
	req := new(httpagent.Request)

	req.Method = http.MethodGet
	req.URL = url.String()

	resp, err := client.Execute(req)
	if err != nil {
		return nil, err
	}

	ent, err := resp.GetEntity()
	if err != nil {
		return nil, err
	}

	if !inst.innerIsJSON(ent) {
		msg := "JWI: the web response body is not a JSON, have content-type: '%s'"
		return nil, fmt.Errorf(msg, ent.ContentType)
	}

	return ent.Data, nil
}

func (inst *innerLoader) innerLoadTextFromRes(c context.Context, url lang.URL) ([]byte, error) {
	allres := inst.context.ac.GetResources()
	return allres.ReadBinary(url.String())
}

func (inst *innerLoader) innerLoadTextFromFile(c context.Context, url lang.URL) ([]byte, error) {
	uri := url.String()
	file, err := inst.context.fs.NewURI(afs.URI(uri))
	if err != nil {
		return nil, err
	}
	return file.GetIO().ReadBinary(nil)
}

func (inst *innerLoader) innerLoadText(c context.Context, url lang.URL) ([]byte, error) {

	if inst.innerIsFile(url) {
		return inst.innerLoadTextFromFile(c, url)
	}

	if inst.innerIsWeb(url) {
		return inst.innerLoadTextFromWeb(c, url)
	}

	if inst.innerIsRes(url) {
		return inst.innerLoadTextFromRes(c, url)
	}

	const msg = "JWI: cannot load service-list from URL '%s'"
	return nil, fmt.Errorf(msg, url)
}

func (inst *innerLoader) _impl() jwi.Loader {
	return inst
}
