package repository

import (
	"context"

	"backend/internal/models"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository { return &ProductRepository{} }

func (r *ProductRepository) Create(ctx context.Context, q Querier, p models.Product) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		INSERT INTO products (sku, name, uom, is_active) VALUES ($1, $2, $3, $4) RETURNING id
	`, p.SKU, p.Name, p.UOM, p.IsActive).Scan(&id)
	return id, err
}

func (r *ProductRepository) List(ctx context.Context, q Querier) ([]models.Product, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, sku, name, uom, is_active FROM products ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.SKU, &p.Name, &p.UOM, &p.IsActive); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type LocationRepository struct{}

func NewLocationRepository() *LocationRepository { return &LocationRepository{} }

func (r *LocationRepository) Create(ctx context.Context, q Querier, l models.Location) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		INSERT INTO locations (code, name, type) VALUES ($1, $2, $3) RETURNING id
	`, l.Code, l.Name, l.Type).Scan(&id)
	return id, err
}

func (r *LocationRepository) List(ctx context.Context, q Querier) ([]models.Location, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, code, name, type FROM locations ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Location
	for rows.Next() {
		var l models.Location
		if err := rows.Scan(&l.ID, &l.Code, &l.Name, &l.Type); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

type SupplierRepository struct{}

func NewSupplierRepository() *SupplierRepository { return &SupplierRepository{} }

func (r *SupplierRepository) Create(ctx context.Context, q Querier, s models.Supplier) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		INSERT INTO suppliers (name, contact) VALUES ($1, $2) RETURNING id
	`, s.Name, s.Contact).Scan(&id)
	return id, err
}

func (r *SupplierRepository) List(ctx context.Context, q Querier) ([]models.Supplier, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, name, contact FROM suppliers ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Supplier
	for rows.Next() {
		var s models.Supplier
		if err := rows.Scan(&s.ID, &s.Name, &s.Contact); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
