package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/labstack/echo/v5"

	"github.com/ynvara/veltris-service/internal/app"
	"github.com/ynvara/veltris-service/internal/config"
	"github.com/ynvara/veltris-service/internal/database"
	"github.com/ynvara/veltris-service/internal/logger"
	"github.com/ynvara/veltris-service/internal/redis"
	"github.com/ynvara/veltris-service/modules/developer"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/role"
	"github.com/ynvara/veltris-service/modules/iam/role_permission"
	"github.com/ynvara/veltris-service/modules/iam/user"
	"github.com/ynvara/veltris-service/modules/iam/user_permission_additional"
	"github.com/ynvara/veltris-service/modules/iam/user_role"
)

// @title Veltris Service API
// @version 1.0
// @description API documentation for Veltris Service.
// @BasePath /
//
// @securityDefinitions.apikey EntityKeyAuth
// @in header
// @name X-Entity-Key
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	cfg := config.Load()

	log := logger.New(cfg.AppEnv)
	slog.SetDefault(log)

	db, err := database.NewPostgres(cfg, log)
	if err != nil {
		log.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Error("Failed to close database", "error", err)
		}
	}()

	if err := database.Migrate(
		db,
		log,
		&developer.Developer{},
		&entity.Entity{},
		&user.User{},
		&role.Role{},
		&permission.Permission{},
		&rolepermission.RolePermission{},
		&userrole.UserRole{},
		&userpermissionadditional.UserPermissionAdditional{},
	); err != nil {
		log.Error("Failed to run database migration", "error", err)
		os.Exit(1)
	}

	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		return
	}

	rdb, err := redis.NewClient(cfg, log)
	if err != nil {
		log.Error("Failed to initialize redis", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := redis.Close(rdb); err != nil {
			log.Error("Failed to close redis", "error", err)
		}
	}()

	e := app.New(cfg, log, db, rdb)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info(
		"Starting application",
		"app", cfg.AppName,
		"env", cfg.AppEnv,
		"port", cfg.AppPort,
	)

	sc := echo.StartConfig{
		Address: ":" + strconv.Itoa(cfg.AppPort),
	}

	if err := sc.Start(ctx, e); err != nil {
		log.Error("Server stopped", "error", err)
	}
}
