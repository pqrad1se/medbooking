package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/pqrad1se/medbooking/internal/config"
	"github.com/pqrad1se/medbooking/internal/database"
	"github.com/pqrad1se/medbooking/internal/handler"
	"github.com/pqrad1se/medbooking/internal/logging"
	"github.com/pqrad1se/medbooking/internal/repository/postgres"
	"github.com/pqrad1se/medbooking/internal/service"
)

func main() {
	slog.SetDefault(slog.New(logging.ContextHandler{Handler: slog.NewTextHandler(os.Stdout, nil)}))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	users := postgres.NewUserRepo(pool)
	procedures := postgres.NewProcedureRepo(pool)
	specialists := postgres.NewSpecialistRepo(pool)
	schedules := postgres.NewScheduleRepo(pool)
	appointments := postgres.NewAppointmentRepo(pool)

	procedureSvc := service.NewProcedureService(procedures)
	specialistSvc := service.NewSpecialistService(specialists)
	appointmentSvc := service.NewAppointmentService(appointments, procedures, specialists, schedules, users, loc, time.Now)
	healthSvc := service.NewHealthService(pool, cfg.AppName, cfg.Version, cfg.Env)

	router := handler.NewRouter(handler.Handlers{
		Health:       handler.NewHealthHandler(healthSvc),
		Procedures:   handler.NewProcedureHandler(procedureSvc),
		Specialists:  handler.NewSpecialistHandler(specialistSvc),
		Appointments: handler.NewAppointmentHandler(appointmentSvc),
	})

	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("server started", "port", cfg.HTTPPort, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server", "err", err)
			stop()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "err", err)
	}
	slog.Info("server stopped")
}
