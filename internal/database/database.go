package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return db, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS products (
	id BIGSERIAL PRIMARY KEY,
	sku TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	uom TEXT NOT NULL DEFAULT 'pcs',
	is_active BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS locations (
	id BIGSERIAL PRIMARY KEY,
	code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	type TEXT NOT NULL DEFAULT 'toko'
);

CREATE TABLE IF NOT EXISTS suppliers (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	contact TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS stock_balances (
	product_id BIGINT NOT NULL REFERENCES products(id),
	location_id BIGINT NOT NULL REFERENCES locations(id),
	qty_on_hand NUMERIC NOT NULL DEFAULT 0,
	PRIMARY KEY (product_id, location_id)
);

CREATE TABLE IF NOT EXISTS stock_movements (
	id BIGSERIAL PRIMARY KEY,
	product_id BIGINT NOT NULL REFERENCES products(id),
	location_id BIGINT NOT NULL REFERENCES locations(id),
	movement_type TEXT NOT NULL,
	qty NUMERIC NOT NULL,
	ref_doc_type TEXT NOT NULL,
	ref_doc_id BIGINT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_stock_movements_product_location
	ON stock_movements (product_id, location_id, created_at);

CREATE TABLE IF NOT EXISTS purchase_receipts (
	id BIGSERIAL PRIMARY KEY,
	doc_number TEXT NOT NULL UNIQUE,
	supplier_id BIGINT NOT NULL REFERENCES suppliers(id),
	location_id BIGINT NOT NULL REFERENCES locations(id),
	status TEXT NOT NULL DEFAULT 'draft',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	posted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS purchase_receipt_items (
	id BIGSERIAL PRIMARY KEY,
	purchase_receipt_id BIGINT NOT NULL REFERENCES purchase_receipts(id),
	product_id BIGINT NOT NULL REFERENCES products(id),
	qty NUMERIC NOT NULL,
	price NUMERIC NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS sales (
	id BIGSERIAL PRIMARY KEY,
	doc_number TEXT NOT NULL UNIQUE,
	location_id BIGINT NOT NULL REFERENCES locations(id),
	status TEXT NOT NULL DEFAULT 'draft',
	total_amount NUMERIC NOT NULL DEFAULT 0,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	posted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS sale_items (
	id BIGSERIAL PRIMARY KEY,
	sale_id BIGINT NOT NULL REFERENCES sales(id),
	product_id BIGINT NOT NULL REFERENCES products(id),
	qty NUMERIC NOT NULL,
	price NUMERIC NOT NULL DEFAULT 0
);
`

// migarate data
func Migrate(db *sql.DB) error {
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}
