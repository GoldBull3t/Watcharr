package job

import (
	"sync"
	"testing"
)

func TestAddUniqueJob_ConcurrentOnlyOneSucceeds(t *testing.T) {
	const goroutines = 10
	var wg sync.WaitGroup
	errs := make([]error, goroutines)
	ids := make([]string, goroutines)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ids[idx], errs[idx] = AddUniqueJob("concurrent_test_job", 99999)
		}(i)
	}
	wg.Wait()

	successes := 0
	var winnerID string
	for i, err := range errs {
		if err == nil {
			successes++
			winnerID = ids[i]
		}
	}
	if winnerID != "" {
		defer RmJob(winnerID, 99999)
	}
	if successes != 1 {
		t.Fatalf("expected exactly 1 AddUniqueJob to succeed, got %d", successes)
	}
}
