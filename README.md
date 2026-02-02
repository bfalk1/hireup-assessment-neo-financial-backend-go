# Technical Assessment: Senior Backend Developer (Go)

**Project:** Transaction Fraud Detection Engine  
**Role:** Senior Backend Developer  
**Tech Stack:** Go 1.21+, Gin, standard library  
**Focus:** Concurrency, Performance Optimization, Middleware Architecture, Real-time Scoring

---

## Getting Started

Clone this repository:
```bash
git clone [REPO_URL]
cd neo-financial-backend-go
```

See `SETUP.md` for detailed setup instructions.

---

## 1. Scenario & Context

You are a Senior Backend Engineer at Neo Financial. We're building a real-time fraud detection system for our digital banking platform.

**The Problem:** We maintain user risk profiles in a legacy risk assessment system. It's reliable but slow (~100ms latency per read). We need a high-performance middleware layer that scores transactions in real-time before they're processed.

**The "Ask" from Leadership:**
> "Build a robust fraud scoring engine that evaluates every transaction in real-time. Each transaction receives a risk score based on the user's profile and transaction characteristics. If the combined score exceeds our threshold (75), block the transaction immediately with a 403 Forbidden. This system must handle hundreds of concurrent transactions without race conditions and must add less than 20ms of latency to the pipeline."

---

## 2. Technical Requirements

### A. The Middleware (The Gatekeeper)
Create a Gin middleware component (`FraudDetectionMiddleware`).
- Intercept every transaction request
- Calculate a risk score based on user profile + transaction factors
- If score ≤ 75: Allow the request to proceed
- If score > 75: Return `403 Forbidden` with fraud alert details

### B. The Concurrency Challenge (Race Conditions)
**Scenario:** A compromised account triggers 10 rapid transactions simultaneously. Your system must:
- Score all transactions consistently using the same user profile
- Track transaction velocity (rapid transactions increase risk)
- Ensure scoring state is thread-safe (no data races)

**Constraint:** You cannot rely solely on the database due to latency. You must implement a strategy for concurrent access (mutexes, channels, sync.Map, or atomic operations).

### C. Performance (The 20ms Limit)
The provided `RiskProfileRepository` has a simulated latency of 100ms. You must implement caching to meet the 20ms latency requirement while ensuring eventual consistency.

### D. Risk Scoring Algorithm
Implement a scoring engine that considers:
- **Base Risk Score** (from user profile): 0-50 points
- **Transaction Amount Factor**: High amounts increase risk (0-25 points)
- **Velocity Factor**: Rapid successive transactions increase risk (0-25 points)

### E. Testing (Critical)
You must implement comprehensive unit tests:
- **Test 1:** `TestScoreTransaction_HighRiskBlocked` (score > 75 returns blocked)
- **Test 2:** `TestConcurrentTransactions_NoDataRace` (10 concurrent transactions complete without race conditions)
- **Test 3:** `TestVelocityTracking_RapidTransactionsIncreaseScore` (transaction velocity affects scoring)

---

## 3. Project Structure

```
neo-financial-backend-go/
├── cmd/
│   └── server/
│       └── main.go                      # Application entry point
├── internal/
│   ├── models/
│   │   └── models.go                    # Data structures
│   ├── services/
│   │   └── fraud_service.go             # TODO: Implement
│   ├── middleware/
│   │   └── fraud_middleware.go          # TODO: Implement
│   └── repositories/
│       └── risk_profile_repository.go   # PROVIDED - DO NOT MODIFY
├── tests/
│   ├── fraud_service_test.go            # TODO: Implement tests
│   └── fraud_middleware_test.go         # TODO: Implement tests
├── go.mod
├── README.md
└── SETUP.md
```

---

## 4. What You Need to Implement

### FraudService (`internal/services/fraud_service.go`)
**Status:** Currently returns `ErrNotImplemented`

**Task:** Implement `ScoreTransaction(ctx context.Context, userID string, txn Transaction) (*ScoringResult, error)`

**Requirements:**
- Implement caching to avoid 100ms database calls
- Add concurrency control (sync.Mutex, sync.RWMutex, or channels)
- Track transaction velocity per user
- Calculate composite risk score
- Ensure < 20ms latency after cache warm-up
- Return `ScoringResult` with breakdown of risk factors

