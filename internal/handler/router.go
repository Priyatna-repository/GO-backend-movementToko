package handler

import (
	"database/sql"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Deps struct {
	Master          *MasterHandler
	PurchaseReceipt *PurchaseReceiptHandler
	Sale            *SaleHandler
	Stock           *StockHandler
}

func NewRouter(db *sql.DB, deps Deps) *gin.Engine {
	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/health", func(c *gin.Context) {
		status := "ok"
		if err := db.PingContext(c.Request.Context()); err != nil {
			c.JSON(503, gin.H{"status": "db_unreachable", "error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"status": status})
	})

	api := r.Group("/api")
	{
		api.POST("/products", deps.Master.CreateProduct)
		api.GET("/products", deps.Master.ListProducts)

		api.POST("/locations", deps.Master.CreateLocation)
		api.GET("/locations", deps.Master.ListLocations)

		api.POST("/suppliers", deps.Master.CreateSupplier)
		api.GET("/suppliers", deps.Master.ListSuppliers)

		api.POST("/purchase-receipts", deps.PurchaseReceipt.Create)
		api.GET("/purchase-receipts/:id", deps.PurchaseReceipt.Get)
		api.POST("/purchase-receipts/:id/items", deps.PurchaseReceipt.AddItem)
		api.POST("/purchase-receipts/:id/confirm", deps.PurchaseReceipt.Confirm)

		api.POST("/sales", deps.Sale.Create)
		api.GET("/sales/:id", deps.Sale.Get)
		api.POST("/sales/:id/items", deps.Sale.AddItem)
		api.POST("/sales/:id/checkout", deps.Sale.Checkout)

		api.GET("/stock/balance", deps.Stock.GetBalance)
		api.GET("/stock/movements", deps.Stock.ListMovements)
	}

	return r
}
