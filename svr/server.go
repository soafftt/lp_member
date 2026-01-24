package svr

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type RouterParam struct {
	fx.In
	Engine *gin.Engine
	// 핵심: "routes" 그룹에 있는 모든 컴포넌트를 슬라이스로 주입받음
	Routes []Route `group:"routes"`
}

func RegisterAllRoutes(p RouterParam) {
	// 주입받은 모든 핸들러를 순회하며 등록
	for _, route := range p.Routes {
		route.RegisterRoutes(p.Engine)
	}
}

func NewEngine(logger *zap.Logger) *gin.Engine {
	engin := gin.New()

	//engin.Use(MiddlewareWithZap(logger))
	engin.Use(gin.Recovery())

	return engin
}

var Module = fx.Module("server",
	fx.Provide(gin.Default),
	fx.Invoke(RegisterAllRoutes), // 여기서 등록 로직 실행
)
