package fleet

import (
	"context"
	"time"

	"taxi/platform"
)

type Rides interface {
	DriverBusy(ctx context.Context, driverID string) (bool, error)
	RiderOut(ctx context.Context, riderID string) (bool, error)
}

type Service struct {
	repo  *Repo
	rides Rides
	now   func() time.Time
}

func NewService(repo *Repo, rides Rides) *Service {
	return &Service{repo: repo, rides: rides, now: time.Now}
}

func (s *Service) AddRider(ctx context.Context, name string) (Rider, error) {
	clean, err := cleanName(name)
	if err != nil {
		return Rider{}, err
	}
	return s.repo.InsertRider(ctx, clean)
}

func (s *Service) Rider(ctx context.Context, id string) (Rider, error) {
	return s.repo.Rider(ctx, id)
}

func (s *Service) BlockRider(ctx context.Context, id string, blocked bool) (Rider, error) {
	if _, err := s.repo.Rider(ctx, id); err != nil {
		return Rider{}, err
	}
	if blocked {
		out, err := s.rides.RiderOut(ctx, id)
		if err != nil {
			return Rider{}, err
		}
		if out {
			return Rider{}, platform.Conflict("already out")
		}
	}
	return s.repo.SetBlocked(ctx, id, blocked)
}

func (s *Service) AddDriver(ctx context.Context, name, car, plate, area string) (Driver, error) {
	cleanedName, err := cleanName(name)
	if err != nil {
		return Driver{}, err
	}
	cleanedCar, err := cleanCar(car)
	if err != nil {
		return Driver{}, err
	}
	cleanedPlate, err := cleanPlate(plate)
	if err != nil {
		return Driver{}, err
	}
	if err = cleanArea(area); err != nil {
		return Driver{}, err
	}
	return s.repo.InsertDriver(ctx, Driver{Name: cleanedName, Car: cleanedCar, Plate: cleanedPlate, Area: area})
}

func (s *Service) Driver(ctx context.Context, id string) (Driver, error) {
	return s.repo.Driver(ctx, id)
}

func (s *Service) idle(ctx context.Context, id string) error {
	busy, err := s.rides.DriverBusy(ctx, id)
	if err != nil {
		return err
	}
	if busy {
		return platform.Conflict("busy")
	}
	return nil
}

func (s *Service) SetOnline(ctx context.Context, id string, online bool) (Driver, error) {
	if _, err := s.repo.Driver(ctx, id); err != nil {
		return Driver{}, err
	}
	if !online {
		if err := s.idle(ctx, id); err != nil {
			return Driver{}, err
		}
	}
	if err := s.repo.SetOnline(ctx, id, online); err != nil {
		return Driver{}, err
	}
	return s.repo.Driver(ctx, id)
}

func (s *Service) SetArea(ctx context.Context, id, area string) (Driver, error) {
	if err := cleanArea(area); err != nil {
		return Driver{}, err
	}
	if _, err := s.repo.Driver(ctx, id); err != nil {
		return Driver{}, err
	}
	if err := s.idle(ctx, id); err != nil {
		return Driver{}, err
	}
	if err := s.repo.SetArea(ctx, id, area); err != nil {
		return Driver{}, err
	}
	return s.repo.Driver(ctx, id)
}

func (s *Service) StartShift(ctx context.Context, driverID string) (Shift, error) {
	if _, err := s.repo.Driver(ctx, driverID); err != nil {
		return Shift{}, err
	}
	return s.repo.StartShift(ctx, driverID)
}

func (s *Service) EndShift(ctx context.Context, driverID string) (Shift, error) {
	if _, err := s.repo.Driver(ctx, driverID); err != nil {
		return Shift{}, err
	}
	if err := s.idle(ctx, driverID); err != nil {
		return Shift{}, err
	}
	return s.repo.EndShift(ctx, driverID)
}

func (s *Service) Shifts(ctx context.Context, driverID string) ([]Shift, error) {
	if _, err := s.repo.Driver(ctx, driverID); err != nil {
		return nil, err
	}
	return s.repo.Shifts(ctx, driverID, 50)
}

func (s *Service) Online(ctx context.Context, area string) ([]Driver, error) {
	if err := cleanArea(area); err != nil {
		return nil, err
	}
	return s.repo.Online(ctx, area)
}

func (s *Service) Supply(ctx context.Context) (map[string]int, error) {
	return s.repo.Supply(ctx)
}

func (s *Service) Strike(ctx context.Context, driverID, tripID string) error {
	if _, err := s.repo.Driver(ctx, driverID); err != nil {
		return err
	}
	return s.repo.AddStrike(ctx, driverID, tripID, s.now())
}
