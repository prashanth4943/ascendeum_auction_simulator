package internals

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"auction-app/models"
	"auction-app/utils"
)

type Simulator struct {
	Ctx         context.Context
	Rand        *rand.Rand
	NumAuctions int
	NumBidders  int
	Timeout     time.Duration
	Auctions    []*Auction
	StartTime   time.Time
	EndTime     time.Time
	NumCPU      int
}

func NewSimulator(ctx context.Context, r *rand.Rand, numAuctions, numBidders int, timeout time.Duration, numCPU int) *Simulator {
	return &Simulator{
		Ctx:         ctx,
		Rand:        r,
		NumAuctions: numAuctions,
		NumBidders:  numBidders,
		Timeout:     timeout,
		Auctions:    make([]*Auction, numAuctions),
		NumCPU:      numCPU,
	}
}

func (s *Simulator) Start() {
	s.StartTime = time.Now()

	metrics := utils.NewMetrics()
	metrics.SetStart(time.Now())

	var wg sync.WaitGroup
	wg.Add(s.NumAuctions)

	// Semaphore to limit max concurrent auctions to available CPUs
	// sem := make(chan struct{}, s.NumCPU)
	sem := make(chan struct{}, s.NumAuctions)

	for i := 0; i < s.NumAuctions; i++ {
		sem <- struct{}{} // acquire slot
		go func(i int) {
			defer func() { <-sem }() // release slot
			defer wg.Done()

			select {
			case <-s.Ctx.Done():
				return
			default:
				// create auction
				item := models.AuctionItem{ID: fmt.Sprintf("item-%d", i+1)}
				// creating sample dummy attributes
				for j := 0; j < 20; j++ {
					item.Attributes[j] = fmt.Sprintf("attr-%d-%d", i+1, j+1)
				}

				auction := NewAuction(item, s.Timeout)
				s.Auctions[i] = auction
				auction.StartAuction(metrics)

				var bidderWG sync.WaitGroup
				bidderWG.Add(s.NumBidders)
				for b := 0; b < s.NumBidders; b++ {
					bidder := &Bidder{ID: fmt.Sprintf("user-%d", b+1), Rand: s.Rand, Ctx: s.Ctx}
					go func(bidder *Bidder, auction *Auction) {
						defer bidderWG.Done()
						bidder.PlaceBid(auction.BidCh, s.Timeout, metrics)
					}(bidder, auction)
				}
				bidderWG.Wait()
				<-auction.DoneCh
			}
		}(i)
	}

	wg.Wait()
	s.EndTime = time.Now()
	metrics.SetEnd(time.Now())
	metrics.PrintSummary()
	// s.PrintMetrics()
}

//  not in use now as metrics in centralized in utils/metrics.go

// IMPORTANT uncomment the below function and call it in line 91 to get realtime metrics

// func (s *Simulator) PrintMetrics() {
// 	fmt.Println("=================================")
// 	fmt.Printf("Simulated %d auctions with %d bidders each\n", s.NumAuctions, s.NumBidders)
// 	fmt.Printf("Total simulation time: %v\n", s.EndTime.Sub(s.StartTime))
// 	for _, a := range s.Auctions {
// 		winner := "None"
// 		amount := 0.0
// 		if a.Winner != nil {
// 			winner = a.Winner.BidderID
// 			amount = a.Winner.Amount
// 		}
// 		fmt.Printf("Auction %s: Winner=%s Amount=%.2f BidsReceived=%d Duration=%v\n",
// 			a.Item.ID, winner, amount, a.BidCount, a.EndTime.Sub(a.StartTime))
// 	}
// 	fmt.Println("=================================")
// }
