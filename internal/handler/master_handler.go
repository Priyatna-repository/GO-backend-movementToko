package handler

import (
	"database/sql"
	"net/http"

	"backend/internal/models"
	"backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type MasterHandler struct {
	db          *sql.DB
	productRepo *repository.ProductRepository
	locationRepo *repository.LocationRepository
	supplierRepo *repository.SupplierRepository
}

func NewMasterHandler(db *sql.DB, p *repository.ProductRepository, l *repository.LocationRepository, s *repository.SupplierRepository) *MasterHandler {
	return &MasterHandler{db: db, productRepo: p, locationRepo: l, supplierRepo: s}
}

func (h *MasterHandler) CreateProduct(c *gin.Context) {
	var req models.Product
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !req.IsActive {
		req.IsActive = true
	}
	if req.UOM == "" {
		req.UOM = "pcs"
	}
	id, err := h.productRepo.Create(c.Request.Context(), h.db, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *MasterHandler) ListProducts(c *gin.Context) {
	items, err := h.productRepo.List(c.Request.Context(), h.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *MasterHandler) CreateLocation(c *gin.Context) {
	var req models.Location
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Type == "" {
		req.Type = "toko"
	}
	id, err := h.locationRepo.Create(c.Request.Context(), h.db, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *MasterHandler) ListLocations(c *gin.Context) {
	items, err := h.locationRepo.List(c.Request.Context(), h.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *MasterHandler) CreateSupplier(c *gin.Context) {
	var req models.Supplier
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.supplierRepo.Create(c.Request.Context(), h.db, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *MasterHandler) ListSuppliers(c *gin.Context) {
	items, err := h.supplierRepo.List(c.Request.Context(), h.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}
