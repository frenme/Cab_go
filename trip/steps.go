package trip

import "errors"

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
