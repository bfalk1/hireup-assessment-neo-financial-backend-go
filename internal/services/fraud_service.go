// Package services contains business logic implementations.
//
// TODO: Implement this service with:
// 1. Caching strategy to avoid 100ms database calls
// 2. Concurrency control (sync.Mutex, sync.RWMutex, channels, or sync.Map)
// 3. Transaction velocity tracking
// 4. Performance optimization to meet 20ms latency requirement
package services

import (
	"context"
	"errors"

	"github.com/neo-financial/fraud-detection-assessment/internal/models"
	"github.com/neo-financial/fraud-detection-assessment/internal/repositories"
)

// ErrNotImplemented is returned when a method is not yet implemented.
var ErrNotImplemented = errors.New("not implemented")

// BlockingThreshold is the score above which transactions are blocked.
const BlockingThreshold = 75

// FraudService handles transaction risk scoring and fraud detection.
//
// Requirements:
// - Use caching to avoid calling RiskProfileRepository on every request
// - Handle race conditions (atomic operations, mutex, or channels)
// - Track transaction velocity per user (transactions in last 60 seconds)
// - Must add < 20ms latency to the request pipeline after cache warm-up
type FraudService struct {
	repository *repositories.RiskProfileRepository
	// TODO: Add your caching and concurrency control structures here
	// Examples:
	// - cache map[string]*models.UserRiskProfile with sync.RWMutex
	// - velocityTracker to count recent transactions per user
	// - sync.Map for concurrent-safe caching
}

// NewFraudService creates a new fraud detection service.
func NewFraudService(repo *repositories.RiskProfileRepository) *FraudService {
	return &FraudService{
		repository: repo,
		// TODO: Initialize your caching and velocity tracking structures
	}
}

// ScoreTransaction evaluates a transaction and returns a risk score.
//
// This operation must be thread-safe and handle concurrent requests.
//
// Scoring Algorithm:
//   Total Score = Base Risk Score + Amount Factor + Velocity Factor
//
//   Base Risk Score (0-50): From user's risk profile
//   Amount Factor (0-25):   amount / transaction_limit * 25 (capped at 25)
//   Velocity Factor (0-25): transactions_last_60s * 5 (capped at 25)
//
//   If Total Score > 75: BLOCK transaction
//   If Total Score <= 75: ALLOW transaction
//
// Args:
//   ctx: Context for cancellation and timeouts
//   userID: The user identifier
//   txn: The transaction to score
//
// Returns:
//   *ScoringResult with breakdown of risk factors, or error
//
// TODO: Implement with:
// - Caching to avoid 100ms database calls
// - Atomic operations to prevent race conditions
// - Velocity tracking (count transactions in last 60 seconds)
// - Performance optimization (< 20ms latency after cache warm-up)
func (s *FraudService) ScoreTransaction(ctx context.Context, userID string, txn models.Transaction) (*models.ScoringResult, error) {
	return nil, ErrNotImplemented
}

// GetUserRiskProfile gets the risk profile for a user (with caching).
//
// Args:
//   ctx: Context for cancellation and timeouts
//   userID: The user identifier
//
// Returns:
//   *UserRiskProfile or error
//
// TODO: Implement with caching
func (s *FraudService) GetUserRiskProfile(ctx context.Context, userID string) (*models.UserRiskProfile, error) {
	return nil, ErrNotImplemented
}

// RecordTransaction records a transaction for velocity tracking.
// This should be called after a transaction is scored (for velocity calculation).
//
// Args:
//   userID: The user identifier
//   txn: The transaction that was processed
//
// TODO: Implement velocity tracking
// Hints:
// - Store transaction timestamps per user
// - Use a sliding window (last 60 seconds)
// - Consider using a ring buffer or time-bucketed counts
func (s *FraudService) RecordTransaction(userID string, txn models.Transaction) {
	// TODO: Implement velocity tracking
}

// GetVelocityCount returns the number of transactions for a user in the last 60 seconds.
//
// Args:
//   userID: The user identifier
//
// Returns:
//   Number of transactions in the velocity window
//
// TODO: Implement velocity counting
func (s *FraudService) GetVelocityCount(userID string) int {
	// TODO: Implement velocity counting
	return 0
}

// InvalidateCache removes a user from the cache (for testing or cache refresh).
//
// Args:
//   userID: The user identifier to invalidate
//
// TODO: Implement cache invalidation
func (s *FraudService) InvalidateCache(userID string) {
	// TODO: Implement cache invalidation
}

// WarmCache pre-loads the cache for a user.
// This can be used to avoid the first-request latency penalty.
//
// Args:
//   ctx: Context for cancellation and timeouts
//   userID: The user identifier to warm
//
// Returns:
//   error if cache warming fails
//
// TODO: Implement cache warming
func (s *FraudService) WarmCache(ctx context.Context, userID string) error {
	return ErrNotImplemented
}

// calculateAmountFactor calculates the risk factor based on transaction amount.
// Helper function - you may use or modify this.
//
// Formula: min(25, (amount / transactionLimit) * 25)
//
// Args:
//   amount: Transaction amount
//   limit: User's transaction limit
//
// Returns:
//   Risk factor from 0-25
func calculateAmountFactor(amount, limit float64) int {
	if limit <= 0 {
		return 25 // Max risk if limit is zero or negative
	}
	factor := int((amount / limit) * 25)
	if factor > 25 {
		return 25
	}
	if factor < 0 {
		return 0
	}
	return factor
}

// calculateVelocityFactor calculates the risk factor based on transaction velocity.
// Helper function - you may use or modify this.
//
// Formula: min(25, transactionsInWindow * 5)
//
// Args:
//   transactionsInWindow: Number of transactions in the velocity window
//
// Returns:
//   Risk factor from 0-25
func calculateVelocityFactor(transactionsInWindow int) int {
	factor := transactionsInWindow * 5
	if factor > 25 {
		return 25
	}
	return factor
}
