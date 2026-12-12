package main

import (
	"testing"
	
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	
	"sync"
	
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var testDB *DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"docker.io/library/postgres:18-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		postgres.BasicWaitStrategies(),
	)
	
	if err != nil {
		log.Fatalf("failed to start postgres container: %v", err)
	}

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("failed to get connection string: %v", err)
	}

	testDB, err = NewDB(ctx, connStr)
	if err != nil {
		log.Fatalf("NewDB failed: %v", err)
	}
	if err := RunMigrations(testDB.pool); err != nil {
		log.Fatalf("RunMigrations failed: %v", err)
	}
	if err := RunSeed(ctx, testDB.pool); err != nil {
		log.Fatalf("RunSeed failed: %v", err)
	}

	code := m.Run()

	testDB.Close()
	pgContainer.Terminate(ctx)
	os.Exit(code)
}

func getAmounts(db *DB, ctx context.Context) (map[int]int, error) {
	res := make(map[int]int) // id -> amount

	products, err := db.GetProducts(ctx)
	if err != nil {
		return res, errors.New(fmt.Sprintf("GetProducts returned error: %v", err))
	}
	
	for _, p := range products {
		res[p.ProductID] = p.Amount
	}
	
	return res, nil
}

func TestTwoPurchasesOneIncorrect(t *testing.T) {
	ctx := context.Background()
	
	secondProductAmount := 0
	// fetch second product amount before sending purchase
	{
		products, err := testDB.GetProducts(ctx)
		if err != nil {
			t.Errorf("GetProducts returned error: %v", err)
		}
		
		for _, p := range products {
			if p.ProductID == 2 {
				secondProductAmount = p.Amount
			}
		}
	}
	
	{
		products := make([]Order, 0)
		products = append(products, Order{2, 1}) // valid
		products = append(products, Order{3, 10000}) // invalid, not enough in stock
		
		err := testDB.BuyProducts(ctx, products)
		if err == nil {
			t.Errorf("BuyProducts didn't return error")
		}
	}
	
	{
		products, err := testDB.GetProducts(ctx)
		if err != nil {
			t.Errorf("GetProducts returned error: %v", err)
		}
		
		for _, p := range products {
			if p.ProductID == 2 && p.Amount != secondProductAmount{
				t.Errorf("product's amount has changed")
			}
		}
	}
}

func TestPurchase(t *testing.T) {
	ctx := context.Background()
	
	const secondDecreaseBy = 2
	const thirdDecreaseBy = 2
	
	oldAmounts, err := getAmounts(testDB, ctx)
	if err != nil {
		t.Error(err)
		
	}
	
	{
		products := make([]Order, 0)
		products = append(products, Order{2, secondDecreaseBy})
		products = append(products, Order{3, thirdDecreaseBy})
		
		err = testDB.BuyProducts(ctx, products)
		if err != nil {
			t.Errorf("BuyProducts returned error: %v", err)
		}
	}
	
	newAmounts, err := getAmounts(testDB, ctx)
	if err != nil {
		t.Error(err)
	}
	
	if newAmounts[2] != oldAmounts[2] - secondDecreaseBy {
		t.Errorf("product with id 2 wasn't decreased properly")
	}
	
	if newAmounts[3] != oldAmounts[3] - thirdDecreaseBy {
		t.Errorf("product with id 3 wasn't decreased properly")
	}
	
}

func TestPurchaseConcurrent(t *testing.T) {
	ctx := context.Background()
	
	const workers = 20
	
	const id = 5
	const amount = 1
	
	products := make([]Order, 0)
	products = append(products, Order{id, amount})
	
	oldAmounts, err := getAmounts(testDB, ctx)
	if err != nil {
		t.Error(err)
	}
	
	var wg sync.WaitGroup
	
	for i := 0; i < workers; i++ {
		wg.Go(func () {
			if err := testDB.BuyProducts(ctx, products); err != nil {
				t.Errorf("BuyProducts returned error: %v", err)
			}
		})
	}
	
	wg.Wait()
	
	newAmounts, err := getAmounts(testDB, ctx)
	if err != nil {
		t.Error(err)
	}
	
	have := newAmounts[id]
	want := oldAmounts[id] - amount * workers
	if have != want {
		t.Errorf("failed, want %d, have %d\nstarted with %d, decreased by %d %d times", want, have, oldAmounts[id], amount, workers)
	}
}

func TestPurchaseNonExistentProduct(t *testing.T) {
	ctx := context.Background()
	
	const id = 1337
	const amount = 1
	
	products := make([]Order, 0)
	products = append(products, Order{id, amount})
	
	err := testDB.BuyProducts(ctx, products)
	if err == nil {
		t.Errorf("BuyProducts didn't return error")
	}
}
