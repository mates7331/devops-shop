package main

import (
	"context"
	"github.com/jackc/pgx/v5"
)

const databaseUrl = "postgres://development:development@localhost:5432/devopseshop"

type DB struct {
	conn *pgx.Conn
	ctx context.Context
}

func NewDB(ctx context.Context) (DB, error) {
	conn, err := pgx.Connect(ctx, databaseUrl) // TOOD move to .env
	if err != nil {
		return DB{}, err
	}

	return DB{conn, ctx}, nil
	// defer conn.Close(context.Background())
}

type Product struct {
	Name string
	Amount int
}

func (db *DB) GetProducts() ([]Product, error) {
	query := `SELECT name, amount FROM products`
	rows, err := db.conn.Query(db.ctx, query)
	if err != nil {
		return nil, err
	}
	
	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[Product])

	return products, err
}
