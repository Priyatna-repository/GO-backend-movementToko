package models

import "time"

type Product struct {
	ID       int64  `json:"id"`
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	UOM      string `json:"uom"`
	IsActive bool   `json:"is_active"`
}

type Location struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type Supplier struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Contact string `json:"contact"`
}

type MovementType string

const (
	MovementPenerimaan    MovementType = "PENERIMAAN"
	MovementPenjualan     MovementType = "PENJUALAN"
	MovementTransferOut   MovementType = "TRANSFER_OUT"
	MovementTransferIn    MovementType = "TRANSFER_IN"
	MovementReturSupplier MovementType = "RETUR_SUPPLIER"
	MovementOpnameIn      MovementType = "OPNAME_IN"
	MovementOpnameOut     MovementType = "OPNAME_OUT"
)

// StockMovement adalah kartu stok: append-only, jadi sumber Laporan Mutasi
// Stok. Qty bertanda: positif masuk, negatif keluar.
type StockMovement struct {
	ID           int64        `json:"id"`
	ProductID    int64        `json:"product_id"`
	LocationID   int64        `json:"location_id"`
	MovementType MovementType `json:"movement_type"`
	Qty          float64      `json:"qty"`
	RefDocType   string       `json:"ref_doc_type"`
	RefDocID     int64        `json:"ref_doc_id"`
	CreatedAt    time.Time    `json:"created_at"`
}

// StockBalance adalah saldo on-hand saat ini, hasil agregat StockMovement.
type StockBalance struct {
	ProductID  int64   `json:"product_id"`
	LocationID int64   `json:"location_id"`
	QtyOnHand  float64 `json:"qty_on_hand"`
}

type DocStatus string

const (
	StatusDraft     DocStatus = "draft"
	StatusCompleted DocStatus = "completed"
	StatusCancelled DocStatus = "cancelled"
)

type PurchaseReceipt struct {
	ID         int64      `json:"id"`
	DocNumber  string     `json:"doc_number"`
	SupplierID int64      `json:"supplier_id"`
	LocationID int64      `json:"location_id"`
	Status     DocStatus  `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	PostedAt   *time.Time `json:"posted_at,omitempty"`
}

type PurchaseReceiptItem struct {
	ID                int64   `json:"id"`
	PurchaseReceiptID int64   `json:"purchase_receipt_id"`
	ProductID         int64   `json:"product_id"`
	Qty               float64 `json:"qty"`
	Price             float64 `json:"price"`
}

type Sale struct {
	ID          int64      `json:"id"`
	DocNumber   string     `json:"doc_number"`
	LocationID  int64      `json:"location_id"`
	Status      DocStatus  `json:"status"`
	TotalAmount float64    `json:"total_amount"`
	CreatedAt   time.Time  `json:"created_at"`
	PostedAt    *time.Time `json:"posted_at,omitempty"`
}

type SaleItem struct {
	ID        int64   `json:"id"`
	SaleID    int64   `json:"sale_id"`
	ProductID int64   `json:"product_id"`
	Qty       float64 `json:"qty"`
	Price     float64 `json:"price"`
}
