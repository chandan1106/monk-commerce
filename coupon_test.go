package main

import (	
	"testing"
)

func TestCartWiseStrategy(t *testing.T) {
	strategy := CartWiseStrategy{}
	details := []byte(`{"threshold": 100, "discount": 10}`)

	cart := &Cart{
		Items: []CartItem{
			{ProductID: 1, Quantity: 2, Price: 60}, 
		},
	}

	discount := strategy.CalculateDiscount(cart, details)
	expected := 12.0

	if discount != expected {
		t.Errorf("Expected discount %v, got %v", expected, discount)
	}
}

func TestBxGyStrategy_Applicable(t *testing.T) {
	strategy := BxGyStrategy{}
	
	details := []byte(`{
		"buy_products": [{"product_id": 1, "quantity": 2}],
		"get_products": [{"product_id": 2, "quantity": 1}],
		"repition_limit": 2
	}`)

	cart := &Cart{
		Items: []CartItem{
			{ProductID: 1, Quantity: 5, Price: 50}, 
			{ProductID: 2, Quantity: 3, Price: 30}, 
		},
	}

	discount := strategy.CalculateDiscount(cart, details)
	
	expected := 60.0 

	if discount != expected {
		t.Errorf("Expected discount %v, got %v", expected, discount)
	}
}

func TestBxGyStrategy_IncompleteSet(t *testing.T) {
	strategy := BxGyStrategy{}
	
	details := []byte(`{
		"buy_products": [
			{"product_id": 1, "quantity": 2},
			{"product_id": 2, "quantity": 2}
		],
		"get_products": [{"product_id": 3, "quantity": 1}],
		"repition_limit": 1
	}`)

	cart := &Cart{
		Items: []CartItem{
			{ProductID: 1, Quantity: 2, Price: 50},
			{ProductID: 2, Quantity: 1, Price: 30},
			{ProductID: 3, Quantity: 1, Price: 25}, 
		},
	}

	discount := strategy.CalculateDiscount(cart, details)
	expected := 0.0 

	if discount != expected {
		t.Errorf("Expected discount %v, got %v", expected, discount)
	}
}