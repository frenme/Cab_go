package trip

import (
	"errors"
	"strings"
)

func (s *Store) hot(area string) bool {
	drivers := 0
	open := 0
	for _, driver := range s.Drivers {
		if driver.Online && driver.Area == area {
			drivers++
		}
	}
	if drivers == 0 {
		return false
	}
	for _, trip := range s.Trips {
		if trip.From == area && trip.Status == "open" {
			open++
		}
	}
	return open >= drivers
}

func (s *Store) promoIndex(code string) int {
	for i := range s.Promos {
		if s.Promos[i].Code == code {
			return i
		}
	}
	return -1
}

func (s *Store) takePromo(code string) (int, error) {
	if code == "" {
		return 0, nil
	}
	index := s.promoIndex(code)
	if index < 0 {
		return 0, errors.New("bad code")
	}
	if s.Promos[index].Uses >= 20 {
		return 0, errors.New("used up")
	}
	s.Promos[index].Uses++
	return s.Promos[index].Off, nil
}

func (s *Store) place(riderID, from, to, note, code string) (Trip, error) {
	fare, err := Quote(from, to)
	if err != nil {
		return Trip{}, err
	}
	note, err = cleanNote(note)
	if err != nil {
		return Trip{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.riderIndex(riderID)
	if index < 0 {
		return Trip{}, errors.New("missing rider")
	}
	if s.Riders[index].Blocked {
		return Trip{}, errors.New("blocked")
	}
	if s.riderIsOut(riderID) {
		return Trip{}, errors.New("already out")
	}
	off, err := s.takePromo(code)
	if err != nil {
		return Trip{}, err
	}
	surged := s.hot(from)
	if surged {
		fare = fare * 2
	}
	if off > 0 {
		fare = fare - off
		if fare < 1 {
			fare = 1
		}
	}
	id, err := s.newID()
	if err != nil {
		return Trip{}, err
	}
	trip := Trip{
		ID:        id,
		RiderID:   riderID,
		RiderName: s.Riders[index].Name,
		From:      from,
		To:        to,
		Note:      note,
		Fare:      fare,
		Surge:     surged,
		Status:    "open",
		Steps:     []string{"open"},
	}
	s.Trips = append(s.Trips, trip)
	if err = s.save(); err != nil {
		return Trip{}, err
	}
	return trip, nil
}

func (s *Store) BlockRider(id string, on bool) (Rider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.riderIndex(id)
	if index < 0 {
		return Rider{}, errors.New("missing rider")
	}
	if on && s.riderIsOut(id) {
		return Rider{}, errors.New("already out")
	}
	s.Riders[index].Blocked = on
	if err := s.save(); err != nil {
		return Rider{}, err
	}
	return s.Riders[index], nil
}

func (s *Store) AddPromo(code string, off int) (Promo, error) {
	code = strings.TrimSpace(code)
	if len(code) < 3 || len(code) > 8 || !plainText(code) {
		return Promo{}, errors.New("bad code")
	}
	if off < 1 || off > 10 {
		return Promo{}, errors.New("bad off")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.promoIndex(code) >= 0 {
		return Promo{}, errors.New("already there")
	}
	promo := Promo{Code: code, Off: off}
	s.Promos = append(s.Promos, promo)
	if err := s.save(); err != nil {
		return Promo{}, err
	}
	return promo, nil
}

func (s *Store) Pay(tripID, riderID, method string, tip int) (Receipt, error) {
	if tip < 0 || tip > 30 {
		return Receipt{}, errors.New("bad tip")
	}
	if method != "cash" && method != "card" {
		return Receipt{}, errors.New("bad method")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.tripIndex(tripID)
	if index < 0 {
		return Receipt{}, errors.New("missing trip")
	}
	trip := s.Trips[index]
	if s.riderIndex(riderID) < 0 || trip.RiderID != riderID {
		return Receipt{}, errors.New("not yours")
	}
	if trip.Status != "done" {
		return Receipt{}, errors.New("not done")
	}
	for _, item := range s.Receipts {
		if item.TripID == tripID {
			return Receipt{}, errors.New("already paid")
		}
	}
	id, err := s.newID()
	if err != nil {
		return Receipt{}, err
	}
	receipt := Receipt{
		ID:       id,
		TripID:   tripID,
		RiderID:  riderID,
		DriverID: trip.DriverID,
		Fare:     trip.Fare,
		Tip:      tip,
		Method:   method,
	}
	s.Receipts = append(s.Receipts, receipt)
	if err = s.save(); err != nil {
		return Receipt{}, err
	}
	return receipt, nil
}

func (s *Store) Payout(driverID string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.driverIndex(driverID) < 0 {
		return 0, errors.New("missing driver")
	}
	sum := 0
	for _, item := range s.Receipts {
		if item.DriverID == driverID {
			sum += item.Fare + item.Tip
		}
	}
	return sum, nil
}

func (s *Store) ReceiptsFor(driverID string) ([]Receipt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.driverIndex(driverID) < 0 {
		return nil, errors.New("missing driver")
	}
	out := []Receipt{}
	for i := len(s.Receipts) - 1; i >= 0; i-- {
		if s.Receipts[i].DriverID == driverID {
			out = append(out, s.Receipts[i])
		}
	}
	return out, nil
}
