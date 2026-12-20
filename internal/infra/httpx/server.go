package httpx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

// @TODO yaml 에서 설정하도록
type Server struct {
	*http.Server
}

func NewServer(handler http.Handler, port string) *Server {
	errorLogger := slog.NewLogLogger(slog.Default().Handler(), slog.LevelError)
	errorLogger.SetPrefix("[SVR_ERR] ")

	srv := &http.Server{
		Addr: net.JoinHostPort("", port),

		// 응답 데이터 전송 최대 시간
		WriteTimeout: 15 * time.Second,
		// 요청 헤더를 읽는 최대 시간
		ReadHeaderTimeout: 5 * time.Second,
		// 요청 바디를 읽는 최대 시간
		ReadTimeout: 15 * time.Second,
		// 연결(Keep-Alive)을 유지하는 최대 시간
		IdleTimeout: 60 * time.Second,

		Handler: handler,

		// 서버 인프라 자체의 내부 결함이나 네트워크 레벨의 문제로 발생하는 에러 기록
		// 내부 HTTP 서버(네트워크 연결 처리, 프로토콜 위반, 헤더 파싱 오류 등)가 구동 중에 발생시키는 자체 에러 기록
		ErrorLog: errorLogger,
	}

	return &Server{
		srv,
	}
}

func (s *Server) Run(ctx context.Context, doShutdown func(ctx context.Context)) error {
	sigCtx, sigCtxStop := signal.NotifyContext(
		ctx,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer sigCtxStop()

	// 고루틴 종료 및 에러 전달용 채널
	serverErrCh := make(chan error, 1)

	go func() {
		slog.Info("starting HTTP server", slog.String("addr", s.Addr))
		err := s.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
			return
		}
		// s.Shutdown() 이 불려졌을때 실행
		serverErrCh <- nil
	}()

	select {
	// 시작 실패 시 즉시 에러 반환
	case err := <-serverErrCh:
		if err != nil {
			return fmt.Errorf("failed to start server: %w", err)
		}
		return nil
	case <-sigCtx.Done():
		slog.Info("shutdown signal received, shutting down HTTP server...")
	}

	shutdownCtx, shutdownCtxCancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer shutdownCtxCancel()

	shutdownErr := s.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		switch {
		case errors.Is(shutdownErr, context.DeadlineExceeded):
			slog.Warn("graceful shutdown timed out, forcing exit")
		case errors.Is(shutdownErr, context.Canceled):
			slog.Warn("graceful shutdown context was canceled")
		default:
			slog.Error("HTTP server shutdown failed", slog.Any("error", shutdownErr))
		}

		// 타임아웃이나 취소로 정상 종료에 실패했으므로 열려있는 소켓 강제 종료
		// 대부분 여기까지 내려온다면, 이미 닫힌 소켓을 또 닫으려할때 net.ErrClosed 발생
		if err := s.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			slog.Warn("failed to force close HTTP server", slog.Any("error", err))
		}
	}

	<-serverErrCh

	// 남은 타임아웃 시간 내에서 DB 등 외부 리소스 정리
	// 단, 이미 만료되었거나 남은 시간이 5초 미만이면 최소 5초 보장
	if doShutdown != nil {
		var cleanupCtx context.Context

		if deadline, ok := shutdownCtx.Deadline(); ok && time.Until(deadline) >= 5*time.Second {
			cleanupCtx = shutdownCtx
		} else {
			var cleanupCancel context.CancelFunc
			cleanupCtx, cleanupCancel = context.WithTimeout(context.Background(), 5*time.Second)
			defer cleanupCancel()
		}

		doShutdown(cleanupCtx)
	}

	slog.Info("HTTP server stopped")
	return shutdownErr
}
