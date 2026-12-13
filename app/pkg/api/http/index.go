package http

import (
	"html/template"
	"net/http"
	"path"
	"strings"

	"go.uber.org/zap"
)

// Index godoc
// @Summary Index
// @Description renders podinfo UI
// @Tags HTTP API
// @Produce html
// @Router / [get]
// @Success 200 {string} string "OK"
func (s *Server) indexHandler(w http.ResponseWriter, r *http.Request) {
	_, span := s.tracer.Start(r.Context(), "indexHandler")
	defer span.End()

	tmplPath := path.Join(s.config.UIPath, "vue.html")
	tmpl, err := template.New("vue.html").ParseFiles(tmplPath)
	if err != nil {
		s.logger.Error("failed to parse UI template", zap.String("path", tmplPath), zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := struct {
		Title  string
		Logo   string
		Prefix string
	}{
		Title:  s.config.Hostname,
		Logo:   s.config.UILogo,
		Prefix: strings.TrimSuffix(s.config.Prefix, "/"),
	}

	if err := tmpl.Execute(w, data); err != nil {
		s.logger.Error("failed to execute UI template", zap.String("path", tmplPath), zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
