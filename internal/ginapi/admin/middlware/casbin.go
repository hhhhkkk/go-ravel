package middlware

import (
	"errors"
	"fmt"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/hhhhkkk/goravel/internal/ginapi/common"
)

var ErrForbidden = errors.New("forbidden")

// Authorize asks Casbin whether the current user may call this route.
func Access(c *gin.Context) {

	// Replace this with the user from your session or JWT.
	_, err := common.ParseUid(c)
	if err != nil {
		common.CommonFail(c, err)
		return
	}

	e, err := casbin.NewEnforcer(common.AbsPath("config/model.conf"), common.AbsPath("config/policy.csv"))
	if err != nil {
		common.CommonFail(c, err)
		return
	}

	fmt.Println(c.Request.URL.Path, c.Request.Method)
	allowed, err := e.Enforce("bob", c.Request.URL.Path, c.Request.Method)
	if err != nil {
		common.CommonFail(c, err)
		return
	}
	if !allowed {
		common.CommonFail(c, ErrForbidden)
		return
	}
	c.Next()
}
