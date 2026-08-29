package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"backend/internal/models"
	"backend/internal/repository"
)

var ErrNotDraft = errors.New("dokumen sudah tidak berstatus draft")

// Alur: CreateDraft -> AddItem (berkali-kali) -> Confirm (posting ke stok).
type PurchaseReceiptService struct {
	db    *sql.DB
	repo  *repository.PurchaseReceiptRepository
	stock *StockService
}

func NewPurchaseReceiptService(db *sql.DB, repo *repository.PurchaseReceiptRepository, stock *StockService) *PurchaseReceiptService {
	return &PurchaseReceiptService{db: db, repo: repo, stock: stock}
}

func (s *PurchaseReceiptService) CreateDraft(ctx context.Context, supplierID, locationID int64) (int64, error) {
	docNumber := fmt.Sprintf("GRN-%d", time.Now().UnixNano())
	return s.repo.Create(ctx, s.db, models.PurchaseReceipt{
		DocNumber:  docNumber,
		SupplierID: supplierID,
		LocationID: locationID,
	})
}

func (s *PurchaseReceiptService) AddItem(ctx context.Context, purchaseReceiptID, productID int64, qty, price float64) (int64, error) {
	pr, err := s.repo.Get(ctx, s.db, purchaseReceiptID)
	if err != nil {
		return 0, err
	}
	if pr.Status != models.StatusDraft {
		return 0, ErrNotDraft
	}
	return s.repo.AddItem(ctx, s.db, models.PurchaseReceiptItem{
		PurchaseReceiptID: purchaseReceiptID,
		ProductID:         productID,
		Qty:               qty,
		Price:             price,
	})
}

// Confirm memposting semua item dalam satu transaction -- kalau satu item
// gagal, seluruh penerimaan dibatalkan (all-or-nothing).
func (s *PurchaseReceiptService) Confirm(ctx context.Context, purchaseReceiptID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	pr, err := s.repo.Get(ctx, tx, purchaseReceiptID)
	if err != nil {
		return err
	}
	if pr.Status != models.StatusDraft {
		return ErrNotDraft
	}

	items, err := s.repo.ListItems(ctx, tx, purchaseReceiptID)
	if err != nil {
		return err
	}

	for _, item := range items {
		if err := s.stock.PostMovement(ctx, tx, PostMovementInput{
			ProductID:    item.ProductID,
			LocationID:   pr.LocationID,
			MovementType: models.MovementPenerimaan,
			Qty:          item.Qty,
			RefDocType:   "purchase_receipt",
			RefDocID:     pr.ID,
		}); err != nil {
			return err
		}
	}

	if err := s.repo.UpdateStatus(ctx, tx, purchaseReceiptID, models.StatusCompleted); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *PurchaseReceiptService) Get(ctx context.Context, id int64) (models.PurchaseReceipt, []models.PurchaseReceiptItem, error) {
	pr, err := s.repo.Get(ctx, s.db, id)
	if err != nil {
		return models.PurchaseReceipt{}, nil, err
	}
	items, err := s.repo.ListItems(ctx, s.db, id)
	return pr, items, err
}
