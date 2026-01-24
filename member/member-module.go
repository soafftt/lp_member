package member

import (
	"svr"

	"go.uber.org/fx"
)

var Module = fx.Module("User",
	fx.Provide(
		NewMemberService,
	),
	fx.Provide(
		NewMemberHandler,
		fx.Annotate(
			Proxy,
			fx.As(new(svr.Route)),           // 인터페이스로 바인딩
			fx.ResultTags(`group:"routes"`), // "routes" 그룹에 태깅
		),
	),
)
