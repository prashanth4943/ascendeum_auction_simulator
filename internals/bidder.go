package internals

import (
	"context"
	"math/rand"
	"time"

	"auction-app/models"
	"auction-app/utils"
)

type Bidder struct {
	ID   string
	Rand *rand.Rand
	Ctx  context.Context
}

func (b *Bidder) PlaceBid(auctionCh chan<- models.Bid, timeout time.Duration, metrics *utils.Metrics) {
	// Random decision
	if b.Rand.Intn(4) == 0 {
		return
	}

	// Random delay 10-500ms
	delay := time.Duration(b.Rand.Intn(491)+10) * time.Millisecond
	amount := float64(b.Rand.Intn(1000))
	select {
	case <-time.After(delay):
		select {
		case <-b.Ctx.Done():
			return
		case auctionCh <- models.Bid{
			BidderID: b.ID,
			Amount:   amount,
		}:
			// metrics.RecordBid(b.ID, amount)
			metrics.RecordBid()
		}
	case <-time.After(timeout):
		return
	case <-b.Ctx.Done():
		return
	}
}
