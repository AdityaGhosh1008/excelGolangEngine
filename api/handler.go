package api

import (
	"excel_rule_engine/engine"
	"excel_rule_engine/models"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// GenerateExcelHandler creates the Excel file in memory and streams it back to the client
func GenerateExcelHandler(c *gin.Context) {
	var payload models.RulePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create new file
	f, err := engine.ExecuteRules(nil, payload.Actions, payload.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Rule execution failed: %v", err)})
		return
	}

	// Write to buffer
	buf, err := engine.GenerateBuffer(f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate buffer"})
		return
	}

	filename := payload.Filename
	if filename == "" {
		filename = "output.xlsx"
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

// ProcessExcelHandler creates the Excel file and saves it to the local server filesystem
func ProcessExcelHandler(c *gin.Context) {
	var payload models.RulePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if payload.Filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename is required for processing"})
		return
	}

	// Create new file
	f, err := engine.ExecuteRules(nil, payload.Actions, payload.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Rule execution failed: %v", err)})
		return
	}

	// Save to disk
	if err := f.SaveAs(payload.Filename); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to save file: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "File processed successfully",
		"filename": payload.Filename,
	})
}

// UpdateLocalExcelHandler opens an existing local file and applies rules
func UpdateLocalExcelHandler(c *gin.Context) {
	var payload models.RulePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if payload.Filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename is required for update"})
		return
	}

	path, _ := filepath.Abs(payload.Filename)
	f, err := excelize.OpenFile(path)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Could not open file: %v", err)})
		return
	}
	defer f.Close()

	// Apply rules to existing file
	f, err = engine.ExecuteRules(f, payload.Actions, payload.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Rule execution failed: %v", err)})
		return
	}

	// Save back
	if err := f.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to save file: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "File updated successfully",
		"filename": payload.Filename,
	})
}

// FetchExcelHandler serves a local file by filename
func FetchExcelHandler(c *gin.Context) {
	filename := c.Param("filename")
	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename is required"})
		return
	}

	// Sanitize filename (basic check to prevent directory traversal)
	// In a real app, use more robust validation
	safeFilename := filepath.Base(filename)

	// Check if file exists
	path, _ := filepath.Abs(safeFilename)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	c.File(path)
}
