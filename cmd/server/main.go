// Package main is the entry point for the Fraud Detection API.
//
// Neo Financial - Transaction Fraud Detection Engine
// Technical Assessment: Senior Backend Developer (Go)
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/neo-financial/fraud-detection-assessment/internal/middleware"
	"github.com/neo-financial/fraud-detection-assessment/internal/models"
	"github.com/neo-financial/fraud-detection-assessment/internal/repositories"
	"github.com/neo-financial/fraud-detection-assessment/internal/services"
)

func main() {
	// Initialize repository (singleton - simulates persistent database)
	repository := repositories.NewRiskProfileRepository()

	// Initialize fraud service
	fraudService := services.NewFraudService(repository)

	// Create Gin router
	router := gin.Default()

	// Register middleware
	// TODO: Uncomment once middleware is implemented
	router.Use(middleware.FraudDetectionMiddleware(fraudService))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, models.HealthResponse{
			Status:  "healthy",
			Service: "fraud-detection",
		})
	})

	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, models.HealthResponse{
			Status:  "healthy",
			Service: "fraud-detection",
		})
	})

	// Transaction endpoint
	// If the middleware allows this request through, the transaction passed fraud checks.
	router.POST("/api/transaction", func(c *gin.Context) {
		// Get scoring result from middleware (if available)
		scoringResult, exists := c.Get("scoring_result")

		response := models.TransactionResponse{
			Status:  "approved",
			Message: "Transaction processed successfully",
		}

		if exists {
			if sr, ok := scoringResult.(*models.ScoringResult); ok {
				response.ScoringResult = sr
			}
		}

		c.JSON(http.StatusOK, response)
	})

	// GET version of transaction (for simple testing)
	router.GET("/api/transaction", func(c *gin.Context) {
		c.JSON(http.StatusOK, models.TransactionResponse{
			Status:  "approved",
			Message: "Transaction endpoint ready",
		})
	})

	// Get user risk profile endpoint (for debugging/admin)
	router.GET("/api/risk-profile/:userId", func(c *gin.Context) {
		userID := c.Param("userId")

		profile, err := fraudService.GetUserRiskProfile(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "profile_fetch_failed",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, profile)
	})

	// Start server
	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
