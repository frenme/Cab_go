package trip

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Store struct {
	mu         sync.Mutex
	path       string
	Riders     []Rider
	Drivers    []Driver
	Trips      []Trip
	Shifts     []Shift
	Receipts   []Receipt
	Complaints []Complaint
	Lost       []LostItem
	Promos     []Promo
	Strikes    []Strike
}

type fileData struct {
	Riders     []Rider     `json:"riders"`
	Drivers    []Driver    `json:"drivers"`
	Trips      []Trip      `json:"trips"`
	Shifts     []Shift     `json:"shifts"`
	Receipts   []Receipt   `json:"receipts"`
	Complaints []Complaint `json:"complaints"`
	Lost       []LostItem  `json:"lost"`
	Promos     []Promo     `json:"promos"`
	Strikes    []Strike    `json:"strikes"`
}

func Open(path string) *Store {
	store := &Store{
		path:       path,
		Riders:     []Rider{},
		Drivers:    []Driver{},
		Trips:      []Trip{},
		Shifts:     []Shift{},
		Receipts:   []Receipt{},
		Complaints: []Complaint{},
		Lost:       []LostItem{},
		Promos:     []Promo{},
		Strikes:    []Strike{},
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		return store
	}
	var file fileData
	if json.Unmarshal(buf, &file) != nil {
		return store
	}
	if file.Riders != nil {
		store.Riders = file.Riders
	}
	if file.Drivers != nil {
		store.Drivers = file.Drivers
	}
	if file.Trips != nil {
		store.Trips = file.Trips
	}
	if file.Shifts != nil {
		store.Shifts = file.Shifts
	}
	if file.Receipts != nil {
		store.Receipts = file.Receipts
	}
	if file.Complaints != nil {
		store.Complaints = file.Complaints
	}
	if file.Lost != nil {
		store.Lost = file.Lost
	}
	if file.Promos != nil {
		store.Promos = file.Promos
	}
	if file.Strikes != nil {
		store.Strikes = file.Strikes
	}
	return store
}

func (s *Store) save() error {
	file := fileData{
		Riders: s.Riders, Drivers: s.Drivers, Trips: s.Trips,
		Shifts: s.Shifts, Receipts: s.Receipts, Complaints: s.Complaints,
		Lost: s.Lost, Promos: s.Promos, Strikes: s.Strikes,
	}
	buf, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	return os.WriteFile(s.path, append(buf, '\n'), 0644)
}

func (s *Store) newID() (string, error) {
	const letters = "abcdefghjkmnpqrstuvwxyz"
	for n := 0; n < 8; n++ {
		buf := make([]byte, 4)
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for i := range buf {
			buf[i] = letters[int(buf[i])%len(letters)]
		}
		id := string(buf)
		if !s.idUsed(id) {
			return id, nil
		}
	}
	return "", errors.New("busy")
}

func (s *Store) riderIndex(id string) int {
	for i := range s.Riders {
		if s.Riders[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) driverIndex(id string) int {
	for i := range s.Drivers {
		if s.Drivers[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) tripIndex(id string) int {
	for i := range s.Trips {
		if s.Trips[i].ID == id {
			return i
		}
	}
	return -1
}

func cleanCar(raw string) (string, error) {
	car := strings.TrimSpace(raw)
	if car == "" || len(car) > 24 {
		return "", errors.New("bad car")
	}
	if !plainText(car) {
		return "", errors.New("bad car")
	}
	return car, nil
}

func (s *Store) AddRider(name string) (Rider, error) {
	clean, err := cleanName(name)
	if err != nil {
		return Rider{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.newID()
	if err != nil {
		return Rider{}, err
	}
	rider := Rider{ID: id, Name: clean}
	s.Riders = append(s.Riders, rider)
	if err = s.save(); err != nil {
		return Rider{}, err
	}
	return rider, nil
}

func (s *Store) AddDriver(name, car, plate, area string) (Driver, error) {
	clean, err := cleanName(name)
	if err != nil {
		return Driver{}, err
	}
	car, err = cleanCar(car)
	if err != nil {
		return Driver{}, err
	}
	plate, err = cleanPlate(plate)
	if err != nil {
		return Driver{}, err
	}
	if !knownArea(area) {
		return Driver{}, errors.New("bad area")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.newID()
	if err != nil {
		return Driver{}, err
	}
	driver := Driver{ID: id, Name: clean, Car: car, Plate: plate, Area: area}
	s.Drivers = append(s.Drivers, driver)
	if err = s.save(); err != nil {
		return Driver{}, err
	}
	return driver, nil
}

func (s *Store) SetArea(id, area string) (Driver, error) {
	if !knownArea(area) {
		return Driver{}, errors.New("bad area")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.driverIndex(id)
	if index < 0 {
		return Driver{}, errors.New("missing driver")
	}
	if s.driverBusy(id) {
		return Driver{}, errors.New("busy")
	}
	s.Drivers[index].Area = area
	if err := s.save(); err != nil {
		return Driver{}, err
	}
	return s.Drivers[index], nil
}

func (s *Store) SetOnline(id string, online bool) (Driver, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.driverIndex(id)
	if index < 0 {
		return Driver{}, errors.New("missing driver")
	}
	s.Drivers[index].Online = online
	if err := s.save(); err != nil {
		return Driver{}, err
	}
	return s.Drivers[index], nil
}

func (s *Store) AddTrip(riderID, from, to, note string) (Trip, error) {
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
	if s.riderIsOut(riderID) {
		return Trip{}, errors.New("already out")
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
		Status:    "open",
		Steps:     []string{"open"},
	}
	s.Trips = append(s.Trips, trip)
	if err = s.save(); err != nil {
		return Trip{}, err
	}
	return trip, nil
}

func (s *Store) TripsForRider(id string) ([]Trip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.riderIndex(id) < 0 {
		return nil, errors.New("missing rider")
	}
	out := []Trip{}
	for _, trip := range s.Trips {
		if trip.RiderID == id {
			out = append(out, trip)
		}
	}
	return newestFirst(out), nil
}

func (s *Store) TripsForDriver(id string) ([]Trip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.driverIndex(id)
	if index < 0 {
		return nil, errors.New("missing driver")
	}
	driver := s.Drivers[index]
	out := []Trip{}
	for _, trip := range s.Trips {
		if trip.DriverID == id {
			out = append(out, trip)
			continue
		}
		if driver.Online && trip.Status == "open" && trip.From == driver.Area {
			out = append(out, trip)
		}
	}
	return newestFirst(out), nil
}

func (s *Store) Accept(tripID, driverID string) (Trip, error) {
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
	driver := s.Drivers[driverAt]
	if !driver.Online {
		return Trip{}, errors.New("offline")
	}
	if s.Trips[tripAt].From != driver.Area {
		return Trip{}, errors.New("wrong area")
	}
	if s.Trips[tripAt].Status != "open" {
		return Trip{}, errors.New("taken")
	}
	if s.driverBusy(driver.ID) {
		return Trip{}, errors.New("busy")
	}
	s.Trips[tripAt].Status = "accepted"
	s.Trips[tripAt].DriverID = driver.ID
	s.Trips[tripAt].DriverName = driver.Name
	s.Trips[tripAt].Car = driver.Car
	s.Trips[tripAt].Plate = driver.Plate
	s.Trips[tripAt].Steps = append(s.Trips[tripAt].Steps, "accepted")
	if err := s.save(); err != nil {
		return Trip{}, err
	}
	return s.Trips[tripAt], nil
}
