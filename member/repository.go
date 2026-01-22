package member

import (
	"context"
	"database"
	"errors"
	"log"
	"member/structs"
)

func GetById(ctx context.Context, id int64) (*structs.User, error) {
	conn, err := database.Acquire(ctx)
	if err != nil {
		log.Fatalln(err.Error())
		return nil, errors.New("member#GetById database acquire error")
	}

	row := conn.QueryRow(ctx, "select id, name from \"user\" where id=$1", id)

	var u structs.User
	err = row.Scan(&u.Id, &u.Name)
	if err != nil {
		log.Fatalln(err.Error())
		return nil, errors.New("member#GetById database scan error")
	}

	return &u, nil
}
