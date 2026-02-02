// Package models defines the data structures used throughout the fraud detection system.
package models

import "time"

// Transaction represents an incoming financial transaction to be scored.
type Transaction struct {
	ID        string    `json:"id,omitempty"`
	Amount    float64   `json:"amount"`
	Merchant  string    `json:"merchant"`
	Category  string    `json:"category"`
	Timestamp time.Time `json:"timestamp,omitempty"`
}

// UserRiskProfile represents a user's risk assessment profile from the legacy system.
type UserRiskProfile struct {
	UserID           string    `json:"user_id"`
	BaseRiskScore    int       `json:"base_risk_score"`    // 0-50: Base risk level
	TransactionLimit float64   `json:"transaction_limit"`  // Max allowed transaction amount
	AccountAge       int       `json:"account_age_days"`   // Account age in days
	IsVerified       bool      `json:"is_verified"`        // KYC verified
	FlaggedReason    string    `json:"flagged_reason"`     // Why user is flagged (if any)
	LastUpdated      time.Time `json:"last_updated"`
}

// ScoringResult contains the breakdown of a transaction's risk assessment.
type ScoringResult struct {
	TotalScore     int     `json:"total_score"`      // Combined risk score (0-100)
	BaseRiskScore  int     `json:"base_risk_score"`  // From user profile (0-50)
	AmountFactor   int     `json:"amount_factor"`    // Based on transaction amount (0-25)
	VelocityFactor int     `json:"velocity_factor"`  // Based on transaction frequency (0-25)
	IsBlocked      bool    `json:"is_blocked"`       // True if score > threshold
	Reason         string  `json:"reason,omitempty"` // Explanation if blocked
	Threshold      int     `json:"threshold"`        // The blocking threshold used
}

// FraudAlert is returned when a transaction is blocked.
type FraudAlert struct {
	TransactionID string        `json:"transaction_id"`
	UserID        string        `json:"user_id"`
	Message       string        `json:"message"`
	ScoringResult *ScoringResult `json:"scoring_result"`
}

// TransactionResponse is returned for successful transactions.
type TransactionResponse struct {
	Status        string        `json:"status"`
	Message       string        `json:"message"`
	TransactionID string        `json:"transaction_id,omitempty"`
	ScoringResult *ScoringResult `json:"scoring_result,omitempty"`
}

// ErrorResponse represents an API error.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// HealthResponse represents a health check response.
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}
