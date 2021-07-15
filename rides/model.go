package rides

import (
	"time"

	"taxi/platform"
)

const (
	Open      = "open"
	Accepted  = "accepted"
	Arrived   = "arrived"
	Riding    = "riding"
	Done      = "done"
	Cancelled = "cancelled"
)

const StrikeLimit = 3

type Trip struct {
	ID         string    `json:"id"`
	RiderID    string    `json:"riderId"`
	RiderName  string    `json:"riderName"`
	DriverID   string    `json:"driverId"`
	DriverName string    `json:"driverName"`
	Car        string    `json:"car"`
	Plate      string    `json:"plate"`
	From       string    `json:"from"`
	To         string    `json:"to"`
	Note       string    `json:"note"`
	BaseFare   int       `json:"baseFare"`
	Fare       int       `json:"fare"`
	Surge      bool      `json:"surge,omitempty"`
	Promo      string    `json:"promo,omitempty"`
	Stars      int       `json:"stars,omitempty"`
	Rated      bool      `json:"rated,omitempty"`
	Status     string    `json:"status"`
	Steps      []string  `json:"steps"`
	CreatedAt  time.Time `json:"createdAt"`
}

type AreaRow struct {
	Area    string `json:"area"`
	Note    string `json:"note"`
	Open    int    `json:"open"`
	Drivers int    `json:"drivers"`
}

type Desk struct {
	Earned int `json:"earned"`
	Done   int `json:"done"`
	Active int `json:"active"`
}

func Active(status string) bool {
	return status == Accepted || status == Arrived || status == Riding
}

func cleanNote(raw string) (string, error) {
	return platform.Line(raw, 0, 80, "bad note")
}
