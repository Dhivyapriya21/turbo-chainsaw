package handlers

import (
	"context"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"secaud/backend/agent"
	"secaud/backend/database"
	"secaud/backend/models"
)

type CreateScanRequest struct {
	Target string `json:"target" binding:"required"`
}

// CreateScan POST /api/scans
func CreateScan(c *gin.Context) {
	var req CreateScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := agent.ValidateScanTarget(req.Target); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	scan := models.Scan{
		Status: models.StatusPending,
		Target: req.Target,
	}
	if err := database.DB.Create(&scan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create scan"})
		return
	}

	// Run agent asynchronously
	go runScanAsync(scan.ID, req.Target)

	c.JSON(http.StatusCreated, scan)
}

// GetScan GET /api/scans/:id
func GetScan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid scan id"})
		return
	}

	var scan models.Scan
	if err := database.DB.Preload("Findings").Preload("Report").First(&scan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "scan not found"})
		return
	}

	c.JSON(http.StatusOK, scan)
}

// ListScans GET /api/scans
func ListScans(c *gin.Context) {
	var scans []models.Scan
	database.DB.Order("created_at desc").Find(&scans)
	c.JSON(http.StatusOK, scans)
}

// DeleteScan DELETE /api/scans/:id
func DeleteScan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid scan id"})
		return
	}

	database.DB.Where("scan_id = ?", id).Delete(&models.Finding{})
	database.DB.Where("scan_id = ?", id).Delete(&models.Report{})
	database.DB.Delete(&models.Scan{}, id)

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func runScanAsync(scanID uint, target string) {
	scanDir := os.Getenv("SCAN_DIR")
	if scanDir == "" {
		scanDir = "./"
	}

	// Mark as running
	database.DB.Model(&models.Scan{}).Where("id = ?", scanID).Update("status", models.StatusRunning)

	findings, summary, err := agent.RunScan(context.Background(), target, scanDir)
	if err != nil {
		database.DB.Model(&models.Scan{}).Where("id = ?", scanID).Update("status", models.StatusFailed)
		return
	}

	// Save findings
	for i := range findings {
		findings[i].ScanID = scanID
		database.DB.Create(&findings[i])
	}

	// Build report counts
	counts := map[models.Severity]int{}
	for _, f := range findings {
		counts[f.Severity]++
	}

	report := models.Report{
		ScanID:        scanID,
		Summary:       summary,
		TotalCritical: counts[models.SeverityCritical],
		TotalHigh:     counts[models.SeverityHigh],
		TotalMedium:   counts[models.SeverityMedium],
		TotalLow:      counts[models.SeverityLow],
		TotalInfo:     counts[models.SeverityInfo],
	}
	database.DB.Create(&report)

	database.DB.Model(&models.Scan{}).Where("id = ?", scanID).Update("status", models.StatusDone)
}
