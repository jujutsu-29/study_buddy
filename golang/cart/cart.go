package cart

type Product struct {
	ProductName string
	id          string
	Price       int64
}

type Quantity int

type Cart struct {
	Products map[string]Quantity
	userId   string
}

func (c *Cart) AddItem(products *Product)
