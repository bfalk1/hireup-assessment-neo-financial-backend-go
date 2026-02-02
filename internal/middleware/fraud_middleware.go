// Package middleware contains HTTP middleware implementations.
//
// TODO: Implement this middleware to enforce fraud detection on every request.
//
// Requirements:
// - Intercept every HTTP request to /api/transaction
// - If score <= 75: Allow request to proceed
// - If score > 75: Return 403 Forbidden with fraud alert details
// - Must handle concurrency (race conditions)
// - Must add less than 20ms latency
package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/neo-financial/fraud-detection-assessment/internal/services"
)

// FraudDetectionMiddleware creates a Gin middleware that enforces fraud detection.
//
// Expected headers:
// - X-User-Id: The user identifier (required)
//
// Request body (JSON):
// - amount: Transaction amount (required)
// - merchant: Merchant name (optional)
// - category: Transaction category (optional)
//
// Responses:
// - 400 Bad Request: Missing X-User-Id header or invalid request body
// - 403 Forbidden: Transaction blocked due to high risk score
// - Proceeds to next handler if score <= threshold
//
// TODO: Implement the middleware
func FraudDetectionMiddleware(fraudService *services.FraudService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement fraud detection middleware
		//
		// Steps:
		// 1. Check if this is a transaction endpoint (skip middleware for other routes)
		// 2. Extract X-User-Id from header
		// 3. Parse transaction from request body
		// 4. Call fraudService.ScoreTransaction()
		// 5. If score > threshold, return 403 with FraudAlert
		// 6. If score <= threshold, proceed to next handler
		// 7. After successful transaction, call fraudService.RecordTransaction()
		//
		// Hints:
		// - Use c.GetHeader("X-User-Id") to get the header
		// - Use c.ShouldBindJSON() to parse the request body
		// - Use c.AbortWithStatusJSON() to return 403
		// - Use c.Next() to proceed to the next handler
		// - Use c.Set() to pass data to the next handler

		// For now, just pass through (remove this once implemented)
		c.Next()
	}
}

// Example implementation structure (for reference):
//
// func FraudDetectionMiddleware(fraudService *services.FraudService) gin.HandlerFunc {
//     return func(c *gin.Context) {
//         // Skip non-transaction endpoints
//         if c.Request.URL.Path != "/api/transaction" {
//             c.Next()
//             return
//         }
//
//         // Get user ID from header
//         userID := c.GetHeader("X-User-Id")
//         if userID == "" {
//             c.AbortWithStatusJSON(http.StatusBadRequest, models.ErrorResponse{
//                 Error:   "missing_header",
//                 Message: "X-User-Id header is required",
//             })
//             return
//         }
//
//         // Parse transaction
//         var txn models.Transaction
//         if err := c.ShouldBindJSON(&txn); err != nil {
//             c.AbortWithStatusJSON(http.StatusBadRequest, models.ErrorResponse{
//                 Error:   "invalid_body",
//                 Message: "Invalid transaction data",
//             })
//             return
//         }
//
//         // Score the transaction
//         result, err := fraudService.ScoreTransaction(c.Request.Context(), userID, txn)
//         if err != nil {
//             c.AbortWithStatusJSON(http.StatusInternalServerError, models.ErrorResponse{
//                 Error:   "scoring_failed",
//                 Message: err.Error(),
//             })
//             return
//         }
//
//         // Check if blocked
//         if result.IsBlocked {
//             c.AbortWithStatusJSON(http.StatusForbidden, models.FraudAlert{
//                 UserID:        userID,
//                 Message:       "Transaction blocked due to high risk score",
//                 ScoringResult: result,
//             })
//             return
//         }
//
//         // Store scoring result for the handler
//         c.Set("scoring_result", result)
//         c.Set("user_id", userID)
//         c.Set("transaction", txn)
//
//         c.Next()
//
//         // Record transaction after successful processing
//         fraudService.RecordTransaction(userID, txn)
//     }
// }
