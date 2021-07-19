package main

import (
	"context"

	"go.uber.org/zap"

	"taxi/care"
	"taxi/platform"
)

func main() {
	platform.Main("care", run)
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
	if err = platform.Migrate(ctx, pool, care.Migrations, care.MigrationsDir); err != nil {
		return err
	}
	svc := care.NewService(care.NewRepo(pool), platform.NewRidesClient(ridesURL))
	rt := platform.NewRouter("care", log)
	care.NewAPI(svc).Register(rt)
	rt.Ready(pool.Ping)
	return platform.Serve(ctx, log, platform.Env("ADDR", ":8080"), rt.Handler())
}
