package model

type Transaction struct {
	ID       int
	Name     string
	Products []Products
}

type Products struct {
	ID     int    `json:"id"`
	Name   string `json:"name`
	Amount int    `json:"amount"`
	Price  int    `json:"price"`
}

// type Transaction interface {
// 	GetAllTransaction(id int) transaction
// }
