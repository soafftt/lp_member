package svr

import "github.com/gin-gonic/gin"

type Route interface {
	RegisterRoutes(engine *gin.Engine)
}
