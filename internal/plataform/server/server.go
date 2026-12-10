package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/duddy57/sperium/internal/plataform/config"
	"github.com/klauspost/compress/gzhttp"
)

type Check func(ctx context.Context) error

type Server struct {
	log *slog.Logger
	mux *http.ServeMux
	checks map[string]Check
}

func New(log *slog.Logger) *Server {
 s := &Server{
 	log: log,
  mux: http.NewServeMux(),
  	checks: map[string]Check{},
 }

 s.mux.HandleFunc("GET /healthz", s.healthz)
 s.mux.HandleFunc("GET /readyz", s.readyz)

 return s

 }


 func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
 	writeJSON(w, http.StatusOK, map[string]string{ "status": "ok"})
 }

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
  ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
  defer cancel()
  status, res := http.StatusOK, make(map[string]string, len(s.checks))

  for name, check := range s.checks {
   res[name] = "ok"
   if err := check(ctx); err != nil {
   	s.log.WarnContext(ctx, "not ready", "check", name, "err", err)
    status, res[name] = http.StatusServiceUnavailable, "down"
   }
  }
  writeJSON(w,status, res)
 }

 func writeJSON(w http.ResponseWriter, status int, v any) {
 	w.Header().Set("Content-Type", "application/json")
  	w.WriteHeader(status)
   _ = json.NewEncoder(w).Encode(v)
 }

func (s *Server) Handle(pattern string, h http.Handler) {
s.mux.Handle(pattern, h)
}
func (s *Server) AddCheck(name string, check Check) {
s.checks[name]= check
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
s.mux.ServeHTTP(w, r)
}

func (s *Server) Run(ctx context.Context, addr string, grace time.Duration) error {
       srv := &http.Server{
           // Addr:         fmt.Sprintf(":%d", config.Int("SERVER_PORT", 8080)),
           Handler:      gzhttp.GzipHandler(s),
           ReadHeaderTimeout: config.Duration("READ_HEADER_TIMEOUT", 5 *time.Second),
           IdleTimeout:  config.Duration("SERVER_IDLE_TIMEOUT", 2*time.Second),
           ReadTimeout:  config.Duration("SERVER_READ_TIMEOUT", 10*time.Second),
           WriteTimeout: config.Duration("SERVER_WRITE_TIMEOUT", 30*time.Second),
           ErrorLog:     slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),

       }

       ln, err := net.Listen("tcp", fmt.Sprintf(":%s", addr))
       if err != nil {
       		return err
       }

       s.log.Info("Listening", "addr", ln.Addr().String())


       errc := make(chan error, 2)
       go func() {
           errc <- srv.Serve(ln)
       }()

       select {
       case <-ctx.Done():
           s.log.Info("shutdown signal received")
       case err := <- errc:
           if err != nil {
               s.log.Error("server stopped", "err", err)
           }
           shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
           defer shutdownCancel()
           if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
               return shutdownErr
           }
           return err
       }

       s.log.Info("Encerrando em", "tempo", grace.String())

      shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), grace)
      defer shutdownCancel()
      if err := srv.Shutdown(shutdownCtx); err != nil {
          return err
      }
      s.log.Info("Adeus :)")
      return nil
  }
