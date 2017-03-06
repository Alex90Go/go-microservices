package server

import (
    "fmt"
    "log"
    "net"
    "net/http"
    "time"

    "microservice/config"
)

// Server wraps the HTTP listener.
type Server struct {
    cfg config.Config
    mux *http.ServeMux
}

func New(cfg config.Config) *Server {
    s := &Server{cfg: cfg, mux: http.NewServeMux()}
    s.mux.HandleFunc("/healthz", s.health)
    s.mux.HandleFunc("/", s.index)
    return s
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
    fmt.Fprintln(w, "ok")
}

func (s *Server) index(w http.ResponseWriter, _ *http.Request) {
    fmt.Fprintf(w, "service %s\n", s.cfg.Name)
}

// Listen starts the HTTP server.
func (s *Server) Listen() error {
    timeout := time.Duration(s.cfg.TimeoutMS) * time.Millisecond
    srv := &http.Server{
        Addr:         s.cfg.Address,
        Handler:      s.mux,
        ReadTimeout:  timeout,
        WriteTimeout: timeout,
    }
    log.Printf("http listening on %s", s.cfg.Address)
    return srv.ListenAndServe()
}

func listen(addr string) (net.Listener, error) {
    return net.Listen("tcp", addr)
}
