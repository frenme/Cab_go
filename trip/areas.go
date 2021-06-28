package trip

import "errors"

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

func newestFirst(rows []Trip) []Trip {
	out := make([]Trip, len(rows))
	for i := range rows {
		out[len(rows)-1-i] = rows[i]
	}
	return out
}

func (s *Store) Board() []AreaRow {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := make([]AreaRow, 0, len(Areas))
	for _, area := range Areas {
		row := AreaRow{Area: area, Note: AreaNotes[area]}
		for _, trip := range s.Trips {
			if trip.From == area && trip.Status == "open" {
				row.Open++
			}
		}
		for _, driver := range s.Drivers {
			if driver.Area == area && driver.Online {
				row.Drivers++
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func (s *Store) Desk(id string) (Desk, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.driverIndex(id) < 0 {
		return Desk{}, errors.New("missing driver")
	}
	var desk Desk
	for _, trip := range s.Trips {
		if trip.DriverID != id {
			continue
		}
		if trip.Status == "done" {
			desk.Done++
			desk.Earned += trip.Fare
		}
		if activeStatus(trip.Status) {
			desk.Active++
		}
	}
	return desk, nil
}
