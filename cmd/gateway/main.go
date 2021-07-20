package main

import (
	"context"

	"go.uber.org/zap"

	"taxi/gateway"
	"taxi/platform"
)

func main() {
	platform.Main("gateway", run)
}

func run(ctx context.Context, log *zap.Logger) error {
	upstreams := map[string]string{}
	for name, key := range map[string]string{"rides": "RIDES_URL", "fleet": "FLEET_URL", "billing": "BILLING_URL", "care": "CARE_URL"} {
		value, err := platform.RequiredEnv(key)
		if err != nil {
			return err
		}
		upstreams[name] = value
	}
	rate, err := platform.EnvInt("RATE_LIMIT", 30)
	if err != nil {
		return err
	}
	burst, err := platform.EnvInt("RATE_BURST", 60)
	if err != nil {
		return err
	}
	gw, err := gateway.New(gateway.Config{
		Upstreams: upstreams,
		Page:      platform.Env("PAGE_DIR", "page"),
		Rate:      float64(rate),
		Burst:     burst,
	}, log)
	if err != nil {
		return err
	}
	rt := platform.NewRouter("gateway", log)
	gw.Register(rt)
	return platform.Serve(ctx, log, platform.Env("ADDR", ":8080"), rt.Handler())
}
