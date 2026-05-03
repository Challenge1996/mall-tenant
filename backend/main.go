package main

import (
	"flag"
	"fmt"
	"net/http"

	"mall-tenant/backend/internal/config"
	"mall-tenant/backend/internal/handler"
	"mall-tenant/backend/internal/middleware"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/platform.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	server.AddRoute(rest.Route{
		Method:  http.MethodPost,
		Path:    "/api/platform/login",
		Handler: handler.LoginHandler(ctx),
	})

	server.AddRoute(rest.Route{
		Method:  http.MethodPost,
		Path:    "/api/tenant/login",
		Handler: handler.SubAccountLoginHandler(ctx),
	})

	jwtMiddleware := middleware.NewJwtMiddleware(c.Auth.AccessSecret)
	tenantMiddleware := middleware.NewTenantMiddleware(c.Auth.AccessSecret)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodPost,
				Path:    "/api/platform/logout",
				Handler: handler.LogoutHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodGet,
				Path:    "/api/platform/admin/info",
				Handler: handler.GetAdminInfoHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodPut,
				Path:    "/api/platform/admin/info",
				Handler: handler.UpdateAdminInfoHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodPut,
				Path:    "/api/platform/admin/password",
				Handler: handler.UpdatePasswordHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodPost,
				Path:    "/api/platform/tenant",
				Handler: handler.CreateTenantHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodPut,
				Path:    "/api/platform/tenant",
				Handler: handler.UpdateTenantHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodGet,
				Path:    "/api/platform/tenant/list",
				Handler: handler.GetTenantListHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodGet,
				Path:    "/api/platform/tenant/:id",
				Handler: handler.GetTenantDetailHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodPut,
				Path:    "/api/platform/tenant/status",
				Handler: handler.UpdateTenantStatusHandler(ctx),
			},
		),
	)

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{tenantMiddleware.Middleware(), jwtMiddleware.Middleware()},
			rest.Route{
				Method:  http.MethodDelete,
				Path:    "/api/platform/tenant/:id",
				Handler: handler.DeleteTenantHandler(ctx),
			},
		),
	)

	server.Use(func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		}
	})

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
