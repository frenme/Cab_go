package rides

import "testing"

func TestQuote(t *testing.T) {
	cases := []struct {
		from, to string
		fare     int
		err      string
	}{
		{"Center", "Airport", 22, ""},
		{"Airport", "Center", 22, ""},
		{"Station", "North", 10, ""},
		{"Center", "Center", 0, "same place"},
		{"Center", "Moon", 0, "bad area"},
		{"", "Center", 0, "bad area"},
	}
	for _, c := range cases {
		fare, err := Quote(c.from, c.to)
		if c.err == "" && (err != nil || fare != c.fare) {
			t.Fatalf("%s-%s: %d %v", c.from, c.to, fare, err)
		}
		if c.err != "" && (err == nil || err.Error() != c.err) {
			t.Fatalf("%s-%s: want %q got %v", c.from, c.to, c.err, err)
		}
	}
}

func TestFareTableIsComplete(t *testing.T) {
	areas := []string{"Center", "North", "South", "Station", "Airport"}
	for _, from := range areas {
		for _, to := range areas {
			if from == to {
				continue
			}
			if _, err := Quote(from, to); err != nil {
				t.Fatalf("%s-%s: %v", from, to, err)
			}
		}
	}
}

func TestSurge(t *testing.T) {
	if Surged(5, 0) {
		t.Fatal("no drivers means no surge price")
	}
	if Surged(1, 2) {
		t.Fatal("enough drivers")
	}
	if !Surged(2, 2) || !Surged(3, 1) {
		t.Fatal("surge expected")
	}
}

func TestPrice(t *testing.T) {
	cases := []struct {
		base  int
		surge bool
		off   int
		want  int
	}{
		{22, false, 0, 22},
		{8, true, 0, 16},
		{10, false, 2, 8},
		{6, true, 4, 8},
		{6, false, 10, 1},
	}
	for _, c := range cases {
		if got := Price(c.base, c.surge, c.off); got != c.want {
			t.Fatalf("%+v: %d", c, got)
		}
	}
}

func TestActive(t *testing.T) {
	for status, want := range map[string]bool{Open: false, Accepted: true, Arrived: true, Riding: true, Done: false, Cancelled: false} {
		if Active(status) != want {
			t.Fatal(status)
		}
	}
}
