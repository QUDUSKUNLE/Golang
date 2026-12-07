package main

import (
	"sync"

	"github.com/QUDUSKUNLE/Golang/tutorial/routine"
)

var wg sync.WaitGroup
var lock sync.Mutex

func main() {

	wg.Add(2)
	go routine.GreedyWorker(&wg, &lock)
	go routine.PoliteWorker(&wg, &lock)

	wg.Wait()
}
