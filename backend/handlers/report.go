package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"secaud/backend/database"
	"secaud/backend/models"
)

// GetReport GET /api/reports/:id  (id = scan_id)
func GetReport(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var report models.Report
	if err := database.DB.Where("scan_id = ?", id).First(&report).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "report not found"})
		return
	}

	var findings []models.Finding
	database.DB.Where("scan_id = ?", id).Order("severity").Find(&findings)

	c.JSON(http.StatusOK, gin.H{
		"report":   report,
		"findings": findings,
	})
}
