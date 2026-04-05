package utils

import (
	"fmt"
	"sync"
	"time"
)

type AuctionResult struct {
	ID       string
	Winner   string
	Amount   float64
	BidCount int
	Duration time.Duration
}

type Metrics struct {
	sync.Mutex
	TotalBids         int
	HighestBid        float64
	WinnerID          string
	AuctionsCompleted int
	Results           []AuctionResult
	FirstAuctionStart time.Time
	LastAuctionEnd    time.Time
	StartTime         time.Time
	EndTime           time.Time
}

func NewMetrics() *Metrics {
	return &Metrics{}
}

func (m *Metrics) RecordAuctionStart(t time.Time) {
	m.Lock()
	defer m.Unlock()
	if m.FirstAuctionStart.IsZero() || t.Before(m.FirstAuctionStart) {
		m.FirstAuctionStart = t
	}
}

func (m *Metrics) RecordBid() {
	// func (m *Metrics) RecordBid(userID string, amount float64) {
	m.Lock()
	defer m.Unlock()
	m.TotalBids++
	// if amount > m.HighestBid {
	// 	m.HighestBid = amount
	// 	m.WinnerID = userID
	// }
}

func (m *Metrics) AuctionDone(result AuctionResult, endTime time.Time) {
	m.Lock()
	defer m.Unlock()
	m.AuctionsCompleted++
	m.Results = append(m.Results, result)
	if endTime.After(m.LastAuctionEnd) {
		m.LastAuctionEnd = endTime
	}
}

func (m *Metrics) SetStart(t time.Time) { m.StartTime = t }
func (m *Metrics) SetEnd(t time.Time)   { m.EndTime = t }

func (m *Metrics) PrintSummary() {
	m.Lock()
	defer m.Unlock()
	// duration := m.EndTime.Sub(m.StartTime)
	fmt.Println("==== Simulation Metrics ====")
	fmt.Println("=================================")
	for _, r := range m.Results {
		fmt.Printf("Auction %s: Winner=%s Amount=%.2f BidsReceived=%d Duration=%v\n",
			r.ID, r.Winner, r.Amount, r.BidCount, r.Duration)
	}
	fmt.Println("=================================")
	fmt.Println("Total Bids:         ", m.TotalBids)
	fmt.Println("Highest Bid:        ", m.HighestBid)
	// fmt.Println("Overall Winner ID:  ", m.WinnerID)
	fmt.Println("Auctions Completed: ", m.AuctionsCompleted)
	// fmt.Println("Total Duration:     ", duration.String())
	fmt.Println("First Auction Start:     ", m.FirstAuctionStart.Format(time.RFC3339Nano))
	fmt.Println("Last Auction End:        ", m.LastAuctionEnd.Format(time.RFC3339Nano))
	fmt.Println("First→Last Duration:     ", m.LastAuctionEnd.Sub(m.FirstAuctionStart))
	fmt.Println("Total Simulation Time:   ", m.EndTime.Sub(m.StartTime))
}
