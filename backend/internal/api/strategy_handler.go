package api

import (
	"errors"
	"net/http"
	"strconv"
	"strategy-backend/internal/model"
	"strategy-backend/internal/pkg/response"
	"strategy-backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type StrategyHandler struct {
	service *service.StrategyService
}

func NewStrategyHandler(s *service.StrategyService) *StrategyHandler {
	return &StrategyHandler{service: s}
}

// strategyRequest 定義新增與更新時的欄位驗證（符合 §4.2 規範）
type strategyRequest struct {
	Name        string `json:"name" binding:"required,max=100"`
	Symbol      string `json:"symbol" binding:"required,max=20"`
	Status      string `json:"status" binding:"required,oneof=active inactive"` // 只能填這兩個值
	Description string `json:"description" binding:"max=500"`
}

// getCurrentUserID 封裝從 Gin Context 取得 UserID 的小工具
func getCurrentUserID(c *gin.Context) (uint64, bool) {
	val, exists := c.Get("current_user_id")
	if !exists {
		return 0, false
	}
	id, ok := val.(uint64)
	return id, ok
}

// CreateHandler POST /api/v1/strategies
func (h *StrategyHandler) CreateHandler(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Missing user identity")
		return
	}

	var req strategyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	strategy := &model.Strategy{
		UserID:      userID,
		Name:        req.Name,
		Symbol:      req.Symbol,
		Status:      req.Status,
		Description: req.Description,
	}

	if err := h.service.CreateStrategy(strategy); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create strategy")
		return
	}

	response.Success(c, http.StatusCreated, strategy)
}

// GetHandler GET /api/v1/strategies/:id
func (h *StrategyHandler) GetHandler(c *gin.Context) {
	userID, _ := getCurrentUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid strategy ID format")
		return
	}

	strategy, err := h.service.GetStrategyByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "Strategy not found or unauthorized")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Server internal error")
		return
	}

	response.Success(c, http.StatusOK, strategy)
}

// ListHandler GET /api/v1/strategies
func (h *StrategyHandler) ListHandler(c *gin.Context) {
	userID, _ := getCurrentUserID(c)

	// 解析 Query String 參數並帶入預設值
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")
	status := c.Query("status")
	sort := c.DefaultQuery("sort", "-created_at")

	// 參數界限安全防護
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	list, total, err := h.service.ListStrategies(userID, page, pageSize, keyword, status, sort)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch strategies")
		return
	}

	// 回傳統一的成功列表 JSON Shape
	response.SuccessList(c, http.StatusOK, list, page, pageSize, total)
}

// UpdateHandler PUT /api/v1/strategies/:id
func (h *StrategyHandler) UpdateHandler(c *gin.Context) {
	userID, _ := getCurrentUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid strategy ID format")
		return
	}

	var req strategyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	updated, err := h.service.UpdateStrategy(id, userID, req.Name, req.Symbol, req.Status, req.Description)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "Strategy not found or unauthorized")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update strategy")
		return
	}

	response.Success(c, http.StatusOK, updated)
}

// DeleteHandler DELETE /api/v1/strategies/:id
func (h *StrategyHandler) DeleteHandler(c *gin.Context) {
	userID, _ := getCurrentUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid strategy ID format")
		return
	}

	err = h.service.DeleteStrategy(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "Strategy not found or unauthorized")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete strategy")
		return
	}

	// 軟刪除成功，回傳 204 No Content，不帶 Body
	c.Status(http.StatusNoContent)
}