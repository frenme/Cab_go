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
	if _, err = store.AddDriver("Bob", " ", "AA 100", "Center"); err == nil || err.Error() != "bad car" {
		t.Fatalf("car %v", err)
	}
	if _, err = store.AddDriver("Bob", "Skoda", "A", "Center"); err == nil || err.Error() != "bad plate" {
		t.Fatalf("plate %v", err)
	}
	driver, err := store.AddDriver("Bob", "Skoda", "AA 100", "Center")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SetOnline(driver.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddTrip(rider.ID, "Center", "Center", ""); err == nil || err.Error() != "same place" {
		t.Fatalf("same %v", err)
	}
	if _, err = store.AddTrip(rider.ID, "Center", "Airport", "bags!!"); err == nil || err.Error() != "bad note" {
		t.Fatalf("note %v", err)
	}
	trip, err := store.AddTrip(rider.ID, "Center", "Airport", "two bags")
	if err != nil || trip.Fare != 22 || trip.Note != "two bags" {
		t.Fatal(trip, err)
	}
	if _, err = store.Finish(trip.ID, driver.ID); err == nil || err.Error() != "not yours" {
		t.Fatalf("finish %v", err)
	}
	got, err := store.Accept(trip.ID, driver.ID)
	if err != nil || got.Status != "accepted" || got.Plate != "AA 100" || got.Car != "Skoda" {
		t.Fatal(got, err)
	}
	if _, err = store.Accept(trip.ID, driver.ID); err == nil || err.Error() != "taken" {
		t.Fatalf("taken %v", err)
	}
	if _, err = store.Finish(trip.ID, driver.ID); err == nil || err.Error() != "too soon" {
		t.Fatalf("early finish %v", err)
	}
	if _, err = store.Arrive(trip.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	riding, err := store.Start(trip.ID, driver.ID)
	if err != nil || riding.Status != "riding" {
		t.Fatal(riding, err)
	}
	done, err := store.Finish(trip.ID, driver.ID)
	if err != nil || done.Status != "done" || len(done.Steps) != 5 {
		t.Fatal(done, err)
	}
	rows, err := store.TripsForRider(rider.ID)
	if err != nil || len(rows) != 1 || rows[0].Status != "done" {
		t.Fatal(rows, err)
	}
	desk, err := store.Desk(driver.ID)
	if err != nil || desk.Done != 1 || desk.Earned != 22 {
		t.Fatal(desk, err)
	}
	board := store.Board()
	if len(board) != len(Areas) || board[0].Area != "Center" || board[0].Drivers != 1 {
		t.Fatal(board)
	}
	if _, err = store.Cancel(done.ID, rider.ID); err == nil || err.Error() != "not open" {
		t.Fatalf("cancel done %v", err)
	}
	other, err := store.AddTrip(rider.ID, "North", "South", "")
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := store.Cancel(other.ID, rider.ID)
	if err != nil || cancelled.Status != "cancelled" {
		t.Fatal(cancelled, err)
	}
	cara, err := store.AddRider("Cara")
	if err != nil {
		t.Fatal(err)
	}
	dan, err := store.AddRider("Dan")
	if err != nil {
		t.Fatal(err)
	}
	first, err := store.AddTrip(cara.ID, "Center", "North", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Accept(first.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	second, err := store.AddTrip(dan.ID, "Center", "South", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Accept(second.ID, driver.ID); err == nil || err.Error() != "busy" {
		t.Fatalf("busy %v", err)
	}
	if _, err = store.AddTrip(cara.ID, "South", "Airport", ""); err == nil || err.Error() != "already out" {
		t.Fatalf("cara %v", err)
	}
	if _, err = store.AddTrip(rider.ID, "Station", "Airport", ""); err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddTrip(rider.ID, "South", "North", ""); err == nil || err.Error() != "already out" {
		t.Fatalf("ada %v", err)
	}
}
