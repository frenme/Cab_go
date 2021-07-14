package fleet

import (
	"context"
	"time"

	"taxi/platform"
)

type RidesHTTP struct {
	client *platform.Client
}

func NewRidesHTTP(base string) *RidesHTTP {
	return &RidesHTTP{client: platform.NewClient(base, 3*time.Second)}
}

func (r *RidesHTTP) DriverBusy(ctx context.Context, driverID string) (bool, error) {
	var out struct {
		Busy bool `json:"busy"`
	}
	err := r.client.Get(ctx, "/internal/driver-busy?"+platform.Query("id", driverID), &out)
	return out.Busy, err
}

func (r *RidesHTTP) RiderOut(ctx context.Context, riderID string) (bool, error) {
	var out struct {
		Out bool `json:"out"`
	}
	err := r.client.Get(ctx, "/internal/rider-out?"+platform.Query("id", riderID), &out)
	return out.Out, err
}
