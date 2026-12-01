package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"errors"
	
	"golang.org/x/crypto/bcrypt"
	"fmt"
)

type DB struct {
	pool *pgxpool.Pool
}

func NewDB(ctx context.Context, databaseUrl string) (*DB, error) {
	pool, err := pgxpool.New(ctx, databaseUrl)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return &DB{pool: pool}, nil
}

func (db *DB) Close() {
	db.pool.Close()
}

type Product struct {
	Name string
	ProductID int
	Amount int
}

func (db *DB) GetProducts(ctx context.Context) ([]Product, error) {
	query := `SELECT productID, name, amount FROM products`
	rows, err := db.pool.Query(ctx, query)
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

func (db *DB) BuyProducts(ctx context.Context, products []Order) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return err
	}
	
	defer tx.Rollback(ctx)

	// find
	for _, order := range products {
		var name string
		var amount int
		
		query := `SELECT name, amount FROM products WHERE productid=$1`
		err := tx.QueryRow(ctx, query, order.Id).Scan(&name, &amount)
		if err != nil {
			return err
		}
		
		if amount < order.Amount {
			return ErrNotEnoughStock
		}
	}
	
	// if all products amounts are ok, we can decrease stock amounts
	ids := make([]int, len(products))
	amounts := make([]int, len(products))
	
	query := `
		UPDATE products AS i
		SET amount = i.amount - u.amount
		FROM UNNEST($1::int[], $2::int[]) AS u(id, amount)
		WHERE i.productid = u.id
	`
	_, err = tx.Exec(ctx, query, ids, amounts)
	if err != nil {
		return err
	}
	
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	
	for i, order := range products {
		ids[i] = order.Id
		amounts[i] = order.Amount
		
		// 15 takes around 2.5 seconds
		a, err := bcrypt.GenerateFromPassword([]byte("bottleneck"), 15)
		fmt.Println(a)
		fmt.Println(err)
	}
	
	return nil
}
