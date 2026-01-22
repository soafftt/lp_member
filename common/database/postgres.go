package database

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

type Postgres struct {
	Pool *pgxpool.Conn
}

type PostgresConn struct {
	Conn *pgxpool.Conn
}

var postgresPool *pgxpool.Pool

func ConnectPostgres(lc fx.Lifecycle) {
	lc.Append(
		fx.Hook{
			OnStart: func(ctx context.Context) error {
				fmt.Println("1")
				connStr := "postgres://postgres:1234@localhost:55000/lezhin"

				pool, err := pgxpool.New(context.Background(), connStr)
				if err != nil {
					log.Fatal("database connection error")
					panic(err)
				}

				postgresPool = pool

				return nil

			},
			OnStop: func(ctx context.Context) error {
				if postgresPool != nil {
					postgresPool.Close()
				}

				fmt.Println("3")

				return nil
			},
		},
	)
}

func Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	conn, err := postgresPool.Acquire(ctx)
	if err != nil {
		log.Fatal("database acquire error", err)
		return nil, errors.New("database accuire error")
	}
	return conn, nil
}

func Close() {
	if postgresPool != nil {
		postgresPool.Close()
	}
}
