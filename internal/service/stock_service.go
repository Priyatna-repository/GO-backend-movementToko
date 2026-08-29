package service

import (
	"context"
	"database/sql"
	"errors"

	"backend/internal/models"
	"backend/internal/repository"
)

var ErrInsufficientStock = errors.New("stok tidak mencukupi")

// StockService adalah satu-satunya pintu masuk untuk mengubah saldo stok.
// Semua modul Material Movement wajib memanggil PostMovement, bukan
// mengubah stock_balances langsung.
type StockService struct {
	stockRepo *repository.StockRepository
}

func NewStockService(stockRepo *repository.StockRepository) *StockService {
	return &StockService{stockRepo: stockRepo}
}

// Qty bertanda: positif = masuk, negatif = keluar. AllowNegative dipakai
// khusus Opname, yang boleh mengoreksi saldo meski hasilnya jadi minus.
type PostMovementInput struct {
	ProductID     int64
	LocationID    int64
	MovementType  models.MovementType
	Qty           float64
	RefDocType    string
	RefDocID      int64
	AllowNegative bool
}

// PostMovement harus dipanggil di dalam *sql.Tx milik pemanggil, supaya
// lock saldo + insert ledger + update saldo jadi satu unit atomic.
func (s *StockService) PostMovement(ctx context.Context, tx *sql.Tx, in PostMovementInput) error {
	// Lock baris saldo produk+lokasi ini, mencegah race condition antar
	// transaksi konkuren untuk produk yang sama.
	current, err := s.stockRepo.LockOrCreateBalance(ctx, tx, in.ProductID, in.LocationID)
	if err != nil {
		return err
	}

	if !in.AllowNegative && current.QtyOnHand+in.Qty < 0 {
		return ErrInsufficientStock
	}

	if err := s.stockRepo.InsertMovement(ctx, tx, models.StockMovement{
		ProductID:    in.ProductID,
		LocationID:   in.LocationID,
		MovementType: in.MovementType,
		Qty:          in.Qty,
		RefDocType:   in.RefDocType,
		RefDocID:     in.RefDocID,
	}); err != nil {
		return err
	}

	return s.stockRepo.AdjustBalance(ctx, tx, in.ProductID, in.LocationID, in.Qty)
}

// GetBalance tidak mengunci baris -- q boleh *sql.DB atau *sql.Tx.
func (s *StockService) GetBalance(ctx context.Context, q repository.Querier, productID, locationID int64) (float64, error) {
	return s.stockRepo.GetBalance(ctx, q, productID, locationID)
}

func (s *StockService) ListMovements(ctx context.Context, q repository.Querier, locationID, productID *int64) ([]models.StockMovement, error) {
	return s.stockRepo.ListMovements(ctx, q, locationID, productID)
}
