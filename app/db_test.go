package main

import (
	"testing"
	
	"context"
	"errors"
	"fmt"
	
	"sync"
)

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
	db, err := NewDB(ctx, "")
	if err != nil {
		t.Errorf("NewDB returned err: %v", err)
	}
	
	secondProductAmount := 0
	// fetch second product amount before sending purchase
	{
		products, err := db.GetProducts(ctx)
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
		
		err = db.BuyProducts(ctx, products)
		if err == nil {
			t.Errorf("BuyProducts didn't return error")
		}
	}
	
	{
		products, err := db.GetProducts(ctx)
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
	db, err := NewDB(ctx, "")
	if err != nil {
		t.Errorf("NewDB returned err: %v", err)
	}
	
	const secondDecreaseBy = 2
	const thirdDecreaseBy = 2
	
	oldAmounts, err := getAmounts(db, ctx)
	if err != nil {
		t.Error(err)
		
	}
	
	{
		products := make([]Order, 0)
		products = append(products, Order{2, secondDecreaseBy})
		products = append(products, Order{3, thirdDecreaseBy})
		
		err = db.BuyProducts(ctx, products)
		if err != nil {
			t.Errorf("BuyProducts returned error: %v", err)
		}
	}
	
	newAmounts, err := getAmounts(db, ctx)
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
	db, err := NewDB(ctx, "")
	if err != nil {
		t.Errorf("NewDB returned err: %v", err)
	}
	
	const workers = 20
	
	const id = 5
	const amount = 1
	
	products := make([]Order, 0)
	products = append(products, Order{id, amount})
	
	oldAmounts, err := getAmounts(db, ctx)
	if err != nil {
		t.Error(err)
	}
	
	var wg sync.WaitGroup
	
	for i := 0; i < workers; i++ {
		wg.Go(func () {
			if err := db.BuyProducts(ctx, products); err != nil {
				t.Errorf("BuyProducts returned error: %v", err)
			}
		})
	}
	
	wg.Wait()
	
	newAmounts, err := getAmounts(db, ctx)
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
	db, err := NewDB(ctx, "")
	if err != nil {
		t.Errorf("NewDB returned err: %v", err)
	}
	
	const id = 1337
	const amount = 1
	
	products := make([]Order, 0)
	products = append(products, Order{id, amount})
	
	err = db.BuyProducts(ctx, products)
	if err == nil {
		t.Errorf("BuyProducts didn't return error")
	}
}
