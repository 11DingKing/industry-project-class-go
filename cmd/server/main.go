package main

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/auth"
	"github.com/11DingKing/industry-project-class-go/internal/config"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"github.com/11DingKing/industry-project-class-go/internal/httpapi"
	"github.com/11DingKing/industry-project-class-go/internal/repository"
	"github.com/11DingKing/industry-project-class-go/internal/security"
	"github.com/11DingKing/industry-project-class-go/internal/service"
	sqlstore "github.com/11DingKing/industry-project-class-go/internal/storage/sqlite"
	"github.com/11DingKing/industry-project-class-go/internal/worker"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	db, err := sqlstore.Open(ctx, cfg.DBPath)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err := sqlstore.Migrate(ctx, db); err != nil {
		panic(err)
	}
	store := repository.New(db)
	seed(ctx, store)
	aud := audit.New(store)
	as := auth.New(store, store, cfg.SessionTTL)
	ps := service.NewProjectService(store, store, aud)
	ws := service.NewWorkflowService(store, aud)
	out := worker.New(store, cfg.WorkerInterval)
	out.Register("audit-index", func(context.Context, string, string) error { return nil })
	go func() {
		if err := out.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("worker stopped", "error", err)
		}
	}()
	api := httpapi.New(as, ps, ws, func() bool { return db.PingContext(context.Background()) == nil })
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		slog.Info("server started", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "error", err)
			cancel()
		}
	}()
	<-ctx.Done()
	shutdown, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	_ = server.Shutdown(shutdown)
}
func seed(ctx context.Context, s *repository.SQL) {
	if _, err := s.FindUserByEmail(ctx, "lead@example.com"); err == nil {
		return
	}
	_ = s.CreateUser(ctx, &domain.User{ID: "lead-1", Email: "lead@example.com", Name: "课程负责人", PasswordHash: security.HashPassword("password"), Role: domain.RoleLead, Active: true, CreatedAt: time.Now().UTC()})
	_ = s.CreateUser(ctx, &domain.User{ID: "mentor-1", Email: "mentor@example.com", Name: "企业导师", PasswordHash: security.HashPassword("password"), Role: domain.RoleMentor, Active: true, CreatedAt: time.Now().UTC()})
}
