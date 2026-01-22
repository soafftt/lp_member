package main

import (
	"context"
	"database"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type User struct {
	Id   int64
	Name string
}

// main 함수
func main() {
	ctx := context.Background()

	users, err := database.Acquire(
		ctx,
		func(c *database.PostgresConn) ([]User, error) {
			rows, err := c.Conn.Query(ctx, "select id, name from \"user\"")
			if err != nil {
				fmt.Print("Query Error")
				fmt.Println(err)
				return nil, errors.New("database query exception")
			}

			users, err := pgx.CollectRows(rows, pgx.RowToStructByName[User])
			if err != nil {
				fmt.Println("row mapping error")
				fmt.Println(err)
				return nil, errors.New("row mapping error")
			}
			return users, nil
		})

	if err != nil {
		fmt.Println("ExecuteQuery failed")
		return
	}

	for _, user := range users {
		fmt.Println(user.Id)
	}
}
