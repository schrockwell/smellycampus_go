// Package server is the HTTP front end for the Storrs Odor Watch.
package server

import (
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"smellycampus/internal/hbi"
	"smellycampus/web"
)

type Server struct {
	site string
	tmpl *template.Template
}

func New() *Server {
	tmpl := template.Must(
		template.New("index").Funcs(templateFuncs()).Parse(web.IndexTemplate),
	)
	return &Server{
		site: hbi.DefaultSite,
		tmpl: tmpl,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	files := http.FileServer(http.FS(web.Static()))
	mux.Handle("/styles/", files)
	mux.Handle("/scripts/", files)
	mux.Handle("/images/", files)

	mux.HandleFunc("/api/smell", s.handleAPI)
	mux.HandleFunc("/up", s.handleUp)
	mux.HandleFunc("/", s.handleIndex)

	return logRequests(mux)
}

func (s *Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.Handler())
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %s %d %dB %s", clientIP(r), r.Method, r.RequestURI, rec.status, rec.bytes, time.Since(start))
	})
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		if i := strings.IndexByte(fwd, ','); i >= 0 {
			return strings.TrimSpace(fwd[:i])
		}
		return fwd
	}
	return r.RemoteAddr
}
