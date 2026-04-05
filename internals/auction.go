package internals

import (
	"fmt"
	"time"

	"auction-app/models"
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
		BidCh:   make(chan models.Bid, 100), // buffer for bidders
		Timeout: timeout,
		DoneCh:  make(chan struct{}),
	}
}

// StartAuction collects bids, applies timeout, and determines the winner
func (a *Auction) StartAuction() {
	a.StartTime = time.Now()
	go func() {
		defer close(a.DoneCh)

		timer := time.NewTimer(a.Timeout)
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
				if hasBid {
					a.Winner = &highestBid
					fmt.Printf("Auction %s Winner: %s Amount: %.2f\n",
						a.Item.ID, highestBid.BidderID, highestBid.Amount)
				} else {
					fmt.Printf("Auction %s has no bids.\n", a.Item.ID)
				}
				return
			}
		}
	}()
}
