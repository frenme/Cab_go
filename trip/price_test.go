package trip

import "testing"

func TestQuote(t *testing.T) {
	got, err := Quote("Center", "Airport")
	if err != nil || got != 22 {
		t.Fatal(got, err)
	}
	back, err := Quote("Airport", "Center")
	if err != nil || back != got {
		t.Fatal(back, err)
	}
	north, err := Quote("North", "Station")
	if err != nil || north != 10 {
		t.Fatal(north, err)
	}
	station, err := Quote("Station", "North")
	if err != nil || station != north {
		t.Fatal(station, err)
	}
	if _, err = Quote("Center", "Center"); err == nil || err.Error() != "same place" {
		t.Fatal(err)
	}
	if _, err = Quote("Center", "Moon"); err == nil || err.Error() != "bad area" {
		t.Fatal(err)
	}
}
