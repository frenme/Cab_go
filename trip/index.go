package trip

func (s *Store) idUsed(id string) bool {
	return s.riderIndex(id) >= 0 || s.driverIndex(id) >= 0 || s.tripIndex(id) >= 0 ||
		s.shiftIndex(id) >= 0 || s.receiptIndex(id) >= 0 || s.complaintIndex(id) >= 0 ||
		s.lostIndex(id) >= 0 || s.strikeIndex(id) >= 0
}

func (s *Store) shiftIndex(id string) int {
	for i := range s.Shifts {
		if s.Shifts[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) receiptIndex(id string) int {
	for i := range s.Receipts {
		if s.Receipts[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) complaintIndex(id string) int {
	for i := range s.Complaints {
		if s.Complaints[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) lostIndex(id string) int {
	for i := range s.Lost {
		if s.Lost[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) strikeIndex(id string) int {
	for i := range s.Strikes {
		if s.Strikes[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) openShift(driverID string) int {
	for i := range s.Shifts {
		if s.Shifts[i].DriverID == driverID && s.Shifts[i].End == "" {
			return i
		}
	}
	return -1
}

func (s *Store) strikeCount(driverID string) int {
	count := 0
	for _, item := range s.Strikes {
		if item.DriverID == driverID {
			count++
		}
	}
	return count
}
