package main

import (
	"products/model"

	"github.com/gin-gonic/gin"
)

func main() {
	dummyData := []model.Product{
		{
			ID:     1,
			Name:   "sampo",
			Amount: 1,
			Price:  10000,
		}, {
			ID:     2,
			Name:   "biskuit",
			Amount: 1,
			Price:  5000,
		},
	}
	r := gin.Default()

	r.GET("/products", func(ctx *gin.Context) {
		ctx.JSON(200, dummyData)
	})

	r.Run(":3030")

}
