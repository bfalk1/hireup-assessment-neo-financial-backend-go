// Package repositories provides data access layer implementations.
//
// IMPORTANT: DO NOT MODIFY THIS FILE.
// This repository simulates a slow legacy risk assessment system with ~100ms latency.
// You must implement caching to avoid calling this on every request!
package repositories

import (
	"context"
	"sync"
	"time"

	"github.com/neo-financial/fraud-detection-assessment/internal/models"
)

// RiskProfileRepository provides access to user risk profiles.
// This simulates a slow legacy system with ~100ms latency per operation.
//
// DO NOT MODIFY THIS STRUCT OR ITS METHODS.
type RiskProfileRepository struct {
	mu       sync.RWMutex
	profiles map[string]*models.UserRiskProfile
}

// NewRiskProfileRepository creates a new repository with pre-seeded test data.
//
// DO NOT MODIFY THIS FUNCTION.
func NewRiskProfileRepository() *RiskProfileRepository {
	repo := &RiskProfileRepository{
		profiles: make(map[string]*models.UserRiskProfile),
	}

	// Pre-seed test users
	// DO NOT MODIFY THESE VALUES
	repo.profiles["user_trusted"] = &models.UserRiskProfile{
		UserID:           "user_trusted",
		BaseRiskScore:    10, // Low risk
		TransactionLimit: 10000.00,
		AccountAge:       365 * 3, // 3 years
		IsVerified:       true,
		FlaggedReason:    "",
		LastUpdated:      time.Now(),
	}

	repo.profiles["user_normal"] = &models.UserRiskProfile{
		UserID:           "user_normal",
		BaseRiskScore:    30, // Medium risk
		TransactionLimit: 5000.00,
		AccountAge:       180, // 6 months
		IsVerified:       true,
		FlaggedReason:    "",
		LastUpdated:      time.Now(),
	}

	repo.profiles["user_flagged"] = &models.UserRiskProfile{
		UserID:           "user_flagged",
		BaseRiskScore:    60, // High risk
		TransactionLimit: 1000.00,
		AccountAge:       30, // 1 month
		IsVerified:       false,
		FlaggedReason:    "Suspicious activity detected",
		LastUpdated:      time.Now(),
	}

	repo.profiles["user_blocked"] = &models.UserRiskProfile{
		UserID:           "user_blocked",
		BaseRiskScore:    90, // Extremely high risk
		TransactionLimit: 0.00,
		AccountAge:       7, // 1 week
		IsVerified:       false,
		FlaggedReason:    "Account under investigation",
		LastUpdated:      time.Now(),
	}

	return repo
}

// GetUserRiskProfile retrieves a user's risk profile.
// Simulated latency: ~100ms
//
// DO NOT MODIFY THIS METHOD.
func (r *RiskProfileRepository) GetUserRiskProfile(ctx context.Context, userID string) (*models.UserRiskProfile, error) {
	// Simulate database latency - DO NOT REMOVE
	select {
	case <-time.After(100 * time.Millisecond):
		// Continue after delay
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	profile, exists := r.profiles[userID]
	if !exists {
		// Return a default high-risk profile for unknown users
		return &models.UserRiskProfile{
			UserID:           userID,
			BaseRiskScore:    50, // Unknown users get moderate-high risk
			TransactionLimit: 100.00,
			AccountAge:       0,
			IsVerified:       false,
			FlaggedReason:    "Unknown user",
			LastUpdated:      time.Now(),
		}, nil
	}

	// Return a copy to prevent mutation
	profileCopy := *profile
	return &profileCopy, nil
}

// UpdateRiskProfile updates a user's risk profile.
// Simulated latency: ~100ms
//
// DO NOT MODIFY THIS METHOD.
func (r *RiskProfileRepository) UpdateRiskProfile(ctx context.Context, profile *models.UserRiskProfile) error {
	// Simulate database latency - DO NOT REMOVE
	select {
	case <-time.After(100 * time.Millisecond):
		// Continue after delay
	case <-ctx.Done():
		return ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	profileCopy := *profile
	profileCopy.LastUpdated = time.Now()
	r.profiles[profile.UserID] = &profileCopy

	return nil
}

// SetUserRiskProfile sets a user's risk profile (for testing).
// Simulated latency: ~100ms
//
// DO NOT MODIFY THIS METHOD.
func (r *RiskProfileRepository) SetUserRiskProfile(ctx context.Context, userID string, baseRisk int, limit float64) error {
	// Simulate database latency - DO NOT REMOVE
	select {
	case <-time.After(100 * time.Millisecond):
		// Continue after delay
	case <-ctx.Done():
		return ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.profiles[userID] = &models.UserRiskProfile{
		UserID:           userID,
		BaseRiskScore:    baseRisk,
		TransactionLimit: limit,
		AccountAge:       30,
		IsVerified:       false,
		FlaggedReason:    "",
		LastUpdated:      time.Now(),
	}

	return nil
}

// GetAllProfiles returns all profiles (for testing/debugging).
// Simulated latency: ~100ms
//
// DO NOT MODIFY THIS METHOD.
func (r *RiskProfileRepository) GetAllProfiles(ctx context.Context) (map[string]*models.UserRiskProfile, error) {
	// Simulate database latency - DO NOT REMOVE
	select {
	case <-time.After(100 * time.Millisecond):
		// Continue after delay
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(map[string]*models.UserRiskProfile)
	for k, v := range r.profiles {
		profileCopy := *v
		result[k] = &profileCopy
	}
	return result, nil
}
