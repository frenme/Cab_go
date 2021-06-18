package trip

import (
	"path/filepath"
	"testing"
)

func TestRideRules(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "store.json"))
	rider, err := store.AddRider("Ada")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddDriver("Bob", " ", "Center"); err == nil || err.Error() != "bad car" {
		t.Fatalf("car %v", err)
	}
	driver, err := store.AddDriver("Bob", "Skoda", "Center")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SetOnline(driver.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddTrip(rider.ID, "Center", "Center"); err == nil || err.Error() != "same place" {
		t.Fatalf("same %v", err)
	}
	trip, err := store.AddTrip(rider.ID, "Center", "Airport")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Finish(trip.ID, driver.ID); err == nil || err.Error() != "not yours" {
		t.Fatalf("finish %v", err)
	}
	got, err := store.Accept(trip.ID, driver.ID)
	if err != nil || got.Status != "accepted" {
		t.Fatal(err)
	}
	if _, err = store.Accept(trip.ID, driver.ID); err == nil || err.Error() != "taken" {
		t.Fatalf("taken %v", err)
	}
	done, err := store.Finish(trip.ID, driver.ID)
	if err != nil || done.Status != "done" {
		t.Fatal(err)
	}
	rows, err := store.TripsForRider(rider.ID)
	if err != nil || len(rows) != 1 || rows[0].Status != "done" {
		t.Fatal(rows, err)
	}
}
