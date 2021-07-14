package fleet

import (
	"context"
	"testing"
	"time"

	"taxi/platform/pgtest"
)

type fakeRides struct {
	busy map[string]bool
	out  map[string]bool
}

func (f *fakeRides) DriverBusy(ctx context.Context, id string) (bool, error) {
	return f.busy[id], nil
}

func (f *fakeRides) RiderOut(ctx context.Context, id string) (bool, error) {
	return f.out[id], nil
}

func newService(t *testing.T) (*Service, *fakeRides) {
	t.Helper()
	pool := pgtest.Pool(t, Migrations, MigrationsDir)
	rides := &fakeRides{busy: map[string]bool{}, out: map[string]bool{}}
	return NewService(NewRepo(pool), rides), rides
}

func wantErr(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil || err.Error() != msg {
		t.Fatalf("want %q, got %v", msg, err)
	}
}

func TestDriverRules(t *testing.T) {
	ctx := context.Background()
	svc, rides := newService(t)
	_, err := svc.AddDriver(ctx, "Bob", " ", "AA 100", "Center")
	wantErr(t, err, "bad car")
	_, err = svc.AddDriver(ctx, "Bob", "Skoda", "A", "Center")
	wantErr(t, err, "bad plate")
	_, err = svc.AddDriver(ctx, "Bob", "Skoda", "AA 100", "Moon")
	wantErr(t, err, "bad area")
	_, err = svc.AddDriver(ctx, "Bob!", "Skoda", "AA 100", "Center")
	wantErr(t, err, "bad name")
	driver, err := svc.AddDriver(ctx, " Bob ", "Skoda", "AA 100", "Center")
	if err != nil || driver.Name != "Bob" || driver.Online {
		t.Fatal(driver, err)
	}
	online, err := svc.SetOnline(ctx, driver.ID, true)
	if err != nil || !online.Online {
		t.Fatal(online, err)
	}
	rides.busy[driver.ID] = true
	_, err = svc.SetOnline(ctx, driver.ID, false)
	wantErr(t, err, "busy")
	_, err = svc.SetArea(ctx, driver.ID, "North")
	wantErr(t, err, "busy")
	rides.busy[driver.ID] = false
	moved, err := svc.SetArea(ctx, driver.ID, "North")
	if err != nil || moved.Area != "North" {
		t.Fatal(moved, err)
	}
	_, err = svc.SetOnline(ctx, "nobody", true)
	wantErr(t, err, "missing driver")
	list, err := svc.Online(ctx, "North")
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
	supply, err := svc.Supply(ctx)
	if err != nil || supply["North"] != 1 || supply["Center"] != 0 {
		t.Fatal(supply, err)
	}
}

func TestShifts(t *testing.T) {
	ctx := context.Background()
	svc, rides := newService(t)
	driver, err := svc.AddDriver(ctx, "Bob", "Skoda", "AA 100", "Center")
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.StartShift(ctx, "nobody")
	wantErr(t, err, "missing driver")
	shift, err := svc.StartShift(ctx, driver.ID)
	if err != nil || shift.End != nil {
		t.Fatal(shift, err)
	}
	got, err := svc.Driver(ctx, driver.ID)
	if err != nil || !got.Online {
		t.Fatal(got, err)
	}
	_, err = svc.StartShift(ctx, driver.ID)
	wantErr(t, err, "already on")
	rides.busy[driver.ID] = true
	_, err = svc.EndShift(ctx, driver.ID)
	wantErr(t, err, "busy")
	rides.busy[driver.ID] = false
	ended, err := svc.EndShift(ctx, driver.ID)
	if err != nil || ended.End == nil {
		t.Fatal(ended, err)
	}
	got, err = svc.Driver(ctx, driver.ID)
	if err != nil || got.Online {
		t.Fatal(got, err)
	}
	_, err = svc.EndShift(ctx, driver.ID)
	wantErr(t, err, "not on")
	rows, err := svc.Shifts(ctx, driver.ID)
	if err != nil || len(rows) != 1 || rows[0].End == nil {
		t.Fatal(rows, err)
	}
}

func TestRiderBlock(t *testing.T) {
	ctx := context.Background()
	svc, rides := newService(t)
	rider, err := svc.AddRider(ctx, "Ada")
	if err != nil {
		t.Fatal(err)
	}
	rides.out[rider.ID] = true
	_, err = svc.BlockRider(ctx, rider.ID, true)
	wantErr(t, err, "already out")
	rides.out[rider.ID] = false
	blocked, err := svc.BlockRider(ctx, rider.ID, true)
	if err != nil || !blocked.Blocked {
		t.Fatal(blocked, err)
	}
	got, err := svc.Rider(ctx, rider.ID)
	if err != nil || !got.Blocked {
		t.Fatal(got, err)
	}
	_, err = svc.BlockRider(ctx, "nobody", true)
	wantErr(t, err, "missing rider")
}

func TestStrikesExpire(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t)
	driver, err := svc.AddDriver(ctx, "Bob", "Skoda", "AA 100", "Center")
	if err != nil {
		t.Fatal(err)
	}
	for _, trip := range []string{"t1", "t2"} {
		if err = svc.Strike(ctx, driver.ID, trip); err != nil {
			t.Fatal(err)
		}
	}
	svc.now = func() time.Time { return time.Now().Add(-48 * time.Hour) }
	if err = svc.Strike(ctx, driver.ID, "t3"); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Driver(ctx, driver.ID)
	if err != nil || got.Strikes != 2 {
		t.Fatal(got, err)
	}
	wantErr(t, svc.Strike(ctx, "nobody", "t4"), "missing driver")
}
