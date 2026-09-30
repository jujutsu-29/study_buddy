package cache

import (
	"testing"
	"time"
)

func TestLazyEviction(t *testing.T) {
	myCache := NewCache()
	myCache.StartGarbageCollector()

	myCache.SetValue("rajtilak", "pandey", 1*time.Second)
	value, err := myCache.GetValue("rajtilak")

	if err != nil || value != "pandey" {
		t.Errorf("Expected to find key 'rajtilak' with value 'pandey', but got '%s'", value)
	}

	// Wait for 2 seconds to ensure the TTL has expired
	time.Sleep(2 * time.Second)

	// Check that the key has been evicted
	_, err = myCache.GetValue("rajtilak")
	if err == nil {
		t.Errorf("Expected key 'rajtilak' to be evicted, but it still exists")
	}
}
