package trip

import (
	"errors"
	"strings"
)

var Areas = []string{"Center", "North", "South", "Station", "Airport"}

type Rider struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Driver struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Car    string `json:"car"`
	Area   string `json:"area"`
	Online bool   `json:"online"`
}

type Trip struct {
	ID         string `json:"id"`
	RiderID    string `json:"riderId"`
	RiderName  string `json:"riderName"`
	DriverID   string `json:"driverId"`
	DriverName string `json:"driverName"`
	From       string `json:"from"`
	To         string `json:"to"`
	Status     string `json:"status"`
}

func knownArea(area string) bool {
	for _, item := range Areas {
		if item == area {
			return true
		}
	}
	return false
}

func cleanName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || len(name) > 24 {
		return "", errors.New("bad name")
	}
	if !plainText(name) {
		return "", errors.New("bad name")
	}
	return name, nil
}

func plainText(text string) bool {
	for _, r := range text {
		if r == ' ' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			continue
		}
		return false
	}
	return true
}
