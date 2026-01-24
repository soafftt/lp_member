package main

import (
	"context"
	"database"
	"member"
	"net/http"
	"svr"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

func RunServer(lc fx.Lifecycle, engin *gin.Engine) {
	server := &http.Server{
		Addr:    ":8080",
		Handler: engin,
	}

	lc.Append(
		fx.Hook{
			OnStart: func(ctx context.Context) error {
				go func() {
					if err := server.ListenAndServe(); err != nil {
						panic(err)
					}
				}()
				return nil
			},
			OnStop: func(ctx context.Context) error {
				if err := server.Shutdown(ctx); err != nil {
					panic(err)
				}
				return nil
			},
		},
	)
}

// main 함수
func main() {
	app := fx.New(
		member.Module,
		svr.Module,
		fx.Invoke(
			database.ConnectPostgres,
			RunServer,
		),
	)
	app.Run()
}
