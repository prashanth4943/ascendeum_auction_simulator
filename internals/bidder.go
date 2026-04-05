package internals

import (
	"context"
	"math/rand"
	"time"

	"auction-app/models"
)

type Bidder struct {
	ID   string
	Rand *rand.Rand
	Ctx  context.Context
}

func (b *Bidder) PlaceBid(auctionCh chan<- models.Bid, timeout time.Duration) {
	// Random decision
	if b.Rand.Intn(2) == 0 {
		return
	}

	// Random delay 10-500ms
	delay := time.Duration(b.Rand.Intn(491)+10) * time.Millisecond
	select {
	case <-time.After(delay):
		select {
		case <-b.Ctx.Done():
			return
		case auctionCh <- models.Bid{
			BidderID: b.ID,
			Amount:   float64(b.Rand.Intn(1000)),
		}:
		}
	case <-time.After(timeout):
		return
	case <-b.Ctx.Done():
		return
	}
}
