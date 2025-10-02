package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func ConnectDB() {
	
	cnnstr := fmt.Sprintf("postgres://")

	pool, err := pgxpool.New(context.Background(), cnnstr)
	if err != nil {
		panic(fmt.Errorf("unable to connect :((, %v", err)) //
	}

	Pool = pool
	fmt.Println("connected! :)")
}