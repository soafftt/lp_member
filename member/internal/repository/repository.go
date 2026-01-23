package repository

import (
	"context"
	"database"
	"errors"
	"log"
	"member/structs"

	"github.com/jackc/pgx/v5"
)

func GetById(ctx context.Context, id int64) (*structs.UserInfo, error) {
	conn, err := database.Acquire(ctx)
	if err != nil {
		log.Fatalln(err.Error())
		return nil, errors.New("member#GetById database acquire error")
	}

	row, err := conn.Query(ctx, "select * from \"user\" where id=$1", id)
	if err != nil {
		log.Fatalln(err.Error())
		return nil, errors.New("member#GetById query error")
	}

	defer row.Close()

	userInfo, err := pgx.CollectOneRow(row, pgx.RowToStructByName[structs.UserInfo])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Println("GetById no rows found")
			return nil, nil
		}

		log.Fatalln(err.Error())
		return nil, errors.New("member#GetById query error")
	}

	return &userInfo, nil
}
