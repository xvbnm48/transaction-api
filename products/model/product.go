package model

type Product struct {
	ID     int    `json:"id"`
	Name   string `json:"name`
	Amount int    `json:"amount"`
	Price  int    `json:"price"`
}

type Products interface {
	GetAllProducts(id int) Product
}
