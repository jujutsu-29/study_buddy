package ratelimiter

import "sync"

// Manager holds all the token buckets for all users.
type Manager struct {
	// A map where the key is the UserID/IP (string) and the value is a pointer to their Bucket.
	buckets map[string]*TokenBucket
	
	// A Mutex to protect the map from data races when multiple Goroutines try to add new users at once.
	mu      sync.Mutex
	
	// Default configuration for new buckets
	defaultCapacity float64
	defaultRate     float64
}

// NewManager is our constructor function for the Manager.
func NewManager(capacity float64, rate float64) *Manager {
	return &Manager{
		// We MUST initialize maps in Go using 'make', otherwise they are nil and will crash!
		buckets:         make(map[string]*TokenBucket),
		defaultCapacity: capacity,
		defaultRate:     rate,
	}
}

// Allow is the main entry point for our rate limiter.
// It checks if a specific user (by ID) is allowed to make a request.
func (m *Manager) Allow(userID string) bool {
	// 1. Lock the Manager to safely read/write to the map
	m.mu.Lock()

	// 2. Check if the user already has a bucket
	bucket, exists := m.buckets[userID]
	
	// 3. If they don't exist, create a new bucket for them and save it in the map
	if !exists {
		bucket = NewTokenBucket(m.defaultCapacity, m.defaultRate)
		m.buckets[userID] = bucket
	}

	// 4. Unlock the Manager map BEFORE we check the individual bucket!
	// This is a crucial performance optimization. We only needed to lock the map 
	// to find or create the bucket. Now that we have the bucket, we can unlock the map 
	// so other users can be processed while this specific user does their math.
	m.mu.Unlock()

	// 5. Call the Allow() method on the user's specific bucket. 
	// (Remember, the bucket has its own internal Mutex to protect its own math!)
	return bucket.Allow()
}
