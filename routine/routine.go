package routine

import (
	"fmt"
	"sync"
	"time"
)

const runtime = 1 * time.Second

type Pi struct {
	Digits []byte
}

func GreedyWorker(wg *sync.WaitGroup, sharedLock *sync.Mutex) {
	defer wg.Done()

	var count int
	for begin := time.Now(); time.Since(begin) <= runtime; {
		sharedLock.Lock()
		time.Sleep(3 * time.Nanosecond)
		sharedLock.Unlock()
	
		count++
	}
	fmt.Printf("Greedy worker was able to execute %v work loops\n", count)
}

func PoliteWorker(wg *sync.WaitGroup, sharedLock *sync.Mutex) {
	defer wg.Done()

	var count int
	for begin := time.Now(); time.Since(begin) <= runtime; {
		sharedLock.Lock()
		time.Sleep(1 *time.Nanosecond)
		sharedLock.Unlock()

		sharedLock.Lock()
		time.Sleep(1 *time.Nanosecond)
		sharedLock.Unlock()

		sharedLock.Lock()
		time.Sleep(1 * time.Nanosecond)
		sharedLock.Unlock()

		count++
	}
	fmt.Printf("Polite worker was able to execute %v work loops.\n", count)
}

// CalculatePi calculates digits of Pi between the begin and end place
func CalculatePi(begin, end int64, pi *Pi)
