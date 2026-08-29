package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"backend/internal/models"
	"backend/internal/repository"
)

// Alur: CreateDraft -> AddItem (cek stok ringan) -> Checkout (posting,
// cek stok definitif dengan lock di StockService.PostMovement).
type SaleService struct {
	db    *sql.DB
	repo  *repository.SaleRepository
	stock *StockService
}

func NewSaleService(db *sql.DB, repo *repository.SaleRepository, stock *StockService) *SaleService {
	return &SaleService{db: db, repo: repo, stock: stock}
}

func (s *SaleService) CreateDraft(ctx context.Context, locationID int64) (int64, error) {
	docNumber := fmt.Sprintf("INV-%d", time.Now().UnixNano())
	return s.repo.Create(ctx, s.db, models.Sale{
		DocNumber:  docNumber,
		LocationID: locationID,
	})
}

func (s *SaleService) AddItem(ctx context.Context, saleID, productID int64, qty, price float64) (int64, error) {
	sale, err := s.repo.Get(ctx, s.db, saleID)
	if err != nil {
		return 0, err
	}
	if sale.Status != models.StatusDraft {
		return 0, ErrNotDraft
	}

	available, err := s.stock.GetBalance(ctx, s.db, productID, sale.LocationID)
	if err != nil {
		return 0, err
	}
	if available < qty {
		return 0, ErrInsufficientStock
	}

	return s.repo.AddItem(ctx, s.db, models.SaleItem{
		SaleID:    saleID,
		ProductID: productID,
		Qty:       qty,
		Price:     price,
	})
}

func (s *SaleService) Checkout(ctx context.Context, saleID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	sale, err := s.repo.Get(ctx, tx, saleID)
	if err != nil {
		return err
	}
	if sale.Status != models.StatusDraft {
		return ErrNotDraft
	}

	items, err := s.repo.ListItems(ctx, tx, saleID)
	if err != nil {
		return err
	}

	for _, item := range items {
		if err := s.stock.PostMovement(ctx, tx, PostMovementInput{
			ProductID:    item.ProductID,
			LocationID:   sale.LocationID,
			MovementType: models.MovementPenjualan,
			Qty:          -item.Qty,
			RefDocType:   "sale",
			RefDocID:     sale.ID,
		}); err != nil {
			return err
		}
	}

	if err := s.repo.UpdateStatus(ctx, tx, saleID, models.StatusCompleted); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *SaleService) Get(ctx context.Context, id int64) (models.Sale, []models.SaleItem, error) {
	sale, err := s.repo.Get(ctx, s.db, id)
	if err != nil {
		return models.Sale{}, nil, err
	}
	items, err := s.repo.ListItems(ctx, s.db, id)
	return sale, items, err
}
