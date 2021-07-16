package rides

import (
	"context"
	"sort"
	"time"

	"go.uber.org/zap"

	"taxi/platform"
)

type Dispatcher struct {
	svc   *Service
	after time.Duration
	every time.Duration
	log   *zap.Logger
}

func NewDispatcher(svc *Service, after, every time.Duration, log *zap.Logger) *Dispatcher {
	return &Dispatcher{svc: svc, after: after, every: every, log: log}
}

func (d *Dispatcher) Run(ctx context.Context) error {
	if d.after <= 0 {
		<-ctx.Done()
		return nil
	}
	ticker := time.NewTicker(d.every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			matched, err := d.Once(ctx)
			if err != nil {
				d.log.Warn("dispatch failed", zap.Error(err))
				continue
			}
			if matched > 0 {
				d.log.Info("dispatched", zap.Int("trips", matched))
			}
		}
	}
}

func (d *Dispatcher) Once(ctx context.Context) (int, error) {
	waiting, err := d.svc.repo.Waiting(ctx, d.after, 20)
	if err != nil {
		return 0, err
	}
	matched := 0
	for _, trip := range waiting {
		drivers, err := d.svc.fleet.Online(ctx, trip.From)
		if err != nil {
			return matched, err
		}
		sort.SliceStable(drivers, func(i, j int) bool { return drivers[i].Strikes < drivers[j].Strikes })
		for _, driver := range drivers {
			if driver.Strikes >= StrikeLimit {
				continue
			}
			busy, err := d.svc.repo.DriverBusy(ctx, driver.ID)
			if err != nil {
				return matched, err
			}
			if busy {
				continue
			}
			_, err = d.svc.assign(ctx, trip, driver)
			if err == nil {
				matched++
				break
			}
			if _, known := err.(*platform.Error); !known {
				return matched, err
			}
		}
	}
	return matched, nil
}
