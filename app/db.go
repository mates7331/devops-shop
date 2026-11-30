package main

import (
	"fmt"

	"context"
	"github.com/jackc/pgx/v5"
	"os"
)

const databaseUrl = "postgres://development:development@localhost:5432/devopseshop"

func NewDB(ctx context.Context) *pgx.Conn {
	conn, err := pgx.Connect(ctx, databaseUrl) // TOOD move to .env
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	return conn
	// defer conn.Close(context.Background())
}

