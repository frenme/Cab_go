package rides

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"taxi/platform"
	"taxi/platform/pgtest"
)

type fakeFleet struct {
	mu      sync.Mutex
	riders  map[string]FleetRider
	drivers map[string]FleetDriver
	strikes []string
	down    bool
}

func newFleet() *fakeFleet {
	return &fakeFleet{riders: map[string]FleetRider{}, drivers: map[string]FleetDriver{}}
}

func (f *fakeFleet) Rider(ctx context.Context, id string) (FleetRider, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return FleetRider{}, platform.Unavailable("upstream unavailable")
	}
	rider, ok := f.riders[id]
	if !ok {
		return FleetRider{}, platform.NotFound("missing rider")
	}
	return rider, nil
}

func (f *fakeFleet) Driver(ctx context.Context, id string) (FleetDriver, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	driver, ok := f.drivers[id]
	if !ok {
		return FleetDriver{}, platform.NotFound("missing driver")
	}
	return driver, nil
}

func (f *fakeFleet) Online(ctx context.Context, area string) ([]FleetDriver, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []FleetDriver{}
	for _, driver := range f.drivers {
		if driver.Online && driver.Area == area {
			out = append(out, driver)
		}
	}
	return out, nil
}

func (f *fakeFleet) Supply(ctx context.Context) (map[string]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]int{}
	for _, driver := range f.drivers {
		if driver.Online {
			out[driver.Area]++
		}
	}
	return out, nil
}

func (f *fakeFleet) Strike(ctx context.Context, driverID, tripID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	driver := f.drivers[driverID]
	driver.Strikes++
	f.drivers[driverID] = driver
	f.strikes = append(f.strikes, tripID)
	return nil
}

func (f *fakeFleet) addRider(id string) FleetRider {
	rider := FleetRider{ID: id, Name: "Rider " + id}
	f.riders[id] = rider
	return rider
}

func (f *fakeFleet) addDriver(id, area string) FleetDriver {
	driver := FleetDriver{ID: id, Name: "Driver " + id, Car: "Skoda", Plate: "AA " + id, Area: area, Online: true}
	f.drivers[id] = driver
	return driver
}

type fakeBilling struct {
	codes    map[string]int
	redeemed map[string]string
	released []string
}

func (b *fakeBilling) Redeem(ctx context.Context, code, tripID string) (int, error) {
	off, ok := b.codes[code]
	if !ok {
		return 0, platform.Bad("bad code")
	}
	b.redeemed[tripID] = code
	return off, nil
}

func (b *fakeBilling) Release(ctx context.Context, tripID string) error {
	b.released = append(b.released, tripID)
	return nil
}

type rig struct {
	svc     *Service
	repo    *Repo
	fleet   *fakeFleet
	billing *fakeBilling
}

func newRig(t *testing.T) *rig {
	t.Helper()
	pool := pgtest.Pool(t, Migrations, MigrationsDir)
	repo := NewRepo(pool)
	fleet := newFleet()
	billing := &fakeBilling{codes: map[string]int{"SAVE2": 2}, redeemed: map[string]string{}}
	return &rig{svc: NewService(repo, fleet, billing, zap.NewNop(), nil), repo: repo, fleet: fleet, billing: billing}
}

func wantErr(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil || err.Error() != msg {
		t.Fatalf("want %q, got %v", msg, err)
	}
}

