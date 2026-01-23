package main

import (
	"context"
	"database"
	"fmt"
	"member"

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
	info, err := member.GetById(ctx, 6)
	if err != nil {
		fmt.Println(err.Error())
		panic(err)
	}
	fmt.Println("User Info:")
	fmt.Println(info)

	// 애플리케이션 종료

	app.Stop(ctx)
}
