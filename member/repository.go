package member

import (
	"context"
	"database"
	"errors"
	"log"
	"member/structs"

	"github.com/jackc/pgx/v5"
)

func (user structs.User) insert(ctx context.Context, user *structs.User) (int64, error) {
	conn := database.Acquire()


	database.Acquire(
		ctx,
		func(pc *database.PostgresConn) ([]T, error) {
			tx, err := pc.Conn.BeginTx(ctx)
			if err != nill {
				log.Fatalln(err.Error())
				errors.New("member#insert databaase beginTran error")
			}

			tag, _ := pc.Conn.Exec(ctx, "insert into \"user\" (id, name) values (1, 2)", user.Id, user.Name)
			

			return tag.RowsAffected(), nil
		}
	)
}
