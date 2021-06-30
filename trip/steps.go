package trip

import "errors"

func activeStatus(status string) bool {
	return status == "accepted" || status == "arrived" || status == "riding"
}

func (s *Store) riderIsOut(id string) bool {
	for _, trip := range s.Trips {
		if trip.RiderID == id && (trip.Status == "open" || activeStatus(trip.Status)) {
			return true
		}
	}
	return false
}

func (s *Store) driverBusy(id string) bool {
	for _, trip := range s.Trips {
		if trip.DriverID == id && activeStatus(trip.Status) {
			return true
		}
	}
	return false
}

func (s *Store) advance(tripID, driverID, from, to string) (Trip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tripAt := s.tripIndex(tripID)
	if tripAt < 0 {
		return Trip{}, errors.New("missing trip")
	}
	if s.driverIndex(driverID) < 0 {
		return Trip{}, errors.New("missing driver")
	}
	if s.Trips[tripAt].DriverID != driverID {
		return Trip{}, errors.New("not yours")
	}
	if s.Trips[tripAt].Status != from {
		return Trip{}, errors.New("too soon")
	}
	s.Trips[tripAt].Status = to
	s.Trips[tripAt].Steps = append(s.Trips[tripAt].Steps, to)
	if err := s.save(); err != nil {
		return Trip{}, err
	}
	return s.Trips[tripAt], nil
}

func (s *Store) Arrive(tripID, driverID string) (Trip, error) {
	return s.advance(tripID, driverID, "accepted", "arrived")
}

func (s *Store) Start(tripID, driverID string) (Trip, error) {
	return s.advance(tripID, driverID, "arrived", "riding")
}

func (s *Store) Finish(tripID, driverID string) (Trip, error) {
	return s.advance(tripID, driverID, "riding", "done")
}

func (s *Store) Cancel(tripID, riderID string) (Trip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tripAt := s.tripIndex(tripID)
	if tripAt < 0 {
		return Trip{}, errors.New("missing trip")
	}
	if s.riderIndex(riderID) < 0 {
		return Trip{}, errors.New("missing rider")
	}
	if s.Trips[tripAt].RiderID != riderID {
		return Trip{}, errors.New("not yours")
	}
	if s.Trips[tripAt].Status != "open" {
		return Trip{}, errors.New("not open")
	}
	s.Trips[tripAt].Status = "cancelled"
	s.Trips[tripAt].Steps = append(s.Trips[tripAt].Steps, "cancelled")
	if err := s.save(); err != nil {
		return Trip{}, err
	}
	return s.Trips[tripAt], nil
}
