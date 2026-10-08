package cart

import (
	"testing"
)

func TestCartFunc(t *testing.T) {
	userId := "123"
	myCart := NewCart(userId)

	product := &Product{
		ProductName: "Product 1",
		ID:          "prod-1",
		Price:       100,
	}

	for i := 0; i < 5; i++ {
		myCart.AddItem(product, userId)
	}

	if myCart.Products[product.ID].Quantity != 5 {
		t.Errorf("Expected quantity to be 5, but got %d", myCart.Products[product.ID].Quantity)
	}

	myCart.RemoveItem(product)
	if myCart.Products[product.ID].Quantity != 4 {
		t.Errorf("Expected quantity to be 4 after removal, but got %d", myCart.Products[product.ID].Quantity)
	}

	myCart.UpdateQuantity(product, 10)
	if myCart.Products[product.ID].Quantity != 10 {
		t.Errorf("Expected quantity to be 10 after update, but got %d", myCart.Products[product.ID].Quantity)
	}

	totalBill := myCart.TotalBill()
	expectedBill := int64(1000)
	if totalBill != expectedBill {
		t.Errorf("Expected total bill to be %d, but got %d", expectedBill, totalBill)
	}
}
