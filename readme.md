# Auction Simulator (Go)

## Project Structure

```
auction-app/
    main.go                  - entry point, resource configuration
    internals/
        simulator.go         - orchestrates auctions and bidders
        auction.go           - per-auction logic, winner selection
        bidder.go            - per-bidder logic, bid placement
    models/
        auction_item.go      - AuctionItem struct with 20 attributes
        bid.go               - Bid struct (bidder ID + amount)
    utils/
        metrics.go           - centralized metrics collection and reporting
```

---

## How It Works

### Execution Flow

1. `main.go` configures system resources and starts the simulator
2. The simulator launches 40 auction goroutines concurrently
3. Each auction spawns 100 bidder goroutines
4. Bidders place bids on the auction's channel with a random delay
5. Each auction collects bids until its timeout fires, then declares a winner
6. Once all auctions finish, metrics are printed

### Concurrency Model

Each auction is an independent goroutine with its own bid channel. There is a single consumer per auction channel (the auction goroutine itself), which means auction state — bid count, highest bid, winner — is never accessed by more than one goroutine at a time. This eliminates the need for mutexes on auction state.

Bidders are also goroutines, communicating with auctions purely through channels. No shared mutable state exists between bidder goroutines.

---

## File-by-File Breakdown

### main.go

Entry point. Responsible for two things before starting the simulation:

- CPU standardization: calls `runtime.GOMAXPROCS(runtime.NumCPU())` to pin the Go scheduler to the number of logical CPUs available on the host, preventing over-scheduling
- RAM standardization: calls `debug.SetMemoryLimit()` to cap the process heap, preventing unbounded memory growth under load

Also creates the root `context.Context` with `context.WithCancel`. A cancel-based context (rather than a timeout context) is used here because the simulation has no fixed wall-clock deadline — each auction manages its own timeout internally. The cancel is deferred, which cleans up context resources when main exits.

### internals/simulator.go

Orchestrates the entire simulation. Creates all auction and bidder goroutines, waits for completion, and reports timing.

Key points:

- Uses a semaphore channel (`sem`) to control how many auctions run concurrently. The semaphore is sized to `NumAuctions` (40), not `NumCPU`, because auction goroutines are I/O bound — they spend the vast majority of their time blocked on channel receives and timer waits, not consuming CPU. Limiting to `NumCPU` would serialize auctions unnecessarily and inflate total runtime from ~1 second to ~10 seconds. See the "Semaphore Sizing" section below for a full explanation.
- Records `FirstAuctionStart` and `LastAuctionEnd` through the metrics instance for accurate end-to-end timing
- Passes the single shared `metrics` instance down to both `StartAuction` and `PlaceBid` so all recording is centralized

Note on `PrintMetrics`:

```go
// not in use now as metrics are centralized in utils/metrics.go
// IMPORTANT: uncomment the below function and call it in simulator.go (Start method)
// to get real-time per-auction output directly from the simulator instead of metrics.go
// func (s *Simulator) PrintMetrics() {
```

This function printed per-auction results inline during simulation. It is preserved as a reference but replaced by `metrics.PrintSummary()`, which consolidates all output in one place.

### internals/auction.go

Manages a single auction lifecycle. Starts a goroutine that reads from a buffered bid channel and tracks the highest bid seen. When the `time.Timer` fires, it records the winner (or notes no bids were received), builds an `AuctionResult`, and calls `metrics.AuctionDone()`.

The buffered channel (size 100) ensures bidders are not blocked if the auction goroutine is briefly busy processing another bid.

### internals/bidder.go

Simulates a single bidder for one auction. Each call to `PlaceBid` runs in its own goroutine and:

- Uses a local `rand.New(rand.NewSource(...))` — not the shared simulator rand — to avoid data races across goroutines
- Randomly skips bidding (~25% chance) to simulate real-world non-participation
- Waits a random delay (10–500ms) before sending a bid, simulating network or decision latency
- Respects both the auction timeout and context cancellation via a `select` statement

The bid amount is a random float in [0, 1000).

### utils/metrics.go