func (r *rig) ride(t *testing.T, riderID, driverID string) Trip {
	t.Helper()
	ctx := context.Background()
	trip, err := r.svc.Book(ctx, riderID, "Center", "Airport", "", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []func(context.Context, string, string) (Trip, error){r.svc.Accept, r.svc.Arrive, r.svc.Start, r.svc.Finish} {
		if trip, err = step(ctx, trip.ID, driverID); err != nil {
			t.Fatal(err)
		}
	}
	return trip
}

func TestTripLifecycle(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	rider := r.fleet.addRider("ada")
	driver := r.fleet.addDriver("bob", "Center")
	_, err := r.svc.Book(ctx, rider.ID, "Center", "Center", "", "")
	wantErr(t, err, "same place")
	_, err = r.svc.Book(ctx, rider.ID, "Center", "Airport", "bags!!", "")
	wantErr(t, err, "bad note")
	_, err = r.svc.Book(ctx, "nobody", "Center", "Airport", "", "")
	wantErr(t, err, "missing rider")
	trip, err := r.svc.Book(ctx, rider.ID, "Center", "Airport", "two bags", "")
	if err != nil || trip.Fare != 22 || trip.Note != "two bags" || trip.Status != Open || len(trip.Steps) != 1 {
		t.Fatal(trip, err)
	}
	_, err = r.svc.Book(ctx, rider.ID, "North", "South", "", "")
	wantErr(t, err, "already out")
	_, err = r.svc.Finish(ctx, trip.ID, driver.ID)
	wantErr(t, err, "not yours")
	_, err = r.svc.Finish(ctx, "nothing", driver.ID)
	wantErr(t, err, "missing trip")
	_, err = r.svc.Accept(ctx, trip.ID, "ghost")
	wantErr(t, err, "missing driver")
	other := r.fleet.addDriver("cara", "North")
	_, err = r.svc.Accept(ctx, trip.ID, other.ID)
	wantErr(t, err, "wrong area")
	accepted, err := r.svc.Accept(ctx, trip.ID, driver.ID)
	if err != nil || accepted.Status != Accepted || accepted.DriverID != driver.ID || accepted.Plate != "AA bob" {
		t.Fatal(accepted, err)
	}
	_, err = r.svc.Start(ctx, trip.ID, driver.ID)
	wantErr(t, err, "too soon")
	_, err = r.svc.Cancel(ctx, trip.ID, rider.ID)
	wantErr(t, err, "not open")
	_, err = r.svc.Arrive(ctx, trip.ID, driver.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.svc.Start(ctx, trip.ID, driver.ID)
	if err != nil {
		t.Fatal(err)
	}
	done, err := r.svc.Finish(ctx, trip.ID, driver.ID)
	if err != nil || done.Status != Done || len(done.Steps) != 5 {
		t.Fatal(done, err)
	}
	desk, err := r.svc.Desk(ctx, driver.ID)
	if err != nil || desk.Earned != 22 || desk.Done != 1 || desk.Active != 0 {
		t.Fatal(desk, err)
	}
	rows, err := r.svc.Board(ctx)
	if err != nil || rows[0].Area != "Center" || rows[0].Drivers != 1 || rows[0].Open != 0 {
		t.Fatal(rows, err)
	}
	_, err = r.svc.Cancel(ctx, trip.ID, rider.ID)
	wantErr(t, err, "not open")
}

func TestOneTripPerDriver(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	ada, ben := r.fleet.addRider("ada"), r.fleet.addRider("ben")
	driver := r.fleet.addDriver("bob", "Center")
	first, err := r.svc.Book(ctx, ada.ID, "Center", "North", "", "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.svc.Book(ctx, ben.ID, "Center", "South", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.svc.Accept(ctx, first.ID, driver.ID); err != nil {
		t.Fatal(err)
	}
	_, err = r.svc.Accept(ctx, second.ID, driver.ID)
	wantErr(t, err, "busy")
	_, err = r.svc.Accept(ctx, first.ID, driver.ID)
	wantErr(t, err, "taken")
	busy, err := r.svc.DriverBusy(ctx, driver.ID)
	if err != nil || !busy {
		t.Fatal(busy, err)
	}
}

func TestParallelAccept(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	rider := r.fleet.addRider("ada")
	trip, err := r.svc.Book(ctx, rider.ID, "Center", "North", "", "")
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{"d1", "d2", "d3", "d4", "d5", "d6"}
	for _, id := range ids {
		r.fleet.addDriver(id, "Center")
	}
	var wg sync.WaitGroup
	wins := make(chan string, len(ids))
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if _, err := r.svc.Accept(ctx, trip.ID, id); err == nil {
				wins <- id
			}
		}(id)
	}
	wg.Wait()
	close(wins)
	if len(wins) != 1 {
		t.Fatalf("%d drivers got the same trip", len(wins))
	}
}

func TestSurgeAndPromo(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	ada, ben, cara := r.fleet.addRider("ada"), r.fleet.addRider("ben"), r.fleet.addRider("cara")
	r.fleet.addDriver("bob", "Center")
	first, err := r.svc.Book(ctx, ada.ID, "Center", "Airport", "", "")
	if err != nil || first.Surge || first.Fare != 22 {
		t.Fatal(first, err)
	}
	second, err := r.svc.Book(ctx, ben.ID, "Center", "North", "", "")
	if err != nil || !second.Surge || second.Fare != 16 || second.BaseFare != 8 {
		t.Fatal(second, err)
	}
	place, err := r.svc.Queue(ctx, second.ID)
	if err != nil || place != 2 {
		t.Fatal(place, err)
	}
	_, err = r.svc.Book(ctx, cara.ID, "North", "South", "", "NOPE")
	wantErr(t, err, "bad code")
	promo, err := r.svc.Book(ctx, cara.ID, "North", "South", "", "SAVE2")
	if err != nil || promo.Fare != 10 || promo.Promo != "SAVE2" || r.billing.redeemed[promo.ID] != "SAVE2" {
		t.Fatal(promo, err)
	}
	if _, err = r.svc.Cancel(ctx, promo.ID, cara.ID); err != nil {
		t.Fatal(err)
	}
	if len(r.billing.released) != 1 || r.billing.released[0] != promo.ID {
		t.Fatal(r.billing.released)
	}
}

