package rides

import (
	"context"
	"time"

	"taxi/platform"
)

type FleetHTTP struct {
	client *platform.Client
}

func NewFleetHTTP(base string) *FleetHTTP {
	return &FleetHTTP{client: platform.NewClient(base, 3*time.Second)}
}

func (f *FleetHTTP) Rider(ctx context.Context, id string) (FleetRider, error) {
	var out FleetRider
	err := f.client.Get(ctx, "/internal/rider?"+platform.Query("id", id), &out)
	return out, err
}

func (f *FleetHTTP) Driver(ctx context.Context, id string) (FleetDriver, error) {
	var out FleetDriver
	err := f.client.Get(ctx, "/internal/driver?"+platform.Query("id", id), &out)
	return out, err
}

func (f *FleetHTTP) Online(ctx context.Context, area string) ([]FleetDriver, error) {
	var out struct {
		Drivers []FleetDriver `json:"drivers"`
	}
	err := f.client.Get(ctx, "/internal/drivers?"+platform.Query("area", area), &out)
	return out.Drivers, err
}

func (f *FleetHTTP) Supply(ctx context.Context) (map[string]int, error) {
	var out struct {
		Areas map[string]int `json:"areas"`
	}
	err := f.client.Get(ctx, "/internal/supply", &out)
	return out.Areas, err
}

func (f *FleetHTTP) Strike(ctx context.Context, driverID, tripID string) error {
	body := map[string]string{"driverId": driverID, "tripId": tripID}
	return f.client.Post(ctx, "/internal/strikes", body, nil)
}

type BillingHTTP struct {
	client *platform.Client
}

func NewBillingHTTP(base string) *BillingHTTP {
	return &BillingHTTP{client: platform.NewClient(base, 3*time.Second)}
}

func (b *BillingHTTP) Redeem(ctx context.Context, code, tripID string) (int, error) {
	var out struct {
		Off int `json:"off"`
	}
	err := b.client.Post(ctx, "/internal/promos/redeem", map[string]string{"code": code, "tripId": tripID}, &out)
	return out.Off, err
}

func (b *BillingHTTP) Release(ctx context.Context, tripID string) error {
	return b.client.Post(ctx, "/internal/promos/release", map[string]string{"tripId": tripID}, nil)
}
