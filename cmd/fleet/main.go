package main

import (
	"context"

	"go.uber.org/zap"

	"taxi/fleet"
	"taxi/platform"
)

func main() {
	platform.Main("fleet", run)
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
	if err = platform.Migrate(ctx, pool, fleet.Migrations, fleet.MigrationsDir); err != nil {
		return err
	}
	svc := fleet.NewService(fleet.NewRepo(pool), fleet.NewRidesHTTP(ridesURL))
	rt := platform.NewRouter("fleet", log)
	fleet.NewAPI(svc).Register(rt)
	rt.Ready(pool.Ping)
	return platform.Serve(ctx, log, platform.Env("ADDR", ":8080"), rt.Handler())
}
