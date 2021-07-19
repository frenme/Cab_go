package billing

import (
	"context"
	"sync"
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

func newService(t *testing.T, trips fakeTrips) *Service {
	t.Helper()
	pool := pgtest.Pool(t, Migrations, MigrationsDir)
	return NewService(NewRepo(pool), trips)
}

func wantErr(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil || err.Error() != msg {
		t.Fatalf("want %q, got %v", msg, err)
	}
}

func TestPromos(t *testing.T) {
	ctx := context.Background()
	svc := newService(t, fakeTrips{})
	_, err := svc.AddPromo(ctx, "no", 2, 0)
	wantErr(t, err, "bad code")
	_, err = svc.AddPromo(ctx, "save2", 0, 0)
	wantErr(t, err, "bad off")
	_, err = svc.AddPromo(ctx, "save2", 2, 5000)
	wantErr(t, err, "bad uses")
	promo, err := svc.AddPromo(ctx, "save2", 2, 2)
	if err != nil || promo.MaxUses != 2 {
		t.Fatal(promo, err)
	}
	_, err = svc.AddPromo(ctx, "save2", 2, 0)
	wantErr(t, err, "already there")
	_, err = svc.Redeem(ctx, "nope", "t1")
	wantErr(t, err, "bad code")
	off, err := svc.Redeem(ctx, "save2", "t1")
	if err != nil || off != 2 {
		t.Fatal(off, err)
	}
	off, err = svc.Redeem(ctx, "save2", "t1")
	if err != nil || off != 2 {
		t.Fatal("redeem must be idempotent", off, err)
	}
	if _, err = svc.Redeem(ctx, "save2", "t2"); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Redeem(ctx, "save2", "t3")
	wantErr(t, err, "used up")
	if err = svc.Release(ctx, "t2"); err != nil {
		t.Fatal(err)
	}
	if err = svc.Release(ctx, "t2"); err != nil {
		t.Fatal("release must be idempotent", err)
	}
	if _, err = svc.Redeem(ctx, "save2", "t3"); err != nil {
		t.Fatal(err)
	}
	stored, err := svc.repo.Promo(ctx, "save2")
	if err != nil || stored.Uses != 2 {
		t.Fatal(stored, err)
	}
}

func TestPromoLimitHoldsUnderLoad(t *testing.T) {
	ctx := context.Background()
	svc := newService(t, fakeTrips{})
	if _, err := svc.AddPromo(ctx, "burst", 1, 5); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wins := make(chan int, 30)
	for n := 0; n < 30; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if _, err := svc.Redeem(ctx, "burst", platform.NewID()); err == nil {
				wins <- n
			}
		}(n)
	}
	wg.Wait()
	close(wins)
	if len(wins) != 5 {
		t.Fatalf("%d redemptions for a limit of 5", len(wins))
	}
}

func TestPayments(t *testing.T) {
	ctx := context.Background()
	trips := fakeTrips{
		"done":  {ID: "done", RiderID: "ada", DriverID: "bob", Status: "done", Fare: 22},
		"done2": {ID: "done2", RiderID: "ben", DriverID: "bob", Status: "done", Fare: 8},
		"open":  {ID: "open", RiderID: "ada", Status: "open", Fare: 8},
	}
	svc := newService(t, trips)
	_, err := svc.Pay(ctx, "done", "ada", "wire", 0)
	wantErr(t, err, "bad method")
	_, err = svc.Pay(ctx, "done", "ada", "card", 40)
	wantErr(t, err, "bad tip")
	_, err = svc.Pay(ctx, "ghost", "ada", "card", 0)
	wantErr(t, err, "missing trip")
	_, err = svc.Pay(ctx, "done", "ben", "card", 0)
	wantErr(t, err, "not yours")
	_, err = svc.Pay(ctx, "open", "ada", "card", 0)
	wantErr(t, err, "not done")
	receipt, err := svc.Pay(ctx, "done", "ada", "card", 5)
	if err != nil || receipt.Fare != 22 || receipt.Tip != 5 || receipt.DriverID != "bob" {
		t.Fatal(receipt, err)
	}
	_, err = svc.Pay(ctx, "done", "ada", "cash", 0)
	wantErr(t, err, "already paid")
	if _, err = svc.Pay(ctx, "done2", "ben", "cash", 1); err != nil {
		t.Fatal(err)
	}
	payout, err := svc.Payout(ctx, "bob")
	if err != nil || payout.Payout != 36 || payout.Receipts != 2 || payout.Tips != 6 || payout.Card != 27 || payout.Cash != 9 {
		t.Fatal(payout, err)
	}
	rows, err := svc.Receipts(ctx, "bob")
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	empty, err := svc.Payout(ctx, "nobody")
	if err != nil || empty.Payout != 0 {
		t.Fatal(empty, err)
	}
	_, err = svc.Payout(ctx, "")
	wantErr(t, err, "missing driver")
}
