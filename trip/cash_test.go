package trip

import (
	"path/filepath"
	"testing"
)

func TestMoney(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "trips.json"))
	ada, err := store.AddRider("Ada")
	if err != nil {
		t.Fatal(err)
	}
	ben, err := store.AddRider("Ben")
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
	first, err := store.AddTrip(ada.ID, "Center", "Airport", "")
	if err != nil || first.Fare != 22 || first.Surge {
		t.Fatal(first, err)
	}
	second, err := store.AddTrip(ben.ID, "Center", "North", "")
	if err != nil || !second.Surge || second.Fare != 16 {
		t.Fatal(second, err)
	}
	place, err := store.Queue(second.ID)
	if err != nil || place != 2 {
		t.Fatal(place, err)
	}
	if _, err = store.Pay(first.ID, ada.ID, "card", 0); err == nil || err.Error() != "not done" {
		t.Fatalf("early pay %v", err)
	}
	if _, err = store.Accept(first.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Arrive(first.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Start(first.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Finish(first.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Pay(first.ID, ada.ID, "wire", 1); err == nil || err.Error() != "bad method" {
		t.Fatalf("method %v", err)
	}
	if _, err = store.Pay(first.ID, ada.ID, "card", 40); err == nil || err.Error() != "bad tip" {
		t.Fatalf("tip %v", err)
	}
	receipt, err := store.Pay(first.ID, ada.ID, "card", 5)
	if err != nil || receipt.Fare != 22 || receipt.Tip != 5 {
		t.Fatal(receipt, err)
	}
	if _, err = store.Pay(first.ID, ada.ID, "cash", 0); err == nil || err.Error() != "already paid" {
		t.Fatalf("twice %v", err)
	}
	got, err := store.Payout(driver.ID)
	if err != nil || got != 27 {
		t.Fatal(got, err)
	}
	if _, err = store.AddPromo("no", 2); err == nil || err.Error() != "bad code" {
		t.Fatalf("code %v", err)
	}
	if _, err = store.AddPromo("save2", 0); err == nil || err.Error() != "bad off" {
		t.Fatalf("off %v", err)
	}
	if _, err = store.AddPromo("save2", 2); err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddPromo("save2", 2); err == nil || err.Error() != "already there" {
		t.Fatalf("dup %v", err)
	}
	cara, err := store.AddRider("Cara")
	if err != nil {
		t.Fatal(err)
	}
	booked, err := store.Book(cara.ID, "North", "South", "", "save2")
	if err != nil || booked.Surge || booked.Fare != 10 {
		t.Fatal(booked, err)
	}
	if _, err = store.Cancel(booked.ID, cara.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Book(cara.ID, "North", "Station", "", "nope"); err == nil || err.Error() != "bad code" {
		t.Fatalf("bad code %v", err)
	}
	if _, err = store.BlockRider(ada.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddTrip(ada.ID, "South", "Station", ""); err == nil || err.Error() != "blocked" {
		t.Fatalf("blocked %v", err)
	}
}
