package admin

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rlawnsxo131/shorty/internal/app/admin/internal/handler"
	"github.com/rlawnsxo131/shorty/internal/infra/httpx"
	"github.com/rlawnsxo131/shorty/internal/infra/httpx/middleware"
	"github.com/rlawnsxo131/shorty/internal/infra/metrics"
)

type App struct {
	db           *sql.DB
	apiServer    *httpx.Server
	metricServer *httpx.Server
}

func New() (*App, error) {
	r := chi.NewRouter()
	metrics := metrics.New()
	// if err := metrics.RegisterDBStats(db, "shorty"); err != nil {
	// 	_ = db.Close() // 등록 실패 시 이미 열린 DB 커넥션 정리
	// 	return nil, err
	// }

	// middleware
	r.Use(middleware.TraceID)
	r.Use(middleware.ClientIP(middleware.ClientIPOptions{
		TrustIPs: []string{"127.0.0.1/32", "::1/128"},
	}))

	// prometheus 지표 측정
	r.Use(middleware.InFlight(metrics))
	r.Use(middleware.Duration(metrics, middleware.DurationOptions{
		IgnorePaths: []string{"/health", "/metrics"},
	}))

	r.Use(middleware.Logger(middleware.LoggerOptions{
		IgnorePaths: []string{"/health"},
	}))
	r.Use(middleware.CORS(middleware.CorsOptions{
		AllowedOrigins: []string{"http://localhost:8082"},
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
		TrustedOrigins: []string{"https://localhost:8080", "https://localhost:8081", "https://localhost:8082"},
	}))
	r.Use(middleware.Recoverer)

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
	// @TODO 차후 외부에 오픈된 api 에서도 접근을 허용해야 한다면 apiServer 에서 제공가능하도록 작업 필요
	metricServer := httpx.NewServer(metrics.Handler(), "9090")

	app := App{
		apiServer:    apiServer,
		metricServer: metricServer,
	}

	return &app, nil
}

func (a *App) Run() error {
	errCh := make(chan error, 2)

	go func() {
		errCh <- a.metricServer.Run(nil)
	}()
	go func() {
		errCh <- a.apiServer.Run(func(ctx context.Context) {
			// if err := a.db.Close(); err != nil {
			// 	slog.Error("db close error", slog.Any("err", err))
			// }
		})
	}()

	if err := <-errCh; err != nil {
		return err
	}
	return <-errCh
}
