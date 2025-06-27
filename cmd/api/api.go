package main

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

	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/docs"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/env"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type application struct {
	config      config
	store       store.Storage
	logger      *zap.SugaredLogger
	wg          sync.WaitGroup
	kafkaWriter *kafka.Writer
}

type config struct {
	port     int
	db       dbConfig
	env      string
	version  string
	kafkaCfg kafkaConfig
}

type dbConfig struct {
	dsn          string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

type kafkaConfig struct {
	brokers []string
}

func (cf *config) getAddr() string {
	return fmt.Sprintf(":%d", cf.port)
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{env.GetString("CORS_ALLOWED_ORIGIN", "*")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	docsURL := fmt.Sprintf("%s/swagger/doc.json", app.config.getAddr())
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL(docsURL)))

	r.Get("/health", app.healthCheckHandler)

	r.Route("/v1", func(r chi.Router) {
		r.Use(app.UserContextMiddleware)

		r.Route("/phone-numbers", func(r chi.Router) {
			r.Route("/{phone}", func(r chi.Router) {
				r.Get("/phone-reports", app.WithActionLog("getPhoneReports")(app.getPhoneReportsHandler))
				r.Get("/phone-reports/count", app.WithActionLog("getPhoneReportsCount")(app.getPhoneReportsCountHandler))
				r.Get("/suggest-name-statistics", app.WithActionLog("getSuggestNameStatistics")(app.getSuggestNameStatisticsHandler))
				r.Post("/phone-reports", app.WithActionLog("createPhoneReport")(app.createPhoneReportHandler))
			})
		})
	})

	return r
}

func (app *application) run(mux http.Handler) error {
	// Docs
	docs.SwaggerInfo.Version = app.config.version

	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := &http.Server{
		Addr:         app.config.getAddr(),
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	shutdown := make(chan error)

	// Handle shutdown signal
	go app.handleShutdown(srv, cancel, shutdown)

	app.logger.Infow("server has started", "addr", app.config.getAddr(), "env", app.config.env)

	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	err = <-shutdown
	if err != nil {
		return err
	}

	app.logger.Infow("server has stopped", "addr", app.config.getAddr(), "env", app.config.env)

	return nil
}

func (app *application) handleShutdown(srv *http.Server, cancel context.CancelFunc, done chan<- error) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	s := <-quit

	app.logger.Infow("signal caught", "signal", s.String())

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	// Stop HTTP server
	if err := srv.Shutdown(shutdownCtx); err != nil {
		done <- err
		return
	}

	// Cancel background workers
	cancel()

	app.logger.Infow("completing background tasks", "addr", app.config.getAddr(), "env", app.config.env)

	// Blocking until the background goroutines have finished.
	app.wg.Wait()

	done <- nil
}
