package care

import (
	"context"
	"testing"

	"taxi/platform"
	"taxi/platform/pgtest"
)

type fakeTrips map[string]platform.TripRef

func (f fakeTrips) Trip(ctx context.Context, id string) (platform.TripRef, error) {
	trip, ok := f[id]
	if !ok {
		return platform.TripRef{}, platform.NotFound("missing trip")
	}
	return trip, nil
}

func wantErr(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil || err.Error() != msg {
		t.Fatalf("want %q, got %v", msg, err)
	}
}

func newService(t *testing.T) *Service {
	t.Helper()
	pool := pgtest.Pool(t, Migrations, MigrationsDir)
	trips := fakeTrips{
		"done": {ID: "done", RiderID: "ada", DriverID: "bob", Status: "done", Fare: 22},
		"open": {ID: "open", RiderID: "ada", Status: "open", Fare: 8},
	}
	return NewService(NewRepo(pool), trips)
}

func TestComplaints(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	_, err := svc.Complain(ctx, "done", "ada", "")
	wantErr(t, err, "bad text")
	_, err = svc.Complain(ctx, "ghost", "ada", "late")
	wantErr(t, err, "missing trip")
	_, err = svc.Complain(ctx, "done", "ben", "late")
	wantErr(t, err, "not yours")
	_, err = svc.Complain(ctx, "open", "ada", "late")
	wantErr(t, err, "not done")
	filed, err := svc.Complain(ctx, "done", "ada", "driver was late")
	if err != nil || filed.Status != "open" || filed.DriverID != "bob" {
		t.Fatal(filed, err)
	}
	_, err = svc.Complain(ctx, "done", "ada", "again")
	wantErr(t, err, "already filed")
	_, err = svc.CloseComplaint(ctx, filed.ID, "cara")
	wantErr(t, err, "not yours")
	_, err = svc.CloseComplaint(ctx, "ghost", "bob")
	wantErr(t, err, "missing complaint")
	closed, err := svc.CloseComplaint(ctx, filed.ID, "bob")
	if err != nil || closed.Status != "closed" {
		t.Fatal(closed, err)
	}
	_, err = svc.CloseComplaint(ctx, filed.ID, "bob")
	wantErr(t, err, "not open")
	rows, err := svc.Complaints(ctx, "bob")
	if err != nil || len(rows) != 1 || rows[0].Status != "closed" {
		t.Fatal(rows, err)
	}
	_, err = svc.Complaints(ctx, "")
	wantErr(t, err, "missing driver")
}

func TestLostItems(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	_, err := svc.ReportLost(ctx, "done", "ada", "")
	wantErr(t, err, "bad item")
	_, err = svc.ReportLost(ctx, "open", "ada", "black bag")
	wantErr(t, err, "not done")
	lost, err := svc.ReportLost(ctx, "done", "ada", "black bag")
	if err != nil || lost.Status != "open" {
		t.Fatal(lost, err)
	}
	_, err = svc.ReportLost(ctx, "done", "ada", "umbrella")
	wantErr(t, err, "already filed")
	_, err = svc.MarkBack(ctx, lost.ID, "ada")
	wantErr(t, err, "not found")
	_, err = svc.MarkFound(ctx, lost.ID, "cara")
	wantErr(t, err, "not yours")
	found, err := svc.MarkFound(ctx, lost.ID, "bob")
	if err != nil || found.Status != "found" {
		t.Fatal(found, err)
	}
	_, err = svc.MarkFound(ctx, lost.ID, "bob")
	wantErr(t, err, "not open")
	_, err = svc.MarkBack(ctx, lost.ID, "ben")
	wantErr(t, err, "not yours")
	back, err := svc.MarkBack(ctx, lost.ID, "ada")
	if err != nil || back.Status != "back" {
		t.Fatal(back, err)
	}
	rows, err := svc.Lost(ctx, "ada")
	if err != nil || len(rows) != 1 || rows[0].Status != "back" {
		t.Fatal(rows, err)
	}
	_, err = svc.MarkFound(ctx, "ghost", "bob")
	wantErr(t, err, "missing item")
}
