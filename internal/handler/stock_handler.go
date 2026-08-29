package handler

import (
	"database/sql"
	"net/http"
	"strconv"

	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	db    *sql.DB
	stock *service.StockService
}

func NewStockHandler(db *sql.DB, stock *service.StockService) *StockHandler {
	return &StockHandler{db: db, stock: stock}
}

func (h *StockHandler) GetBalance(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Query("product_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "product_id wajib diisi"})
		return
	}
	locationID, err := strconv.ParseInt(c.Query("location_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "location_id wajib diisi"})
		return
	}
	qty, err := h.stock.GetBalance(c.Request.Context(), h.db, productID, locationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"product_id": productID, "location_id": locationID, "qty_on_hand": qty})
}

func (h *StockHandler) ListMovements(c *gin.Context) {
	var locationID, productID *int64
	if v := c.Query("location_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "location_id tidak valid"})
			return
		}
		locationID = &id
	}
	if v := c.Query("product_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "product_id tidak valid"})
			return
		}
		productID = &id
	}

	movements, err := h.stock.ListMovements(c.Request.Context(), h.db, locationID, productID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, movements)
}
