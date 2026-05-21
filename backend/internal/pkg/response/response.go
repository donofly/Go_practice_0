package response

import "github.com/gin-gonic/gin"

type Pagination struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type ErrorDetail struct {
	Field string `json:"field"`
	Rule  string `json:"rule"`
}

type ErrorShape struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []ErrorDetail `json:"details,omitempty"` 
}

// Success 單回傳
func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, gin.H{
		"data": data,
	})
}

func SuccessList(c *gin.Context, status int, data interface{}, page, pageSize int, total int64) {
	c.JSON(status, gin.H{
		"data": data,
		"pagination": Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

func Error(c *gin.Context, status int, code, message string, details ...ErrorDetail) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": ErrorShape{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}