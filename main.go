package main

import (
	"excel_rule_engine/api"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Routes
	v1 := r.Group("/api/v1")
	{
		v1.POST("/generate", api.GenerateExcelHandler)
		v1.POST("/process", api.ProcessExcelHandler)
		v1.POST("/update_local", api.UpdateLocalExcelHandler)
		v1.GET("/fetch/:filename", api.FetchExcelHandler)
	}

	fmt.Println("Server starting on :8080...")
	r.Run(":8080")
}
