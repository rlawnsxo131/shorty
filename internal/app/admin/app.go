package admin

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rlawnsxo131/shorty/internal/app/admin/internal/handler"
	"github.com/rlawnsxo131/shorty/internal/infra/httpx"
	"github.com/rlawnsxo131/shorty/internal/infra/httpx/middleware"
)

type App struct {
	db           *sql.DB
	apiServer    *httpx.Server
	metricServer *httpx.Server
}

func New() (*App, error) {
	r := chi.NewRouter()

	// middleware
	r.Use(middleware.TraceID)
	r.Use(middleware.ClientIP(middleware.ClientIPOptions{
		TrustIPs: []string{"127.0.0.1/32", "::1/128"},
	}))
	r.Use(middleware.Logger(middleware.LoggerOptions{
		IgnorePaths: []string{"/health"},
	}))
	r.Use(middleware.Recoverer)
	r.Use(middleware.CORS(middleware.CorsOptions{
		AllowedOrigins: []string{"http://localhost:8083"},
		AllowedMethods: []string{
			http.MethodOptions,
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
		},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.COP(middleware.COPOptions{
		TrustedOrigins: []string{"https://localhost:8080", "https://localhost:8081"},
	}))

	// default NotFound, NotAllowed handler
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(http.StatusText(http.StatusNotFound)))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte(http.StatusText(http.StatusMethodNotAllowed)))
	})

	// handler
	healthHandler := handler.NewHealth()
	r.Mount(healthHandler.Path(), healthHandler.Router())

	r.Route("/api", func(r chi.Router) {
		authHandler := handler.NewAuth()
		r.Mount(authHandler.Path(), authHandler.Router())

		accountHandler := handler.NewAccount()
		r.Mount(accountHandler.Path(), accountHandler.Router())

		linkHandler := handler.NewLink()
		r.Mount(linkHandler.Path(), linkHandler.Router())
	})

	apiServer := httpx.NewServer(r, "8081")
	// metrics := telemetry.NewMetrics()
	// metricServer := httpx.NewServer(metrics.Handler(), "9090")

	app := App{
		apiServer: apiServer,
		// metricServer: metricServer,
	}

	return &app, nil
}

func (a *App) Run() error {
	// errCh := make(chan error, 2)

	// go func() { errCh <- a.metricServer.Run(nil) }()
	// go func() {
	// 	errCh <- a.apiServer.Run(func(ctx context.Context) {
	// 		// if err := a.db.Close(); err != nil {
	// 		// 	slog.Error("db close error", slog.Any("err", err))
	// 		// }
	// 	})
	// }()

	// if err := <-errCh; err != nil {
	// 	return err
	// }
	// return <-errCh

	err := a.apiServer.Run(func(ctx context.Context) {
		// if err := a.db.Close(); err != nil {
		// 	slog.Error("db close error", slog.Any("err", err))
		// }
	})
	return err
}
