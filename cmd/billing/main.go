package main

import (
	"context"

	"go.uber.org/zap"

	"taxi/billing"
	"taxi/platform"
)

func main() {
	platform.Main("billing", run)
}

func run(ctx context.Context, log *zap.Logger) error {
	dsn, err := platform.RequiredEnv("DATABASE_URL")
	if err != nil {
		return err
	}
	ridesURL, err := platform.RequiredEnv("RIDES_URL")
	if err != nil {
		return err
	}
	pool, err := platform.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err = platform.Migrate(ctx, pool, billing.Migrations, billing.MigrationsDir); err != nil {
		return err
	}
	svc := billing.NewService(billing.NewRepo(pool), platform.NewRidesClient(ridesURL))
	rt := platform.NewRouter("billing", log)
	billing.NewAPI(svc).Register(rt)
	rt.Ready(pool.Ping)
	return platform.Serve(ctx, log, platform.Env("ADDR", ":8080"), rt.Handler())
}