func TestPromoReleasedWhenBookingFails(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	ada := r.fleet.addRider("ada")
	if _, err := r.svc.Book(ctx, ada.ID, "Center", "North", "", ""); err != nil {
		t.Fatal(err)
	}
	trip := Trip{ID: "late", RiderID: ada.ID, RiderName: "Ada", From: "Center", To: "South", BaseFare: 8, Fare: 6, Promo: "SAVE2"}
	err := r.repo.Insert(ctx, trip)
	wantErr(t, err, "already out")
	r.svc.release(ctx, trip)
	if len(r.billing.released) != 1 {
		t.Fatal(r.billing.released)
	}
}

func TestDropAndStrikes(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	rider := r.fleet.addRider("ada")
	driver := r.fleet.addDriver("bob", "Center")
	trip, err := r.svc.Book(ctx, rider.ID, "Center", "South", "", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.svc.Drop(ctx, trip.ID, driver.ID)
	wantErr(t, err, "not yours")
	for n := 0; n < StrikeLimit; n++ {
		current, err := r.fleet.Driver(ctx, driver.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = r.svc.assign(ctx, trip, current); err != nil {
			t.Fatal(n, err)
		}
		dropped, err := r.svc.Drop(ctx, trip.ID, driver.ID)
		if err != nil || dropped.Status != Open || dropped.DriverID != "" || dropped.Car != "" {
			t.Fatal(dropped, err)
		}
	}
	_, err = r.svc.Accept(ctx, trip.ID, driver.ID)
	wantErr(t, err, "too many drops")
	if len(r.fleet.strikes) != StrikeLimit {
		t.Fatal(r.fleet.strikes)
	}
}

func TestRating(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	rider := r.fleet.addRider("ada")
	driver := r.fleet.addDriver("bob", "Center")
	open, err := r.svc.Book(ctx, rider.ID, "Center", "Airport", "", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.svc.Rate(ctx, open.ID, rider.ID, 5)
	wantErr(t, err, "not done")
	for _, step := range []func(context.Context, string, string) (Trip, error){r.svc.Accept, r.svc.Arrive, r.svc.Start, r.svc.Finish} {
		if _, err = step(ctx, open.ID, driver.ID); err != nil {
			t.Fatal(err)
		}
	}
	_, err = r.svc.Rate(ctx, open.ID, rider.ID, 9)
	wantErr(t, err, "bad stars")
	_, err = r.svc.Rate(ctx, open.ID, "ben", 4)
	wantErr(t, err, "not yours")
	rated, err := r.svc.Rate(ctx, open.ID, rider.ID, 4)
	if err != nil || rated.Stars != 4 || !rated.Rated {
		t.Fatal(rated, err)
	}
	_, err = r.svc.Rate(ctx, open.ID, rider.ID, 5)
	wantErr(t, err, "already rated")
	score, err := r.svc.Score(ctx, driver.ID)
	if err != nil || score != 4 {
		t.Fatal(score, err)
	}
}

func TestListsAndMissingPeople(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	rider := r.fleet.addRider("ada")
	driver := r.fleet.addDriver("bob", "Center")
	if rows, err := r.svc.ForRider(ctx, rider.ID); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	if _, err := r.svc.ForRider(ctx, "nobody"); err == nil || err.Error() != "missing rider" {
		t.Fatal(err)
	}
	if _, err := r.svc.ForDriver(ctx, "nobody"); err == nil || err.Error() != "missing driver" {
		t.Fatal(err)
	}
	trip := r.ride(t, rider.ID, driver.ID)
	rows, err := r.svc.ForDriver(ctx, driver.ID)
	if err != nil || len(rows) != 1 || rows[0].ID != trip.ID {
		t.Fatal(rows, err)
	}
	r.fleet.down = true
	_, err = r.svc.Book(ctx, rider.ID, "Center", "North", "", "")
	var known *platform.Error
	if !errors.As(err, &known) || known.Status != 503 {
		t.Fatalf("fleet outage should be 503, got %v", err)
	}
}

func TestDispatcher(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	ada, ben := r.fleet.addRider("ada"), r.fleet.addRider("ben")
	tired := r.fleet.addDriver("tired", "Center")
	tired.Strikes = StrikeLimit
	r.fleet.drivers[tired.ID] = tired
	r.fleet.addDriver("fresh", "Center")
	first, err := r.svc.Book(ctx, ada.ID, "Center", "North", "", "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.svc.Book(ctx, ben.ID, "Center", "South", "", "")
	if err != nil {
		t.Fatal(err)
	}
	dispatcher := NewDispatcher(r.svc, time.Nanosecond, time.Second, zap.NewNop())
	time.Sleep(5 * time.Millisecond)
	matched, err := dispatcher.Once(ctx)
	if err != nil || matched != 1 {
		t.Fatal(matched, err)
	}
	got, err := r.svc.Trip(ctx, first.ID)
	if err != nil || got.DriverID != "fresh" {
		t.Fatal(got, err)
	}
	left, err := r.svc.Trip(ctx, second.ID)
	if err != nil || left.Status != Open {
		t.Fatal(left, err)
	}
}
