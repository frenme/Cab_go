package rides

import (
	"context"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"

	"taxi/platform"
	"taxi/zone"
)

type Service struct {
	repo    *Repo
	fleet   Fleet
	billing Billing
	log     *zap.Logger
	moves   *prometheus.CounterVec
}

func NewService(repo *Repo, fleet Fleet, billing Billing, log *zap.Logger, reg prometheus.Registerer) *Service {
	moves := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "rides_trip_moves_total",
		Help: "Trips moved to a status",
	}, []string{"status"})
	if reg == nil {
		reg = prometheus.NewRegistry()
	}
	reg.MustRegister(moves)
	return &Service{repo: repo, fleet: fleet, billing: billing, log: log, moves: moves}
}

func (s *Service) Book(ctx context.Context, riderID, from, to, note, code string) (Trip, error) {
	base, err := Quote(from, to)
	if err != nil {
		return Trip{}, err
	}
	note, err = cleanNote(note)
	if err != nil {
		return Trip{}, err
	}
	rider, err := s.fleet.Rider(ctx, riderID)
	if err != nil {
		return Trip{}, err
	}
	if rider.Blocked {
		return Trip{}, platform.Forbidden("blocked")
	}
	out, err := s.repo.RiderOut(ctx, riderID)
	if err != nil {
		return Trip{}, err
	}
	if out {
		return Trip{}, platform.Conflict("already out")
	}
	supply, err := s.fleet.Supply(ctx)
	if err != nil {
		return Trip{}, err
	}
	waiting, err := s.repo.OpenIn(ctx, from)
	if err != nil {
		return Trip{}, err
	}
	surged := Surged(waiting, supply[from])
	trip := Trip{
		ID:        platform.NewID(),
		RiderID:   riderID,
		RiderName: rider.Name,
		From:      from,
		To:        to,
		Note:      note,
		BaseFare:  base,
		Surge:     surged,
		Promo:     strings.TrimSpace(code),
	}
	off := 0
	if trip.Promo != "" {
		if off, err = s.billing.Redeem(ctx, trip.Promo, trip.ID); err != nil {
			return Trip{}, err
		}
	}
	trip.Fare = Price(base, surged, off)
	if err = s.repo.Insert(ctx, trip); err != nil {
		s.release(ctx, trip)
		return Trip{}, err
	}
	s.moves.WithLabelValues(Open).Inc()
	return s.repo.Get(ctx, trip.ID)
}

func (s *Service) release(ctx context.Context, trip Trip) {
	if trip.Promo == "" {
		return
	}
	if err := s.billing.Release(ctx, trip.ID); err != nil {
		s.log.Warn("promo release failed", zap.String("trip", trip.ID), zap.Error(err))
	}
}

func (s *Service) Accept(ctx context.Context, tripID, driverID string) (Trip, error) {
	trip, err := s.repo.Get(ctx, tripID)
	if err != nil {
		return Trip{}, err
	}
	driver, err := s.fleet.Driver(ctx, driverID)
	if err != nil {
		return Trip{}, err
	}
	if !driver.Online {
		return Trip{}, platform.Conflict("offline")
	}
	if trip.From != driver.Area {
		return Trip{}, platform.Conflict("wrong area")
	}
	if trip.Status != Open {
		return Trip{}, platform.Conflict("taken")
	}
	return s.assign(ctx, trip, driver)
}

func (s *Service) assign(ctx context.Context, trip Trip, driver FleetDriver) (Trip, error) {
	if driver.Strikes >= StrikeLimit {
		return Trip{}, platform.Forbidden("too many drops")
	}
	assigned, err := s.repo.Assign(ctx, trip.ID, driver)
	if err != nil {
		return Trip{}, err
	}
	s.moves.WithLabelValues(Accepted).Inc()
	return assigned, nil
}

func (s *Service) move(ctx context.Context, tripID, driverID, from, to string) (Trip, error) {
	trip, moved, err := s.repo.Advance(ctx, tripID, driverID, from, to)
	if err != nil {
		return Trip{}, err
	}
	if moved {
		s.moves.WithLabelValues(to).Inc()
		return trip, nil
	}
	current, err := s.repo.Get(ctx, tripID)
	if err != nil {
		return Trip{}, err
	}
	if _, err = s.fleet.Driver(ctx, driverID); err != nil {
		return Trip{}, err
	}
	if current.DriverID != driverID {
		return Trip{}, platform.Forbidden("not yours")
	}
	return Trip{}, platform.Conflict("too soon")
}

func (s *Service) Arrive(ctx context.Context, tripID, driverID string) (Trip, error) {
	return s.move(ctx, tripID, driverID, Accepted, Arrived)
}

func (s *Service) Start(ctx context.Context, tripID, driverID string) (Trip, error) {
	return s.move(ctx, tripID, driverID, Arrived, Riding)
}

