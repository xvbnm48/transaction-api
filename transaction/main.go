package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"transaction/model"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	// resp, _ := http.Get("http:localhost:3000/products")
	// // if err != nil {

	// // }
	// body, _ := io.ReadAll(resp.Body)
	// resp.Body.Close()

	// fmt.Println(body)

	r.GET("/transaction", func(ctx *gin.Context) {
		res, err := http.Get("http://localhost:3030/products")
		fmt.Println("res: ", res)
		if err != nil {
			ctx.JSON(404, "error")
			return
		}
		defer res.Body.Close()

		fmt.Println(res)
		body, err := io.ReadAll(res.Body)
		if err != nil {
			ctx.JSON(404, "error read")
		}

		var products []model.Products
		if err := json.Unmarshal(body, &products); err != nil {
			ctx.JSON(404, "error")
			return
		}

		data := model.Transaction{
			ID:       1,
			Name:     "transaction 1",
			Products: products,
		}

		ctx.JSON(200, data)
	})

	r.Run(":3031")
}
