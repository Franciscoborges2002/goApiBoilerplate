package utils

import (
	"goApiBoilerplate/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

/*
API standard response to created
*/
func SuccessCreated(ctx *gin.Context, message string, data interface{}) {
	ctx.JSON(http.StatusCreated, models.ApiResponse{
		Status:    "success",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Message:   message,
		Data:      data,
	})
}

/*
API standard response to success operation
*/
func Success(ctx *gin.Context, message string, data interface{}) {
	ctx.JSON(http.StatusOK, models.ApiResponse{
		Status:    "success",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Message:   message,
		Data:      data,
	})
}

/*
API standard response to success operation
*/
func SuccessList(ctx *gin.Context, message string, data interface{}, metadata interface{}) {
	ctx.JSON(http.StatusOK, models.ApiResponse{
		Status:    "success",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Message:   message,
		Data:      data,
		Metadata:  metadata,
	})
}

/*
API standard response to success operation, and specify the http code
*/
func SuccessWithCode(ctx *gin.Context, code int, message string, data interface{}) {
	ctx.JSON(code, models.ApiResponse{
		Status:    "success",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Message:   message,
		Data:      data,
	})
}

/*
API standard response to error/failed operation, and specify the http code
*/
func Error(c *gin.Context, code int, message string) {
	c.JSON(code, models.ApiResponse{
		Status:    "error",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Message:   message,
		Data:      nil,
	})
}
