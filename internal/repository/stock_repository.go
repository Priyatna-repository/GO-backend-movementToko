package repository

import (
	"context"
	"database/sql"
	"errors"

	"backend/internal/models"
)

var ErrBalanceNotFound = errors.New("stock balance not found")

type StockRepository struct{}

func NewStockRepository() *StockRepository {
	return &StockRepository{}
}

// LockOrCreateBalance mengunci baris saldo (SELECT ... FOR UPDATE) supaya
// transaksi lain untuk produk+lokasi yang sama menunggu sampai transaksi
// ini selesai. Wajib dipanggil dengan q berupa *sql.Tx.
func (r *StockRepository) LockOrCreateBalance(ctx context.Context, q Querier, productID, locationID int64) (models.StockBalance, error) {
	_, err := q.ExecContext(ctx, `
		INSERT INTO stock_balances (product_id, location_id, qty_on_hand)
		VALUES ($1, $2, 0)
		ON CONFLICT (product_id, location_id) DO NOTHING
	`, productID, locationID)
	if err != nil {
		return models.StockBalance{}, err
	}

	var balance models.StockBalance
	row := q.QueryRowContext(ctx, `
		SELECT product_id, location_id, qty_on_hand
		FROM stock_balances
		WHERE product_id = $1 AND location_id = $2
		FOR UPDATE
	`, productID, locationID)
	if err := row.Scan(&balance.ProductID, &balance.LocationID, &balance.QtyOnHand); err != nil {
		return models.StockBalance{}, err
	}
	return balance, nil
}

func (r *StockRepository) AdjustBalance(ctx context.Context, q Querier, productID, locationID int64, deltaQty float64) error {
	_, err := q.ExecContext(ctx, `
		UPDATE stock_balances
		SET qty_on_hand = qty_on_hand + $3
		WHERE product_id = $1 AND location_id = $2
	`, productID, locationID, deltaQty)
	return err
}

// InsertMovement menulis ke ledger. Sengaja tidak ada Update/Delete untuk
// tabel ini -- append-only.
func (r *StockRepository) InsertMovement(ctx context.Context, q Querier, m models.StockMovement) error {
	_, err := q.ExecContext(ctx, `
		INSERT INTO stock_movements (product_id, location_id, movement_type, qty, ref_doc_type, ref_doc_id)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, m.ProductID, m.LocationID, m.MovementType, m.Qty, m.RefDocType, m.RefDocID)
	return err
}

// GetBalance membaca tanpa lock, untuk keperluan tampilan/cek ringan.
func (r *StockRepository) GetBalance(ctx context.Context, q Querier, productID, locationID int64) (float64, error) {
	var qty float64
	row := q.QueryRowContext(ctx, `
		SELECT qty_on_hand FROM stock_balances WHERE product_id = $1 AND location_id = $2
	`, productID, locationID)
	err := row.Scan(&qty)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return qty, err
}

// ListMovements adalah sumber data Laporan Mutasi Stok.
func (r *StockRepository) ListMovements(ctx context.Context, q Querier, locationID *int64, productID *int64) ([]models.StockMovement, error) {
	query := `
		SELECT id, product_id, location_id, movement_type, qty, ref_doc_type, ref_doc_id, created_at
		FROM stock_movements
		WHERE ($1::bigint IS NULL OR location_id = $1)
		  AND ($2::bigint IS NULL OR product_id = $2)
		ORDER BY created_at DESC
	`
	rows, err := q.QueryContext(ctx, query, locationID, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.StockMovement
	for rows.Next() {
		var m models.StockMovement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.LocationID, &m.MovementType, &m.Qty, &m.RefDocType, &m.RefDocID, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
