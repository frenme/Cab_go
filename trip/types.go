package trip

import (
	"errors"
	"strings"
)

var Areas = []string{"Center", "North", "South", "Station", "Airport"}

type Rider struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Blocked bool   `json:"blocked,omitempty"`
}

type Driver struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Car    string `json:"car"`
	Plate  string `json:"plate"`
	Area   string `json:"area"`
	Online bool   `json:"online"`
}

type Trip struct {
	ID         string   `json:"id"`
	RiderID    string   `json:"riderId"`
	RiderName  string   `json:"riderName"`
	DriverID   string   `json:"driverId"`
	DriverName string   `json:"driverName"`
	Car        string   `json:"car"`
	Plate      string   `json:"plate"`
	From       string   `json:"from"`
	To         string   `json:"to"`
	Note       string   `json:"note"`
	Fare       int      `json:"fare"`
	Surge      bool     `json:"surge,omitempty"`
	Stars      int      `json:"stars,omitempty"`
	Rated      bool     `json:"rated,omitempty"`
	Status     string   `json:"status"`
	Steps      []string `json:"steps"`
}

type Shift struct {
	ID       string `json:"id"`
	DriverID string `json:"driverId"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Minutes  int    `json:"minutes"`
}

type Receipt struct {
	ID       string `json:"id"`
	TripID   string `json:"tripId"`
	RiderID  string `json:"riderId"`
	DriverID string `json:"driverId"`
	Fare     int    `json:"fare"`
	Tip      int    `json:"tip"`
	Method   string `json:"method"`
}

type Complaint struct {
	ID       string `json:"id"`
	TripID   string `json:"tripId"`
	RiderID  string `json:"riderId"`
	DriverID string `json:"driverId"`
	Text     string `json:"text"`
	Status   string `json:"status"`
}

type LostItem struct {
	ID       string `json:"id"`
	TripID   string `json:"tripId"`
	RiderID  string `json:"riderId"`
	DriverID string `json:"driverId"`
	Item     string `json:"item"`
	Status   string `json:"status"`
}

type Promo struct {
	Code string `json:"code"`
	Off  int    `json:"off"`
	Uses int    `json:"uses"`
}

type Strike struct {
	ID       string `json:"id"`
	DriverID string `json:"driverId"`
	TripID   string `json:"tripId"`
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

func cleanNote(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if len(text) > 80 || !plainText(text) {
		return "", errors.New("bad note")
	}
	return text, nil
}

func cleanPlate(raw string) (string, error) {
	plate := strings.TrimSpace(raw)
	if len(plate) < 2 || len(plate) > 10 || !plainText(plate) {
		return "", errors.New("bad plate")
	}
	return plate, nil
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
