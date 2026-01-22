package database

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

type PostgresConn struct {
	Conn *pgxpool.Conn
}

var postgresDB Postgres

func init() {
	connStr := "postgres://postgres:1234@localhost:55000/lezhin"
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatal("database connection error")
		panic(err)
	}

	postgresDB = Postgres{pool: pool}
}

func Acquire[T any](ctx context.Context, execute func(*PostgresConn) ([]T, error)) ([]T, error) {
	conn, err := postgresDB.pool.Acquire(ctx)
	if err != nil {
		log.Fatal("database acquire error", err)
		return nil, errors.New("database accuire error")
	}

	defer func() {
		fmt.Println("Pool release")
		conn.Release()
	}()

	return execute(&PostgresConn{Conn: conn})
}
