package internals

import (
	"fmt"
	"time"

	"auction-app/models"
	"auction-app/utils"
)

type Auction struct {
	Item      models.AuctionItem
	BidCh     chan models.Bid
	Timeout   time.Duration
	Winner    *models.Bid
	DoneCh    chan struct{}
	BidCount  int
	StartTime time.Time
	EndTime   time.Time
}

func NewAuction(item models.AuctionItem, timeout time.Duration) *Auction {
	return &Auction{
		Item:    item,
		BidCh:   make(chan models.Bid, 100),
		Timeout: timeout,
		DoneCh:  make(chan struct{}),
	}
}

func (a *Auction) StartAuction(metrics *utils.Metrics) {
	a.StartTime = time.Now()
	metrics.RecordAuctionStart(a.StartTime)
	go func() {
		defer close(a.DoneCh)

		timer := time.NewTimer(a.Timeout)
		defer timer.Stop()

		var highestBid models.Bid
		hasBid := false

		for {
			select {
			case bid := <-a.BidCh:
				a.BidCount++
				if !hasBid || bid.Amount > highestBid.Amount {
					highestBid = bid
					hasBid = true
				}
			case <-timer.C:
				a.EndTime = time.Now()
				result := utils.AuctionResult{
					ID:       a.Item.ID,
					Winner:   "None",
					Amount:   0.0,
					BidCount: a.BidCount,
					Duration: a.EndTime.Sub(a.StartTime),
				}
				if hasBid {
					a.Winner = &highestBid
					result.Winner = highestBid.BidderID
					result.Amount = highestBid.Amount
					// fmt.Printf("Auction %s Winner: %s Amount: %.2f\n",
					// 	a.Item.ID, highestBid.BidderID, highestBid.Amount)
				} else {
					fmt.Printf("Auction %s has no bids.\n", a.Item.ID)
				}
				metrics.AuctionDone(result, a.EndTime)
				return
			}
		}
	}()
}
