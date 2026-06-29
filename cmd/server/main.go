package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/config"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/database"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/handler"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/logger"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/repository"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/router"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/security"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/service"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)
	log.Info("starting bank service")

	db, err := database.Connect(cfg.DSN(), log)
	if err != nil {
		log.WithError(err).Fatal("database connection failed")
	}
	defer db.Close()

	if err := database.RunMigrations(db, cfg.MigrationsPath); err != nil {
		log.WithError(err).Fatal("migrations failed")
	}
	log.Info("database migrations applied")

	pgp, err := security.LoadOrCreatePGP(cfg.PGPKeyPath)
	if err != nil {
		log.WithError(err).Fatal("pgp initialization failed")
	}
	jwt := security.NewJWTManager(cfg.JWTSecret, cfg.JWTTTL)

	// Repositories.
	userRepo := repository.NewUserRepository()
	accountRepo := repository.NewAccountRepository()
	cardRepo := repository.NewCardRepository()
	txRepo := repository.NewTransactionRepository()
	creditRepo := repository.NewCreditRepository()
	scheduleRepo := repository.NewScheduleRepository()

	// Services.
	emailSvc := service.NewEmailService(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom, cfg.SMTPConfigured(), log)
	cbrSvc := service.NewCBRService(cfg.CBRMargin, cfg.CBRDefaultRate, log)
	authSvc := service.NewAuthService(db, userRepo, jwt, log)
	accountSvc := service.NewAccountService(db, accountRepo, txRepo, log)
	txSvc := service.NewTransactionService(db, accountRepo, txRepo, log)
	cardSvc := service.NewCardService(db, cardRepo, accountRepo, txRepo, pgp, cfg.HMACSecret, log)
	creditSvc := service.NewCreditService(db, creditRepo, scheduleRepo, accountRepo, txRepo, cbrSvc, log)
	analyticsSvc := service.NewAnalyticsService(db, accountRepo, txRepo, scheduleRepo, creditRepo, cfg.MaxForecastDays, log)

	// Scheduler for overdue credit payments.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	scheduler := service.NewScheduler(db, scheduleRepo, accountRepo, creditRepo, txRepo, emailSvc, cfg.SchedulerInterval, cfg.OverduePenaltyRate, log)
	scheduler.Start(ctx)

	// HTTP layer.
	h := handler.New(authSvc, accountSvc, cardSvc, txSvc, creditSvc, analyticsSvc, cbrSvc, log)
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(h, jwt, log),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.WithField("port", cfg.Port).Info("HTTP server listening")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("server error")
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Info("shutting down")
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.WithError(err).Error("graceful shutdown failed")
	}
}
