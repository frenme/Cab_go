package billing

import (
	"context"
	"strings"

	"taxi/platform"
)

type Service struct {
	repo  *Repo
	trips platform.TripSource
}

func NewService(repo *Repo, trips platform.TripSource) *Service {
	return &Service{repo: repo, trips: trips}
}

func (s *Service) AddPromo(ctx context.Context, code string, off, maxUses int) (Promo, error) {
	code = strings.TrimSpace(code)
	if len(code) < 3 || len(code) > 8 || !platform.PlainText(code) {
		return Promo{}, platform.Bad("bad code")
	}
	if off < 1 || off > 10 {
		return Promo{}, platform.Bad("bad off")
	}
	if maxUses == 0 {
		maxUses = 20
	}
	if maxUses < 1 || maxUses > 1000 {
		return Promo{}, platform.Bad("bad uses")
	}
	promo := Promo{Code: code, Off: off, MaxUses: maxUses}
	if err := s.repo.AddPromo(ctx, promo); err != nil {
		return Promo{}, err
	}
	return promo, nil
}

func (s *Service) Redeem(ctx context.Context, code, tripID string) (int, error) {
	code = strings.TrimSpace(code)
	if code == "" || tripID == "" {
		return 0, platform.Bad("bad code")
	}
	return s.repo.Redeem(ctx, code, tripID)
}

func (s *Service) Release(ctx context.Context, tripID string) error {
	return s.repo.Release(ctx, tripID)
}

func (s *Service) Pay(ctx context.Context, tripID, riderID, method string, tip int) (Receipt, error) {
	if tip < 0 || tip > 30 {
		return Receipt{}, platform.Bad("bad tip")
	}
	if method != "cash" && method != "card" {
		return Receipt{}, platform.Bad("bad method")
	}
	trip, err := s.trips.Trip(ctx, tripID)
	if err != nil {
		return Receipt{}, err
	}
	if riderID == "" || trip.RiderID != riderID {
		return Receipt{}, platform.Forbidden("not yours")
	}
	if trip.Status != "done" {
		return Receipt{}, platform.Conflict("not done")
	}
	return s.repo.AddReceipt(ctx, Receipt{
		TripID:   trip.ID,
		RiderID:  riderID,
		DriverID: trip.DriverID,
		Fare:     trip.Fare,
		Tip:      tip,
		Method:   method,
	})
}

func (s *Service) Receipts(ctx context.Context, driverID string) ([]Receipt, error) {
	if driverID == "" {
		return nil, platform.Bad("missing driver")
	}
	return s.repo.Receipts(ctx, driverID)
}

func (s *Service) Payout(ctx context.Context, driverID string) (Payout, error) {
	if driverID == "" {
		return Payout{}, platform.Bad("missing driver")
	}
	return s.repo.Payout(ctx, driverID)
}
