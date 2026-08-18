// Package httpx gom cách trả lỗi HTTP để mọi module nói cùng một giọng.
// Nó không biết module nào tồn tại — chỉ biết gin và mã lỗi.
package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ServerError giấu chi tiết kỹ thuật khỏi khách, nhưng vẫn nhét lỗi vào
// gin để middleware logger ghi lại được.
func ServerError(c *gin.Context, err error) {
	c.Error(err) //nolint:errcheck // gin gom lỗi để middleware logger ghi lại
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi hệ thống, vui lòng thử lại"})
}

// BadRequest — lỗi do dữ liệu khách gửi lên, thông báo bằng tiếng Việt.
func BadRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": msg})
}

// BadRequestCode kèm mã lỗi ổn định để frontend bắt được mà không so chuỗi tiếng Việt.
func BadRequestCode(c *gin.Context, code, msg string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": msg, "code": code})
}

// NotFound — tài nguyên không tồn tại.
func NotFound(c *gin.Context, msg string) {
	c.JSON(http.StatusNotFound, gin.H{"error": msg})
}
