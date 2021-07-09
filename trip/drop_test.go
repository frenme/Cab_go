package trip

import (
	"path/filepath"
	"testing"
)

func TestDrops(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "trips.json"))
	rider, err := store.AddRider("Ada")
	if err != nil {
		t.Fatal(err)
	}
	driver, err := store.AddDriver("Bob", "Skoda", "AA 100", "Center")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SetOnline(driver.ID, true); err != nil {
		t.Fatal(err)
	}
	trip, err := store.AddTrip(rider.ID, "Center", "South", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Drop(trip.ID, driver.ID); err == nil || err.Error() != "not yours" {
		t.Fatalf("before %v", err)
	}
	for n := 0; n < 3; n++ {
		if _, err = store.Accept(trip.ID, driver.ID); err != nil {
			t.Fatal(n, err)
		}
		dropped, err := store.Drop(trip.ID, driver.ID)
		if err != nil || dropped.Status != "open" || dropped.DriverID != "" {
			t.Fatal(dropped, err)
		}
	}
	if _, err = store.Accept(trip.ID, driver.ID); err == nil || err.Error() != "too many drops" {
		t.Fatalf("limit %v", err)
	}
	if store.strikeCount(driver.ID) != 3 {
		t.Fatal(store.strikeCount(driver.ID))
	}
}
