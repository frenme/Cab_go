package platform

import (
	"context"
	"time"
)

type TripRef struct {
	ID       string `json:"id"`
	RiderID  string `json:"riderId"`
	DriverID string `json:"driverId"`
	Status   string `json:"status"`
	Fare     int    `json:"fare"`
}

type TripSource interface {
	Trip(ctx context.Context, id string) (TripRef, error)
}

type RidesClient struct {
	client *Client
}

func NewRidesClient(base string) *RidesClient {
	return &RidesClient{client: NewClient(base, 3*time.Second)}
}

func (c *RidesClient) Trip(ctx context.Context, id string) (TripRef, error) {
	var out TripRef
	err := c.client.Get(ctx, "/internal/trip?"+Query("id", id), &out)
	return out, err
}
