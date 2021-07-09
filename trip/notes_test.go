package trip

import (
	"path/filepath"
	"testing"
)

func TestNotes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trips.json")
	store := Open(path)
	rider, err := store.AddRider("Ada")
	if err != nil {
		t.Fatal(err)
	}
	driver, err := store.AddDriver("Bob", "Skoda", "AA 100", "Center")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.AddDriver("Cara", "Golf", "BB 200", "North")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SetOnline(driver.ID, true); err != nil {
		t.Fatal(err)
	}
	trip, err := store.AddTrip(rider.ID, "Center", "Airport", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Rate(trip.ID, rider.ID, 5); err == nil || err.Error() != "not done" {
		t.Fatalf("early %v", err)
	}
	if _, err = store.Accept(trip.ID, driver.ID); err != nil {
		t.Fatal(err)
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
	if _, err = store.Rate(trip.ID, rider.ID, 9); err == nil || err.Error() != "bad stars" {
		t.Fatalf("stars %v", err)
	}
	rated, err := store.Rate(trip.ID, rider.ID, 4)
	if err != nil || rated.Stars != 4 {
		t.Fatal(rated, err)
	}
	if _, err = store.Rate(trip.ID, rider.ID, 5); err == nil || err.Error() != "already rated" {
		t.Fatalf("twice %v", err)
	}
	score, err := store.Score(driver.ID)
	if err != nil || score != 4 {
		t.Fatal(score, err)
	}
	if _, err = store.Complain(trip.ID, rider.ID, ""); err == nil || err.Error() != "bad text" {
		t.Fatalf("text %v", err)
	}
	filed, err := store.Complain(trip.ID, rider.ID, "driver was late")
	if err != nil || filed.Status != "open" {
		t.Fatal(filed, err)
	}
	if _, err = store.CloseComplaint(filed.ID, other.ID); err == nil || err.Error() != "not yours" {
		t.Fatalf("other %v", err)
	}
	closed, err := store.CloseComplaint(filed.ID, driver.ID)
	if err != nil || closed.Status != "closed" {
		t.Fatal(closed, err)
	}
	if _, err = store.CloseComplaint(filed.ID, driver.ID); err == nil || err.Error() != "not open" {
		t.Fatalf("closed %v", err)
	}
	if _, err = store.ReportLost(trip.ID, rider.ID, ""); err == nil || err.Error() != "bad item" {
		t.Fatalf("item %v", err)
	}
	lost, err := store.ReportLost(trip.ID, rider.ID, "black bag")
	if err != nil || lost.Status != "open" {
		t.Fatal(lost, err)
	}
	if _, err = store.MarkBack(lost.ID, rider.ID); err == nil || err.Error() != "not found" {
		t.Fatalf("early back %v", err)
	}
	if _, err = store.MarkFound(lost.ID, other.ID); err == nil || err.Error() != "not yours" {
		t.Fatalf("found other %v", err)
	}
	found, err := store.MarkFound(lost.ID, driver.ID)
	if err != nil || found.Status != "found" {
		t.Fatal(found, err)
	}
	back, err := store.MarkBack(lost.ID, rider.ID)
	if err != nil || back.Status != "back" {
		t.Fatal(back, err)
	}
	again := Open(path)
	rows, err := again.LostFor(rider.ID)
	if err != nil || len(rows) != 1 || rows[0].Status != "back" {
		t.Fatal(rows, err)
	}
	complaints, err := again.ComplaintsFor(driver.ID)
	if err != nil || len(complaints) != 1 || complaints[0].Status != "closed" {
		t.Fatal(complaints, err)
	}
}
