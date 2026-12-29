package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/nikita-itmo-gh-acc/car_estimator_api_gateway/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	health "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

type Server struct {
	r                  *mux.Router
	port               string
	logger             *slog.Logger
	connections        []*grpc.ClientConn
	requests, failures atomic.Uint64
	slots              chan struct{}
}

func NewServer(conf *config.Config, log *slog.Logger) (*Server, error) {
	s := &Server{r: mux.NewRouter(), port: conf.Port, logger: log, slots: make(chan struct{}, 128)}
	for _, addr := range []string{conf.ProfileServiceAddr, conf.FeedServiceAddr, conf.PredictionServiceAddr} {
		if addr == "" {
			s.close()
			return nil, errors.New("missing gRPC address")
		}
		c, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			s.close()
			return nil, err
		}
		s.connections = append(s.connections, c)
	}
	p := &ProfileHandler{r: s.r.PathPrefix("/profile").Subrouter(), logger: log}
	p.setupgRPC(s.connections[0])
	p.setupRoutes()
	f := &FeedHandler{r: s.r.PathPrefix("/feed").Subrouter(), logger: log}
	f.setupgRPC(s.connections[1])
	f.setupRoutes()
	m := &PredictionHandler{r: s.r.PathPrefix("/prediction").Subrouter(), logger: log}
	m.setupgRPC(s.connections[2])
	m.setupRoutes()
	s.r.HandleFunc("/livez", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }).Methods("GET")
	s.r.HandleFunc("/readyz", s.ready).Methods("GET")
	s.r.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "car_http_requests_total %d\ncar_http_5xx_total %d\ncar_http_inflight %d\n", s.requests.Load(), s.failures.Load(), len(s.slots))
	}).Methods("GET")
	return s, nil
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	for _, c := range s.connections {
		resp, err := health.NewHealthClient(c).Check(ctx, &health.HealthCheckRequest{})
		if err != nil || resp.Status != health.HealthCheckResponse_SERVING {
			http.Error(w, "unavailable", 503)
			return
		}
	}
	w.WriteHeader(200)
}
func (s *Server) close() {
	for _, c := range s.connections {
		c.Close()
	}
}

type response struct {
	http.ResponseWriter
	code int
}

func (w *response) WriteHeader(code int) { w.code = code; w.ResponseWriter.WriteHeader(code) }

func (s *Server) ServeHTTP(out http.ResponseWriter, r *http.Request) {
	start := time.Now()
	w := &response{out, 200}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	s.requests.Add(1)
	defer func() {
		if recover() != nil {
			http.Error(w, "internal error", 500)
		}
		if w.code >= 500 {
			s.failures.Add(1)
		}
		s.logger.Info("http", "method", r.Method, "status", w.code, "duration_ms", time.Since(start).Milliseconds())
	}()
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		http.Error(w, "busy", 429)
		return
	}
	if r.ContentLength > 1<<20 {
		http.Error(w, "body too large", 413)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if values := r.Header.Values("Authorization"); len(values) == 1 {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", values[0])
	}
	s.r.ServeHTTP(w, r.WithContext(ctx))
}

func (s *Server) Run() error {
	defer s.close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	srv := &http.Server{Addr: ":" + s.port, Handler: s, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	drain, stop := context.WithTimeout(context.Background(), 12*time.Second)
	defer stop()
	return srv.Shutdown(drain)
}
