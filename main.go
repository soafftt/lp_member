package main

import (
	"context"
	"database"
	"fmt"

	"go.uber.org/fx"
)

// main 함수
func main() {
	ctx := context.Background()

	app := fx.New(
		fx.Invoke(database.ConnectPostgres),
	)

	app.Start(ctx)

	// 로직 수행
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	app.Stop(ctx)
}
