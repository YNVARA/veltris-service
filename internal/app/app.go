package app

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	echomw "github.com/labstack/echo/v5/middleware"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/config"
	"github.com/ynvara/veltris-service/internal/docs"
	"github.com/ynvara/veltris-service/internal/jwt"
	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/internal/response"
	"github.com/ynvara/veltris-service/modules/developer"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/health"
	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/role"
	"github.com/ynvara/veltris-service/modules/iam/role_permission"
	"github.com/ynvara/veltris-service/modules/iam/user"
	"github.com/ynvara/veltris-service/modules/iam/user_permission_additional"
	"github.com/ynvara/veltris-service/modules/iam/user_role"
)

// Module represents a self-contained feature module that can register its routes on an Echo group.
// Using *echo.Group allows mounting modules at root or under any prefix when combining services.
type Module interface {
	RegisterRoutes(g *echo.Group)
}

// New creates and configures the Echo instance with middlewares and default modules.
func New(cfg *config.Config, log *slog.Logger, db *gorm.DB, rdb *goredis.Client) *echo.Echo {
	e := echo.New()
	e.Logger = log
	e.HTTPErrorHandler = func(c *echo.Context, err error) {
		code := http.StatusInternalServerError
		msg := http.StatusText(code)

		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			code = httpErr.Code
			if httpErr.Message != "" {
				msg = httpErr.Message
			} else {
				msg = http.StatusText(code)
			}
		}

		_ = response.Error(c, code, msg)
	}

	jwtSvc := jwt.New(cfg)

	e.Use(echomw.Recover())
	e.Use(middleware.RequestLogger(log))

	e.GET("/", func(c *echo.Context) error {
		return response.OK(c, "service is running", map[string]string{
			"app": cfg.AppName,
			"env": cfg.AppEnv,
		})
	})

	docs.RegisterRoutes(e)

	RegisterModules(e.Group(""), DefaultModules(cfg, db, rdb, jwtSvc)...)

	return e
}

// DefaultModules returns all built-in service modules.
func DefaultModules(cfg *config.Config, db *gorm.DB, rdb *goredis.Client, jwtSvc *jwt.Service) []Module {
	return []Module{
		health.NewModule(cfg.AppName, cfg.AppEnv, db, rdb),
		developer.NewModule(db, rdb, jwtSvc),
		entity.NewModule(db),
		user.NewModule(db, rdb, jwtSvc),
		role.NewModule(db),
		permission.NewModule(db),
		rolepermission.NewModule(db),
		userrole.NewModule(db),
		userpermissionadditional.NewModule(db),
	}
}

// RegisterModules mounts all given modules onto the provided Echo route group.
func RegisterModules(g *echo.Group, modules ...Module) {
	for _, m := range modules {
		m.RegisterRoutes(g)
	}
}