func (s *Service) Finish(ctx context.Context, tripID, driverID string) (Trip, error) {
	return s.move(ctx, tripID, driverID, Riding, Done)
}

func (s *Service) Cancel(ctx context.Context, tripID, riderID string) (Trip, error) {
	trip, cancelled, err := s.repo.Cancel(ctx, tripID, riderID)
	if err != nil {
		return Trip{}, err
	}
	if cancelled {
		s.moves.WithLabelValues(Cancelled).Inc()
		s.release(ctx, trip)
		return trip, nil
	}
	current, err := s.repo.Get(ctx, tripID)
	if err != nil {
		return Trip{}, err
	}
	if _, err = s.fleet.Rider(ctx, riderID); err != nil {
		return Trip{}, err
	}
	if current.RiderID != riderID {
		return Trip{}, platform.Forbidden("not yours")
	}
	return Trip{}, platform.Conflict("not open")
}

func (s *Service) Drop(ctx context.Context, tripID, driverID string) (Trip, error) {
	current, err := s.repo.Get(ctx, tripID)
	if err != nil {
		return Trip{}, err
	}
	if _, err = s.fleet.Driver(ctx, driverID); err != nil {
		return Trip{}, err
	}
	if current.DriverID != driverID {
		return Trip{}, platform.Forbidden("not yours")
	}
	if current.Status != Accepted {
		return Trip{}, platform.Conflict("too soon")
	}
	trip, dropped, err := s.repo.Unassign(ctx, tripID, driverID, func() error {
		return s.fleet.Strike(ctx, driverID, tripID)
	})
	if err != nil {
		return Trip{}, err
	}
	if !dropped {
		return Trip{}, platform.Conflict("too soon")
	}
	s.moves.WithLabelValues("dropped").Inc()
	return trip, nil
}

func (s *Service) Rate(ctx context.Context, tripID, riderID string, stars int) (Trip, error) {
	if stars < 1 || stars > 5 {
		return Trip{}, platform.Bad("bad stars")
	}
	trip, rated, err := s.repo.Rate(ctx, tripID, riderID, stars)
	if err != nil {
		return Trip{}, err
	}
	if rated {
		return trip, nil
	}
	current, err := s.repo.Get(ctx, tripID)
	if err != nil {
		return Trip{}, err
	}
	if current.RiderID != riderID {
		return Trip{}, platform.Forbidden("not yours")
	}
	if current.Status != Done {
		return Trip{}, platform.Conflict("not done")
	}
	return Trip{}, platform.Conflict("already rated")
}

func (s *Service) Score(ctx context.Context, driverID string) (int, error) {
	if _, err := s.fleet.Driver(ctx, driverID); err != nil {
		return 0, err
	}
	return s.repo.Score(ctx, driverID)
}

func (s *Service) ForRider(ctx context.Context, riderID string) ([]Trip, error) {
	rows, err := s.repo.ForRider(ctx, riderID)
	if err != nil || len(rows) > 0 {
		return rows, err
	}
	if _, err = s.fleet.Rider(ctx, riderID); err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *Service) ForDriver(ctx context.Context, driverID string) ([]Trip, error) {
	rows, err := s.repo.ForDriver(ctx, driverID)
	if err != nil || len(rows) > 0 {
		return rows, err
	}
	if _, err = s.fleet.Driver(ctx, driverID); err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *Service) Desk(ctx context.Context, driverID string) (Desk, error) {
	if _, err := s.fleet.Driver(ctx, driverID); err != nil {
		return Desk{}, err
	}
	return s.repo.Desk(ctx, driverID)
}

func (s *Service) Board(ctx context.Context) ([]AreaRow, error) {
	open, err := s.repo.OpenByArea(ctx)
	if err != nil {
		return nil, err
	}
	supply, err := s.fleet.Supply(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]AreaRow, 0, len(zone.Areas))
	for _, area := range zone.Areas {
		rows = append(rows, AreaRow{Area: area, Note: zone.Notes[area], Open: open[area], Drivers: supply[area]})
	}
	return rows, nil
}

func (s *Service) Queue(ctx context.Context, tripID string) (int, error) {
	trip, err := s.repo.Get(ctx, tripID)
	if err != nil {
		return 0, err
	}
	if trip.Status != Open {
		return 0, platform.Conflict("not open")
	}
	return s.repo.Queue(ctx, trip)
}

func (s *Service) Trip(ctx context.Context, id string) (Trip, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) DriverBusy(ctx context.Context, id string) (bool, error) {
	return s.repo.DriverBusy(ctx, id)
}

func (s *Service) RiderOut(ctx context.Context, id string) (bool, error) {
	return s.repo.RiderOut(ctx, id)
}
