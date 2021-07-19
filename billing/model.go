package billing

import "time"

type Promo struct {
	Code    string `json:"code"`
	Off     int    `json:"off"`
	MaxUses int    `json:"maxUses"`
	Uses    int    `json:"uses"`
}

type Receipt struct {
	ID        string    `json:"id"`
	TripID    string    `json:"tripId"`
	RiderID   string    `json:"riderId"`
	DriverID  string    `json:"driverId"`
	Fare      int       `json:"fare"`
	Tip       int       `json:"tip"`
	Method    string    `json:"method"`
	CreatedAt time.Time `json:"createdAt"`
}

type Payout struct {
	Payout   int `json:"payout"`
	Receipts int `json:"receipts"`
	Tips     int `json:"tips"`
	Cash     int `json:"cash"`
	Card     int `json:"card"`
}
