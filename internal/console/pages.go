package console

import (
	"embed"
	"io"
	"net/http"
)

//go:embed web/*.html
var webFS embed.FS

func (s *Server) pageElevators(w http.ResponseWriter, r *http.Request) {
	s.servePage(w, "web/elevators.html")
}

func (s *Server) pageRides(w http.ResponseWriter, r *http.Request) {
	s.servePage(w, "web/rides.html")
}

func (s *Server) pageRescue(w http.ResponseWriter, r *http.Request) {
	s.servePage(w, "web/rescue.html")
}

func (s *Server) pageAudit(w http.ResponseWriter, r *http.Request) {
	s.servePage(w, "web/audit.html")
}

func (s *Server) servePage(w http.ResponseWriter, name string) {
	page, err := webFS.Open(name)
	if err != nil {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}
	defer page.Close()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.Copy(w, page)
}
