package care

import "time"

type Complaint struct {
	ID        string    `json:"id"`
	TripID    string    `json:"tripId"`
	RiderID   string    `json:"riderId"`
	DriverID  string    `json:"driverId"`
	Text      string    `json:"text"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type LostItem struct {
	ID        string    `json:"id"`
	TripID    string    `json:"tripId"`
	RiderID   string    `json:"riderId"`
	DriverID  string    `json:"driverId"`
	Item      string    `json:"item"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}