### FraudDetectionMiddleware (`internal/middleware/fraud_middleware.go`)
**Status:** Needs implementation

**Task:** Implement the Gin middleware

**Requirements:**
- Extract `X-User-Id` from request header
- Parse transaction details from request body
- Call `FraudService.ScoreTransaction()`
- Return `403 Forbidden` if score > 75 (include risk breakdown in response)
- Allow request to proceed if score ≤ 75

### Tests (`tests/`)
**Status:** Test files provided with stubs

**Task:** Implement all test methods

**Requirements:**
- `TestScoreTransaction_HighRiskBlocked`
- `TestScoreTransaction_LowRiskAllowed`
- `TestConcurrentTransactions_NoDataRace`
- `TestVelocityTracking_RapidTransactionsIncreaseScore`
- `TestCaching_AvoidsRepeatedDatabaseCalls`
- Middleware integration tests

---

## 5. Provided Code (DO NOT MODIFY)

### `RiskProfileRepository` (`internal/repositories/risk_profile_repository.go`)
```go
// This simulates your slow legacy risk assessment system
// DO NOT MODIFY THIS FILE

type RiskProfileRepository struct {
    // ...
}

func (r *RiskProfileRepository) GetUserRiskProfile(ctx context.Context, userID string) (*UserRiskProfile, error)
    // Gets user risk profile. Simulated 100ms latency.

func (r *RiskProfileRepository) UpdateRiskProfile(ctx context.Context, profile *UserRiskProfile) error
    // Updates risk profile. Simulated 100ms latency.
```

### Test Users (pre-seeded data)
- `user_trusted`: Base risk 10, transaction limit $10,000 (low risk user)
- `user_normal`: Base risk 30, transaction limit $5,000 (average user)  
- `user_flagged`: Base risk 60, transaction limit $1,000 (high risk user)
- `user_blocked`: Base risk 90, transaction limit $0 (blocked user, always fails)

---

## 6. Success Criteria

Your implementation is complete when:
- [ ] All tests implemented and passing (`go test ./...`)
- [ ] `FraudService.ScoreTransaction()` fully implemented
- [ ] Middleware registered and working
- [ ] High-risk transactions blocked (returns 403)
- [ ] Concurrent transactions handled without data races (`go test -race ./...`)
- [ ] Velocity tracking increases score for rapid transactions
- [ ] Response time < 20ms after cache warm-up

---

## 7. Testing

### Run Tests
```bash
# Run all tests
go test ./... -v

# Run with race detector (important!)
go test -race ./... -v

# Run specific test file
go test ./tests/fraud_service_test.go -v

# Run with coverage
go test ./... -cover
```

### Test the API
```bash
# Start the API
go run cmd/server/main.go

# Test a low-risk transaction (should succeed)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -H "X-User-Id: user_trusted" \
  -d '{"amount": 100.00, "merchant": "Coffee Shop", "category": "food"}'

# Test a high-risk transaction (should return 403)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -H "X-User-Id: user_flagged" \
  -d '{"amount": 5000.00, "merchant": "Unknown Merchant", "category": "electronics"}'
```

---

## 8. Risk Scoring Formula

```
Total Score = Base Risk Score + Amount Factor + Velocity Factor

Base Risk Score (0-50): From user's risk profile
Amount Factor (0-25): Based on transaction amount relative to user's limit
Velocity Factor (0-25): Based on transaction frequency in last 60 seconds

If Total Score > 75: BLOCK transaction
If Total Score ≤ 75: ALLOW transaction
```

### Amount Factor Calculation
```
amount_ratio = transaction_amount / user_transaction_limit
amount_factor = min(25, amount_ratio * 25)
```

### Velocity Factor Calculation
```
transactions_last_60s = count of transactions in last 60 seconds
velocity_factor = min(25, transactions_last_60s * 5)
```

---

## 9. Evaluation Criteria

We're looking for:
1. **Correctness** - Does the race detector pass? Are scores calculated correctly?
2. **Performance** - Is latency under 20ms after cache warm-up?
3. **Code Quality** - Clean, idiomatic Go, well-organized
4. **Testing** - Comprehensive tests that verify requirements
5. **Concurrency** - Proper use of Go's concurrency primitives

---

## Questions?

If anything is unclear, make reasonable assumptions and document them. We're more interested in your problem-solving approach than perfect requirements interpretation.

Good luck! 🚀
