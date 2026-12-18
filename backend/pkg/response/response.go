package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

func Error(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}

func BadRequest(c *gin.Context, msg string) { Error(c, http.StatusBadRequest, "bad_request", msg) }
func Unauthorized(c *gin.Context, msg string) { Error(c, http.StatusUnauthorized, "unauthorized", msg) }
func Forbidden(c *gin.Context, msg string) { Error(c, http.StatusForbidden, "forbidden", msg) }
func NotFound(c *gin.Context, msg string) { Error(c, http.StatusNotFound, "not_found", msg) }
func Conflict(c *gin.Context, msg string) { Error(c, http.StatusConflict, "conflict", msg) }
func Internal(c *gin.Context, msg string) { Error(c, http.StatusInternalServerError, "internal", msg) }
