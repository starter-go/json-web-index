package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/starter-go/base/lang"
	"github.com/starter-go/json-web-index/common/api/jwi"
	"github.com/starter-go/libgin"
)

////////////////////////////////////////////////////////////////////////////////

type JwiIndexController struct {

	//starter:component

	_as func(libgin.Controller) //starter:as(".")

	JwiSer jwi.Service //starter:inject("#")

	ConfigURL string //starter:inject("${json-web-index.server.source-json-file}")

}

// Registration implements [libgin.Controller].
func (inst *JwiIndexController) Registration() *libgin.ControllerRegistration {
	return &libgin.ControllerRegistration{
		Route: inst.route,
	}
}

func (inst *JwiIndexController) route(rp libgin.RouterProxy) error {
	const (
		path1 = "/index.json"
		path2 = "/info/refs"
	)
	rp.GET(path1, inst.handleGetIndexJson1)
	rp.GET(path2, inst.handleGetIndexJson2)
	return nil
}

func (inst *JwiIndexController) handleGetIndexJson1(c *gin.Context) {
	inst.innerHandleGetIndexJsonN(c, false)
}

func (inst *JwiIndexController) handleGetIndexJson2(c *gin.Context) {
	inst.innerHandleGetIndexJsonN(c, true)
}

func (inst *JwiIndexController) innerHandleGetIndexJsonN(c *gin.Context, checkServiceName bool) {
	vo, err := inst.innerDoGetIndexJson(c, checkServiceName)
	if err != nil {
		code := http.StatusInternalServerError
		v2 := make(map[string]string)
		v2["error"] = err.Error()
		c.AbortWithStatusJSON(code, v2)
		return
	}
	code := http.StatusOK
	c.JSON(code, vo)
}

func (inst *JwiIndexController) innerDoGetIndexJson(c *gin.Context, checkServiceName bool) (*jwi.VO, error) {

	if checkServiceName {
		err := inst.innerCheckServiceName(c)
		if err != nil {
			return nil, err
		}
	}

	ser := inst.JwiSer
	url := inst.ConfigURL
	disc := ser.GetDiscoverer()

	return disc.DiscoverWithURL(c, lang.URL(url))
}

func (inst *JwiIndexController) innerCheckServiceName(c *gin.Context) error {

	want := "json-web-index"
	have := c.Query("service")

	if want != have {
		return fmt.Errorf("unsupported service named '%s'", have)
	}

	return nil
}

func (inst *JwiIndexController) _impl() libgin.Controller {
	return inst
}

////////////////////////////////////////////////////////////////////////////////
