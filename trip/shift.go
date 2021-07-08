package trip

import (
	"errors"
	"time"
)

func (s *Store) StartShift(driverID string) (Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.driverIndex(driverID)
	if index < 0 {
		return Shift{}, errors.New("missing driver")
	}
	if s.openShift(driverID) >= 0 {
		return Shift{}, errors.New("already on")
	}
	id, err := s.newID()
	if err != nil {
		return Shift{}, err
	}
	s.Drivers[index].Online = true
	shift := Shift{
		ID:       id,
		DriverID: driverID,
		Start:    time.Now().Format("2006-01-02 15:04"),
	}
	s.Shifts = append(s.Shifts, shift)
	if err = s.save(); err != nil {
		return Shift{}, err
	}
	return shift, nil
}

func (s *Store) EndShift(driverID string) (Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.driverIndex(driverID)
	if index < 0 {
		return Shift{}, errors.New("missing driver")
	}
	if s.driverBusy(driverID) {
		return Shift{}, errors.New("busy")
	}
	at := s.openShift(driverID)
	if at < 0 {
		return Shift{}, errors.New("not on")
	}
	start, err := time.ParseInLocation("2006-01-02 15:04", s.Shifts[at].Start, time.Local)
	minutes := 0
	if err == nil {
		minutes = int(time.Since(start).Minutes())
		if minutes < 0 {
			minutes = 0
		}
		if minutes > 18*60 {
			minutes = 18 * 60
		}
	}
	s.Shifts[at].End = time.Now().Format("2006-01-02 15:04")
	s.Shifts[at].Minutes = minutes
	s.Drivers[index].Online = false
	if err = s.save(); err != nil {
		return Shift{}, err
	}
	return s.Shifts[at], nil
}

func (s *Store) ShiftsFor(driverID string) ([]Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.driverIndex(driverID) < 0 {
		return nil, errors.New("missing driver")
	}
	out := []Shift{}
	for i := len(s.Shifts) - 1; i >= 0; i-- {
		if s.Shifts[i].DriverID == driverID {
			out = append(out, s.Shifts[i])
		}
	}
	return out, nil
}

func (s *Store) Queue(tripID string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.tripIndex(tripID)
	if index < 0 {
		return 0, errors.New("missing trip")
	}
	if s.Trips[index].Status != "open" {
		return 0, errors.New("not open")
	}
	place := 1
	for i := 0; i < index; i++ {
		if s.Trips[i].From == s.Trips[index].From && s.Trips[i].Status == "open" {
			place++
		}
	}
	return place, nil
}
