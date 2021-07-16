package main

import (
	"context"
	"time"

	"go.uber.org/zap"

	"taxi/platform"
	"taxi/rides"
)

func main() {
	platform.Main("rides", run)
}

func run(ctx context.Context, log *zap.Logger) error {
	dsn, err := platform.RequiredEnv("DATABASE_URL")
	if err != nil {
		return err
	}
	fleetURL, err := platform.RequiredEnv("FLEET_URL")
	if err != nil {
		return err
	}
	billingURL, err := platform.RequiredEnv("BILLING_URL")
	if err != nil {
		return err
	}
	after, err := platform.EnvDuration("DISPATCH_AFTER", 0)
	if err != nil {
		return err
	}
	every, err := platform.EnvDuration("DISPATCH_EVERY", 5*time.Second)
	if err != nil {
		return err
	}
	pool, err := platform.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err = platform.Migrate(ctx, pool, rides.Migrations, rides.MigrationsDir); err != nil {
		return err
	}
	rt := platform.NewRouter("rides", log)
	svc := rides.NewService(rides.NewRepo(pool), rides.NewFleetHTTP(fleetURL), rides.NewBillingHTTP(billingURL), log, rt.Registry())
	rides.NewAPI(svc).Register(rt)
	rt.Ready(pool.Ping)
	dispatcher := rides.NewDispatcher(svc, after, every, log)
	return platform.Serve(ctx, log, platform.Env("ADDR", ":8080"), rt.Handler(), dispatcher.Run)
}
