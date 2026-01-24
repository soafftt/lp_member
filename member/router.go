package member

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

type MemberRouter struct {
	fx.In

	Service *MemberService
}

func Proxy(m MemberRouter) *MemberRouter {
	return &m
}

func (r MemberRouter) RegisterRoutes(router *gin.Engine) {
	router.GET("/test", func(ctx *gin.Context) {
		r.Service.GetById(ctx, 1)
		ctx.JSON(http.StatusOK, gin.H{"message": "Hello from Gin + Fx!"})
	})
}
