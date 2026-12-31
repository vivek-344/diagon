package app

import (
	"context"
	"errors"
	"net/http"
	"sync"
)

func (a *App) Run(ctx context.Context) error {
	serverErrors := make(chan error, 2)

	var wg sync.WaitGroup

	startServer := func(
		name string,
		srv *http.Server,
	) {
		wg.Add(1)

		go func() {
			defer wg.Done()

			a.logger.Info(
				"server listening",
				"server", name,
				"address", srv.Addr,
			)

			var err error

			if srv.TLSConfig != nil {
				err = srv.ListenAndServeTLS("", "")
			} else {
				err = srv.ListenAndServe()
			}

			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				serverErrors <- err
			}
		}()
	}

	startServer("http", a.httpServer)
	startServer("metrics", a.metricsServer)

	var runErr error

	select {
	case runErr = <-serverErrors:
		a.logger.Error(
			"gateway server failed",
			"error", runErr,
		)

	case <-ctx.Done():
		a.logger.Info("shutting down gateway")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		a.cfg.App.ShutdownTimeout,
	)
	defer cancel()

	var shutdownErr error

	for _, srv := range []*http.Server{
		a.httpServer,
		a.metricsServer,
	} {
		if err := srv.Shutdown(shutdownCtx); err != nil {
			shutdownErr = errors.Join(
				shutdownErr,
				err,
			)

			_ = srv.Close()
		}
	}

	wg.Wait()

	if runErr == nil && shutdownErr == nil {
		a.logger.Info("gateway shutdown complete")
	}

	return errors.Join(runErr, shutdownErr)
}
