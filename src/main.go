package main

import (
	"auction-app/internals"
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"runtime/debug"
	"time"
)

func main() {
	// Set GOMAXPROCS to number of vCPUs
	numCPU := runtime.NumCPU()
	// log.Fatalln("sdksjdksajd", numCPU)
	runtime.GOMAXPROCS(numCPU)
	fmt.Printf("Running with %d vCPUs\n", numCPU)

	const memLimitBytes = 512 * 1024 * 1024 // 512 MiB
	debug.SetMemoryLimit(memLimitBytes)
	fmt.Printf("Memory limit set to: %d MiB\n", memLimitBytes/1024/1024)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	// log.Fatalln("mnbmnbmbm", *r)

	sim := internals.NewSimulator(ctx, r, 40, 100, 1*time.Second, numCPU)
	sim.Start()
}
