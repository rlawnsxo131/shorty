package admin

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rlawnsxo131/shorty/internal/app/admin/internal/handler"
	"github.com/rlawnsxo131/shorty/internal/infra/httpx"
	"github.com/rlawnsxo131/shorty/internal/infra/httpx/middleware"
	"github.com/rlawnsxo131/shorty/internal/infra/metrics"
	"golang.org/x/sync/errgroup"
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
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIP(middleware.ClientIPOptions{
		TrustIPs: []string{"127.0.0.1/32", "::1/128"},
	}))
	// prometheus 지표 측정
	r.Use(middleware.InFlight(metrics))
	r.Use(middleware.ObserveRequest(metrics, middleware.ObserveRequestOptions{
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
		TrustedOrigins: []string{"http://localhost:8082"},
	}))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(time.Second * 10))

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

func (a *App) Run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error { return a.metricServer.Run(ctx) })
	g.Go(func() error { return a.apiServer.Run(ctx) })

	// 모든 서버가 정상 종료되거나 타임아웃(최대 30초)으로 닫힐 때까지 대기
	runErr := g.Wait()

	// 모든 서버가 종료된 후, 5초를 보장하여 DB 및 공용 리소스 정리
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	doneChan := make(chan struct{})
	go func() {
		defer close(doneChan)

		// 나중에 생성된 리소스가 먼저 생성된 리소스에 의존하는 경우가 많기 때문에, 다른 리소스 추가 시 역순으로 추가
		// ex)
		// - 생성 순서 : DB 연결 -> Redis 연결 -> Kafka 프로듀서 생성
		// - 종료 순서 : Kafka 프로듀서 닫기 -> Redis 닫기 -> DB 닫기
		if a.db != nil {
			if err := a.db.Close(); err != nil {
				slog.Error("db close error", slog.Any("err", err))
			} else {
				slog.Info("db connection closed")
			}
		}
	}()

	select {
	case <-doneChan:
		slog.Info("all resources closed")
	case <-cleanupCtx.Done():
		slog.Warn("resource cleanup timed out after 5s")
	}

	return runErr
}
