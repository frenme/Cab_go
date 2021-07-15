package rides

import "context"

type FleetRider struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Blocked bool   `json:"blocked"`
}

type FleetDriver struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Car     string `json:"car"`
	Plate   string `json:"plate"`
	Area    string `json:"area"`
	Online  bool   `json:"online"`
	Strikes int    `json:"strikes"`
}

type Fleet interface {
	Rider(ctx context.Context, id string) (FleetRider, error)
	Driver(ctx context.Context, id string) (FleetDriver, error)
	Online(ctx context.Context, area string) ([]FleetDriver, error)
	Supply(ctx context.Context) (map[string]int, error)
	Strike(ctx context.Context, driverID, tripID string) error
}

type Billing interface {
	Redeem(ctx context.Context, code, tripID string) (int, error)
	Release(ctx context.Context, tripID string) error
}
