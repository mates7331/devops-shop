package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"errors"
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
	ProductID int
	Amount int
}

func (db *DB) GetProducts() ([]Product, error) {
	query := `SELECT productID, name, amount FROM products`
	rows, err := db.conn.Query(db.ctx, query)
	if err != nil {
		return nil, err
	}
	
	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[Product])

	return products, err
}

type Order struct {
	Id int
	Amount int
}

var ErrNotEnoughStock = errors.New("not enough in stock")

func (db *DB) BuyProducts(products []Order) error {
	for _, order := range products {
		var name string
		var amount int
		
		query := `SELECT name, amount FROM products WHERE productid=$1`
		err := db.conn.QueryRow(db.ctx, query, order.Id).Scan(&name, &amount)
		if err != nil {
			return err
		}
		
		if amount < order.Amount {
			return ErrNotEnoughStock
		}
	}
	
	return nil
}