Single shared metrics instance passed by pointer throughout the system. Thread-safe via a `sync.Mutex`. Tracks:

- Total bids placed across all auctions
- Number of auctions completed
- Per-auction results (winner, amount, bid count, duration)
- First auction start time and last auction end time
- Overall simulation start and end time

`PrintSummary()` is the only output function — it prints per-auction results followed by global totals. All other files record into this instance; none print independently.

---

## Semaphore Sizing: Auctions vs CPU

The semaphore controls how many auctions run at the same time:

```go
sem := make(chan struct{}, s.NumAuctions) // all 40 run concurrently
```

Limiting to `NumCPU` would be appropriate for CPU-bound work — tasks that actively compute for their entire duration. Auction goroutines are the opposite: they spend nearly all their time blocked on a timer or waiting for a message on a channel. The Go scheduler parks blocked goroutines and runs other work in their place, so having 40 goroutines block-waiting costs almost nothing in CPU terms.

Setting the semaphore to `NumCPU` (e.g., 8) would process auctions in batches of 8, making total runtime roughly `(40 / 8) * 1s = 5s` instead of `~1s`. There is no CPU benefit to this serialization for I/O-bound work.

The general rule:

| Work type         | Semaphore size       |
|-------------------|----------------------|
| CPU bound         | NumCPU               |
| I/O bound         | Much larger, or none |
| Mixed             | NumCPU * 2, or benchmark |

---

## Resource Standardization

### vCPU

```go
runtime.GOMAXPROCS(runtime.NumCPU())
```

Limits the Go runtime to the number of logical CPUs available. Prevents the scheduler from spinning up more OS threads than the host can support.

### RAM

```go
debug.SetMemoryLimit(512 * 1024 * 1024) // 512 MiB
```

Caps the Go runtime's heap size. When the limit is approached, the garbage collector runs more aggressively rather than growing the heap further. Adjust the value based on the available RAM of the deployment environment.

---

## Time Measurement

The simulator records two distinct timestamps for accuracy:

- `FirstAuctionStart`: recorded the moment the first auction goroutine calls `StartAuction`
- `LastAuctionEnd`: updated each time an auction closes; the latest value wins

The reported "First to Last" duration is `LastAuctionEnd - FirstAuctionStart`, which measures exactly the window between the earliest auction starting and the final auction finishing — not the simulator's own setup or teardown time.

---

## Sample Output

```
Auction item-1: Winner=user-44 Amount=998.00 BidsReceived=51 Duration=1.001243s
Auction item-2: Winner=user-17 Amount=995.00 BidsReceived=49 Duration=1.000891s
...
Auction item-40: Winner=user-6 Amount=989.00 BidsReceived=53 Duration=1.001102s
=================================
==== Simulation Metrics ====
Total Bids:               2041
Auctions Completed:       40
First Auction Start:      2025-04-05T10:00:00.000Z
Last Auction End:         2025-04-05T10:00:01.003Z
First to Last Duration:   1.003s
Total Simulation Time:    1.004s
```

---

## Configuration

All simulation parameters are set in `main.go`:

| Parameter       | Value     | Description                        |
|-----------------|-----------|------------------------------------|
| NumAuctions     | 40        | Number of concurrent auctions      |
| NumBidders      | 100       | Bidders per auction                |
| Timeout         | 1 second  | How long each auction runs         |
| MemoryLimit     | 512 MiB   | Maximum heap size                  |
| GOMAXPROCS      | NumCPU    | OS threads for the Go scheduler    |

---

## Note IMPORTANT

- Currently the bidding is not attribute driven as that was in the requirement
- Each auction manages its own deadline via time.NewTimer inside auction.go. The simulation has no fixed wall-clock budget — it is done when all auctions finish naturally, which is guaranteed by bidderWG.Wait() and <-auction.DoneCh. There is nothing left running that needs a forced kill from the context.context.WithTimeout would add an arbitrary global deadline that could cut auctions short due to scheduling jitter, producing incomplete results for no benefit. context.WithCancel with a deferred cancel is good enough , simple hence prefered