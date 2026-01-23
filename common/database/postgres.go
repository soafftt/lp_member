package database

import (
	"context"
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
				// connStr := "postgres://postgres:1234@localhost:55000/lezhin"
				connStr := "postgres://lezhin:lezhin@2024@127.0.0.1:5432/lezhin"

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

				return nil
			},
		},
	)
}

func Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	conn, err := postgresPool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func Close() {
	if postgresPool != nil {
		postgresPool.Close()
	}
}
