package trip

import (
	"path/filepath"
	"testing"
)

func TestShifts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trips.json")
	store := Open(path)
	driver, err := store.AddDriver("Bob", "Skoda", "AA 100", "Center")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.StartShift("none"); err == nil || err.Error() != "missing driver" {
		t.Fatalf("missing %v", err)
	}
	shift, err := store.StartShift(driver.ID)
	if err != nil || shift.End != "" || !store.Drivers[0].Online {
		t.Fatal(shift, err)
	}
	if _, err = store.StartShift(driver.ID); err == nil || err.Error() != "already on" {
		t.Fatalf("again %v", err)
	}
	rider, err := store.AddRider("Ada")
	if err != nil {
		t.Fatal(err)
	}
	trip, err := store.AddTrip(rider.ID, "Center", "Airport", "two bags")
	if err != nil || trip.Fare != 22 {
		t.Fatal(trip, err)
	}
	if _, err = store.Accept(trip.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.EndShift(driver.ID); err == nil || err.Error() != "busy" {
		t.Fatalf("busy %v", err)
	}
	if _, err = store.Arrive(trip.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Start(trip.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Finish(trip.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	ended, err := store.EndShift(driver.ID)
	if err != nil || ended.End == "" || store.Drivers[0].Online {
		t.Fatal(ended, err)
	}
	if _, err = store.EndShift(driver.ID); err == nil || err.Error() != "not on" {
		t.Fatalf("off %v", err)
	}
	again := Open(path)
	rows, err := again.ShiftsFor(driver.ID)
	if err != nil || len(rows) != 1 || rows[0].End == "" {
		t.Fatal(rows, err)
	}
}
