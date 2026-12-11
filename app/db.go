package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"errors"
	"fmt"
	
	// "golang.org/x/crypto/bcrypt"

	"github.com/golang-migrate/migrate/v4"
	pgxdriver "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/stdlib"	
	"github.com/golang-migrate/migrate/v4/source/iofs"
	
	"embed"
)

type DB struct {
	pool *pgxpool.Pool
}

func NewDB(ctx context.Context, databaseUrl string) (*DB, error) {
	pool, err := pgxpool.New(ctx, databaseUrl)
	connStr := pool.Config().ConnString()
	fmt.Println("connecting")
	fmt.Println(connStr)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return &DB{pool: pool}, nil
}

//go:embed migrations/*.sql
var migrationsFS embed.FS

func RunMigrations(pool *pgxpool.Pool) error {
	// Bridge *pgxpool.Pool to *sql.DB
	sourceDriver, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	driver, err := pgxdriver.WithInstance(db, &pgxdriver.Config{})
	if err != nil {
		return err
	}

	m, err := migrate.NewWithInstance(
		"iofs",
		sourceDriver,
		"pgx5",
		driver,
	)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}

func (db *DB) Close() {
	db.pool.Close()
}

type Product struct {
	Name string `json:"name"`
	ProductID int `json:"productid"`
	Amount int `json:"amount"`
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
	Id int `json:"id"`
	Amount int `json:"amount"`
}

var ErrNotEnoughStock = errors.New("not enough products in stock")
var ErrInvalidOrderAmount = errors.New("invalid order amount")

func (db *DB) BuyProducts(ctx context.Context, products []Order) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return err
	}
	
	defer tx.Rollback(ctx)

	// find
	for _, order := range products {
		if order.Amount <= 0 {
			return ErrInvalidOrderAmount
		}
	}
	
	ids := make([]int, len(products))
	amounts := make([]int, len(products))
	
	for i, order := range products {
		ids[i] = order.Id
		amounts[i] = order.Amount
		
		// 15 takes around 2.5 seconds
		// a, err := bcrypt.GenerateFromPassword([]byte("bottleneck"), 15)
	}
	
	for _, order := range products {
		query := `
			SELECT productid, amount
			FROM products
			WHERE productid = ANY($1::int[])
			ORDER BY productid
			FOR UPDATE
		`
		
		rows, err := tx.Query(ctx, query, order.Id)
		defer rows.Close()
		
		for rows.Next() {
			var name string
			var amount int
		
			err = rows.Scan(&name, &amount)
			if err != nil {
				return err
			}
			
			if amount < order.Amount {
				return ErrNotEnoughStock
			}
		}
	}
	
	// if all products amounts are ok, we can decrease stock amounts
	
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
	
	err = tx.Commit(ctx)
	if err != nil {
		return err
	}
	
	return nil
}
