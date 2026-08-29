package repository

import (
	"context"

	"backend/internal/models"
)

type SaleRepository struct{}

func NewSaleRepository() *SaleRepository { return &SaleRepository{} }

func (r *SaleRepository) Create(ctx context.Context, q Querier, s models.Sale) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		INSERT INTO sales (doc_number, location_id, status, total_amount)
		VALUES ($1, $2, $3, 0) RETURNING id
	`, s.DocNumber, s.LocationID, models.StatusDraft).Scan(&id)
	return id, err
}

func (r *SaleRepository) Get(ctx context.Context, q Querier, id int64) (models.Sale, error) {
	var s models.Sale
	err := q.QueryRowContext(ctx, `
		SELECT id, doc_number, location_id, status, total_amount, created_at, posted_at
		FROM sales WHERE id = $1
	`, id).Scan(&s.ID, &s.DocNumber, &s.LocationID, &s.Status, &s.TotalAmount, &s.CreatedAt, &s.PostedAt)
	return s, err
}

func (r *SaleRepository) AddItem(ctx context.Context, q Querier, item models.SaleItem) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		INSERT INTO sale_items (sale_id, product_id, qty, price)
		VALUES ($1, $2, $3, $4) RETURNING id
	`, item.SaleID, item.ProductID, item.Qty, item.Price).Scan(&id)
	if err != nil {
		return 0, err
	}
	_, err = q.ExecContext(ctx, `
		UPDATE sales SET total_amount = (
			SELECT COALESCE(SUM(qty * price), 0) FROM sale_items WHERE sale_id = $1
		) WHERE id = $1
	`, item.SaleID)
	return id, err
}

func (r *SaleRepository) ListItems(ctx context.Context, q Querier, saleID int64) ([]models.SaleItem, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT id, sale_id, product_id, qty, price FROM sale_items WHERE sale_id = $1
	`, saleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.SaleItem
	for rows.Next() {
		var it models.SaleItem
		if err := rows.Scan(&it.ID, &it.SaleID, &it.ProductID, &it.Qty, &it.Price); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *SaleRepository) UpdateStatus(ctx context.Context, q Querier, id int64, status models.DocStatus) error {
	_, err := q.ExecContext(ctx, `
		UPDATE sales SET status = $2, posted_at = CASE WHEN $2 = 'completed' THEN now() ELSE posted_at END
		WHERE id = $1
	`, id, status)
	return err
}
