package platform

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func Main(service string, run func(ctx context.Context, log *zap.Logger) error) {
	log, err := NewLogger(service)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = run(ctx, log)
	stop()
	if err != nil {
		log.Error("stopped", zap.Error(err))
		log.Sync()
		os.Exit(1)
	}
	log.Info("stopped")
	log.Sync()
}

func Serve(ctx context.Context, log *zap.Logger, addr string, handler http.Handler, workers ...func(context.Context) error) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          zap.NewStdLog(log),
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	failed := make(chan error, 1+len(workers))
	var wg sync.WaitGroup
	go func() {
		log.Info("listening", zap.String("addr", addr))
		failed <- srv.ListenAndServe()
	}()
	for _, worker := range workers {
		wg.Add(1)
		go func(run func(context.Context) error) {
			defer wg.Done()
			if err := run(runCtx); err != nil {
				failed <- err
			}
		}(worker)
	}
	var result error
	select {
	case <-runCtx.Done():
	case err := <-failed:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			result = err
		}
	}
	cancel()
	shutdown, release := context.WithTimeout(context.Background(), 10*time.Second)
	defer release()
	if err := srv.Shutdown(shutdown); err != nil && result == nil {
		result = err
	}
	wg.Wait()
	return result
}
