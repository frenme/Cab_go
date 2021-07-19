package care

import (
	"context"

	"taxi/platform"
)

type Service struct {
	repo  *Repo
	trips platform.TripSource
}

func NewService(repo *Repo, trips platform.TripSource) *Service {
	return &Service{repo: repo, trips: trips}
}

func (s *Service) doneTrip(ctx context.Context, tripID, riderID string) (platform.TripRef, error) {
	trip, err := s.trips.Trip(ctx, tripID)
	if err != nil {
		return platform.TripRef{}, err
	}
	if riderID == "" || trip.RiderID != riderID {
		return platform.TripRef{}, platform.Forbidden("not yours")
	}
	if trip.Status != "done" {
		return platform.TripRef{}, platform.Conflict("not done")
	}
	return trip, nil
}

func (s *Service) Complain(ctx context.Context, tripID, riderID, text string) (Complaint, error) {
	clean, err := platform.Line(text, 1, 80, "bad text")
	if err != nil {
		return Complaint{}, err
	}
	trip, err := s.doneTrip(ctx, tripID, riderID)
	if err != nil {
		return Complaint{}, err
	}
	return s.repo.AddComplaint(ctx, Complaint{TripID: trip.ID, RiderID: riderID, DriverID: trip.DriverID, Text: clean})
}

func (s *Service) CloseComplaint(ctx context.Context, id, driverID string) (Complaint, error) {
	closed, ok, err := s.repo.CloseComplaint(ctx, id, driverID)
	if err != nil {
		return Complaint{}, err
	}
	if ok {
		return closed, nil
	}
	current, err := s.repo.Complaint(ctx, id)
	if err != nil {
		return Complaint{}, err
	}
	if driverID == "" || current.DriverID != driverID {
		return Complaint{}, platform.Forbidden("not yours")
	}
	return Complaint{}, platform.Conflict("not open")
}

func (s *Service) Complaints(ctx context.Context, driverID string) ([]Complaint, error) {
	if driverID == "" {
		return nil, platform.Bad("missing driver")
	}
	return s.repo.ComplaintsFor(ctx, driverID)
}

func (s *Service) ReportLost(ctx context.Context, tripID, riderID, item string) (LostItem, error) {
	clean, err := platform.Line(item, 1, 24, "bad item")
	if err != nil {
		return LostItem{}, err
	}
	trip, err := s.doneTrip(ctx, tripID, riderID)
	if err != nil {
		return LostItem{}, err
	}
	return s.repo.AddLost(ctx, LostItem{TripID: trip.ID, RiderID: riderID, DriverID: trip.DriverID, Item: clean})
}

func (s *Service) MarkFound(ctx context.Context, id, driverID string) (LostItem, error) {
	item, ok, err := s.repo.MoveLost(ctx, id, driverID, "open", "found", true)
	if err != nil {
		return LostItem{}, err
	}
	if ok {
		return item, nil
	}
	current, err := s.repo.Lost(ctx, id)
	if err != nil {
		return LostItem{}, err
	}
	if driverID == "" || current.DriverID != driverID {
		return LostItem{}, platform.Forbidden("not yours")
	}
	return LostItem{}, platform.Conflict("not open")
}

func (s *Service) MarkBack(ctx context.Context, id, riderID string) (LostItem, error) {
	item, ok, err := s.repo.MoveLost(ctx, id, riderID, "found", "back", false)
	if err != nil {
		return LostItem{}, err
	}
	if ok {
		return item, nil
	}
	current, err := s.repo.Lost(ctx, id)
	if err != nil {
		return LostItem{}, err
	}
	if riderID == "" || current.RiderID != riderID {
		return LostItem{}, platform.Forbidden("not yours")
	}
	return LostItem{}, platform.Conflict("not found")
}

func (s *Service) Lost(ctx context.Context, riderID string) ([]LostItem, error) {
	if riderID == "" {
		return nil, platform.Bad("missing rider")
	}
	return s.repo.LostFor(ctx, riderID)
}
