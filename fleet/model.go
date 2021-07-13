package fleet

import (
	"time"

	"taxi/platform"
	"taxi/zone"
)

const StrikeLimit = 3

type Rider struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Blocked bool   `json:"blocked,omitempty"`
}

type Driver struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Car     string `json:"car"`
	Plate   string `json:"plate"`
	Area    string `json:"area"`
	Online  bool   `json:"online"`
	Strikes int    `json:"strikes"`
}

type Shift struct {
	ID       string     `json:"id"`
	DriverID string     `json:"driverId"`
	Start    time.Time  `json:"start"`
	End      *time.Time `json:"end,omitempty"`
	Minutes  int        `json:"minutes"`
}

func cleanName(raw string) (string, error) {
	return platform.Line(raw, 1, 24, "bad name")
}

func cleanCar(raw string) (string, error) {
	return platform.Line(raw, 1, 24, "bad car")
}

func cleanPlate(raw string) (string, error) {
	return platform.Line(raw, 2, 10, "bad plate")
}

func cleanArea(area string) error {
	if !zone.Known(area) {
		return platform.Bad("bad area")
	}
	return nil
}
