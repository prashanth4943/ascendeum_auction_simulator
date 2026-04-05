Auction Simulator (Go)

Overview

This project implements a concurrent Auction Simulator in Go that models multiple auctions running in parallel, with simulated bidders placing bids under time constraints.

The system is designed to demonstrate:

High concurrency using goroutines
Event-driven bid processing using channels
Timeout-based auction closure
Accurate performance measurement
Resource-aware execution


System Design

The system is divided into the following components:

1. Simulator (Orchestrator)
Responsible for:
Starting multiple auctions concurrently
Spawning bidders for each auction
Tracking overall execution time
Entry point: src/main.go
Core logic: handlers/simulator.go

2. Auction Engine
Each auction:
Receives bids via a channel
Runs with a fixed timeout
Determines the winner (highest bid)
Uses a single goroutine per auction for safe, sequential processing
File: handlers/auction.go

3. Bidder Engine
Simulates 100 bidders per auction
Each bidder:
Runs as a goroutine
May or may not place a bid (random participation)
Introduces random delay to simulate real-world latency
File: handlers/bidder.go

4. Models
Defines core data structures:
AuctionItem → contains 20 attributes
Bid → bidder ID and bid amount
Files:
models/auction_item.go
models/bid.go


How Requirements Are Satisfied

 1. 100 Bidders Participating
For each auction:
100 bidder goroutines are spawned
Implementation:
handlers/simulator.go → bidder creation loop
handlers/bidder.go → bidding logic

2. Auction with 20 Attributes
Each auction item contains exactly 20 attributes
Attributes are generated dynamically per auction
Implementation:
models/auction_item.go → struct definition
handlers/simulator.go → attribute initialization

3. Bidders Receive Attributes & Respond Optionally
All bidders receive auction context
Each bidder:
Randomly decides whether to participate
Simulates delay before responding
Not all bidders respond → satisfies requirement
Implementation:
handlers/bidder.go → random participation logic

4. Bid Mechanism
Bids are represented as:
Bid { BidderID, Amount }
Bid value is a simulated monetary amount (randomized)
Winner is determined as:
Highest bid received before timeout
Implementation:
models/bid.go
handlers/auction.go → winner selection logic

5. Auction Timeout Handling
Each auction runs with a fixed timeout
After timeout:
Auction stops accepting bids
Winner is declared based on received bids
Implementation:
handlers/auction.go → time.Timer + select

6. 40 Concurrent Auctions
40 auctions are executed in parallel using goroutines
Each auction operates independently
Implementation:
handlers/simulator.go → auction goroutines

7. Time Measurement
Tracks:
Start time → when simulation begins
End time → when all auctions complete
Measures total execution duration
Implementation:
handlers/simulator.go → StartTime, EndTime

8. Resource Standardization (vCPU & RAM)
CPU usage:
Controlled using runtime.GOMAXPROCS()
Matches available vCPUs
Concurrency control:
Semaphore pattern used to limit parallel auctions
Memory:
Controlled via buffered channels and lightweight goroutines
Implementation:
src/main.go → CPU configuration
handlers/simulator.go → concurrency control

9. Concurrency & Race Safety
Uses:
Goroutines for parallel execution
Channels for communication
Auction state is handled by a single goroutine per auction
→ eliminates race conditions
No shared mutable state across goroutines

Key Design Decisions

Channel-based communication ensures event-driven processing
Single consumer per auction avoids race conditions
Randomized delays and participation simulate real-world uncertainty
Buffered channels improve performance under load
Context support enables graceful cancellation

Execution Flow

Simulator starts and records start time
40 auctions are launched concurrently
Each auction:
Spawns 100 bidders
Collects bids via channel
Closes after timeout
Declares winner
Simulator waits for all auctions to finish
End time is recorded and metrics are printed

📈 Output Metrics

For each auction:

Winner ID
Winning bid amount
Number of bids received
Auction duration

Global:

Total simulation time
🔮 Possible Enhancements
Attribute-driven bidding strategy
Advanced resource throttling
Real-time metrics endpoint
Distributed auction simulation

✅ Summary

This implementation demonstrates:

Scalable concurrent system design in Go
Proper use of goroutines, channels, and context
Clean separation of concerns
Accurate time and resource handling

💡 Notes
Bidding is currently randomized for simulation purposes
Attributes are generated but not yet used for decision-making (can be extended)