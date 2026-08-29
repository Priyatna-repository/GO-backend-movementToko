package repository

import (
	"context"

	"backend/internal/models"
)

type PurchaseReceiptRepository struct{}

func NewPurchaseReceiptRepository() *PurchaseReceiptRepository { return &PurchaseReceiptRepository{} }

func (r *PurchaseReceiptRepository) Create(ctx context.Context, q Querier, pr models.PurchaseReceipt) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		INSERT INTO purchase_receipts (doc_number, supplier_id, location_id, status)
		VALUES ($1, $2, $3, $4) RETURNING id
	`, pr.DocNumber, pr.SupplierID, pr.LocationID, models.StatusDraft).Scan(&id)
	return id, err
}

func (r *PurchaseReceiptRepository) Get(ctx context.Context, q Querier, id int64) (models.PurchaseReceipt, error) {
	var pr models.PurchaseReceipt
	err := q.QueryRowContext(ctx, `
		SELECT id, doc_number, supplier_id, location_id, status, created_at, posted_at
		FROM purchase_receipts WHERE id = $1
	`, id).Scan(&pr.ID, &pr.DocNumber, &pr.SupplierID, &pr.LocationID, &pr.Status, &pr.CreatedAt, &pr.PostedAt)
	return pr, err
}

func (r *PurchaseReceiptRepository) AddItem(ctx context.Context, q Querier, item models.PurchaseReceiptItem) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		INSERT INTO purchase_receipt_items (purchase_receipt_id, product_id, qty, price)
		VALUES ($1, $2, $3, $4) RETURNING id
	`, item.PurchaseReceiptID, item.ProductID, item.Qty, item.Price).Scan(&id)
	return id, err
}

func (r *PurchaseReceiptRepository) ListItems(ctx context.Context, q Querier, purchaseReceiptID int64) ([]models.PurchaseReceiptItem, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT id, purchase_receipt_id, product_id, qty, price
		FROM purchase_receipt_items WHERE purchase_receipt_id = $1
	`, purchaseReceiptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PurchaseReceiptItem
	for rows.Next() {
		var it models.PurchaseReceiptItem
		if err := rows.Scan(&it.ID, &it.PurchaseReceiptID, &it.ProductID, &it.Qty, &it.Price); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *PurchaseReceiptRepository) UpdateStatus(ctx context.Context, q Querier, id int64, status models.DocStatus) error {
	_, err := q.ExecContext(ctx, `
		UPDATE purchase_receipts SET status = $2, posted_at = CASE WHEN $2 = 'completed' THEN now() ELSE posted_at END
		WHERE id = $1
	`, id, status)
	return err
}
