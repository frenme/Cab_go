package trip

import "errors"

func (s *Store) Drop(tripID, driverID string) (Trip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tripAt := s.tripIndex(tripID)
	driverAt := s.driverIndex(driverID)
	if tripAt < 0 {
		return Trip{}, errors.New("missing trip")
	}
	if driverAt < 0 {
		return Trip{}, errors.New("missing driver")
	}
	if s.Trips[tripAt].DriverID != driverID {
		return Trip{}, errors.New("not yours")
	}
	if s.Trips[tripAt].Status != "accepted" {
		return Trip{}, errors.New("too soon")
	}
	id, err := s.newID()
	if err != nil {
		return Trip{}, err
	}
	s.Strikes = append(s.Strikes, Strike{ID: id, DriverID: driverID, TripID: tripID})
	s.Trips[tripAt].Status = "open"
	s.Trips[tripAt].DriverID = ""
	s.Trips[tripAt].DriverName = ""
	s.Trips[tripAt].Car = ""
	s.Trips[tripAt].Plate = ""
	s.Trips[tripAt].Steps = append(s.Trips[tripAt].Steps, "open")
	if err = s.save(); err != nil {
		return Trip{}, err
	}
	return s.Trips[tripAt], nil
}
