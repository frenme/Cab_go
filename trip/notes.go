package trip

import "errors"

func (s *Store) Rate(tripID, riderID string, stars int) (Trip, error) {
	if stars < 1 || stars > 5 {
		return Trip{}, errors.New("bad stars")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.tripIndex(tripID)
	if index < 0 {
		return Trip{}, errors.New("missing trip")
	}
	if s.riderIndex(riderID) < 0 || s.Trips[index].RiderID != riderID {
		return Trip{}, errors.New("not yours")
	}
	if s.Trips[index].Status != "done" {
		return Trip{}, errors.New("not done")
	}
	if s.Trips[index].Rated {
		return Trip{}, errors.New("already rated")
	}
	s.Trips[index].Stars = stars
	s.Trips[index].Rated = true
	if err := s.save(); err != nil {
		return Trip{}, err
	}
	return s.Trips[index], nil
}

func (s *Store) Score(driverID string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.driverIndex(driverID) < 0 {
		return 0, errors.New("missing driver")
	}
	sum := 0
	count := 0
	for _, trip := range s.Trips {
		if trip.DriverID == driverID && trip.Rated {
			sum += trip.Stars
			count++
		}
	}
	if count == 0 {
		return 0, nil
	}
	return (sum + count/2) / count, nil
}

func (s *Store) Complain(tripID, riderID, text string) (Complaint, error) {
	clean, err := cleanNote(text)
	if err != nil || clean == "" {
		return Complaint{}, errors.New("bad text")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.tripIndex(tripID)
	if index < 0 {
		return Complaint{}, errors.New("missing trip")
	}
	trip := s.Trips[index]
	if s.riderIndex(riderID) < 0 || trip.RiderID != riderID {
		return Complaint{}, errors.New("not yours")
	}
	if trip.Status != "done" {
		return Complaint{}, errors.New("not done")
	}
	for _, item := range s.Complaints {
		if item.TripID == tripID {
			return Complaint{}, errors.New("already filed")
		}
	}
	id, err := s.newID()
	if err != nil {
		return Complaint{}, err
	}
	row := Complaint{
		ID:       id,
		TripID:   tripID,
		RiderID:  riderID,
		DriverID: trip.DriverID,
		Text:     clean,
		Status:   "open",
	}
	s.Complaints = append(s.Complaints, row)
	if err = s.save(); err != nil {
		return Complaint{}, err
	}
	return row, nil
}

func (s *Store) CloseComplaint(id, driverID string) (Complaint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.complaintIndex(id)
	if index < 0 {
		return Complaint{}, errors.New("missing complaint")
	}
	if s.driverIndex(driverID) < 0 || s.Complaints[index].DriverID != driverID {
		return Complaint{}, errors.New("not yours")
	}
	if s.Complaints[index].Status != "open" {
		return Complaint{}, errors.New("not open")
	}
	s.Complaints[index].Status = "closed"
	if err := s.save(); err != nil {
		return Complaint{}, err
	}
	return s.Complaints[index], nil
}

func (s *Store) ComplaintsFor(driverID string) ([]Complaint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.driverIndex(driverID) < 0 {
		return nil, errors.New("missing driver")
	}
	out := []Complaint{}
	for i := len(s.Complaints) - 1; i >= 0; i-- {
		if s.Complaints[i].DriverID == driverID {
			out = append(out, s.Complaints[i])
		}
	}
	return out, nil
}

func cleanItem(raw string) (string, error) {
	text, err := cleanName(raw)
	if err != nil || text == "" {
		return "", errors.New("bad item")
	}
	return text, nil
}

func (s *Store) ReportLost(tripID, riderID, item string) (LostItem, error) {
	clean, err := cleanItem(item)
	if err != nil {
		return LostItem{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.tripIndex(tripID)
	if index < 0 {
		return LostItem{}, errors.New("missing trip")
	}
	trip := s.Trips[index]
	if s.riderIndex(riderID) < 0 || trip.RiderID != riderID {
		return LostItem{}, errors.New("not yours")
	}
	if trip.Status != "done" {
		return LostItem{}, errors.New("not done")
	}
	for _, row := range s.Lost {
		if row.TripID == tripID {
			return LostItem{}, errors.New("already filed")
		}
	}
	id, err := s.newID()
	if err != nil {
		return LostItem{}, err
	}
	row := LostItem{
		ID:       id,
		TripID:   tripID,
		RiderID:  riderID,
		DriverID: trip.DriverID,
		Item:     clean,
		Status:   "open",
	}
	s.Lost = append(s.Lost, row)
	if err = s.save(); err != nil {
		return LostItem{}, err
	}
	return row, nil
}

func (s *Store) MarkFound(id, driverID string) (LostItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.lostIndex(id)
	if index < 0 {
		return LostItem{}, errors.New("missing item")
	}
	if s.driverIndex(driverID) < 0 || s.Lost[index].DriverID != driverID {
		return LostItem{}, errors.New("not yours")
	}
	if s.Lost[index].Status != "open" {
		return LostItem{}, errors.New("not open")
	}
	s.Lost[index].Status = "found"
	if err := s.save(); err != nil {
		return LostItem{}, err
	}
	return s.Lost[index], nil
}

func (s *Store) MarkBack(id, riderID string) (LostItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.lostIndex(id)
	if index < 0 {
		return LostItem{}, errors.New("missing item")
	}
	if s.riderIndex(riderID) < 0 || s.Lost[index].RiderID != riderID {
		return LostItem{}, errors.New("not yours")
	}
	if s.Lost[index].Status != "found" {
		return LostItem{}, errors.New("not found")
	}
	s.Lost[index].Status = "back"
	if err := s.save(); err != nil {
		return LostItem{}, err
	}
	return s.Lost[index], nil
}

func (s *Store) LostFor(riderID string) ([]LostItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.riderIndex(riderID) < 0 {
		return nil, errors.New("missing rider")
	}
	out := []LostItem{}
	for i := len(s.Lost) - 1; i >= 0; i-- {
		if s.Lost[i].RiderID == riderID {
			out = append(out, s.Lost[i])
		}
	}
	return out, nil
}
