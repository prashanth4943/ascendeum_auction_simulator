package main

import (
	"auction-app/internals"
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"time"
)

func main() {
	// Set GOMAXPROCS to number of vCPUs
	numCPU := runtime.NumCPU()
	// log.Fatalln("sdksjdksajd", numCPU)
	runtime.GOMAXPROCS(numCPU)
	fmt.Printf("Running with %d vCPUs\n", numCPU)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	// log.Fatalln("mnbmnbmbm", *r)

	sim := internals.NewSimulator(ctx, r, 40, 100, 1*time.Second, numCPU)
	sim.Start()
}
