package main

import (
	"log"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/handler"
	"backend/internal/repository"
	"backend/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("gagal konek database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("gagal migrasi database: %v", err)
	}

	productRepo := repository.NewProductRepository()
	locationRepo := repository.NewLocationRepository()
	supplierRepo := repository.NewSupplierRepository()
	stockRepo := repository.NewStockRepository()
	purchaseReceiptRepo := repository.NewPurchaseReceiptRepository()
	saleRepo := repository.NewSaleRepository()

	stockService := service.NewStockService(stockRepo)
	purchaseReceiptService := service.NewPurchaseReceiptService(db, purchaseReceiptRepo, stockService)
	saleService := service.NewSaleService(db, saleRepo, stockService)

	deps := handler.Deps{
		Master:          handler.NewMasterHandler(db, productRepo, locationRepo, supplierRepo),
		PurchaseReceipt: handler.NewPurchaseReceiptHandler(purchaseReceiptService),
		Sale:            handler.NewSaleHandler(saleService),
		Stock:           handler.NewStockHandler(db, stockService),
	}

	router := handler.NewRouter(db, deps)

	log.Printf("server berjalan di :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
